# Design

## Context

See proposal.md — Why. Current state:

- `web/js/llm.ts` tries Chrome's built-in Prompt API first (`window.LanguageModel` / `window.ai.languageModel`), then falls back to `@mlc-ai/web-llm` v0.2.82 (vendored via `make setup` into `web/vendor/mlc-web-llm`, gitignored; version pinned in `Makefile` as `WEBLLM_VERSION`).
- The Chrome path builds every prompt as `<instructions>\n${systemPrompt}\n</instructions>\n\n${text}` — the system prompt is string-concatenated into the user turn on every message, and a new session is created per message.
- `web/js/analyzer.ts` destroys and recreates the LLM session on every chat send (`destroyLlmSession()` before `createSession()`), so no conversation context survives between turns.
- Model registry (`MODELS` in `llm.ts`) has a single entry: `Llama-3.2-1B-Instruct-q4f16_1-MLC` (~879 MB).
- Bundling: `cmd/assetgen` runs esbuild over `web/js/analyzer.ts` and `web/js/llm-worker.ts`, aliasing `@mlc-ai/web-llm` to the vendored `lib/index.js`. Output is hashed into `web/assets/` and recorded in `internal/shared/assets_gen.go`.
- Server side (`internal/features/projects/chat_context.go`, `internal/metrics/chat_context.go`) builds system/user prompts; this change adds an optional `previousTopic` request field and topic carry-over there, nothing else.
- The chat-context response already returns `contextMetric` (the topic actually used), which the client can echo back on the next request.
- The userPrompt bundle is capped server-side at 3400 bytes (~1000 tokens) and generation at `max_tokens: 512`. Against a 4K-token model window, resending the bundle every turn leaves room for only ~2 exchanges.
- WebLLM exposes `interruptGenerate()` on the engine (verified in `web/vendor/mlc-web-llm/lib/engine.d.ts`); the Chrome Prompt API supports an `AbortSignal` on `prompt()`/`promptStreaming()`.

Constraints: no Node/npm project in-repo (vendored tarball + esbuild via Go); Chrome Prompt API is Chromium-only and gated behind hardware/flags; web-llm requires WebGPU.

## Goals / Non-Goals

**Goals:**

- Move to `@mlc-ai/web-llm` v0.2.89 without breaking the esbuild/vendor pipeline.
- Correct Chrome Prompt API usage (system role via `initialPrompts`, matching `availability()` options).
- Multi-turn chat: keep one session per (model, system-prompt) pair across turns.
- Offer a newer small model (LFM2.5-1.2B) in the registry with a sensible default.
- Let visitors stop an in-progress response on both runtimes.
- Keep follow-up questions on-topic via server-side topic carry-over.

**Non-Goals:**

- No server-side LLM calls; no changes to prompt *content* building beyond topic selection.
- No change to the analysis pipeline or metric AI review endpoint.
- No model warm-up/preloading — the download is large and many visitors never open the assistant; the model loads only when a question is sent.
- No rate limiting on the chat-context endpoint (separate concern, not part of this change).
- No new UI beyond the stop control (the existing `#llm-model-select` and cache-clear button stay).

## Decisions

**Placement:** Browser bundle changes live in `web/js/*.ts` plus the `Makefile` version pin. Topic carry-over is owned by `internal/features/projects` (the `chat_context.go` handler accepts the optional field) with the matching logic in `internal/metrics` (where `MatchMetricFromMessage` and `ChatContextInfo` already live). `cmd/assetgen`/`internal/shared` need no edits unless the vendored package layout changes in 0.2.89 (verify during implementation).

**Decision: Bump `WEBLLM_VERSION` to 0.2.89 and re-vendor.**
v0.2.83+ adds cross-origin storage, integrity verification, and OPFS caching improvements; v0.2.86+ adds Gemma 4 E2B and rebuilt libraries; v0.2.89 adds SmolLM3/LFM2.5/MiniCPM5 and fixes long-prompt argument-limit bugs relevant to our scan-snippet prompts. Alternative considered: stay on 0.2.82 and only fix the Chrome path — rejected because the model-registry goal requires the newer prebuilt catalog.

