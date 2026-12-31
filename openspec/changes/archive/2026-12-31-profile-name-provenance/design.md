# Design

## Context

See proposal.md — Why. Current state: `OAuthLoginOrRegister` (internal/services/users.go) updates the avatar but no longer the name on sign-in (the `profile-update` branch removed name syncing entirely). `UpdateProfile` (internal/services/users.go) writes the name via `UpdateUser` (COALESCE-based, internal/db/queries/users.sql). The users table has no provenance column. Deletion already anonymizes the row (`AnonymizeUser`: name = 'Deleted account', username = `deleted-<hex>`, avatar NULL), satisfying the "retain a record with a fake name" requirement with no change.

## Goals / Non-Goals

**Goals:**
- Provider name syncs on sign-in until the user explicitly saves a local name.
- A saved local name is never overwritten by provider sync.
- One-way flag: once overridden, only another explicit local save can change it (no "revert to GitHub" UI in this change).

**Non-Goals:**
- Profanity filtering, reporting, or moderation tooling.
- Any change to the anonymized soft-delete flow.
- Avatar sync semantics (unchanged).

## Decisions

**Placement:** The flag lives on the `users` table and all read/write logic stays in `internal/services/users.go` (`OAuthLoginOrRegister`, `UpdateProfile`). The profile feature (`internal/features/profile`) keeps calling `UpdateProfile` unchanged — the handler does not need to know about provenance. This keeps the auth/OAuth flow and the settings flow consistent through one service.

**Column:** `name_overridden BOOLEAN NOT NULL DEFAULT false` on `users`. Alternative considered: storing `name_source` as an enum/text (`provider`/`local`). Rejected — a boolean is sufficient for the two-state policy and simpler for SQLC; an enum invites a third state the spec doesn't define.

**Query strategy:** Extend the existing `UpdateUser` query with `name_overridden = COALESCE(sqlc.narg('name_overridden'), name_overridden)` so `UpdateProfile` can set the flag in the same statement as the name. Alternative: a dedicated `MarkNameOverridden` query. Rejected — two statements means two round trips and a partial-failure window; the COALESCE pattern matches the existing query style.

**Sync condition:** In both name-relevant paths of `OAuthLoginOrRegister` (existing-identity path and webhook-link path), include `Name: db.Text(oauth.Name)` in the `UpdateUser` params only when `!user.NameOverridden`. When the provider supplies an empty name, `coalesce` behavior is unchanged (empty string would be written); guard with the existing `coalesce(oauth.Name, user.Name)` pattern only in the synced branch to avoid clearing a name when the provider returns none.

**Backfill default:** `false` for all existing rows, so current names sync from the provider on next sign-in. Alternative: default `true` to freeze existing names. Rejected — the product intent is that the GitHub name is the source of truth unless the user opts out; freezing existing rows would preserve exactly the stale/abusive names this change targets. Users who had locally changed their name before this change will see it replaced on next sign-in; they can re-save it once.

## Risks / Trade-offs

- [Existing users' pre-change local names get overwritten on next sign-in] → Acceptable per product intent; the name is recoverable from GitHub or by re-saving. Documented in the proposal's Impact section.
- [Provider returns an empty name during sync] → Guard the synced branch so an empty provider name never clears the stored name.
- [Flag is one-way; no UI to revert to provider name] → Explicitly out of scope; a future change can add a "use GitHub name" action that clears the flag.

## Migration Plan

1. `make migrate-new name=add_user_name_overridden` — add column with `NOT NULL DEFAULT false`; down migration drops it.
2. `make sqlc` to regenerate types.
3. Deploy is additive: old code ignores the new column, so no downtime or ordering constraint. Rollback = drop column; the flag's absence simply reverts to current behavior.