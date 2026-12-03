# Spec Delta

## ADDED Requirements

### Requirement: Localized about page
The system SHALL render the informational pages (help, about, privacy) with copy that reflects the visitor's preferred locale (`en`, `es`, `pt`), instead of a single hard-coded language. About page copy lives under an `about:` i18n namespace, grouped by section, so translators can locate and translate each string.

#### Scenario: About page renders in the visitor's language
- **WHEN** a visitor requests the about page with `lang=es`
- **THEN** the about page displays its intro, goals, fair-play, anti-patterns, future, and contact copy translated into Spanish

#### Scenario: About page falls back to English
- **WHEN** a visitor's preferred locale has no translation for an about page string
- **THEN** the about page displays the English copy from `en.yaml`

#### Scenario: About page contains no hard-coded copy
- **WHEN** the about page template is rendered for any supported locale
- **THEN** every visible string comes from i18n keys under the `about:` namespace rather than a literal string in `about.templ`
