# Design

## Context

The about page (`internal/features/help/about.templ`) renders all of its copy as literal strings inside the template, so it can only ever display English and cannot be translated. The sibling help page (`help.templ`) already resolves copy through `i18n.T(ctx, "...")` (see its `SignInGate` component, which calls `i18n.T(ctx, "SignIn")`), proving that a templ component in this feature can resolve i18n keys without an explicit `context.Context` parameter — the locale middleware adds it to the context. See proposal.md for motivation.

## Goals / Non-Goals

**Goals:**
- Localize the about page so its copy is resolved through i18n keys under an `about:` namespace, grouped by section, honoring the visitor's selected locale (`en` default, with `es` / `pt` supported once translated).

**Non-Goals:**
- Localizing any other page (help, blog, profile, projects, etc.).
- Providing real `es` / `pt` translations — only the auto-generated labels from `make i18n` for now.

## Decisions

- **Group keys under an `about:` namespace, by section.** Keys are nested as `about.intro.*`, `about.goals.*` (including `cards.fun/learn/kind`), `about.fairplay.*`, `about.antipatterns.*`, `about.future.*`, `about.contact.*`. Rationale: matches the user's requested structure and the project's existing nested namespaces (`profile.`, `projects.`), so translators can locate strings. Alternative: a flat key list — rejected as hard to find for translators.
- **Resolve each string with `i18n.T(ctx, "about.<key>")`, mirroring `help.templ`.** The template's implicit context (already exercised by `SignInGate`) provides the locale, so no `AboutPage` signature change is needed.
- **Keep emoji icons and the `mailto:` link literal.** They are not language-dependent; only their surrounding copy moves to keys.
- **YAML formatting: multi-line block scalars (`>-`), single-line double-quoted.** Matches project localization conventions; `i18n.T` returns the decoded string regardless.
- **Render the four fair-play rules from one block scalar (`about.fairplay.rules`).** The task splits `rules` on newlines and renders each line as its own `<li>` (templ escapes text content, so there is no XSS). Alternative: a separate key per rule — rejected because the user explicitly designed the `>-` block to keep the list together for translators.
- **Three keys added beyond the initially listed structure**, needed so no English remains templ-hardcoded: `about.goals.body` (summary paragraph after the cards), `about.fairplay.rulesHeading` ("What counts"), and `about.contact.body` ("Questions? Reach us at"). Recorded as assumptions.

## Risks / Trade-offs

- **A translation containing a newline renders an extra list item; one without fewer.** → Mitigation: split on `\n` and trim each line so the list shape tracks the translation.
- **New keys not yet in `en.yaml` cause `i18n.T` to emit the key name.** → Mitigation: pre-load every key in `en.yaml`; run `make i18n` (expected "up to date") and regenerate templ before shipping.
- **Edit generated `es.yaml` / `pt.yaml`.** → They receive placeholder auto-generated labels now; expected, not a regression.

## Open Questions

None.
