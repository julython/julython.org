# Design

## Context

See proposal.md — Why. Current state that shapes the approach:

- The `users` table already has `is_active` (indexed) and an `updated_at` trigger; no migration is needed for a soft delete.
- The existing `DeactivateUser` query also sets `is_banned=true`/`banned_reason` — it is a ban operation, not a deletion, and would pollute `ListBannedUsers`.
- `DeleteUserIdentifiersByUser` already exists and removes all identifier rows (OAuth identities, emails, and the encrypted GitHub token stored in identifier `data`).
- Hard delete is blocked by non-cascading FKs (`reports`, `audit_logs`, `analysis_metrics`) and would cascade away `commits`, `players`, and `teams` — rejected in the proposal.
- `OAuthLoginOrRegister` matches by identifier key, then verified email, then username; once identifiers are gone and the username is anonymized, a repeat sign-in falls through to "create new user" with no code changes.
- No production code uses transactions yet; sqlc generates `Queries.WithTx`, and `UserService` currently holds only `*db.Queries`. Constructor call sites: `internal/api/router.go` and `internal/testutil/db.go`.
- Webhook detection already exists: `GitHubService.ListRepos(includeWebhooks=true)` fetches each repo's webhooks, and the `WebhookRepos` handler marks a repo as linked when a webhook is `Active` and its URL starts with the configured `webhookURL`. The user's GitHub token lives in `user_identifiers` and is removed by `DeleteAccount`, so any webhook check must run before deletion. `GitHubService` has a hardcoded API base URL and no tests today; `profile_test.go` never mocks GitHub.

## Goals / Non-Goals

**Goals:**

- One atomic operation: anonymize the user row and remove all identifiers, or nothing happens.
- Reuse existing schema and queries wherever possible; no migration.
- Keep the deletion surface entirely within the existing profile feature.
- Give users a chance to clean up webhooks they control before losing access to the webhooks page.

**Non-Goals:**

- Automatic webhook cleanup (the gate asks users to remove webhooks themselves), admin deletion, hard delete, FK migrations, data export (see proposal).
- Changing leaderboard/players queries to hide deleted users.

## Decisions

**Placement** (per project rule):

- `internal/features/profile` owns the HTTP surface: the new route, handler, settings-page danger-zone UI (`.templ`), and i18n strings.
- `internal/services` (`UserService` in `users.go`) owns the deletion logic as a new `DeleteAccount(ctx, userID)` method — user lifecycle already lives there (`OAuthLoginOrRegister`, `UpdateProfile`).
- `internal/db/queries/users.sql` owns the new SQL; regenerate with `make sqlc`. No new packages; `internal/shared` untouched.

**Soft delete via a new `AnonymizeUser` query, not `DeactivateUser`.** A dedicated query sets `is_active=false` plus placeholder identity fields without touching ban columns. Alternative (reuse `DeactivateUser`) rejected: deletion is not a ban and would surface the user in banned-user listings.

**Anonymization format:**

- `username`: `deleted-` + first 12 hex chars of the user UUID (20 chars, fits `VARCHAR(25)`, unique per user, frees the original username).
- `name`: fixed placeholder `Deleted account` (no uniqueness constraint).
- `avatar_url`: `NULL`.

**Transaction via pool-aware `UserService`.** Add the `*pgxpool.Pool` (or a minimal `Begin` interface) to `NewUserService`/`MustNewUserService` and run anonymize + `DeleteUserIdentifiersByUser` in one transaction using the generated `WithTx`. Order matters and partial failure is not acceptable: anonymize-first-then-identifier-delete-failure would leave a loginable anonymized account (OAuth re-link via username), and identifier-first-then-anonymize-failure has the same hole via the username-match path. Two constructor call sites (`router.go`, `testutil/db.go`) need updating. Alternative considered: a single data-modifying CTE statement (atomic without wiring changes) — rejected as too clever for future maintainers; the pool wiring is the standard sqlc pattern and enables future transactions.

**Route and confirmation:** `POST /profile/delete`, form-encoded (browsers cannot issue `DELETE` from a plain form; HTMX is optional here). The settings danger-zone form includes a confirmation checkbox (`confirm=delete`); the handler rejects requests without it with a validation error re-rendered on the settings page. Alternative (type-your-username confirmation) rejected as excessive friction for this site; the JS confirm dialog is UX sugar only — server-side field validation is the gate.

