# i18n Specification

## Purpose

Define the rules and requirements for the `shared.Localized()` and `shared.LocalizedMap()` helpers that enable injecting templ.Components into translation strings, and establish guidelines for safe embedded HTML within translated text.

## Requirements

### Requirement: Localized HTML injection helper

The system SHALL provide a `shared.Localized()` helper that accepts a context, placeholder name, and a templ.Component, returning a `c18n.M` value that renders the component as raw HTML when `c18n.M.Replace` substitutes `%{placeholders}`.

#### Scenario: Localized helper returns injectable value

- **WHEN** `shared.Localized` is called with a templ.Component
- **THEN** it returns a value that, when substituted by `c18n.M.Replace`, renders the component's HTML output

#### Scenario: Component renders with active locale context

- **WHEN** the injected component calls `i18n.T()` internally
- **THEN** it uses the locale from the context passed to `Localized`

#### Scenario: Render errors produce empty output

- **WHEN** the component's Render method returns an error
- **THEN** the substituted value is an empty string (no crash, no partial output)

### Requirement: Multi-placeholder mapping helper

The system SHALL provide a `shared.LocalizedMap()` helper that accepts a context and a mapping of placeholder names to templ.Components, returning a `c18n.M` value that substitutes each matching `%{placeholder}` in a translation string.

#### Scenario: Mapping helper substitutes named placeholders

- **WHEN** `shared.LocalizedMap` is called with a map of placeholder names to components
- **THEN** each `%{name}` placeholder in the translation string is replaced with the corresponding component's rendered HTML

#### Scenario: Mapped components render with active locale context

- **WHEN** a mapped component calls `i18n.T()` internally
- **THEN** it uses the locale from the context passed to `LocalizedMap`

### Requirement: Embedded HTML in translated text

The system SHALL allow embedded HTML elements (anchors, strong, em, etc.) within translated strings via component injection, while ensuring callers are responsible for escaping any user-controlled text.

#### Scenario: Anchor tags rendered inline

- **WHEN** a templ.Component renders an `<a>` element and is injected via `Localized`
- **THEN** the anchor appears as raw HTML within the surrounding translated sentence

#### Scenario: Inline HTML elements (strong, em) rendered inline

- **WHEN** a templ.Component renders inline HTML elements
- **THEN** they appear as raw HTML within the surrounding translated sentence

#### Scenario: User-controlled content is not escaped by Localized

- **WHEN** a templ.Component includes user-controlled text
- **THEN** the caller must ensure the text is escaped through templ's native text nodes, never unsafe HTML

#### Scenario: Injected anchors are not double-escaped

- **WHEN** a templ.Component is injected via `Localized`
- **THEN** the resulting HTML contains the actual element, not HTML-escaped entities (e.g., no `&lt;a`)