**Decision: Chrome Prompt API — pass system prompt via `initialPrompts` at `create()` time.**
`LanguageModel.create({ initialPrompts: [{ role: "system", content: systemPrompt }], expectedInputs/expectedOutputs })` per the current Prompt API spec; then `session.promptStreaming(userText)` per turn. Also pass the same options to `availability()` (the docs require matching options) and listen for `downloadprogress` via the `monitor` callback so the existing progress bubble works on the Chrome path too. Alternative considered: keep concatenation — rejected; it burns context window every turn and the model may treat instructions as user content.

**Decision: Session reuse keyed by (modelId, systemPrompt hash); evidence bundle sent once per session.**
`analyzer.ts` keeps `llmSession` plus the key it was created with. On send: fetch chat-context, compute key; if it matches the live session, reuse it; otherwise destroy and recreate. Metric AI review keeps its current create-then-destroy behavior (it uses a different system prompt and should not pollute chat context). WebLLM's `chat.completions.create` with a messages array preserves history only if we send it — so for the WebLLM path we accumulate a messages array in the session wrapper and resend it each turn (stateless engine, stateful wrapper). For the Chrome path the session object itself holds context.

**Decision: Question-only follow-ups — the scan-evidence bundle is sent once per session, not every turn.**
When the fetched `systemPrompt` matches the live session's (same topic, same model), the client sends only the raw user question to the model; the session's retained history — including the model's own generated answers — carries the scan context forward. A mismatch (new topic keyword, model change, general-chat switch) recreates the session with the full bundle. Rationale: the evidence bundle is ~1000 tokens of the 4K window; resending it every turn overflows after ~2 exchanges, while question-only follow-ups (~560 tokens/turn) sustain ~5–6. The generated output is the compressed context. Alternative considered: server-side summarization of the bundle for follow-ups — rejected; it adds a second prompt-building path and the session history already preserves the evidence verbatim.

**Decision: Stop control — covers the whole in-progress window, per-runtime cancellation, partial answer kept.**
`analyzer.ts` gains a stop button enabled from the moment a question or metric review is submitted until it completes — including model download/loading, not just streaming. (A first-use WebLLM load takes minutes, and the auto-triggered review never touched the button, which read as "always disabled.") The `LLMSession` interface gains `cancel()` for the streaming phase: the Chrome wrapper holds an `AbortController` per prompt and passes its `signal` to `promptStreaming()`; the WebLLM wrapper calls `engine.interruptGenerate()` and stops consuming the stream. Creation becomes cancellable via a module-level `cancelPendingCreation()`: the WebLLM path keeps the loading worker reference, terminates it, and races engine creation against a cancel promise (UI recovers immediately; the download truly stops); the Chrome path has no abort API, so it marks the creation canceled and destroys the session if `create()` still resolves. Canceled creations surface a sentinel `LLMCanceledError` that callers swallow silently (no error bubble). The stop click calls `llmSession.cancel()` when a session exists, otherwise `cancelPendingCreation()`; the metric AI review toggles the same button through its adapter. Alternative considered: destroying the session on stop — rejected; it would force a model reload for the next question.

**Decision: Topic carry-over — client echoes `contextMetric`, server prefers it on keyword miss.**
The chat-context response already includes `contextMetric`; `analyzer.ts` stores it and sends it back as an optional `previousTopic` field on the next request. In `chat_context.go`, when `MatchMetricFromMessage` finds no keyword and `previousTopic` is a known metric type (`isKnownMetricType`), use it as `TopicMetric` instead of defaulting to `"readme"` (keeping `UsedDefaultTopic` false and the same L1-row lookup/fallback logic). The client drops `previousTopic` when the model or page changes, and never sends one for the first question. Alternative considered: server-side per-session topic state — rejected; the endpoint is stateless and public, and the client already knows the last topic. This keeps the change additive: old clients simply never send the field.

**Decision: Player-page tiles deep-link with `?ai={metricKey}` and auto-trigger the review.**
The shared `analysis.MetricTile`/`Grid` gain an optional project slug: when set, tiles render as anchors to `/projects/{slug}?ai={metricKey}` instead of buttons. The player page passes the slug only when the project's `MetricAIEnabled` is true (new `boardInfo` field copied from `ProjectAnalysisBoard`); the project page passes none and keeps the current button + delegated-listener behavior. On the project page, `analyzer.ts` reads the `ai` parameter at load, validates it against the known metric keys, and — when `data-metric-ai-enabled` is set — scrolls to the assistant panel and calls the existing `runMetricAIReview`, reusing its session handling and error display. The parameter stays in the URL so a reload re-triggers the review. Alternative considered: client-side click handling on the player page — rejected; the player page ships no analyzer bundle, and plain links work without JavaScript and degrade gracefully.

