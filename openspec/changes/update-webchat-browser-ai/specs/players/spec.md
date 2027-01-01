# Spec Delta

## Purpose

Defines the public player page: board cards for a player's projects and their recent commits.

## ADDED Requirements

### Requirement: Recent commits link to GitHub

The system SHALL render each recent commit on the player page with its abbreviated SHA linking to the commit on GitHub (full SHA as the tooltip), matching the project page's commit list, and SHALL link the commit author to the author's player page.

#### Scenario: Commit SHA links to GitHub

- **WHEN** a visitor views recent commits on a player page
- **THEN** each commit's short SHA links to the commit's GitHub URL in a new tab, with the full SHA shown on hover

#### Scenario: Author links to the player page

- **WHEN** a visitor views recent commits on a player page
- **THEN** the commit author's name links to that author's player page