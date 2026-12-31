# Proposal

## Why

Display names are publicly visible on the leaderboard, profile pages, and players page, and the current behavior (never overwrite a name once set locally, and never sync it from the provider after registration) lets a user set an abusive or misleading name that persists forever, while also preventing users who never customized their name from keeping it aligned with their GitHub profile. Treating the GitHub name as the default source of truth — while still honoring an explicit local choice — reduces abuse and keeps names current.

## What Changes

- Add a `name_overridden` flag to the users table, set to true only when a user explicitly saves a display name via profile settings.
- On OAuth sign-in, sync the display name from the provider only while `name_overridden` is false; once a user has saved a local name, the local name is preserved permanently (avatar sync is unchanged).
- New OAuth registrations start with `name_overridden = false`, so their provider name remains syncable until they edit it locally.
- Existing accounts start with `name_overridden = false` (backfill default), meaning their stored name will sync from the provider on next sign-in until they save a name locally.
- Account deletion behavior is unchanged: deleted accounts are already anonymized with a placeholder name (`Deleted account`) and a fake username, retaining a non-identifying record.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `profile`: The "Local name changes preserved on sign-in" requirement is replaced by provider-name-sync-with-local-override semantics: the provider name syncs on sign-in until the user explicitly saves a local name, after which the local name is preserved.

## Impact

- Database: new migration adding `users.name_overridden` (boolean, not null, default false); SQLC regeneration.
- `internal/services/users.go`: `UpdateProfile` marks the name as overridden; `OAuthLoginOrRegister` conditionally syncs the name in both the existing-identity and webhook-link paths.
- `internal/db/queries/users.sql`: `UpdateUser` gains an optional `name_overridden` parameter (or a dedicated query is added).
- Tests: existing OAuth name-preservation tests updated to cover both the synced and overridden branches.
- Out of scope: profanity/blocklist filtering, name reporting, admin moderation tooling, and any change to the anonymized-deletion flow. The GitHub name itself can still be offensive; provider-side moderation and existing admin ban tooling remain the abuse backstop.