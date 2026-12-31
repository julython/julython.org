# Spec Delta

## ADDED Requirements

### Requirement: Display name persistence

The system SHALL persist a user's display name update to the database and the session, and SHALL show the updated name in the profile UI after reload.

#### Scenario: Name update persists after reload

- **WHEN** a signed-in user submits a valid display name update
- **THEN** the name is stored for the user and the profile pages show the updated name after a reload

#### Scenario: Name update survives session reload

- **WHEN** a signed-in user reloads the settings page after a successful name update
- **THEN** the settings form shows the updated name

### Requirement: Local name changes preserved on sign-in

The system SHALL preserve a user's locally-changed display name when the user signs in through an OAuth provider, and SHALL NOT overwrite the stored name with the provider's name on sign-in.

#### Scenario: Re-login keeps local name

- **WHEN** a user who has changed their display name locally signs in again through the OAuth provider
- **THEN** the stored display name remains the locally-changed name

#### Scenario: Avatar may sync from provider

- **WHEN** a user signs in through the OAuth provider and the provider supplies an avatar
- **THEN** the stored avatar is updated from the provider while the display name is left unchanged