# Tasks

## 1. i18n Command Redesign

- [x] 1.1 Create structured i18n yaml format where placeholder values are English translations and verify format correctness
- [x] 1.2 Implement LLM translation fallback to use English translation when needed and verify behavior
- [x] 1.3 Add validation to ensure missing translations default to English and verify correctness
- [x] 1.4 Write unit tests for the i18n command redesign and verify test coverage
- [x] 1.5 Update CI pipeline to run i18n validation and structured yaml checks
- [x] 1.6 Locate any 'legacy default' translation entries and replace them with English translations and verify the replacement

## 2. Internationalization Setup

- [x] 2.1 Add `help` namespace to i18n locale files and verify schema with `make i18n`
- [x] 2.2 Update help page template to use `shared.Localized()` for inline link injection (`blogPostLink()`, `pyConPage()`) and verify rendering with local test

## 3. Translation Content Creation

- [x] 3.1 Create `en.yaml` entries for ALL help page text (paragraphs, table headers/cells, list descriptions, inline HTML elements like `<strong>`) and verify file format with `make i18n`
- [x] 3.2 Add Spanish (`es.yaml`) translations for ALL help page text and verify validation
- [x] 3.3 Add Portuguese (`pt.yaml`) translations for ALL help page text and verify validation

## 4. Implementation

- [x] 4.1 Extract all hardcoded English strings from help page template into `i18n.T()` calls, create corresponding translation keys in `en.yaml`, and verify rendering with unit test
- [x] 4.2 Add fallback to English translations when locale is missing and verify fallback behavior with test
- [x] 4.3 Update CI pipeline to run translation validation and verify pipeline passes

## 5. Verification

- [x] 5.1 Run help page integration test and verify correct language rendering with injected inline components (anchors render as HTML, not escaped, across all locales)
- [x] 5.2 Perform manual verification of help page in supported locales

## 6. Inline Component Injection

- [x] 6.1 Implement `shared.Localized()` helper that accepts a context, placeholder name, and templ.Component, returning a c18n.M value for HTML injection, and verify behavior with unit test
- [x] 6.2 Write unit tests verifying that injected components render as raw HTML (not escaped), render with active locale context, and handle render errors gracefully
- [x] 6.3 Document the `shared.Localized()` API and the responsibility of callers to escape user-controlled text

## 7. Shared Text Components and Injection API Refinement

- [x] 7.1 Replace the duplicated `Unsafe()` helpers (help, blog, game) with `templ.Raw` at call sites
- [x] 7.2 Add shared `text.Strong`/`text.Span`/`text.Link` components (key-based translation with optional CSS classes) and convert inline translated `<strong>`/`<span>`/`<a>` patterns across templates
- [x] 7.3 Teach `i18nsync` to extract translation keys from the shared text components and add a CI `-check` mode that fails on keys missing from a locale
- [x] 7.4 Replace `shared.LocalizedM()` with `shared.LocalizedMap()` so multi-placeholder injection reads as a placeholder-to-component mapping