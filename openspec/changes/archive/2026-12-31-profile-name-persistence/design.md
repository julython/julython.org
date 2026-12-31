# Design

## Context

See proposal.md - Why. The behaviors being documented are already implemented:

- **Session persistence**: `internal/features/profile/profile.go` — `UpdateSettings` updates the session user object stored under the auth session key so the new name survives reload.
- **OAuth name preservation**: `internal/services/users.go` — `OAuthLoginOrRegister` no longer overwrites the stored name with the provider's name on sign-in (avatar still syncs).

This change is spec-only: it documents these behaviors in `openspec/specs/profile/spec.md` so they are protected by the spec going forward.

## Goals / Non-Goals

**Goals:**
- Document the two implemented behaviors as spec requirements in the `profile` capability
- Keep the delta spec minimal and aligned with existing spec style

**Non-Goals:**
- Any code changes
- Changing avatar/username sync behavior
- Adding new profile fields

## Decisions

### Placement

The change is owned by the existing `profile` capability (`openspec/specs/profile/spec.md`). No new capability is introduced; both behaviors are profile-scoped. The delta spec goes at `openspec/changes/profile-name-persistence/specs/profile/spec.md`.

### ADDED vs MODIFIED

The existing "Settings update" requirement covers validation of the name input but says nothing about persistence or OAuth interaction. The new behaviors are additive concerns, so they are documented as ADDED requirements rather than modifying the existing requirement.

### Requirement granularity

Two requirements, one behavior each:
1. "Display name persistence" — update persists to database and session, shown after reload
2. "Local name changes preserved on sign-in" — OAuth sign-in keeps the local name; avatar may still sync

## Risks / Trade-offs

**Risk**: Spec-only changes can drift from implementation.
→ **Mitigation**: The behaviors are covered by existing tests (`internal/features/profile/profile_test.go` "name update persists to database", `internal/services/users_test.go` webhook-linking test asserting the name is preserved).