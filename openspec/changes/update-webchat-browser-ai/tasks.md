# Tasks

## 1. Vendor upgrade

- [x] 1.1 Bump `WEBLLM_VERSION` to 0.2.89 in the Makefile, run `make setup` to re-vendor, and verify `web/vendor/mlc-web-llm/lib/index.js` exists and the package version in `web/vendor/mlc-web-llm/package.json` reads 0.2.89
- [x] 1.2 Verify the vendored package layout still matches `webLLMVendorIndex` in `cmd/assetgen/main.go`; if the entry point moved, update the constant and note it in the commit
- [x] 1.3 Run `make tailwind` (assetgen) and verify both `analyzer.*.js` and `llm-worker.*.js` bundles build without esbuild errors and `internal/shared/assets_gen.go` is regenerated

## 2. Chrome Prompt API fix

- [x] 2.1 Rework `tryChromePromptAPI` in `web/js/llm.ts` to pass the system prompt via `initialPrompts: [{ role: "system", content }]` at `create()` time and pass matching options to `availability()`; verify by code review that no prompt concatenation remains and the user turn contains only the user prompt
- [x] 2.2 Wire Chrome `downloadprogress` (via the `monitor` callback) into the existing `onProgress` bubble; verify in Chrome (with the API enabled) that a first-use download shows progress in the assistant panel

## 3. Multi-turn sessions

- [x] 3.1 Add session-key tracking (modelId + system prompt) in `web/js/analyzer.ts` so consecutive chat questions reuse the live session and only recreate it when the key changes or the model select changes; verify by sending two follow-up questions in Chrome and confirming the second answer references the first exchange
- [x] 3.2 Send the scan-evidence bundle only on session creation: when the fetched `systemPrompt` matches the live session's, send only the raw question to the model; on mismatch (topic change, model change) recreate the session with the full bundle; verify in Chrome that a follow-up answer still reflects the first question's scan context and that a topic-switching question gets fresh evidence
- [x] 3.3 Add bounded message-history accumulation (last 6 turns, oldest dropped first) to the WebLLM session wrapper in `web/js/llm.ts` so follow-ups carry context on the fallback path; verify with WebLLM forced on (Chrome AI disabled) that a follow-up question is answered in context
- [x] 3.4 Keep metric AI review on its own create/destroy path; verify clicking a metric AI tile still produces a review and does not pollute the chat session context

## 4. Model registry

- [x] 4.1 Add `LFM2.5-1.2B-Instruct-q4f16_1-MLC` (~1001 MB, verified in the v0.2.89 catalog) to `MODELS` in `web/js/llm.ts`, keeping Llama 3.2 1B as the default; verify the id loads in Chrome via the assistant panel
- [x] 4.2 Verify the model chooser lists all registry entries, persists selection through `july-llm-model` localStorage, and that switching models destroys the session and shows the download notice for uncached models

## 5. Stop control

- [x] 5.1 Add `cancel()` to the `LLMSession` interface in `web/js/llm.ts`: Chrome wrapper holds an `AbortController` per prompt and passes its `signal` to `promptStreaming()`; WebLLM wrapper calls `engine.interruptGenerate()` and stops consuming the stream; verify both paths compile via `make tailwind`
- [x] 5.2 Add a stop button in `web/js/analyzer.ts` enabled only while a response streams; on cancel, keep the partial text in the bubble and re-enable the input; verify in Chrome that stopping mid-answer leaves the partial text visible and the next question works without a model reload
- [ ] 5.3 Make the stop control cover the whole in-progress window: enable it from send/review submission until completion (including model loading and the metric AI review path), and make cancel effective during creation — WebLLM terminates the loading worker and races the engine-creation promise; Chrome marks the creation canceled and destroys a late-resolving session; canceled creations recover silently via a sentinel error; verify with `make tailwind` and `make test`

## 6. Topic carry-over

- [x] 6.1 Accept an optional `previousTopic` field in `chatContextRequest` (`internal/features/projects/chat_context.go`); when `MatchMetricFromMessage` finds no keyword and `previousTopic` passes `isKnownMetricType`, use it as `TopicMetric` instead of the README default; add Go tests covering carry-over, keyword-wins, unknown-topic rejection, and first-question default; verify with `make test tests=./internal/features/projects/ ./internal/metrics/`
- [x] 6.2 In `web/js/analyzer.ts`, store `contextMetric` from each chat-context response and send it as `previousTopic` on the next request; clear it on page load and model change; verify by asking a CI-keyword question followed by "how do I run that?" and confirming the response's `contextMetric` stays `ci`

## 7. Player page assistant entry

- [x] 7.1 Add an optional project slug to the shared tile component: when set, `Grid`/`MetricTile` render as links to `/projects/{slug}?ai={metricKey}` instead of buttons; the player page passes the slug only when metric AI is enabled (add `MetricAIEnabled` to `boardInfo`), the project page keeps buttons; verify with `make templ` and `make test tests=./internal/features/players/ ./internal/features/projects/`
- [x] 7.2 In `web/js/analyzer.ts`, read the `ai` query parameter at load, validate it against the known metric keys, and when metric AI is enabled scroll to the assistant panel and run the metric review via the existing path; verify the bundle builds via `make tailwind`

## 8. Commit rows

- [x] 8.1 Select the stored commit URL in `GetCommitsByUserAndGame` (`internal/db/queries/commits.sql`), regenerate SQLC, add `URL` to `RecentCommit` and a `ShortHash()` helper in `internal/features/players`, and render the short-SHA GitHub link (full hash in `title`, new tab) mirroring the project page's `CommitRow`; verify with `make sqlc`, `make templ`, and `make test tests=./internal/features/players/`
- [x] 8.2 Give the project page's commit rows the player page's look: left-join users in `GetCommitsByProject` for username/avatar, add `Username`/`AvatarURL` to `CommitEntry`, and redesign `CommitRow` with the avatar, "author pushed to project" line (author links to their player page when known; project name plain), card styling, and the verified/flagged badges, languages, and date retained; verify with `make sqlc`, `make templ`, and `make test tests=./internal/features/projects/`

## 9. Verification and docs

- [x] 9.1 Run `make test` and verify all Go tests pass, including the new chat-context carry-over tests
- [ ] 9.2 Manual smoke test in Chrome on a project detail page: ask a question, stop mid-answer, ask a follow-up without keywords, run a metric AI review, clear the model cache, re-ask; click a metric tile on the player page and confirm it navigates to the project page and auto-runs the review; check the project page's commit rows show avatars and working author/SHA links; verify each step behaves per the `projects/webchat` and `projects` spec scenarios
- [x] 9.3 Update user-facing docs if the assistant's model list or behavior description changed (help page copy, `docs/`), add any i18n strings for the stop control, and run `make i18n` to sync