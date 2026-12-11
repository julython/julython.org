# Spec Delta

## ADDED Requirements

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