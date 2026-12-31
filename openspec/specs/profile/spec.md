# Profile

## Purpose

Give authenticated users a profile overview, GitHub webhook management, and account settings.

## Requirements

### Requirement: Profile overview

The system SHALL show the signed-in user's username, name, avatar, and verified emails, redirecting unauthenticated visitors to login.

#### Scenario: Unauthenticated overview

- **WHEN** an unauthenticated request hits the profile overview
- **THEN** the user is redirected to login

### Requirement: Webhook repository listing

The system SHALL list the user's GitHub repositories with pagination and indicate which already have an active Julython webhook.

#### Scenario: Missing GitHub token

- **WHEN** the user has no stored GitHub token
- **THEN** the repository list request is rejected as unauthorized

### Requirement: Add webhook

The system SHALL create a GitHub webhook on a selected repository pointing at the configured webhook URL for push events.

#### Scenario: Missing owner or repo

- **WHEN** an add-webhook request omits owner or repo
- **THEN** a bad-request response is returned

### Requirement: Delete webhook

The system SHALL delete a previously created GitHub webhook for a repository.

#### Scenario: Repository not found

- **WHEN** the repository for a delete request cannot be found
- **THEN** a not-found response is returned

### Requirement: Settings update

The system SHALL update the user's display name from form or JSON input with validation.

#### Scenario: Empty name

- **WHEN** the submitted name is empty
- **THEN** the update is rejected with a validation message

#### Scenario: Name too long

- **WHEN** the submitted name exceeds 120 characters
- **THEN** the update is rejected with a validation message

### Requirement: Display name persistence

The system SHALL persist a user's display name update to the database and the session, and SHALL show the updated name in the profile UI after reload.

#### Scenario: Name update persists after reload

- **WHEN** a signed-in user submits a valid display name update
- **THEN** the name is stored for the user and the profile pages show the updated name after a reload

#### Scenario: Name update survives session reload

- **WHEN** a signed-in user reloads the settings page after a successful name update
- **THEN** the settings form shows the updated name

### Requirement: Local name changes preserved on sign-in

The system SHALL sync a user's display name from the OAuth provider on sign-in only while the user has not explicitly saved a local display name, and SHALL preserve a user's locally-saved display name (and SHALL NOT overwrite it with the provider's name) once the user has saved one through profile settings.

#### Scenario: Re-login syncs provider name when never overridden

- **WHEN** a user who has never saved a local display name signs in again through the OAuth provider and the provider supplies a name
- **THEN** the stored display name is updated from the provider's name

#### Scenario: Re-login keeps local name

- **WHEN** a user who has saved a display name through profile settings signs in again through the OAuth provider
- **THEN** the stored display name remains the locally-saved name

#### Scenario: Avatar may sync from provider

- **WHEN** a user signs in through the OAuth provider and the provider supplies an avatar
- **THEN** the stored avatar is updated from the provider while the display name is left unchanged

#### Scenario: Saving a name marks it as locally overridden

- **WHEN** a signed-in user saves a valid display name through profile settings
- **THEN** the name is stored and the user's name is marked as locally overridden, so future sign-ins will not overwrite it

#### Scenario: New registration starts unoverridden

- **WHEN** a new user registers through the OAuth provider
- **THEN** their display name is taken from the provider and is not marked as locally overridden

### Requirement: Self-service account deletion

The system SHALL allow a signed-in user to delete their own account from profile settings, requiring an explicit confirmation step before the deletion is carried out.

#### Scenario: Confirmed deletion

- **WHEN** a signed-in user submits a deletion request with valid confirmation
- **THEN** the account is deleted, the user is signed out, and they are redirected to the home page

#### Scenario: Unauthenticated deletion request

- **WHEN** an unauthenticated request hits the deletion endpoint
- **THEN** the request is rejected and no account is deleted

#### Scenario: Missing confirmation

- **WHEN** a deletion request does not include valid confirmation
- **THEN** the account is not deleted and a validation error is returned

### Requirement: Webhook pre-check before deletion

The system SHALL check the user's GitHub repositories for active Julython webhooks before deleting an account and SHALL reject the deletion when any are found, asking the user to remove them first.

#### Scenario: Active webhooks block deletion

- **WHEN** a user with at least one GitHub repository having an active Julython webhook submits a confirmed deletion request
- **THEN** the account is not deleted and an error message directs the user to remove the webhooks from their profile webhooks page first

#### Scenario: No active webhooks

- **WHEN** a user with no active Julython webhooks submits a confirmed deletion request
- **THEN** the deletion proceeds

#### Scenario: Check cannot be completed

- **WHEN** the webhook check fails because GitHub is unreachable or the stored token is invalid
- **THEN** the deletion proceeds and the check failure is logged

#### Scenario: Delete action gated on repository check

- **WHEN** the profile settings page loads
- **THEN** the delete action is unavailable until the background repository check completes, and remains unavailable with guidance to remove the webhooks when active Julython webhooks are found

### Requirement: Anonymized soft delete

The system SHALL delete an account by deactivating and anonymizing it rather than removing the row: the user is marked inactive, their name, username, and avatar are replaced with non-identifying placeholders, and the original username is freed for reuse. Existing commits, scores, and teams SHALL remain, attributed to the anonymized account.

#### Scenario: Deleted user is anonymized

- **WHEN** an account deletion completes
- **THEN** the user is marked inactive and their name, username, and avatar no longer identify them

#### Scenario: Username freed for reuse

- **WHEN** an account is deleted
- **THEN** its former username is no longer reserved and can be assigned to another account

#### Scenario: Game history preserved

- **WHEN** a user with commits and leaderboard scores deletes their account
- **THEN** those commits and scores remain, attributed to the anonymized account

### Requirement: No re-login after deletion

The system SHALL remove all login identifiers and stored credentials (OAuth identities, email addresses, access tokens) when an account is deleted, so the deleted account can never be logged into again; a later sign-in with the same provider creates a new, separate account.

#### Scenario: Deleted account cannot log in

- **WHEN** a person attempts to sign in with the GitHub account of a deleted profile
- **THEN** the deleted account is not matched and a new account is created instead

#### Scenario: Stored tokens are removed

- **WHEN** an account is deleted
- **THEN** no OAuth access tokens or email identifiers remain stored for that account