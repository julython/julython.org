# Proposal

## Why

Users have no way to remove their own account from Julython (issue #102, open since 2014, milestone 2.0). The profile feature offers settings and webhook management but no deletion path, so anyone who signs up is permanently registered with their name, avatar, email, and GitHub token stored. People expect a self-service way to delete their account, and leaving no path at all is a privacy and data-hygiene gap.

## What Changes

- Add self-service account deletion: a signed-in user can delete their own profile from Profile settings, behind an explicit confirmation step.
- Before deleting, the system checks the user's GitHub repositories for active Julython webhooks; if any are found, deletion is blocked with a message asking the user to remove them first from the profile webhooks page. If the check cannot complete (GitHub unreachable or token invalid), deletion proceeds and the failure is logged.
- Deletion is a soft delete: the user is marked inactive, their name/username/avatar are anonymized, and all user identifiers (OAuth identities, emails, encrypted tokens) are removed so the account can never log in again and the original username is freed for reuse.
- The current session is destroyed on deletion and the user is returned to the home page.
- Game history is preserved: commits, player rows, and teams remain, attributed to the anonymized user row.
- New UI: a "danger zone" section on the profile settings page with a confirmation-gated delete action.

Out of scope:

- Admin or moderator deletion of other users' profiles (no admin tooling exists yet).
- Hard deletion of the `users` row or any migration relaxing foreign keys (`reports`, `audit_logs`, `analysis_metrics` reference users without CASCADE; a hard delete would also cascade away commits, players, and teams).
- Automatic removal of GitHub webhooks the user created — the gate asks users to remove them themselves; any that remain degrade gracefully (the webhook handler creates a fresh `gh-{owner}` user on the next push).
- Account data export or email-based deletion flows.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `profile`: adds account-deletion requirements — a signed-in user can permanently deactivate and anonymize their own account from settings, with confirmation, session destruction, and identifier removal; unauthenticated and unconfirmed requests are rejected, and deletion is blocked while the user has active Julython webhooks on their GitHub repos.

## Impact

- `internal/features/profile/` — new delete route and handler, settings-page danger-zone UI (`.templ` + regenerated Go), types.
- `internal/services/users.go` — new account-deletion service method (anonymize + remove identifiers, transactional).
- `internal/services/github.go` — injectable API base URL for deterministic webhook-gate tests; no production behavior change.
- `internal/config/config.go` — `GITHUB_API_BASE_URL` config setting (empty means the production API), used to point a running app at a test double.
- `internal/testutil/`, `test/e2e/` — containerized end-to-end suite outside the internal app (build tag `e2e`): the real server binary against a testcontainers Postgres and a WireMock GitHub API double.
- `internal/db/queries/users.sql` — new queries for anonymization and identifier removal; regenerate with `make sqlc`. No database migration needed (reuses the existing `is_active` column).
- `internal/i18n/locales/` — new user-facing strings, synced with `make i18n`.
- Tests: `internal/features/profile/profile_test.go`, `internal/services/users_test.go`.