# Proposal

## Why

The project assistant ("webchat") on project detail pages runs entirely in the browser and is built on two aging pieces: `@mlc-ai/web-llm` v0.2.82 (current release is v0.2.89, with newer model families and fixes) and Chrome's built-in Prompt API used through a stale call shape. The Chrome path concatenates the system prompt into the user message instead of passing it as an `initialPrompts` system message, and the model registry still offers only Llama 3.2 1B. Newer browser-AI capabilities (structured session prompts, sampling modes, richer model options in web-llm) are unused, so reply quality and reliability lag what the platform now supports.

## What Changes

- Upgrade the vendored `@mlc-ai/web-llm` package from 0.2.82 to 0.2.89 (Makefile pin + re-vendor via `make setup`).
- Fix the Chrome Prompt API integration in `web/js/llm.ts`: pass the system prompt via `initialPrompts: [{ role: "system", ... }]` at session creation instead of string-concatenating it into every user prompt; align `availability()`/`create()` options.
- Expand the WebLLM model registry with LFM2.5-1.2B-Instruct (verified in the v0.2.89 catalog: ~1001 MB, 4K context, low-resource), alongside the existing Llama 3.2 1B.
- Reuse the loaded session across chat turns instead of destroying and recreating it on every message (web-llm engine and Chrome sessions both support multi-turn context), while keeping per-metric AI review behavior intact.
- Add a stop control that cancels an in-progress response on both runtimes (AbortController for the Chrome Prompt API, `interruptGenerate()` for WebLLM), leaving the partial answer visible.
- Carry the previous exchange's topic into follow-up questions: the client echoes the last `contextMetric` back to the chat-context endpoint, and the server reuses it when a follow-up matches no topic keyword instead of falling back to README.
- Make player-page metric tiles actionable: when metric AI is available for a project, tiles on the player page link to the project page with an `?ai={metric}` parameter, and the project page scrolls to the assistant panel and starts that metric's AI review automatically.
- Fix player-page recent commits: the author link rendered an empty `/player/` (the row never carried the joined username), and the commit SHA was plain text — it now links to GitHub with a short hash, matching the project page's commit list.
- Give the project page's commit rows the same look as the player page's: author avatar (initials fallback for commits without a linked user), "author pushed to project" line with the author linking to their player page, and card styling — while keeping the project page's verified/flagged badges, languages, and date.
- Keep the existing fallback chain (Chrome Prompt API → WebLLM) and the cache-clear UI working with the new versions.

Out of scope: server-side LLM providers, auth/permissions for chat, model warm-up/preloading (the download is large and many visitors never use the assistant), and any change to the analysis (L1) pipeline.

## Capabilities

### New Capabilities

- `projects/webchat`: Browser-based project assistant behavior — how the assistant obtains model context from the server, which in-browser AI runtimes are used and in what order, how sessions and models are managed, and how cache/download state is presented.

### Modified Capabilities

(none — the existing `projects` spec covers listing/detail/board/rescan; the assistant is new spec-level behavior not yet covered there)

## Impact

- `Makefile` (WEBLLM_VERSION pin), `web/vendor/mlc-web-llm` (re-vendored, gitignored)
- `web/js/llm.ts`, `web/js/analyzer.ts`, `web/js/llm-worker.ts` (browser bundle sources)
- `cmd/assetgen` unchanged unless the vendored package layout changes in 0.2.89
- `internal/features/projects/chat_context.go` + `internal/metrics/chat_context.go` (optional `previousTopic` field on the chat-context request; topic carry-over when no keyword matches)
- `internal/components/analysis` (shared tile component gains an optional project-slug link mode), `internal/features/players` (board cards pass the slug when metric AI is enabled; recent-commit rows gain the GitHub URL and username)
- `internal/db/queries/commits.sql` (`GetCommitsByUserAndGame` selects the stored commit URL; `GetCommitsByProject` left-joins users for the commit author's username/avatar) + regenerated SQLC types
- `internal/features/projects/projects.templ` only if new UI controls are needed (stop button)
- `POST /api/projects/{id}/analysis/chat-context` gains an optional request field; response shape unchanged
- Users with cached models will re-download when the model id changes