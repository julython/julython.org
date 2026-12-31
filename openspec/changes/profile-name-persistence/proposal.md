# Proposal

## Why

The profile-update change implemented two behaviors that are not yet documented in the profile spec: (1) a user's display name update must persist to the database and be reflected in the session and UI after reload, and (2) OAuth login must preserve a user's locally-changed display name instead of overwriting it with the provider's name. The spec should describe these behaviors so future changes don't regress them.

## What Changes

- Add a requirement to the `profile` capability: display name updates persist to the database and the session, and the updated name is shown after reload.
- Add a requirement to the `profile` capability: OAuth sign-in preserves the user's locally-changed display name (avatar may still sync from the provider).
- Sync the delta spec into `openspec/specs/profile/spec.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `profile`: Two new requirements added — display name persistence across sessions, and preservation of local name changes on OAuth sign-in.

## Impact

- **Spec**: `openspec/specs/profile/spec.md` (new requirements)
- **Code**: none — the behaviors are already implemented in `internal/features/profile/profile.go` (session update) and `internal/services/users.go` (OAuth login preserves name). This change only documents them.

## Out of Scope

- Changing how avatar or username sync from the provider works
- Adding new profile fields
- Any code changes