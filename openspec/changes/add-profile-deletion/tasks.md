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

- [x] 4.1 Add e2e harness support to `internal/testutil`: `SharedConnStr` (host-reachable DSN for the shared test Postgres container), exported `TestPassword`, and `LoginAsURL` extracted from `LoginAs` so external tests can sign in against any base URL. Add `TestReLoginAfterDeleteCreatesNewAccount` in `internal/services/users_test.go` covering the spec scenario that a re-login with the same GitHub identity after deletion creates a new, separate account (the GitHub OAuth endpoints are not mockable at the app level, so this stays a service test). Verify: `make test tests=./internal/services/` passes.
- [x] 4.2 Add the containerized end-to-end suite `internal/e2e` (build tag `e2e`, run via `make test-e2e`): build the server from source and run it against a testcontainers Postgres plus a WireMock container standing in for the GitHub API through the `GITHUB_API_BASE_URL` config setting. Exercise the full flow: sign in, add a webhook through the app, confirm deletion is blocked with a message directing to the webhooks page, remove the webhook, delete the account, confirm in the database that the user row is inactive/anonymized with no identifiers left, and confirm the deleted account can no longer sign in. Verify: `make test-e2e` passes.
- [x] 4.3 Run the full `make test` suite and `openspec validate add-profile-deletion`. Verify: all tests green and the change validates.

## Workflow follow-up

- Archive the change once implementation is verified and reviewed (`openspec-archive-change`).
- Close GitHub issue #102 when the change is merged and deployed.