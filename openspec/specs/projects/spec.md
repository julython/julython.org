# Projects

## Purpose

List and detail registered projects, show their analysis board and game activity, and let owners trigger re-analysis.

## Requirements

### Requirement: Project listing

The system SHALL list active projects with search, service filtering, and cursor-based pagination.

#### Scenario: Search filter

- **WHEN** the list is requested with a search term
- **THEN** only matching active projects are returned

#### Scenario: Cursor pagination

- **WHEN** more results exist than the page size
- **THEN** a next cursor is provided pointing at the last returned project

### Requirement: Project detail

The system SHALL show a project's metadata, analysis board, game activity summary, and recent commits.

#### Scenario: Unknown slug

- **WHEN** a project detail is requested for a slug that does not exist
- **THEN** a not-found response is returned

### Requirement: Project commit rows show author identity

The system SHALL render each recent commit on the project page with the author's avatar (falling back to initials when the commit has no linked user), an "author pushed to project" line in which the author links to their player page when known, and the same card styling used by the player page's recent commits, while continuing to show verified/flagged state, languages, and the commit date.

#### Scenario: Commit with a linked user

- **WHEN** a visitor views recent commits on a project page and a commit's author has a Julython account
- **THEN** the row shows the author's avatar, the author's name links to their player page, and the row uses the player page's card styling

#### Scenario: Commit without a linked user

- **WHEN** a commit has no linked Julython user
- **THEN** the row shows an initials avatar and the author name is not a link

### Requirement: Analysis board

The system SHALL render an analysis board of metric tiles with levels and scores and SHALL compute earned points from score times level.

#### Scenario: Metric tiles

- **WHEN** analysis metrics exist for a project
- **THEN** a tile is shown per metric with its level and score

### Requirement: Edit permission

The system SHALL allow editing or rescanning a project only for an admin or the project owner.

#### Scenario: Non-owner edit attempt

- **WHEN** a non-owner without admin role attempts to rescan a project
- **THEN** the rescan control is not offered

### Requirement: L1 rescan

The system SHALL allow an owner to trigger a new L1 analysis scan for an eligible GitHub project.

#### Scenario: Private project rescan

- **WHEN** the project is private
- **THEN** the rescan is disabled with a private reason