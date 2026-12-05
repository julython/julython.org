# Spec Delta

## Purpose
Restructure the i18n command to use English translations as default values and provide fallback to English translations when translations are missing or LLM is unavailable.

## ADDED Requirements
### Requirement: English as default translation
The system SHALL use the English translation as the default when a translation is missing for a locale.
#### Scenario: Missing translation fallback
- **WHEN** a translation key has no entry for a target locale
- **THEN** the system returns the English translation for that key
#### Scenario: LLM translation failure
- **WHEN** the local LLM responsible for generating translations is unavailable
- **THEN** the system uses the English translation as the default value

### Requirement: Inline component injection in translations
The system SHALL support injecting templ.Components into translation strings through %{placeholder} substitution, rendering the component as raw HTML within the translated text.
#### Scenario: Blog link injection
- **WHEN** the help page renders the scoring blog post reference
- **THEN** the translated sentence wraps an injected `<a>` anchor that renders as raw HTML
#### Scenario: PyCon code of conduct link injection
- **WHEN** the help page renders the code of conduct reference
- **THEN** the translated sentence wraps an injected `<a>` anchor that renders as raw HTML
#### Scenario: Inline anchors are not HTML-escaped
- **WHEN** a templ.Component is injected via `shared.Localized`
- **THEN** the resulting HTML contains the actual `<a>` element, not escaped entities

### Requirement: Structured i18n yaml format
The system SHALL store i18n translations in a structured yaml format where placeholder values are the English translations, allowing fallback without additional logic.
#### Scenario: Structured yaml generation
- **WHEN** generating i18n yaml files
- **THEN** placeholder values are populated with English translations as defaults
#### Scenario: LLM translation failure
- **WHEN** the local LLM responsible for generating translations is unavailable
- **THEN** the system uses the English translation as the default value