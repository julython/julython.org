# Spec Delta

## ADDED Requirements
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