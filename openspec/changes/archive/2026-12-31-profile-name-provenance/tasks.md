# Tasks

## 1. Database and generated code

- [x] 1.1 Create migration `add_user_name_overridden` via `make migrate-new name=add_user_name_overridden`: up adds `name_overridden BOOLEAN NOT NULL DEFAULT false` to `users`; down drops the column. Verify: `make migrate-up` then `make migrate-down` (or psql inspection) succeeds and the column exists with default false.
- [x] 1.2 Update `UpdateUser` in `internal/db/queries/users.sql` to include `name_overridden = COALESCE(sqlc.narg('name_overridden'), name_overridden)` and run `make sqlc`. Verify: `make generate` succeeds and `db.UpdateUserParams` has a `NameOverridden pgtype.Bool` field.

## 2. Service logic

- [x] 2.1 In `UpdateProfile` (internal/services/users.go), pass `NameOverridden: db.True` (or equivalent pgtype.Bool true) in the `UpdateUser` call so saving a name marks it overridden. Verify: unit test asserting `GetUserByID(...).NameOverridden` is true after `UpdateProfile`.
- [x] 2.2 In `OAuthLoginOrRegister`, sync `Name` from the provider only when `!user.NameOverridden` in both the existing-identity path and the webhook-link path, guarding against an empty provider name clearing the stored name. Verify: tests in internal/services/users_test.go covering (a) unoverridden user's name updates from provider on re-login, (b) overridden user's name is preserved, (c) empty provider name does not clear the stored name.
- [x] 2.3 Update the existing `TestOAuthLoginWebhookUser` expectation: an unoverridden webhook-linked user now receives the provider name; add an overridden-user case. Verify: `make test tests=./internal/services/` passes.

## 3. Integration verification

- [x] 3.1 Run the full suite and confirm profile tests still pass, adding one profile-feature test that a saved name survives a simulated re-login (name overridden) while an unsaved user's name syncs. Verify: `make test` passes.