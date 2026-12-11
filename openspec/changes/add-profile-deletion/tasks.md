# Tasks

## 1. Database queries

- [x] 1.1 Add an `AnonymizeUser` query to `internal/db/queries/users.sql`: for the given user id, set `is_active=false`, the placeholder name `Deleted account`, the provided anonymized username, and `avatar_url=NULL` (do not touch ban columns). Verify: `make sqlc` regenerates cleanly and `go build ./...` passes.

## 2. Service layer

- [x] 2.1 Give `UserService` transaction capability: add the connection pool (or a minimal begin interface) to `NewUserService`/`MustNewUserService` and update the call sites in `internal/api/router.go` and `internal/testutil/db.go`. Verify: `go build ./...` passes and the existing `make test` suite is green with no behavior change.
- [x] 2.2 Implement `DeleteAccount(ctx, userID)` in `internal/services/users.go`: one transaction running `AnonymizeUser` (username = `deleted-` + first 12 hex chars of the user UUID) plus the existing `DeleteUserIdentifiersByUser`, per design.md. Add tests in `internal/services/users_test.go` following existing patterns: user ends inactive and anonymized, all identifiers (OAuth, emails, tokens) are gone, and the user's commits and player rows remain. Verify: `make test tests=./internal/services/` passes.

## 3. Profile feature (HTTP + UI)

- [x] 3.1 Make `GitHubService`'s API base URL injectable in `internal/services/github.go`: add an exported constructor variant taking a base URL, with `NewGitHubService` defaulting to the production URL. Add service tests using an httptest server covering `ListRepos(includeWebhooks=true)` webhook fetching against the fake server. Verify: `make test tests=./internal/services/` passes and production behavior is unchanged (default URL).
- [x] 3.2 Extract the active-webhook matching rule (active webhook whose URL starts with the configured `webhookURL`) into a shared helper in `internal/features/profile` used by both `WebhookRepos` and the new gate. Add a `POST /profile/delete` route and handler in `profile.go`: reject unauthenticated requests, require the `confirm=delete` form field (validation error re-rendered on the settings page when missing), run the webhook gate per design.md (block with a validation error directing to `/profile/webhooks` when active Julython webhooks are found; proceed and log when the check cannot complete), then call `DeleteAccount`, destroy the session, and redirect to `/` with 303; log the deletion. Add handler tests in `profile_test.go` covering: confirmed deletion (session destroyed, redirect), unauthenticated rejection, missing/invalid confirmation rejection, deletion blocked when webhooks exist, deletion proceeds when no webhooks, and deletion proceeds when the check fails. Verify: `make test tests=./internal/features/profile/` passes.
- [x] 3.3 Add a danger-zone card to `internal/features/profile/settings.templ` below the existing name form: warning copy, confirmation checkbox (`confirm=delete`), and a delete button posting to `/profile/delete`, following the existing card pattern and tab indentation. Verify: `make templ` regenerates cleanly and the settings page renders the new card.
- [x] 3.4 Add the new user-facing strings in the templ/Go code first, then run `make i18n` to sync locales. Verify: the new `profile.*` keys are present in `internal/i18n/locales` for every supported locale.

## 4. Integration verification

- [ ] 4.1 Run the full `make test` suite and `openspec validate add-profile-deletion`. Then exercise the flow manually with `make dev`: sign in, add a webhook to a repo, attempt deletion and confirm it is blocked with a message directing to the webhooks page; remove the webhook, delete the account, confirm in the database that the user row is inactive/anonymized with no identifiers left, then sign in again with the same GitHub account and confirm a new, separate account is created. Verify: all steps succeed and no test regresses.

## Workflow follow-up

- Archive the change once implementation is verified and reviewed (`openspec-archive-change`).
- Close GitHub issue #102 when the change is merged and deployed.