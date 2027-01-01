# Spec Delta

## Purpose

Deltas to the projects capability: the project detail page's recent-commits list gains parity with the player page's commit rows.

## ADDED Requirements

### Requirement: Project commit rows show author identity

The system SHALL render each recent commit on the project page with the author's avatar (falling back to initials when the commit has no linked user), an "author pushed to project" line in which the author links to their player page when known, and the same card styling used by the player page's recent commits, while continuing to show verified/flagged state, languages, and the commit date.

#### Scenario: Commit with a linked user

- **WHEN** a visitor views recent commits on a project page and a commit's author has a Julython account
- **THEN** the row shows the author's avatar, the author's name links to their player page, and the row uses the player page's card styling

#### Scenario: Commit without a linked user

- **WHEN** a commit has no linked Julython user
- **THEN** the row shows an initials avatar and the author name is not a link