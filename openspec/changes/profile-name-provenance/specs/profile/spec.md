# Spec Delta

## MODIFIED Requirements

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