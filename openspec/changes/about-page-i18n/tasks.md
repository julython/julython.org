# Tasks

## 1. Add the `about:` namespace to en.yaml

- [x] 1.1 Add an `about:` namespace to `internal/i18n/locales/en.yaml` with keys `about.intro.title/body/bodyFollowUp`, `about.goals.title/body/cards.{fun,learn,kind}.emoji/title/body`, `about.fairplay.title/body/rulesHeading/rules` (block scalar, 4 rules), `about.antipatterns.title/body/disclaimer`, `about.future.title/body/majordomoTitle/majordomoBody/majordomoBodyFollowUp`, `about.contact.body/email` (multi-line strings as `>-`, single-line as double-quoted). Verify by running `make i18n` and confirming it reports "up to date" with all keys detected (no missing-key warnings).

## 2. Refactor about.templ to resolve copy through i18n keys

- [x] 2.1 Add the `github.com/invopop/ctxi18n/i18n` import to `internal/features/help/about.templ` and regenerate (`make templ`) — verify the templ compiles with no errors.
- [x] 2.2 Replace every hardcoded about-page string with `i18n.T(ctx, "about.<key>")` (heading titles, intro/goals/fairplay/antipatterns/future bodies, card titles/bodies, the "What counts" sub-heading, and contact). Keep emoji icons and the `mailto:help@julython.org` link literal. Verify by loading the page in `make dev` that it renders identically to before and a grep for remaining hard-coded copy returns nothing.

## 3. Render the fair-play rules as list items

- [x] 3.1 Split `about.fairplay.rules` on newlines and render each line as its own `<li>` (preserving the list styling). Verify in `make dev` that all four rules render as separate list items on the English page.

## 4. Verify localized rendering

- [x] 4.1 Run `make i18n` again and confirm `internal/i18n/locales/es.yaml` and `pt.yaml` now contain the new `about.*` keys (auto-generated labels are expected). Verify by grepping those files for the new keys.
- [ ] 4.2 With `make dev`, load the about page with `lang=es` and confirm the localized (translated-label) copy renders and the layout matches English. Verify by comparing the rendered page against the English render. (Blocked: Ollama unavailable for es/pt translation sync)
- [x] 4.3 Run `make test tests=./internal/features/help/` and confirm no regressions. Verify by the green test run.

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result updates `openspec/specs/help/spec.md`.
