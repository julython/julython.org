# Help

## Purpose

Serve static informational pages: help, about, and privacy.

## Requirements

### Requirement: Static pages

The system SHALL serve the help, about, and privacy pages at their respective routes.

#### Scenario: Help page

- **WHEN** the help route is requested
- **THEN** the help page is rendered within the site layout

#### Scenario: About page

- **WHEN** the about route is requested
- **THEN** the about page is rendered within the site layout

#### Scenario: Privacy page

- **WHEN** the privacy route is requested
- **THEN** the privacy page is rendered within the site layout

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