**Webhook gate before deletion.** After confirmation validation and before `DeleteAccount`, the handler checks for active Julython webhooks: skip the check when the user has no GitHub token (webhooks can only exist if one was used); otherwise page through `ListRepos(includeWebhooks=true)` applying the same matching rule as the webhooks page (active webhook whose URL starts with the configured `webhookURL`), extracted into a shared helper so `WebhookRepos` and the gate use one rule. Any match → reject with a validation error on the settings page directing the user to `/profile/webhooks`; deletion does not run. Check errors (invalid/expired token, GitHub unreachable) → log a warning and proceed: a user with a dead token cannot manage webhooks through the UI either, so blocking would trap them, and leftover webhooks degrade gracefully. Scan capped at ~10 pages × 100 repos to bound latency; users beyond that are vanishingly rare and the graceful-degradation path covers misses. Testability: add an injectable base URL to `GitHubService` via an exported constructor variant (defaulting to the production URL) so the block path is covered deterministically with an httptest server. The base URL is also a config setting (`GITHUB_API_BASE_URL` → `cfg.GitHubAPIBaseURL` → `profile.Register`), so a running app can be pointed at a test double; the containerized e2e suite (`internal/e2e`, build tag `e2e`) runs the real server binary against a testcontainers Postgres and a WireMock GitHub double. Alternative considered: a repo-lister interface with a fake in the profile package — rejected as more invasive to the handler's structure and leaves `GitHubService` untested.

**Background check on the settings page.** The slow repo scan runs before the user clicks delete, not when they click. The danger zone renders a disabled delete button inside an HTMX region (`hx-trigger="load"`, same pattern as the webhooks repo list) that calls `GET /profile/delete/check`. The check runs the same gate scan under a 10s context deadline and stores its outcome (`blocked`/`clear`/`failed`, count, timestamp) as a JSON string in the user's session; the swapped fragment enables the button only when the outcome permits deletion — `clear`, or `failed` (fail-open keeps deletion possible when GitHub is unreachable). `POST /profile/delete` trusts a session outcome younger than 5 minutes and otherwise re-runs the scan synchronously under the same deadline, so direct API callers keep the server-side guarantee without paying for a duplicate scan in the common path. Trade-off: with JavaScript disabled the button stays disabled — consistent with the webhooks page, which already requires HTMX to list repos.

**Session and redirect:** handler calls `session.Destroy(ctx)` (same as `auth.Logout`) and redirects to `/` with 303. Deletion is logged via zerolog.

**UI:** a second card ("danger zone") on `settings.templ` below the existing name form, following the existing card/fragment pattern. New strings go into Go/templ code first, then `make i18n` syncs `internal/i18n/locales`.

## Risks / Trade-offs

- [Commit-level PII remains: `commits.author`/`commits.email` keep original strings] → Accepted: soft delete preserves game history; removing commit PII would require hard delete or rewriting history (out of scope).
- [Deleted users still appear on historical leaderboards with placeholder names] → Accepted trade-off of history preservation; filtering by `is_active` in leaderboard queries can be a follow-up change if desired.
- [Anonymized-username collision (48-bit suffix)] → The unique index enforces it; on violation the transaction aborts, the error is logged, and deletion fails loudly. Probability is negligible.
- [Concurrent sessions in other browsers survive deletion] → scs sessions hold a `SessionUser` snapshot and expire naturally; the account cannot re-authenticate. No cheap way to revoke other sessions; documented limitation.
- [First transaction usage in the codebase] → Small, standard wiring change (`WithTx` is generated); covered by service tests.
- [Webhook gate depends on GitHub availability and a valid token] → Check failure proceeds with deletion (logged), so GitHub outages cannot trap users; the scan is capped (~1,000 repos) to bound latency; any missed webhooks degrade gracefully on the next push.

## Migration Plan

No database migration. Deploy as a normal release. Rollback = redeploy the previous binary; already-deleted accounts remain anonymized (irreversible by design, user-initiated) — no data is lost beyond identifiers, which deletion intentionally removes.