# Design

## Context
The help section currently serves static pages (help, about, privacy) and supports localized content for the about page. We need to extend translation support to the help page to serve non-English users.

## Goals / Non-Goals
**Goals:**
- Provide translated help content per locale.
- Maintain fallback to English.
- Keep changes minimal and consistent with existing i18n patterns.

**Non-Goals:**
- Change the core help rendering architecture.
- Add new features beyond translation support.

## Decisions
- Use an existing i18n namespace `help:` for help page translations, following the pattern used for `about:`.
- Store translations in `internal/i18n/locales/<locale>.yaml` under the `help:` keys.
- Render help page templates using the current layout but with localized strings.
- Use `shared.Localized()` for single-placeholder injection and `shared.LocalizedMap()` for a named placeholder→component mapping when a translation string contains multiple inline elements, enabling inline links and other HTML elements within translated sentences.
- Render injected translation strings with `templ.Raw` at call sites (all injected content is repo-authored), and use the shared `text.Strong`/`text.Span`/`text.Link` components for inline translated elements with optional CSS classes.

## Risks / Trade-offs
- **Risk:** Incomplete translations causing missing content.
  **Mitigation:** Provide fallback to English and validate translations in CI.
- **Risk:** Performance impact from loading extra translation files.
  **Mitigation:** Lazy-load translations as needed.

## Migration Plan
- Add translation entries for help page messages.
- Deploy updated help page rendering to consume translations.
- Monitor production for missing translations.

## Open Questions
- Determine the initial set of supported locales.
- Decide between machine vs. human translation for help content.