**Decision: Player-page recent commits reuse the stored commit URL.**
The commits table stores the full GitHub URL per commit (`commits.url`, NOT NULL, written by the webhook handler), so `GetCommitsByUserAndGame` selects it and the player page renders the same short-SHA link as the project page's `CommitRow` — no URL construction from the project URL. The `RecentCommit` row also carries the joined `username` so the author link resolves (it previously rendered an empty `/player/`). Alternative considered: building `{project.url}/commit/{hash}` in the handler — rejected; the stored URL is authoritative and already what the project page links to.

**Decision: Project-page commit rows adopt the player page's row design.**
`GetCommitsByProject` left-joins `users` (on the nullable `commits.user_id`) to carry `username`/`avatar_url` into `CommitEntry`; `AvatarFallback` already renders initials when there is no avatar. The row keeps the player page's card container, avatar, "author pushed to project" line, and message block, but: the project name is plain text (the row is already on that project's page — no self-link), the author links to `/player/{username}` only when a username exists, and the project page's verified/flagged badges, languages, and absolute date are retained (badges beside the SHA link, languages/date in the meta line). "pushed to" stays hardcoded, matching the player page's existing markup. Alternative considered: extracting one shared commit-row component — rejected; the two rows carry different data (game badges/languages vs. pushed-to phrasing) and a shared component would need more parameters than it saves.

**Decision: Registry addition — LFM2.5-1.2B-Instruct-q4f16_1-MLC, keeping Llama 3.2 1B as the default.**
Verified against the v0.2.89 catalog (`src/config.ts` at the tag): `model_id: "LFM2.5-1.2B-Instruct-q4f16_1-MLC"`, `vram_required_MB: 1001.09`, `low_resource_required: true`, 4K context window. Chosen over Qwen3-1.7B/SmolLM3-3B (~2GB) to keep the opt-in download modest. Default stays Llama 3.2 1B to protect first-run download size; the chooser persists via the existing `july-llm-model` localStorage key.

**Decision: Keep the `process = undefined` esbuild banner and alias strategy.**
0.2.89 still ships `lib/index.js` in the npm package; if the layout changed, update `webLLMVendorIndex` in `cmd/assetgen/main.go` — the only acceptable Go-side edit.

## Risks / Trade-offs

- [0.2.89 API drift from 0.2.82 (engine/worker handler signatures)] → Implementation starts with a clean `make setup` + `make tailwind` build of both bundles; `WebWorkerMLCEngineHandler` usage in `llm-worker.ts` is verified against the vendored types.
- [New model ids guessed wrong → runtime 404 on model download] → Ids are read from the vendored catalog, never hardcoded from memory; a manual smoke test in Chrome is a task.
- [Multi-turn context grows past the 4K window] → Evidence bundle is sent once per session (question-only follow-ups, ~560 tokens/turn); the WebLLM wrapper still caps accumulated history (last 6 turns) and drops the oldest turns first; chat-context prompts already truncate scan snippets server-side.
- [Users with cached Llama 1B see no change; users who picked nothing get the same default] → No migration needed; cache-clear button already handles stale caches.
- [Chrome Prompt API availability varies by Chrome version/flags] → Existing fallback chain is unchanged; the fix only improves the Chrome path when it is available.
- [Topic carry-over keeps a stale topic when the visitor changes subject without keywords] → Acceptable: the model still sees the full question, and an explicit keyword always wins over the carried topic.
- [Interrupted WebLLM generation leaves the engine mid-stream] → `interruptGenerate()` is the documented API for this; the wrapper drops the in-flight stream and the next prompt starts fresh.

## Migration Plan

Single deploy: re-vendor + rebuild assets ship with the normal release. No DB migration. The chat-context API change is additive (optional `previousTopic` field), so old and new clients work against either server version. Rollback = revert the commit (vendored dir is gitignored; `make setup` re-fetches the pinned version).

## Open Questions

None — the registry addition (LFM2.5-1.2B-Instruct-q4f16_1-MLC) was verified against the v0.2.89 catalog during planning.