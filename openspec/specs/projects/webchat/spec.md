# projects/webchat Specification

## Purpose

Defines the browser-based project assistant: how it obtains model context from the server, which in-browser AI runtimes it uses and in what order, and how model sessions, downloads, and caches are managed for visitors.

## Requirements

### Requirement: Server-provided chat context

The system SHALL obtain the assistant's system prompt and user prompt for a visitor question from the project chat-context endpoint, and SHALL NOT alter the meaning of those prompts in the browser.

#### Scenario: Question answered with server context

- **WHEN** a visitor sends a question in the assistant panel
- **THEN** the assistant sends the question to the chat-context endpoint and uses the returned system and user prompts for the model request

#### Scenario: Endpoint failure

- **WHEN** the chat-context endpoint returns an error
- **THEN** the assistant displays an error message in the chat log and does not contact any model

### Requirement: In-browser runtime selection order

The system SHALL attempt the browser's built-in AI runtime first, then fall back to the bundled in-browser LLM engine, and SHALL report a clear error when neither is available.

#### Scenario: Built-in AI available

- **WHEN** the browser exposes a usable built-in language model
- **THEN** the assistant uses it without downloading any model

#### Scenario: Built-in AI unavailable

- **WHEN** the built-in language model is unavailable or fails to initialize
- **THEN** the assistant falls back to the bundled engine and informs the visitor which runtime is in use

#### Scenario: No runtime available

- **WHEN** neither runtime can be initialized
- **THEN** the assistant displays an error explaining the browser requirements

### Requirement: Built-in AI system prompt handling

When using the browser's built-in AI runtime, the system SHALL provide the assistant's system prompt as a system-role initial prompt at session creation, and SHALL NOT concatenate it into the user message.

#### Scenario: System prompt respected

- **WHEN** a session is created with the built-in runtime and a question is asked
- **THEN** the system prompt is passed as a system-role message and the model's reply follows that role's instructions

### Requirement: Multi-turn conversation context

The system SHALL reuse an established model session across consecutive chat questions so that follow-up questions retain conversation context, and SHALL recreate the session when the visitor changes the selected model.

#### Scenario: Follow-up question

- **WHEN** a visitor asks a follow-up question after an answer without changing the model
- **THEN** the assistant reuses the existing session and the model can reference the earlier exchange

#### Scenario: Model changed mid-conversation

- **WHEN** a visitor selects a different model in the assistant header
- **THEN** the current session is destroyed and the next question uses a session created with the newly selected model

### Requirement: Scan context sent once per session

Within an established session, the system SHALL send the scan-evidence context to the model only when the session is created, and SHALL send only the visitor's new question on subsequent turns, relying on the session's retained history — including the model's generated answers — as the ongoing context.

#### Scenario: Follow-up without re-sending evidence

- **GIVEN** an established session whose first question included scan-evidence context
- **WHEN** the visitor asks a follow-up question that resolves to the same topic
- **THEN** the model request contains only the new question, and the answer still reflects the earlier scan context

#### Scenario: Topic change re-sends evidence

- **WHEN** a visitor's question resolves to a different topic than the live session's
- **THEN** a new session is created and the full scan-evidence context is sent with it

### Requirement: Stopping an in-progress response

The system SHALL let a visitor cancel an in-progress assistant operation — including model download/loading and response generation — on every in-browser AI runtime, and SHALL keep any text already produced visible after cancellation.

#### Scenario: Stop during generation

- **WHEN** a visitor activates the stop control while a response is streaming
- **THEN** generation halts, the partial answer remains in the chat log, and the input is ready for the next question

#### Scenario: Stop during model loading

- **WHEN** a visitor activates the stop control while the model is still downloading or loading
- **THEN** the load halts, the control returns to its idle state without an error message, and the input is ready for the next question

#### Scenario: Stop when idle

- **WHEN** no response is generating
- **THEN** the stop control is not offered or is disabled

### Requirement: Topic carry-over for follow-ups

When a visitor's message matches no topic keyword, the system SHALL reuse the topic of the most recent exchange for that project's assistant instead of defaulting to the README topic, so follow-up questions stay on the subject being discussed.

#### Scenario: Follow-up without keywords

- **GIVEN** the previous exchange in the assistant matched the CI topic
- **WHEN** the visitor asks "how do I run that?" which matches no topic keyword
- **THEN** the chat context is built for the CI topic rather than the README default

#### Scenario: First question without keywords

- **WHEN** a visitor's first message matches no topic keyword
- **THEN** the chat context uses the README default topic as before

### Requirement: Assistant entry from the player page

When metric AI is available for a project, the system SHALL make that project's metric tiles on the player page navigate to the project page and start the AI review for the clicked metric, so visitors are not left with tiles that appear interactive but do nothing.

#### Scenario: Tile clicked on the player page

- **GIVEN** metric AI is enabled for the project behind a player-page board card
- **WHEN** a visitor clicks a metric tile on the player page
- **THEN** the browser navigates to that project's page and the assistant panel scrolls into view and starts the AI review for the clicked metric

#### Scenario: Metric AI unavailable

- **WHEN** metric AI is not available for the project
- **THEN** the player-page tiles do not navigate

### Requirement: Model selection and download transparency

The system SHALL offer a selectable list of in-browser models, SHALL warn before a model must be downloaded, and SHALL show download progress while it happens.

#### Scenario: First use of an uncached model

- **WHEN** a visitor selects a model that is not cached and sends a question
- **THEN** the assistant informs the visitor of the approximate download size before downloading and shows progress while the model loads

#### Scenario: Cached model reuse

- **WHEN** a visitor selects a model that is already cached
- **THEN** no download notice is shown and the model loads from cache

### Requirement: Model cache management

The system SHALL let a visitor delete cached model data, and SHALL report the disk usage of the selected model's cache.

#### Scenario: Clear cache

- **WHEN** a visitor confirms deleting the cached model
- **THEN** its cached data is removed and the next use re-downloads it

#### Scenario: Cache size hint

- **WHEN** the selected model has cached data
- **THEN** the cache control shows the model's approximate size on disk