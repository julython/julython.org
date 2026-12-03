# Proposal

## Why

The about page hardcodes all of its copy in `internal/features/help/about.templ`, so it can only render in English and translators cannot edit the strings. Moving the copy to i18n keys lets the page render in any supported locale and matches every other help feature page.

## What Changes

- Read the about page copy through `i18n.T(ctx, "...")` and route it through an `about:` namespace in `internal/i18n/locales/en.yaml`, grouped by section (`intro` / `goals` / `fairplay` / `antipatterns` / `future` / `contact`) so translators can locate each string.
- Keep emoji icons and the `mailto:` link / markup as-is (not language-dependent).
- Sync to `en.yaml`; let `make i18n` generate translation labels into `es.yaml` / `pt.yaml` (placeholder output).

## Capabilities

### Modified Capabilities

- `help`: the about page currently renders static English copy straight from the template; it now renders localized copy resolved through i18n keys under an `about:` namespace. The on-screen wording for English is unchanged — only the source of the strings changes, so translations (`en`, `es`, `pt`) are honored.

## Impact

- `internal/features/help/about.templ` — refactor hardcoded text into `i18n.T` calls and add the i18n import (`github.com/invopop/ctxi18n/i18n`).
- `internal/i18n/locales/en.yaml` — add the `about:` namespace and all keys (multi-line strings with `>-`, single-line strings double-quoted).
- Regenerate templ (`make templ`) after editing the template.
- `make i18n` verifies every key is detected; `make dev` confirms the page renders identically on `en`.

## Out of Scope

- Localizing any other page (help, blog, profile, projects, etc.).
- Providing real translations in `es.yaml` / `pt.yaml` — only auto-generated labels, for now.
- The help page itself still uses literal `helpHeading` strings and is not localized in this change.
