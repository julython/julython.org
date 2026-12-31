# Proposal

## Why

The profile update functionality exists in the codebase but needs to be verified and potentially enhanced. Users should be able to update their display name at minimum. The current implementation appears to support name updates via the settings page, but we need to ensure it works correctly and consider if additional profile fields should be editable.

## What Changes

- Verify the existing profile update functionality works correctly
- Ensure users can update their display name from the settings page
- Confirm validation rules are enforced (non-empty, max 120 characters)
- Verify the updated name persists to the database
- Verify the updated name is reflected in the session and UI

## Capabilities

### New Capabilities

None - this change verifies existing functionality.

### Modified Capabilities

None - no requirement changes, just verification of existing behavior.

## Impact

- **Code**: `internal/features/profile/profile.go` (UpdateSettings handler), `internal/services/users.go` (UpdateProfile method), `internal/db/users.sql.go` (UpdateUser query)
- **UI**: `internal/features/profile/settings.templ` (settings form)
- **Tests**: `internal/features/profile/profile_test.go` (existing tests cover the update flow)
- **Database**: `users` table (name column)
- **Session**: Session user data (name field)

## Out of Scope

- Adding new profile fields (bio, location, website, etc.)
- Changing username (requires different validation and may have uniqueness constraints)
- Changing avatar URL (handled separately through GitHub OAuth)
- Email management
- Profile privacy settings