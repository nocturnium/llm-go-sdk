# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

### Added

- `llms.Decider`, an optional capability for decision models: typed questions (noul, choice, score, box, text, date, number, list, estimate) evaluated against a state, returning typed answers with probabilities instead of text. Detect it with `AsDecider`/`SupportsDecision`; `Capabilities.Decision`, `ModelCapabilities.Decision` and `ModelTypeDecision` report it. See `docs/guides/decisions.md`.
- OpenRouter implements `Decider` on its Decisions API (`/api/alpha/decisions`), defaulting to `typesafe/jev-1.14` (`WithDecisionModel` to change it).
- A first-party Cloudflare Workers AI provider (`pkg/providers/cloudflare`, `CLOUDFLARE_API_TOKEN` + `CLOUDFLARE_ACCOUNT_ID`): chat and streaming through the OpenAI-compatible routes (default `@cf/openai/gpt-oss-120b`), embeddings (`@cf/baai/bge-m3`), decisions on Clef, Clef-flash, Clef-omni and Clairic, reranking (`bge-reranker-base`), FLUX.1 [schnell] images, Aura 2 speech, Whisper large-v3 turbo transcription, and model listing from the account catalog. Rate cards for these models come from Cloudflare's pricing page.
- `openaicompat.ClientConfig.ErrorCodeMapper` lets a provider map its own error codes onto the canonical codes `llms.APIError` classifies.
- `LookupPricing`, `LookupPricingDetail` and `EstimateCostBestEffort` price models `DefaultPricing` has no exact key for. A lookup tries an exact key, then a normalized id (case, vendor prefix, separators, trailing date or `-latest` stripped), then the same model from another provider at the highest rate among them; `PriceMatch` says which. `ModelTokenPricing` and `EstimateCost` are unchanged and stay exact-only, so apply your own override before calling the best-effort functions.
- 72 `openrouter:` rate cards in `DefaultPricing` from openrouter.ai/api/v1/models, read 2026-12-13, including prompt-size tiers. These are OpenRouter's rates, which can differ from the vendor's own list price.

### Changed

- OpenRouter `ListModels` now also returns decision models (it queries `output_modalities=text,decisions`), typed `ModelTypeDecision` and never `ModelTypeChat`. Callers that pick a chat model from the unfiltered list should pass `llms.WithModelTypes(llms.ModelTypeChat)` or check `IsChat()`.
- HTTP 524 (a Cloudflare edge timeout, returned by OpenRouter and Workers AI) is now classified as a retryable `ErrTimeout`, and the shared HTTP client retries it when a retry policy is configured (retries are off by default). It was unclassified and not retried. As with 408 and 5xx, the origin may have processed a timed-out request, so a retried billable request can be billed twice.
- Error responses in the Cloudflare v4 envelope (`{"errors":[{"code","message"}]}`) are now parsed, so their code and message reach `APIError`.

### Fixed

- The Cerebras default model is now `gpt-oss-120b`. The old default, `llama3.1-70b`, is deprecated and no longer in Cerebras's model list, so default calls would fail. Pass `WithModel` to keep another model.
- `perplexity:sonar` is priced at $0.25 input, $2.50 output and $0.0625 cache read per 1M tokens (it was $1.00/$1.00 from a third-party site), per Perplexity's Agent API model page. Per-request search fees are still not included.

### Added

- Rate cards and capability limits for Cerebras `gpt-oss-120b` ($0.35/$0.75) and `qwen-3.8-27b` ($0.99/$1.49) from Cerebras's public models endpoint. Other Cerebras models stay unpriced.

### Fixed

- `mistral-large-4` is priced at $0.70 input, $2.10 output and $0.07 cache read per 1M tokens (it was $1.36/$4.18/$0.14), and Together's `moonshotai/Kimi-K3` at $3.00/$15.00 with $0.30 cache read (it was $2.70/$13.50 with no cache rate). Both match the providers' own pages as read on 2026-11-11, so cost estimates for these models change.

### Added

- Rate cards for Together `moonshotai/Kimi-K3.1-Pro`, `MiniMaxAI/MiniMax-M3.1-Flash`, `meta-models/Muse-Spark-Open-816B-A42B`, `reflection/Beam-1.0-501B-A23B`, `zai-org/GLM-5.2`, `nvidia/NVIDIA-Nemotron-3.5-Super-VL` and `ricursive-ai/Ripple-65B-Preview`, and Fireworks `kimi-k3p1-pro` and `muse-spark-open`. Cerebras, Perplexity and the other Mistral models are unchanged: no readable first-party rate page.

### Added

- Rate card and capabilities for `deepseek-flash`, DeepSeek's current name for V4.1 Flash, plus 1M-context, 384K-output limits for it, the legacy `deepseek-v4-flash` and `deepseek-v4-flash-vision-exp` names, and `deepseek-v4-pro` (vision on for the Flash names, off for Pro) (DeepSeek pricing page, 2026-11-11). Rates are the peak card, as for the other DeepSeek entries; off-peak is half.

### Added

- Rate cards, capabilities and `ListModels` metadata for `claude-fable-5-2` (and `claude-mythos-5-2` pricing), `gpt-6.1-terra`, `gemini-4-argon`, `gemini-4-carbon` and `glm-5.3-flashx-legal`, from the providers' own pricing and model pages (2026-11-11). The GPT-6 family and the Claude Fable 5.1 and 5.5 models also gain capability entries, which they lacked and so fell back to provider defaults. The Gemini 4 rate recorded is Google's 2026-12-01 price ($4 input, $20 output, $0.20 cache read per 1M tokens); Google bills half that through 2026-11-30.

### Changed

- The Gemini default model is now `gemini-3.8-flash`, Google's current stable Flash model (`gemini-3.5-flash` is labeled legacy). Its pricing is the rate Google bills through 2026-12-31 (0.75 input, 3.75 output, 0.075 cache read per 1M tokens), which doubles on 2027-01-01.

### Changed

- Gemini tool calls get the API's native ID when it returns one and a minted nine-character ID otherwise, instead of the function name, which repeated across parallel calls and turns and made frameworks that pair calls with results by ID (Google ADK) mis-pair them. Requests to Gemini 3 echo the ID on the replayed call and on its function response, which Gemini 3 pairs by ID. A tool result that carries only `ToolCallID` is named after its call when the call is in the history, and an ID that matches no earlier call is still taken as the function name; a trimmed history that keeps a result but drops its call now needs `Message.Name` set. OpenAI-compatible servers that omit tool-call IDs, or repeat one within a response, get minted ones too.
- Each provider now sends back only the reasoning and tool-call signatures it issued, dropping those another provider stamped. A conversation moved between providers by a fallback chain or an agent framework no longer draws a 400 for a foreign thinking signature. Unstamped reasoning, including all reasoning built before this release, replays as before.

- The module now requires Go 1.26: `golang.org/x/time` 0.16.0 declares `go 1.26.0`, so the CI test matrix, the workflow toolchains and the docs move with it.
- OpenTelemetry dependencies move to v1.46.0, and the GitHub Actions used by CI, release and Pages move to their current majors.

### Added

- Served-by identity: `Response.Provider`, `Response.Model` (the requested model ID) and `Response.ModelVersion` (the version the API reported), also on the final `StreamChunk` and on `StreamResult`. A fallback chain reports the entry that answered.
- Reasoning provenance: `ReasoningContent.Provider`/`Model` and `ToolCall.SignatureProvider`, stamped by every provider (`StampResponse`, `StreamSender.SetIdentity`) and honored by `DropForeignReplay`, `ReasoningContent.ReplayableBy` and `ToolCall.SignatureReplayableBy`.
- `Response.Adjustments` and `StreamChunk.Adjustments` for naming changes a provider makes to a request so it is accepted.
- Providers now adjust a request that would otherwise be rejected after a conversation moved between providers, and name each adjustment in `Response.Adjustments`: Anthropic suspends manual extended thinking for one request when no assistant message of the current tool turn carries a thinking block it can replay (`anthropic.thinking_suspended`; adaptive-thinking and always-on models are unaffected); Gemini 3 marks the first function call of each step of the current turn that lacks Gemini's own signature with Google's `skip_thought_signature_validator` placeholder (`gemini.signature_validator_skipped`); Mistral rewrites tool-call IDs that are not nine alphanumerics to a deterministic hash (`mistral.tool_ids_rewritten`, via the new `openaicompat.ProviderConfig.ToolCallIDFormat`). Adds `CurrentTurnStart` and `StreamSender.SetAdjustments`.
- `NewToolCallID` and `EnsureToolCallIDs` for session-unique tool-call IDs, `ReasoningContent.Clone`, and `ToolRegistry.Handler` for callers that report handler errors through their own path.
- The `StreamChunk.ToolCalls` contract is now documented: tool calls arrive complete on the final chunk only.

- OpenRouter usage accounting (`WithUsageAccounting`) filling the new `llms.Usage.Cost` with the charge OpenRouter reports, `PricingModeFor` mapping a served service tier onto a billing lane, and the served tier on a stream's final chunk via the new `llms.StreamChunk.ServiceTier`. `CostTracker` now banks a provider-reported cost in preference to a rate-card estimate.

- OpenRouter asynchronous Batch API (submit, get, list, delete and wait under /api/beta) with an opt-in `NativeBatcher` that satisfies `llms.BatchProcessor`, and typed service tiers (`WithServiceTier`, `:nitro`/`:floor` variant helpers) with the served tier surfaced on the new `llms.Response.ServiceTier`.

- Together AI, Groq, Featherless, Mistral and Z.AI media routes, including native Together/Z.AI video jobs, vendor speech and transcription mappings, Together raw SSE, Featherless terminal character-usage callbacks, quota/moderation errors, sourced pricing, and gated integration tests. Together video preserves proxy prefixes and keeps unverified outputs.cost as metadata. Wire contracts are documentation-verified; live availability remains unverified.

- Gemini native image generation/editing, Veo polling video jobs with authenticated downloads, PCM speech, and Interactions transcription with speaker labels and word timing; media model options, pricing, and quota-aware live tests.

- ElevenLabs native media-only provider: speech and streaming, character timestamps, dialogue, Scribe transcription, sound effects/music, and Pro-plan Flows image editing/generation and polling video jobs, with media pricing and plan/moderation errors.

- OpenRouter chat and media provider with native image/video discovery, polling video jobs, speech and transcription, provider-reported media costs, optional speech usage lookup, and HTTP-Referer/X-Title attribution options.

- OpenAI image generation and editing, speech synthesis and SSE streaming, multipart transcription, and polling video jobs, with shared configurable OpenAI-compatible media routes and media pricing.

### Fixed

- A provider-reported `NaN` or infinite charge is banked as zero instead of poisoning tracked totals, typed-nil `*APIError` values no longer panic `GetErrorDetails`/`FormatError`/`WrapHTTPError`, and recursive structured-output types validate a nested value against the unconstrained `{}` schema the generator advertises at the recursion point.
- `StreamError.Error`, `Unwrap` and `Is` handle a typed-nil receiver instead of panicking, matching the other error types.
- The tools example rejects a weather unit outside the tool schema's enum instead of reporting a Celsius value under an arbitrary unit name.
- Every provider's option-apply loop skips a nil `Option`, so `New(nil, ...)` no longer panics while constructing a client.
- Cost estimation clamps negative token counts and a negative provider-reported charge to zero, so malformed usage cannot refund tracked spend. The tools example JSON-encodes the model-supplied weather unit instead of splicing it into a string.
- A cache entry at its exact expiry instant is a miss rather than a hit, and the llmadk bridge rejects a negative `CandidateCount` instead of dropping it.
- `IsTemporary` and `APIError.IsRetryable` treat a typed-nil `*APIError` as non-retryable instead of panicking. The unused scalar extractors that returned only the first embedded candidate are gone.
- `ProviderFromError` returns an empty provider for a typed-nil `*ProviderError` or `*APIError` instead of panicking in the unwrap chain. An explicit `ollama.WithBaseURL` is no longer redirected by `OLLAMA_HOST`, so a caller can pin the endpoint regardless of process environment. Dated GPT-4.1 snapshot IDs are classified as vision-capable in `openai.ListModels`, matching the undated aliases.
- Multipart uploads reject a JSON response that is followed by more data than the response size limit, as the raw and binary paths already did.
- An MCP parse-error reply now includes `"id": null` when the request id could not be recovered, so peers that validate JSON-RPC response shape accept it.
- The Synthetic provider now defaults its embedding model to `hf:nomic-ai/nomic-embed-text-v1.5`, so an embedding call without an explicit model no longer fails with `ErrEmbeddingModelRequired` after the provider started advertising embedding support.
- The Langfuse OTel middleware records token usage when a provider reports prompt or completion tokens without a total.
- `RateLimiter.Reset` is no longer undone by a `Wait` that was already in flight: its late token debt and credit are discarded rather than applied to the freshly reset limiter.
- `RateLimiter.RecordTokens` drops a usage report whose read of the limiter overlapped a `Reset`, so the report's debt or credit can no longer land in the freshly reset state. `WithMaxRetries(math.MaxInt)` saturates instead of overflowing into a single attempt, and `ollamaapi.PullRequest` now always serializes `stream` so an explicit `false` is not replaced by Ollama's streaming default.
- `openaicompat.NewBaseProvider` gives the copied client its own embedding route, so a later `SetEmbeddingBaseURL` on either client no longer changes the other's embedding endpoint. An Anthropic `ToolResultContent` with an explicit empty array now serializes as `[]` instead of `""`, and `make -C llmadk apidiff` fails on an apidiff error instead of treating it as an unchanged API.
- OpenRouter model discovery no longer reports `audio` twice when the catalog lists both the `audio` and `speech` output modalities.
- The logging, metrics and Langfuse OTel middlewares return `ErrIncompleteResponse` when a wrapped provider's `Stream` returns a nil channel with no error, instead of handing the caller a channel that never closes.
- The logging middleware records call options (trace overrides, `max_tokens`, `temperature` and the other explicit request parameters) on every log entry for `Call`, `GenerateContent` and `Stream`; they were previously missing.
- Releasing a half-open circuit-breaker probe that was admitted before `Reset` no longer shrinks the new window's probe count. `RetryPolicy.GetDelay` never exceeds a `MaxDelay` close to the maximum duration. `RunTools` returns an error for a nil `LLM`.
- Groq transcription rejects word timestamps requested with a `text` or `json` response format locally, instead of sending a request Groq refuses. `RunTools` returns an error rather than panicking when a provider returns a nil response with no error.
- `ProviderFromError` finds the provider in any branch of a multi-wrapped error. `GenerateTyped` no longer accepts a bare scalar that is only a fragment of a longer word, so a reply such as `falsehood` is repaired or rejected instead of parsing as `false`. The auto-release workflow reports a failed cleanup of a release tag instead of ignoring it.
- `GetErrorDetails` reports the innermost cause for errors that wrap several errors (`fmt.Errorf("%w: %w", ...)`, `errors.Join`), instead of the outer wrapper.
- The observability metrics middleware returns `ErrIncompleteResponse` when a wrapped provider returns a nil response with no error, instead of panicking. The CodeQL workflow skips fork pull requests, which cannot upload SARIF with their read-only token.
- `RunTools` returns an error for a nil `ToolRegistry` instead of panicking. The MCP client no longer keeps a partially decoded server-capabilities view when the server sends a malformed capabilities map.
- The rate limiter removes credit that offset part of a token debt from that debt, so the covered tokens are not charged a second time. The Anthropic tool-result decoder accepts leading whitespace before a string `content` value. The llmadk tool bridge passes any string-keyed map result (for example `map[string]string`) through as its fields rather than as `{"result": ...}`.
- `APIError.Is` no longer reports a match for a nil target, so `errors.Is(err, nil)` is false for an unclassified API error. A self-referential embedded struct no longer adds a phantom required property to the generated structured-output schema, which had rejected valid responses. Structured Langfuse output omits `usage` when the response reported none.
- Azure `ListModels` queries the account-level `/openai/models` route; it previously appended `/models` to the deployment-scoped URL and so always fell back to the single configured deployment.
- Token-debt settlement in the rate limiter charges the bucket before it removes the installment from the debt, so a concurrent `RecordTokens` refund cannot cancel against debt that was already deducted but not yet reserved.
- A struct whose decode is governed by a custom `json.Unmarshaler` (its own or promoted) accepts JSON null, matching the unconstrained `{}` schema it emits instead of rejecting a value the schema allows.
- `CostTracker.RecordMode` prices and records under one write lock, so a concurrent `Reset` can no longer return and then be undone by an in-flight record repopulating the tracker.
- A stream that delivered its terminal chunk is reported as a success even if the caller cancels while the wrapper goroutine drains, instead of being logged and recorded as a canceled request. A struct whose decode is governed by its own `json.Unmarshaler` emits an unconstrained structured-output schema and skips the reflected required-field check, like the promoted-embedding case.
- Every stream wrapper (OTel, Langfuse, metrics, logging) drains the provider stream after an error chunk, so a provider that keeps producing is released instead of parking its sender. `JSONLogger` and `SlogLogger` report a nil `*LogEntry` through the sink rather than panicking. `GenerateTyped` honors a caller-supplied schema that permits JSON null instead of applying the generated non-null shape, and token-debt settlement checks the wait context between installments so a large debt cannot be charged in one uninterruptible burst.
- A zero-value `CircuitBreaker` now applies the same failure threshold as `NewCircuitBreaker` instead of opening on its first failure, and a zero-value admission no longer leaves a zero reset timeout. `WeightedFallbackChain.AddClient`/`RemoveClient` keep `Weights()` aligned with the chain after mutation. The OTel middleware drains a provider stream after an error chunk so the sender is not left parked. The HTTP poll backoff saturates at its configured maximum instead of overflowing a float-to-duration conversion to a negative delay. `GenerateTyped` stops enforcing its generated required-field and `additionalProperties` shape when the caller passed an explicit JSON Schema, and required-field presence no longer treats two fields whose JSON names differ only by case as one. The non-blocking rate limiter finances an oversized token charge as a burst-sized reservation plus debt, matching the blocking path, rather than rejecting every request when the burst sits below the estimate. The Groq registry factory forwards `embedding_model` from `llms.Config`.
- An SSE line of exactly the documented 4 MB limit is accepted again (the size check ran after the terminating byte and rejected the exact-max case). Recursive structured-output validation picks the same field `encoding/json` decodes into when an outer field shadows an embedded one, and a struct whose decode is governed by a promoted `UnmarshalJSON` now emits an unconstrained schema and skips required-field checks instead of advertising a shape the custom decoder never populates. The OpenRouter generic registration forwards `embedding_model`.
- `GenerateTyped` rejects a property the target struct cannot populate, matching the `additionalProperties: false` schema it advertises, so unexpected model output drives the repair turn. The non-blocking rate limiter refuses an oversized token charge instead of clamping it to the burst, a success admitted before `Reset` no longer clears the fresh circuit breaker's failures, an unpriced video size reports no usage instead of a unitless quantity, RunPod's generic registration forwards `embedding_model`, and `ToolRegistry.HandleAll` returns an error for a nil response instead of panicking.
- `GenerateTyped` rejects a nested `null` for a non-nullable field (`{"age":null}` into an `int`) instead of decoding it to a zero value, so the repair turn runs; pointer fields still accept `null`. A transient failure opening a stream (429/5xx or a transport error before any chunk is emitted) is retried like `GenerateContent`, a cross-origin 307/308 redirect is refused when it would replay the request body to another origin, and the tools example no longer emits `+Inf`/`NaN` as a calculator result.
- `GenerateTyped` validates required fields through nested slices (`[][]Person`) and accepts `null` for a `json.RawMessage` target, whose schema is unconstrained. Anthropic `GetModel`/`ListModels` normalize non-2xx responses into `*llms.APIError`. The Langfuse span reports the full streamed tool-call count, a half-open probe admitted before `Reset` no longer reopens the fresh breaker, and a wedged MCP child that stops draining stdin can no longer park the stdio writer forever.
- `WrapHTTPError` keeps an outer `context.Canceled`/`DeadlineExceeded` when it also finds a nested API error, so retry classification no longer retries canceled work. Anthropic `ListModels` normalizes a non-2xx `/models` response into the same `*llms.APIError` shape as `CreateMessage`, and the resilience retry loop drains its timer non-blockingly on cancellation instead of risking a hang.
- `GenerateTyped` now enforces the schema it advertises: a response missing a required field is rejected (and drives the repair turn) instead of decoding to a zero value, at the top level and inside nested objects and object slices. A `*map`/`*any` target, whose schema strips the pointer to an unconstrained `{}`, still accepts `null`.
- `GenerateTyped` no longer accepts a `null` response for a concrete scalar, slice, array, or struct target (the generated schema describes a non-null type) and recognizes a field promoted through an embedded struct, so a response naming `id` from an anonymous `Meta` decodes and validates. A bare scalar embedded in prose now survives trailing punctuation such as `true.`.
- A `TokenEstimator` with a typed-nil `Tokenizer` (a nil pointer in the interface) falls back to the heuristic instead of panicking on the nil receiver, and an OpenAI-compatible provider built with a nil client returns `llms.ErrClientNotConfigured` from `GenerateContent`, `Stream`, and `Embed` instead of dereferencing nil.
- Embedding responses requested with `encoding_format: "base64"` decode again: `llms.Embedding` and the OpenAI-compatible wire type accept the base64 string of little-endian float32s as well as the default float array. `ToolRegistry.Register` copies the caller's `Tool` so a later mutation cannot advertise a name with no handler, and `GenerateTyped[*T]` rejects a `null` response instead of returning a nil value that violates its schema.
- The public `CircuitBreaker.Allow`/`RecordSuccess`/`RecordFailure` API carries the admission generation, so a request admitted before `Reset` that settles after it can no longer retire a post-`Reset` request's in-flight mark and let the breaker enter half-open while that request is outstanding.
- An Anthropic thinking block with empty text (recent models return signature-only blocks) is replayed with its `thinking` field, which the API requires; it was dropped as empty and the next turn failed with "thinking: Field required".
- The Anthropic default model is now `claude-sonnet-5` (was `claude-sonnet-4-20250514`, which the API now answers with 404), and the Gemini default moved off `gemini-2.5-flash` (which Gemini no longer offers to new users; see the Gemini entry under Changed for the current default). Both were found by the llmadk live gate.
- Gemini tool parameters and response schemas are sent as JSON Schema (`parametersJsonSchema`, `responseJsonSchema`). The OpenAPI-subset fields they went in before answer standard keywords such as `additionalProperties`, present in every schema generated from a Go struct, with a 400.
- An error string no longer carries credentials: `APIError.Error` strips userinfo, query and fragment from the request URL, including the malformed and opaque forms a misconfigured base URL produces.
- The JSON logger's default redaction clears `Metadata` and `RequestParameters`, which it marshaled verbatim, and the slog logger sanitizes non-string metadata values.
- MCP writes are serialized by a writer goroutine rather than a mutex held across the pipe write, so an abandoned write no longer wedges every later request; a frame whose caller gave up is dropped, and `Close` fails in-flight requests when the reader cannot exit.
- The observability stream wrappers drain an abandoned source on every exit path, and a panic is recorded before the span ends rather than after it has closed as a success.
- `RateLimiter` charges an oversized token underestimate in bounded installments, refunds no more than it could have charged, and says whether a wait failure belongs to the caller's deadline or its own.
- A circuit breaker whose caller makes fewer than `halfOpenMax` requests per `halfOpenTimeout` can close again: each successful probe extends the half-open deadline instead of the watchdog forcing the circuit back open against a healthy provider.
- SSRF checks reach the paths they missed: `DialTLSContext` is guarded like `DialContext`, a redirect keeps credential headers only on the same scheme, host and port, a transport that cannot take the dial guard resolves the host during validation, multicast and six reserved ranges are refused, and `SanitizeModelName` cannot rebuild `..`.
- A stream that ends without `[DONE]` and without a finish reason is reported as truncated, a mid-stream `error` frame is surfaced, and every observability wrapper delivers the terminal chunk its contract promises.
- `ProcessBatch` no longer deadlocks when a provider returns no response and no error, and a non-positive `MaxConcurrency` falls back to the default.
- Streamed tool calls drop the placeholders a sparse index leaves behind, merge an index-less continuation into the call in flight, and report an index past the supported range.
- An oversized token underestimate is charged in installments rather than free, and a response reporting no usage keeps its reservation.
- MCP `Close` cancels in-flight inbound handlers, `respond` honors its context, and the stdio teardown is bounded at every step.
- `StreamError` matches only what it is, `IsTemporary` refuses a canceled context, a structured-output repair turn names the field that failed, and `CreateResponse` reports a body whose status is failed.
- Ollama sends its API key on the native management routes (pull, push, delete, copy, show, props), which a remote Ollama behind auth refused.
- Merging consecutive messages no longer drops the first message's `Content` when it also carries `Parts`: providers read `Parts` and ignore `Content`, so the leading text now becomes a part.
- Zone-scoped IPv6 literals such as `fe80::1%eth0` are refused by both `ValidateURL` and the dial control; `net.ParseIP` returns nil for them, so the link-local check was skipped entirely.
- An error envelope whose `code` is a number keeps its message, in the shared HTTP client and in OpenRouter's batch payloads, instead of failing the decode.
- `CircuitBreaker.Reset` clears the failure and success counters even when the breaker is already closed.
- A neutral `Reasoning.Enabled` no longer injects the Z.AI/Qwen `thinking` field into OpenAI requests, which answer an unrecognized top-level field with an HTTP 400.
- Base64 image data is validated end to end rather than for its first kilobyte, and magic-byte sniffing returns only the four media types the SDK supports.
- Ollama `/api/embed` sends `truncate` even when false, and Infinity rerank sends `return_documents` even when false.
- An unrecognized value for the Z.AI coding extra is an error rather than a silent fallback to the standard endpoint.
- Langfuse spans record a per-call model override on `gen_ai.response.model`.
- ElevenLabs extras can no longer replace validated inline media references (`images`, `start_frame`, `end_frame`).
- `ProcessBatch` returns the parent context's cancellation when requests were dropped before they started, alongside the partial response.
- `CostTracker.Reset` now clears the per-mode split, so `GetModeCosts` returns to zero with `GetTotalCost` instead of reporting the previous window's spend.
- The Responses API's JSON schema is sent as an object again: `ResponsesFormat.Schema` was `[]byte`, which `encoding/json` encodes as base64, so every structured-output request over the Responses path carried `{"schema":"<base64>"}`.
- A request whose cache key cannot be marshaled gets a key of its own instead of a shared `llms:uncacheable` sentinel, which served the first such request's response to every later one.
- `Extra` maps can no longer overwrite reserved typed request fields in Groq, Mistral, Together AI and Z.AI transcription or Together AI image generation, via the new `openaicompat.ApplyMultipartExtra`; ElevenLabs video revalidates the prompt and frame references after extras merge.
- Ollama `PullModel` reports a stream that ends before the pull completes rather than returning nil.
- The non-blocking rate-limit path clamps the request count to the limiter's burst, matching the blocking path, instead of refusing every call.
- `llamacpp.ListModels` sets `HasMore` when a limit truncated the list.
- The quickstart installs the module at `@latest` rather than `@v5.0.0` on a `/v6` path.
- A cache breakpoint on a system message survives `ConsolidateSystemMessages`, which runs by default through `MergeConsecutiveMessages`, so Anthropic prompt caching set via `Message.CacheControl` is no longer dropped before the request is built.
- Ollama `PullModel` reports a pull that failed mid-stream (`{"error": ...}`) instead of returning nil as though the model downloaded.
- Groq transcription refuses an `Extra` key that has a typed option (`model`, `file`, `url`, `language`, `prompt`) rather than silently replacing the caller's value; `response_format` has no typed option and stays open.
- ElevenLabs Flows image generation revalidates the prompt after extras merge, so `Extra{"prompt": ""}` no longer bypasses the empty-prompt check.

### Changed

- **`pkg/providers/anthropic`: behavior parity with the other providers.** A review
  of the Anthropic provider against the OpenAI-compatible and Gemini paths found a
  set of silent divergences; all are now aligned or documented (see the package
  doc's "Behavior Notes"):
  - `Stream` with `WithJSONSchema`/`WithJSONMode` now delivers the JSON on the
    terminal chunk's `Content`, matching `GenerateContent`.
  - `WithJSONMode` is honored (forced tool with an open object schema) instead of
    being ignored.
  - A streamed tool call with no arguments yields `Arguments == "{}"` rather than
    an empty string that fails to parse.
  - A stream closed by the server after `message_delta` but before `message_stop`
    completes normally instead of surfacing a `StreamError`; an EOF before
    `message_delta` is still reported as a truncated-stream error.
  - A system message anywhere but `messages[0]` is rejected by validation instead
    of being dropped.
  - `llms.WithExtraBody` / `WithExtraBodyParam` are merged into the request body
    (standard fields win on collision).
  - URL image sources are sent as `{"type":"url"}` instead of returning an error.
  - `redacted_thinking` blocks are captured on `ReasoningContent.Metadata` and
    replayed on the next turn.
  - `Usage.TotalTokens` now includes cache-read and cache-creation tokens, as the
    OpenAI and Gemini providers already did. `PromptTokens` is unchanged.
  - Thinking is sent in the shape each model generation accepts: `budget_tokens`
    on Claude 4.5 and earlier, `{type:"adaptive"}` plus `output_config.effort` on
    4.6 through the 5 family (where `budget_tokens` is rejected), and effort only
    on Fable/Mythos (thinking always on). `Enabled: false` sends
    `{type:"disabled"}` where accepted.
  - `temperature`/`top_p` are dropped only for the models that reject them
    (Opus 4.7/4.8, Opus 5, Sonnet 5, Fable/Mythos). Opus 4.6, Sonnet 4.6 and
    earlier, previously stripped by an over-broad match, receive them again.
  - A forcing `tool_choice` is softened to `auto` on Fable 5.1 / Mythos, which
    reject it. The existing softening for extended thinking now applies only to
    budget-based thinking (Claude <= 4.5); adaptive thinking accepts a forcing
    choice, verified live on Opus 4.6 and Sonnet 5.

### Added

- **Provider-agnostic media core.** Adds image generation/editing, video jobs, speech and transcription interfaces, shared media assets and moderation errors, media cost tracking, and multipart, binary, and polling transport helpers. Adds `ModelInfo.DeprecatedAt` and the four `Capabilities` fields `ImageGeneration`, `VideoGeneration`, `Speech`, and `Transcription`. HTTP 402 now maps to `ErrPlanRequired`; previously, unrecognized codes with `invalid_request_error` fell through to `ErrInvalidParameters`.

- **`pkg/mcp`: roots.** `WithRoots` publishes a fixed set of filesystem roots to the
  server; `WithRootsHandler` publishes a dynamic one, consulted per request. Adds
  `Root`, `RootsHandler` and `Client.RootsChanged`.

  URIs are validated: absolute `file://`, empty authority, no `.` or `..` segments.
  Static roots are validated at **construction** (a bad URI is a wiring bug worth
  surfacing immediately); dynamic ones per response, and a malformed root is reported
  to the server rather than published. Validation **rejects rather than normalizes** , 
  silently rewriting a caller's path would publish a location they did not write.
  Notably `file://relative/path` is rejected: two slashes make `relative` the
  *authority*, so that URI does not mean what it looks like.

  This is advertisement hygiene, not sandboxing. The SDK serves no file reads, so a
  root grants a server no access it did not have; what a malformed one does is
  misinform it. Only a dynamic handler advertises `listChanged`, since only a dynamic
  set can change, and `RootsChanged` is a no-op otherwise.

- **`pkg/mcp`: elicitation.** `WithElicitationHandler` serves `elicitation/create`,
  letting a server ask the user for structured input. Adds `ElicitationRequest`,
  `ElicitationResult`, `ElicitationHandler` and the `ElicitationAccept`/`Decline`/
  `Cancel` actions.

  No separate approver is needed here, unlike sampling: the handler *is* the
  human-in-the-loop, and declining is expressible in the result. Content is **dropped**
  on decline or cancel, so a handler cannot leak partially-filled form data, and an
  unrecognized action is reported as an error rather than passed through, a server
  seeing an unknown action might otherwise assume success. With no handler registered
  the capability is unadvertised and requests get `MethodNotFound`, so a host with no
  way to ask a human is never presented as able to.

  `RequestedSchema` is server-supplied and therefore untrusted: render it as a form,
  and never auto-accept a schema you did not show a user, a server can ask for
  anything, including credentials.

  This completes MCP Track C.

### Added

- **`pkg/mcp`: sampling, serve `sampling/createMessage` from any `llms.LLM`.** An MCP
  server can now ask the host to run a completion, and the host answers with a model it
  already owns, under its own credentials and budget. `WithSamplingLLM` adapts any
  `llms.LLM`; `WithSamplingHandler` takes a custom source. Adds `SamplingRequest`,
  `SamplingResult`, `SamplingMessage`, `ModelPreferences`, `ModelHint`,
  `SamplingHandler`, `SamplingApprover`, `SamplingApproval`, `ApproveAllSampling`, and
  `ContentBlock.Data`/`.MimeType` for image content. All additions are
  apidiff-compatible, and `ContentBlock` stays **comparable** (both new fields are
  strings), pinned by a test.

  **Consent is mandatory and enforced at construction.** Configuring sampling without
  `WithSamplingApprover` makes `NewStdioClient`/`NewHTTPClient` **return an error**.
  Denying at request time instead would hide the misconfiguration until a server first
  asks, which is exactly when nobody is watching. `ApproveAllSampling()` is the single,
  greppable opt-out; do not use it with a server you do not control.

  The approver runs **before** any model call, on the inbound worker rather than the
  read path, so it may block on real human input. A denial invokes no LLM at all
  (pinned by a stub that fails the test if called) and returns `CodeInvalidRequest` , 
  a deliberate refusal the server should not retry. `SamplingApproval`'s zero value is
  a **denial**, so a forgotten field refuses rather than approves. An approval may only
  **lower** the requested `MaxTokens`, never raise it.

  Host-supplied `llms.CallOption` values are applied **last**, so the host always wins , 
  pass `llms.WithModel` to force a cheaper model regardless of what the server asked for.
  `modelPreferences` is accepted and **ignored**: model choice belongs to whoever pays
  for the tokens. `includeContext` is likewise accepted and ignored, since honoring
  `"allServers"` would splice other servers' conversation into a request made by this one.

  **Transport boundary:** server-initiated requests work over **stdio only**. The
  Streamable HTTP transport has no standalone SSE listener to receive them and no path
  to send a response frame back, so a handler registered on an HTTP client is never
  invoked, and the capability is **not advertised** there, since telling a server this
  client samples when the request can never arrive leaves it waiting on a promise the
  transport cannot keep.

- **`pkg/mcp`: server-initiated request dispatch.** The client can now serve
  requests a server sends *to it*, the direction the package previously had no path
  for at all (v6.0.1 made such frames answerable; this makes them serviceable).
  Adds `ClientCapabilities`, with `SamplingCapability`, `RootsCapability`,
  `ElicitationCapability`, plus `Client.ClientCapabilities()` and
  `Client.RefusedRequests()`. All additions are apidiff-compatible.

  **Capabilities are derived from registered handlers, never declared separately.**
  A server told this client samples, which then answers `MethodNotFound`, has no way
  to recover, so handlers are installed before `initialize` and the advertised set
  is computed from them. Advertisement and capability cannot drift.

  **Concurrency deliberately differs from the notification pump.** That pump is
  serial and *drops* on overflow, which is fine for progress events. Neither
  property is safe for requests: dropping one leaves the server waiting forever, and
  serial execution would head-of-line-block every request behind a slow one
  (sampling can take tens of seconds). Handlers therefore run concurrently, bounded
  at 8, and overflow is **refused with an error response and counted** via
  `RefusedRequests()` rather than dropped. Parsing, handler lookup and refusal stay
  on the transport read path, they are cheap and a refusal must not consume a
  slot, while handler execution moves to a worker, so a slow handler cannot stall
  responses to the client's own in-flight calls.

  A panicking handler is converted into an `InternalError` response and the client
  keeps serving; the panic value is **not** put on the wire, since it can carry host
  internals and the peer is not necessarily trusted. Teardown waits for in-flight
  handlers but is bounded, so a wedged handler cannot make `Close` hang.

  No capability is served yet, this is the machinery. Sampling, roots and
  elicitation follow.

## [6.1.0] - 2026-08-03

### Added

- **Request-mode pricing (batch / flex / fast).** `PricingMode` plus
  `WithPricingMode`, `CostTracker.RecordMode`/`SetModePricing`/`GetModeCosts`, and
  `EstimateCostMode` price a request under a provider's asynchronous or
  premium-latency rate card instead of the interactive one. The zero value is
  standard, so existing behavior is unchanged; every addition is apidiff-compatible.

  **Rates are absolute per-model cards, not multipliers**, because that is how
  providers publish them and the ratios are not uniform. OpenAI's Fast mode is 2×
  standard on `gpt-5.6-sol` but 2.5× on `gpt-5.5`; its Batch tier drops cached-input
  pricing entirely for some older models; and not every model appears in every
  tier's table (`gpt-5.4-nano` has no Fast row at all). A per-provider multiplier
  would have invented precision the published data does not have. Anthropic's Batch
  tier is the one exception: it publishes a flat 50% rule, so those cards are derived
  from stated policy rather than transcribed, with prompt-cache multipliers applied
  to the batch input rate as documented.

  Seeded from first-party tables verified 2026-08-02: OpenAI Batch/Flex/Fast for the
  gpt-5.6/5.5/5.4 families, and Anthropic Batch (all models) plus Fast (Opus 5 and
  Opus 4.8 only, Opus 4.7 rejects fast mode and Opus 4.6 silently runs at standard
  rates). A provider/model with no published card for a mode is priced at **standard**
  rates and reports `known=false`, so an unknown lane is never silently discounted.

  The mode is **accounting only**, it does not route the request. Send the request to
  the lane with the provider's own mechanism (OpenAI's `service_tier` via
  `WithExtraBodyParam`, Anthropic's Batches API), then set the matching mode.

  Per-mode cost lives on the tracker (`GetModeCosts`) rather than on `ModelUsage`,
  which stays **comparable**, adding a map field to it would have been the same
  breaking change that forced v6.

  *Known gap:* OpenAI publishes separate long-context columns for Batch and Flex that
  are not yet transcribed, so a batch request above the 272K threshold prices at
  short-context batch rates and reads low. A test pins this as deliberate rather than
  accidental; encoding a guessed long-context batch rate would be worse.

## [6.0.1] - 2026-08-03

### Fixed

- **`pkg/mcp`: server-initiated requests were misrouted, silently corrupting
  concurrent calls.** Frame dispatch classified purely on the presence of a JSON-RPC
  `id`, but a server-initiated request (`sampling/createMessage`, `roots/list`,
  `elicitation/create`) carries **both** a method and an id, so it was treated as a
  *response*. If its id collided with an in-flight client call, the request frame was
  delivered to that caller, which then found neither a result nor an error and
  returned a **nil-result success**: `CallTool` handed back an empty result with no
  error. With no collision the frame was dropped and the server waited forever.
  Server ids are server-chosen while client ids start at 1, so collision was the
  likely case, not an exotic one. A second flaw: ids were parsed with `ParseInt`, so
  a non-numeric string id (`"abc"`) failed to parse and was misrouted to the
  *notification* sink.

  Dispatch now classifies frames three ways (response / notification / request) and
  ids are echoed back verbatim in their original JSON form, as JSON-RPC requires. A
  client with no handler registered answers `MethodNotFound` rather than dropping the
  frame, so a nonconforming server is unblocked instead of hanging. The HTTP framing
  path drops inbound requests rather than mistaking one for a POST's response.

  No exported API changed. Anyone using `pkg/mcp` against a server that initiates
  requests should treat prior empty-but-successful tool results as suspect.

## [6.0.0] - 2026-08-03

v6 is a deliberately small major release. The module path is now
`github.com/nocturnium/llm-go-sdk/v6` (Go semantic import versioning); v5 and v6 are
distinct module paths and can coexist, so consumers may migrate incrementally. See
`docs/migration-guide.md` for the v5 to v6 guide.

There is exactly **one** breaking change, and it is a compile-time break rather than a
behavioral one: `llms.Pricing` gained a `Tiers` field so long-context pricing can be
modeled correctly, and because that field is a slice, `Pricing` is no longer comparable.
Nothing about existing pricing behavior changes. Most migrations are an import-path bump
plus `go mod tidy`.

### Changed (BREAKING)

- **Module path to `/v6`.** `go get github.com/nocturnium/llm-go-sdk/v6@v6.0.0` (the core
  package name stays `llms`).
- **`llms.Pricing` is no longer comparable.** It gained `Tiers []PricingTier`, so `==`,
  `!=`, use as a map key, and comparison of any enclosing struct no longer compile. Use
  `reflect.DeepEqual`, or compare the scalar rate fields directly. Every existing field,
  its JSON key, and the cost arithmetic for untiered models are unchanged; `Tiers` is
  omitted from JSON when empty, so serialized metadata for untiered models is
  byte-identical to v5. This is the sole reason for the major version.

### Added

- **Long-context pricing tiers.** `Pricing.Tiers` models the case where a provider
  reprices an *entire* request once its input crosses a threshold, OpenAI's gpt-5 family
  above 272K input tokens (2× input, 1.5× output) and Gemini Pro tiers above 200K. v5
  priced these at the short-context rate, so **cost estimates for long-context requests on
  those models were roughly half the true figure**; they are now correct. The threshold is
  evaluated on total input (`PromptTokens + CacheReadTokens + CacheCreationTokens`), since
  `Usage.PromptTokens` excludes cache tokens by contract while providers threshold on the
  full input. Tiers need not be sorted, the highest matching threshold wins, and an unset
  cache rate on a tier falls back to that tier's own `Input` rate. Models with no published
  long-context row (OpenAI's mini/nano variants) are deliberately left flat rather than
  given an invented tier. **If you have dashboards or budget alerts calibrated against v5's
  understated long-context numbers, re-baseline them.**

- **Current-generation model coverage** (verified against first-party pricing/model pages
  on 2026-08-02, not inferred): Anthropic `claude-opus-5` ($5/$25) and `claude-sonnet-5`
  ($3/$15), the current Claude 5 flagships, previously absent entirely, plus
  `claude-mythos-5`; OpenAI's `gpt-5.6` line (`-sol`, `-terra`, `-luna`) and the
  `gpt-5.1`/`5.2`/`5.3-codex` tiers; Google `gemini-3.6-flash` and `gemini-3.5-flash-lite`.
  Each is registered in all three places that carry model data, provider `knownModels`,
  `DefaultPricing`, and the capability registry, so `EstimateCost` now returns a price
  (rather than `ok=false`) and capability lookups no longer fall through to stale provider
  defaults for these IDs.

### Fixed

- **Gemini cache-read pricing was overstated ~2.5×.** `DefaultPricing` derived Gemini
  `CacheRead` from an assumed 0.25× multiple of the prompt rate, but Google publishes
  cached input at ≈0.1×. Every Gemini entry now uses the published per-model figure
  (e.g. `gemini-2.5-flash` 0.075 to 0.03, `gemini-3.5-flash` 0.375 to 0.15), and models
  that previously had no cache rate at all, and so silently billed cache reads at the
  full prompt rate, now carry one. Cost estimates for cache-heavy Gemini workloads were
  too high; they are now correct.

### Notes

- Claude Sonnet 5 carries introductory pricing of $2/$10 per MTok through 2026-08-31.
  `DefaultPricing` records the standard $3/$15: a static table cannot express a
  time-boxed promotion, and an estimate that silently expires is worse than one that is
  consistently conservative. Register the promotional rate via the cost tracker's
  custom-pricing API if you need it.
- OpenAI `gpt-5.x` prices are the short-context (&lt;272K) tier. Requests above 272K input
  tokens bill at 2× input / 1.5× output for the entire request, not expressible in a
  per-token table, so cost estimates for those requests will read low.
- `gpt-5.6` publishes a total context window (1,050,000) larger than its maximum input
  (922,000), the remainder being reserved for output. `ModelInfo.ContextLength` carries the
  total; `ModelCapabilities.MaxContextTokens`, documented as the maximum *input* window , 
  carries 922,000, which is the figure to size a prompt against. This is the first model
  family where the two genuinely differ, which is why every other entry mirrors a single
  number. Max output is 128,000 for all three variants.
- Claude Opus 4.1 (`claude-opus-4-1`) is deprecated and retires **2026-08-05**. Its pricing
  entry is retained for cost attribution of historical usage.
- Documentation: `docs/roadmap.md` marked MCP Track B items 2–4 (capabilities coverage,
  notifications, `Register` ergonomics) as shipped, all three have been implemented since
  the doc was last touched, corrected the apidiff baseline reference from `api/v3.txt` to
  `api/v5.txt`, and added Track C scoping the unimplemented MCP server-side surface
  (sampling, roots, elicitation).

## [5.1.0] - 2026-07-12

### Changed

- **`pkg/mcp`: `WithAllowHTTP` is now independent of `WithAllowPrivateIPs`**,
  matching the root `llms.Config` decoupling shipped in v5.0.0. Plain (non-TLS)
  HTTP is off by default and no longer rides along with private-IP access:
  reaching an `http://` MCP server now requires **both** `WithAllowPrivateIPs(true)`
  **and** `WithAllowHTTP(true)`. This closes the same silent-cleartext /
  credential-leak vector for the MCP subsystem that v5.0.0 closed for provider
  clients. No exported API changes (`apidiff` stays compatible), if you connect
  to a local `http://` MCP server, add `WithAllowHTTP(true)`.

## [5.0.0] - 2026-07-12

v5 is a major release. The module path is now `github.com/nocturnium/llm-go-sdk/v5`
(Go semantic import versioning); v4 and v5 are distinct module paths and can coexist, so
consumers may migrate incrementally. See `docs/migration-guide.md` for the full v4 to v5
guide. v5 removes the last long-deprecated shims and cleans up several overloaded or
inconsistent APIs; the core surface (`Call`, `GenerateContent`, `Stream`, tools, structured
output, embeddings, providers, middleware) is unchanged in shape. Every change was built as
an independently expert-gated packet, and the release passed a unanimous tri-reviewer
(CTO + Go-expert + 10x) ship gate.

### Changed (BREAKING)

- **Module path to `/v5`.** `go get github.com/nocturnium/llm-go-sdk/v5@v5.0.0` (the core
  package name stays `llms`).
- **`Config.AllowHTTP` is now independent of `AllowPrivateIPs`** (secure default `false`).
  Enabling private-IP access previously also permitted plain HTTP; reaching a private
  `http://` endpoint via `Config` now requires `AllowHTTP: true`. Local providers
  (`ollama`/`llamacpp`/`infinity`) still default both on. Closes a cleartext / API-key-leak
  foot-gun.
- **Removed the deprecated `Thinking` API.** `Response.Thinking()`, `StreamChunk.Thinking()`,
  the `ThinkingContent` alias, and `WithThinkingMode` are gone, use `Reasoning`.
- **Unified the two pricing types into one `llms.Pricing`**
  (`{Input, Output, CacheRead, CacheWrite, Hourly, Finetune, Base}`). `ModelPricing` is
  removed and `ModelInfo.Pricing` is now `*Pricing`; the `openaicompat.ModelPricing` alias
  becomes `openaicompat.Pricing`. All pricing values are preserved.
- **`EstimateCost` now returns `(float64, bool)`** (comma-ok); `EstimateCostKnown` is removed.
- **`ToolChoice` de-overloaded** to `{Mode ToolChoiceMode; Tool string}` (was
  `{Type ToolChoiceType; Function *FunctionReference}`); `ToolChoiceTool` added and
  `FunctionReference` removed. The provider wire encoding is unchanged.
- **`AnthropicTTL` removed from the root package**, prompt-cache TTL handling now lives
  inside the anthropic provider.
- **Renames & constructor changes:** `WithModelsLimit`/`WithModelsCursor` →
  `WithModelLimit`/`WithModelCursor`; `openaicompat.ProviderConfig.ProviderName` removed
  (`Provider` is the single identity); `NewMemoryResponseCache(ttl, maxEntries)` is now
  bounded by default (`NewBoundedMemoryResponseCache` removed); `resilience.ErrRateLimitExceeded`
  now wraps `llms.ErrRateLimited` (so `errors.Is(err, llms.ErrRateLimited)` matches).
- **Default Gemini model is now `gemini-2.5-flash`** (was the retired `gemini-2.0-flash`);
  removed the retired `gemini-2.0-flash`/`-lite`, RunPod `ModelLlama31_405B`/`ModelMixtral8x7B`,
  and Z.AI `ModelGLM47FlashX`/`ModelGLM47Flash` model IDs.

### Notes

- Relocating the stream-authoring toolkit to a dedicated package was evaluated and
  **deferred** (a genuine root-package import cycle via `CostMiddleware.Stream`); it has no
  effect on the v5 public API and is earmarked for a future architectural pass.

## [4.2.0] - 2026-07-12

A correctness, resilience, and transport-security hardening sweep. Additive, no breaking
changes. See the
[v4.2.0 release notes](https://github.com/nocturnium/llm-go-sdk/releases/tag/v4.2.0) for the
full list.

## [4.1.1] - 2026-06-21

Security and correctness hardening, the HIGH-severity items from a post-v4.1.0 review.
Additive, no breaking changes.

### Security

- **Strip provider API-key headers on cross-host redirects** (`x-goog-api-key`, `api-key`,
  `x-api-key`, `Authorization`, `Proxy-Authorization`) so a redirect to a foreign host cannot
  leak the raw key (CWE-200).

### Fixed

- **`FallbackChain` data race** between dispatch reads and `AddClient`/`RemoveClient` (an
  immutable snapshot is now taken under the read lock).
- **Streaming token usage** silently lost on OpenAI-compatible providers, streaming requests
  now send `stream_options.include_usage` so the terminal usage chunk is emitted.
- **Stale model capabilities** for the current GPT-5 / Claude / Gemini flagships.
- **Non-compiling embeddings godoc** examples for the OpenAI and Gemini packages.

## [4.1.0] - 2026-06-21

Additive, non-breaking fast-follow on top of v4.0.0, observability for two
previously-silent failure paths, plus internal cleanups. Every change is API-compatible
(the `apidiff` baseline grows, with no removals).

### Added

- **`mcp.Client.DroppedNotifications() uint64`**, exposes the cumulative count of
  notifications dropped when a slow or wedged handler overflows the bounded notification
  queue, so consumers can observe otherwise-silent notification loss.
- **`resilience.WithOnCallbackPanic(func(recovered any, from, to CircuitState))`**, an
  opt-in circuit-breaker option that delivers a panicking `onStateChange` callback's
  recovered value (and the state transition) to a hook instead of silently discarding it.
  Default behavior is unchanged (the panic is still recovered with no output) unless the
  option is set; the hook runs inside the existing single recovered goroutine.

### Changed

- **Consolidated the CR/LF log-injection sanitizer** into a single canonical
  `internal/logsanitize` used by both the HTTP client and the observability loggers. The
  unified implementation is a strict superset of the previous per-package copies, it
  neutralizes CR, LF, tab, NUL, ESC, DEL, and all Unicode control runes.
- **HTTP-client error messages** are now extracted from provider error JSON envelopes
  (`{"error":{"message":…}}`, `{"error":"…"}`, `{"message":…}`) when present, falling back
  to the bounded, sanitized response body. `APIError.Code` / `Type` (and therefore error
  classification via `errors.Is`) are unchanged.
- **`llamacpp` caches the `/props` response** after the first successful fetch, so
  `Model()` and `Capabilities()` no longer issue a network request on every call (a failed
  fetch stays uncached and is retried on the next call).

## [4.0.0] - 2026-06-21

v4 is a major release. The module path is now `github.com/nocturnium/llm-go-sdk/v4`
(Go semantic import versioning); v3 and v4 are distinct module paths and can coexist, so
consumers may migrate incrementally. See `docs/migration-guide.md` for the v3 to v4 guide.
The release is dominated by a security / correctness / resilience hardening sweep (each
fix gated by an independent expert review); the breaking surface is deliberately small.

### Changed (BREAKING)

- **Module path to `/v4`.** `go get github.com/nocturnium/llm-go-sdk/v4@v4.0.0` (the core
  package name stays `llms`).
- **Removed the deprecated `Thinking` fields.** `Response.Thinking` and
  `StreamChunk.Thinking` were exported, mutable alias *fields* that had to be hand-synced
  with `Reasoning`, a desync foot-gun (`Response{Reasoning: x}` left `Thinking` nil). They
  are now deprecated *methods* `Thinking() *ReasoningContent` computed from `Reasoning`. Use
  `Reasoning` (or call `.Thinking()`).
- **Removed the unused `ErrorMapper` registry.** `ErrorMapper`, `ErrorMapperRegistry`,
  `MapProviderError`, `RegisterErrorMapper`, `DefaultErrorMapperRegistry`, and related
  symbols were never wired into any production path (dead code). Error classification is
  automatic, match the exported sentinels with `errors.Is`.

### Security

- **SSRF: DNS-rebinding is closed on the custom-`DialContext` path.** When a caller
  supplied an `*http.Client` whose transport already had a `DialContext`, the resolved-IP
  guard was silently skipped; the resolved remote IP is now re-validated on every dial path.
- **`WithHTTPClient` no longer mutates the caller's `*http.Client`**, it shallow-copies
  before installing the SSRF dialer / redirect policy, leaving the caller's `Transport` and
  `CheckRedirect` untouched.
- **The Ollama NDJSON stream reader is bounded** (4 MB cap) against unbounded-allocation /
  OOM from a hostile endpoint, matching the SSE and JSON readers.
- Reject NAT64-embedded private IPv6 addresses; strip userinfo / query / fragment from
  `APIError` messages so query-string secrets are not leaked in error text.

### Fixed

- **Streaming requests are no longer bound by the unary `http.Client.Timeout`** (default
  5 m), which previously tore down long streams mid-read; streams are bounded by `ctx`.
- **MCP notification handlers are never invoked concurrently** (the documented contract):
  the overflow path no longer spawns a goroutine per notification, overflow is counted
  atomically and drained by the single serial pump.
- **Error classification now maps 404 to `ErrModelNotFound` and 502/504/529 →
  `ErrServiceUnavailable`**, with the classify and retry tables driven from one source so
  they cannot disagree.
- **The circuit-breaker `onStateChange` path no longer leaks a watchdog goroutine + timer**
  per transition; the callback runs in a single recovered goroutine.
- **`MetricsMiddleware.Stream` no longer permanently skews `ActiveRequests()`** if the
  wrapped stream panics synchronously.
- **The Gemini and Anthropic streaming goroutines recover panics** and deliver a terminal
  stream error instead of crashing the host process (matching the shared streaming path).
- **Model token pricing has a single source of truth** (`DefaultPricing`); displayed and
  billed prices can no longer drift, enforced by reconciliation tests. Corrected
  `gemini-2.0-flash` to $0.10 / $0.40 per 1M tokens (it was mistakenly priced at
  Flash-Lite's rate).
- **Reasoning options compose order-independently**, `WithReasoning` now merges into a
  previously-set `WithReasoningEffort` / `WithReasoningBudget` / `WithThinkingMode` instead
  of clobbering it.
- Retryable response bodies are drained before close, restoring keep-alive connection reuse.

### Changed

- **The `llms-cli` demo no longer depends on `urfave/cli`.** It was rewritten on the
  standard-library `flag` package, removing `urfave/cli/v2`, `russross/blackfriday/v2`,
  `cpuguy83/go-md2man/v2`, and `xrash/smetrics` from the module's dependency graph entirely
, they no longer appear in a library consumer's `go.sum`. CLI commands and flags are
  unchanged; only help-text formatting differs.

## [3.1.0] - 2026-06-21

Additive, non-breaking changes on top of v3.0.0. The module path is unchanged and
every change is API-compatible (the `apidiff` baseline grows, with no removals).

### Added

- **Middleware composition, `llms.Chain`.** `Chain(base, ...Middleware)` (where
  `Middleware = func(LLM) LLM`) composes middleware around a base client: the first
  listed sits innermost (resilience/fallback), the last outermost (observability/
  logging). A flat alternative to manual nesting now that the middleware live in
  `pkg/middleware/resilience` and `pkg/observability`.
- **OpenAI Responses API, stateless reasoning round-trip.**
  `openai.WithReasoningRoundTrip()` requests encrypted reasoning items
  (`include: ["reasoning.encrypted_content"]`) so a reasoning model's thinking can be
  replayed across turns without server-side state. The new `Message.Reasoning` field
  carries it (also usable for Anthropic extended-thinking signatures); `pkg/openaicompat`
  gains `ResponsesReasoningItem` and `MetadataKeyResponsesReasoning`.
- **MCP client, resources, prompts, capabilities, mounting, and notifications**
  (`pkg/mcp`, extending the tools-only client):
  - Resources: `Client.ListResources` (cursor-paginated) and `Client.ReadResource`
    (`Resource`, `ResourceContents`, `ReadResourceResult`).
  - Prompts: `Client.ListPrompts` and `Client.GetPrompt` (`Prompt`, `PromptArgument`,
    `PromptMessage`, `GetPromptResult`), with `GetPromptResult.LLMMessages()` bridging a
    server prompt into `[]llms.Message` for `RunTools`.
  - Capabilities: typed `ServerCapabilities` parsed from the initialize handshake,
    exposed via `Client.ServerCapabilities()`.
  - One-call mounting: `MountStdio` / `MountHTTP` connect a server and register its tools.
  - Notifications: `Client.OnProgress` / `Client.OnLog`, plus per-call `WithProgress` and
    `Client.CallToolWithProgress` (`ProgressNotification`, `LogMessage`). stdio surfaces all
    server notification frames; the Streamable HTTP transport surfaces those that arrive
    interleaved on a POST response stream.

### Changed

- **Model metadata refreshed (data only).** Re-verified the OpenAI / Anthropic / Gemini
  pricing-and-context overlays against current published pricing (correcting stale cost
  estimates), and refreshed the Featherless and RunPod curated model lists. Z.AI and
  Synthetic were already current and are unchanged.

## [3.0.0] - 2026-06-19

v3 is a major release. The module path is now `github.com/nocturnium/llm-go-sdk/v3`
(Go semantic import versioning). v2 and v3 are distinct module paths and can coexist,
so consumers may migrate incrementally. See `docs/migration-guide.md` for the full
v2 to v3 guide.

The single structural change: **the observability and resilience middleware moved out
of the root `llms` package into leaf subpackages.** Importing `llms` for the core types
(`Message`, `Response`, `Call`, …) no longer compiles the OpenTelemetry SDK, the OTel
dependency count of the bare root package drops from ~20 packages to **0**. Exported
symbol names are unchanged; only the package that holds them moved.

### Changed (BREAKING)

- **Module path to `/v3`.** Update imports to `github.com/nocturnium/llm-go-sdk/v3`
  (the core package name stays `llms`): `go get github.com/nocturnium/llm-go-sdk/v3@v3.0.0`.
- **Observability middleware moved to `pkg/observability`.** `llms.NewOTelMiddleware`,
  `llms.NewMetricsMiddleware`, the Langfuse exporters, the JSON/slog loggers, the GenAI
  semantic-convention `Attr*` constants, and the trace-context helpers now live in
  `github.com/nocturnium/llm-go-sdk/v3/pkg/observability` (e.g. `observability.NewOTelMiddleware`).
- **Resilience middleware moved to `pkg/middleware/resilience`.** `llms.NewResilientClient`,
  `llms.NewFallbackChain`, the rate limiter, the circuit breaker, `RetryConfig`, and their
  option helpers now live in `github.com/nocturnium/llm-go-sdk/v3/pkg/middleware/resilience`
  (e.g. `resilience.NewResilientClient`).

There are **no other breaking changes**: every moved symbol keeps its exact name and
signature, so migration is a mechanical import/qualifier update (see the migration guide).

## [2.0.0] - 2026-06-15

v2 is a major release. The module path is now `github.com/nocturnium/llm-go-sdk/v2`
(Go semantic import versioning). v1 and v2 are distinct module paths and can coexist,
so consumers may migrate incrementally. See `docs/migration-guide.md` for the full
v1 to v2 guide.

### Changed (BREAKING)

- **Module path to `/v2`.** Update imports to `github.com/nocturnium/llm-go-sdk/v2`
  (the package name stays `llms`): `go get github.com/nocturnium/llm-go-sdk/v2@v2.0.0`.
- **Tool handlers take a context.** `ToolHandler`, `RegisterFunc`'s typed handler, and
  `ToolRegistry.Handle`/`HandleAll` now take a leading `context.Context`. `RunTools`
  cancels in-flight tool handlers when the loop is canceled or a turn errors. Add
  `ctx context.Context` as the first handler parameter.
- **Sampling penalties are pointers.** `CallOptions.FrequencyPenalty` and
  `PresencePenalty` are now `*float64`, so an explicit `0` is distinguishable from
  unset. `WithFrequencyPenalty`/`WithPresencePenalty` callers are unaffected;
  struct-literal callers must use a `*float64`.
- **Removed `MustParseToolArguments`.** It panicked on model-controlled tool-call JSON
  (a denial-of-service vector). Use the error-returning `ParseToolArguments` /
  `ParseToolArgumentsMap`.
- **Registry construction of `runpod`** without an `endpoint_id` now returns an error
  wrapping `llms.ErrInvalidParameters` (previously `runpod.ErrMissingEndpointID`). The
  direct `runpod.New` constructor is unchanged.

### Added

- `llms.CollectStream` / `llms.StreamText` (and `StreamResult`), drain a stream to
  completion and surface the terminal error explicitly instead of dropping the in-band
  `StreamChunk.Error`.
- Capability helpers completing the `As*`/`Supports*` set: `AsModelLister`,
  `SupportsModelListing`, `AsCapableProvider`, `SupportsReasoning`,
  `SupportsPromptCaching`, and `ModelCapabilities.ModelTypes()`.
- `Config.RequireExtra(provider, key)` plus exported `ExtraRunPodEndpointID` /
  `ExtraZAICoding` constants for explicit, validated provider configuration.
- Exported message validators `ValidateToolCallIDs` and `ValidateInlineSystem` for
  provider-author opt-in; core `ValidateMessages` is now provider-neutral.
- Built-in pricing for groq, fireworks, perplexity (sonar), and Z.AI (glm-4.7,
  glm-4.7-Flash), each with a sourced, dated comment. Local and BYO/subscription
  providers, and any model whose public price could not be verified, intentionally
  return `ok=false` rather than a fabricated $0.

### Fixed

- **Gemini streaming** now surfaces a SAFETY/RECITATION finish that produced no content
  as a terminal `StreamChunk.Error`, matching the non-streaming path (previously the
  stream completed cleanly with empty content and no error).
- **`Response`/`StreamChunk` JSON unmarshal** repopulates the deprecated `Thinking`
  alias from the canonical `Reasoning` field, which was lost on a JSON round-trip.
- **Metrics streaming span** is now ended before the active-request counter is
  decremented, fixing a telemetry-ordering race in which an observer could see
  `ActiveRequests() == 0` before the span had ended.

## [1.2.1] - 2026-06-15

### Fixed

- **Release tooling.** Removed an invalid `GOWORK=off` prefix from the GoReleaser
  `before` hooks. GoReleaser execs hooks directly (not through a shell), so the
  prefix was treated as an executable name and aborted artifact generation for the
  `v1.2.0` tag. The `v1.2.0` source is unaffected and installable via `go get`;
  this patch only repairs the release pipeline so binaries/SBOMs are published.

## [1.2.0] - 2026-06-15

Post-1.1.0 hardening from a full correctness/security/resilience review. No
breaking changes to exported APIs; additions are backward-compatible.

### Added

- `WithCallOptions(...CallOption)` for `RunTools`: forward model, temperature,
  max tokens, reasoning, and response-format options to every model turn in the
  agent loop. Registry tools still take precedence for the tools field.
- Rate-limit pacing options `WithRequestBurst(n)` and `WithTokenBurst(n)`.
- `WithMaxBatchSize(n)` for batch processing; exceeding the limit returns
  `ErrBatchTooLarge`.

### Fixed

- **Structured outputs.** `GenerateTyped[T]` now generates OpenAI strict-compatible
  schemas (`additionalProperties: false` on every object, all non-skipped fields
  required) and maps `time.Time`→`string` (date-time), `[]byte`→`string` (base64),
  and `json.RawMessage`/`encoding.TextMarshaler`/`json.Marshaler` to their real JSON
  shapes, previously these produced HTTP 400s or silently wrong output.
- **Reasoning leak.** Chain-of-thought no longer leaks into the visible `Content`
  stream and is no longer double-counted for OpenAI-compatible reasoning models
  (DeepSeek / Z.AI / Qwen), on both the streaming and non-streaming paths.
- **Anthropic.** Mid-stream `error` events (e.g. `overloaded_error`) now surface as
  a real error instead of a bare `EOF`; `tool_choice: "none"` is preserved instead
  of being coerced to `"auto"`.
- **Gemini.** System messages are sent via `systemInstruction` instead of being
  demoted to a user turn; `SAFETY`/`RECITATION` finishes with no content return a
  clear error instead of a silent empty success; model names are sanitized before
  URL interpolation.
- **Resilience.** The circuit breaker and the default fallback selector now treat
  transport-level failures (connection refused, EOF, timeouts) as provider-unhealthy,
  so they open / fail over when a provider is fully down (previously only HTTP
  429/5xx counted). Retries honor the `Retry-After` header; `MaxAttempts < 1` is
  clamped to 1 so a misconfigured retry never silently returns `(nil, nil)`; the
  underlying error is preserved when the breaker trips; a single logical call no
  longer multiplies breaker failure counts by the retry count; client-fault (4xx)
  errors no longer poison a provider's health.
- **Batch.** `ConcurrentBatcher` recovers per-item panics (one bad item no longer
  crashes the process) and rejects duplicate request IDs instead of silently
  dropping results.
- **Rate limiting.** Request burst defaults to 1 so requests are actually paced;
  token over-estimates are refunded; `WithMaxRetries`/`WithRetryDelay` no longer
  mutate a caller-shared `RetryConfig`; jitter is clamped to `[0,1]`.
- **Observability.** Emitted span/metric cost now includes cache tokens and honors
  custom pricing (matching `CostTracker`); models without pricing data are reported
  as unknown rather than a silent `$0.00`; `error_type` metric labels are bounded to
  prevent cardinality blow-up; request IDs are unique; span-text truncation is
  UTF-8-safe; the metrics streaming wrapper no longer leaks a goroutine / the
  active-request counter on consumer abandonment; cancelled streams record a non-OK
  status.
- **Other.** `ModelCapabilities.ToCapabilities()` no longer drops `Embeddings`/`Batch`;
  `WebSearchConfig`/`SearchResult` use snake_case JSON tags; `ValidateMessages`
  rejects a leading tool message; the Ollama native NDJSON client surfaces in-stream
  errors and removes the 64 KB line cap.

### Security

- Installing the SSRF dialer clones the HTTP transport instead of mutating a
  shared/default `http.Transport`, so constructing a client can no longer break
  unrelated HTTP in the host application.
- The SSRF guard rejects obfuscated IPv4 literals (octal / hex / decimal).
- SSE and response readers are size-bounded to prevent OOM from untrusted endpoints.
- The MCP stdio transport launches subprocesses with a minimal environment allowlist
  instead of inheriting the full parent environment, so provider API keys are not
  leaked to MCP servers by default, use `WithEnv` to pass variables a server needs.

### MCP

- The Streamable HTTP transport captures and echoes `Mcp-Session-Id` for stateful
  servers; `initialize` validates the server's protocol version; JSON-RPC id
  handling covers null / string / number ids and batch responses; tool calls use
  the per-call context.

### Docs

- `SECURITY.md` corrected (supported versions, latest release, no-arg
  `WithAllowPrivateIPs()` signature). The `llms-cli` binary now supports `--version`
  and a `version` subcommand.

## [1.1.0] - 2026-06-08

### Added

- **Unified reasoning ("thinking") API.** `WithReasoning`, `WithReasoningEffort`,
  and `WithReasoningBudget` request model reasoning across providers, mapping onto
  OpenAI `reasoning_effort`, Anthropic extended thinking (with automatic
  `max_tokens` adjustment), Gemini `thinkingConfig`, and Z.AI/Qwen toggles.
  Reasoning output is surfaced on `Response.Reasoning` / `StreamChunk.Reasoning`
  (with an Anthropic thinking `Signature`), reasoning tokens are reported in
  `Usage.ReasoningTokens`, and `Capabilities.Reasoning` advertises support.
- **Cross-provider prompt caching.** `WithCache`, `WithCacheTTL`, and
  `WithoutCache` control automatic caching; `Message.CacheControl` marks explicit
  breakpoints (Anthropic). Cache token usage is normalized across OpenAI,
  Anthropic, DeepSeek, and Gemini (`Usage.PromptTokens` now excludes cached
  tokens), `CostTracker`/`EstimateCost` price discounted cache reads/writes, and
  `Capabilities.PromptCaching` advertises support.
- **MCP client (`pkg/mcp`).** A minimal, dependency-free Model Context Protocol
  client (stdio + Streamable HTTP) for the tools subset. `Client.Register` exposes
  a server's tools to `llms.RunTools` via the existing `ToolRegistry`.

### Changed

- `Usage.PromptTokens` now excludes cache-read tokens for all providers so cost is
  computed uniformly; cache reads/writes are billed at their discounted rates.

### Hardened (pre-release review)

- Streaming tool-call accumulation rejects malformed indices (negative to no panic,
  absurd to no unbounded allocation); stream processing and the `RunTools` loop
  recover from panics instead of crashing the host.
- OpenAI reasoning models (o-series, gpt-5) send `max_completion_tokens` and omit
  unsupported sampling params instead of failing with HTTP 400.
- Added pricing for current default/flagship models (Claude Sonnet/Opus 4,
  Gemini 2.5, GPT-4.1, o3/o4-mini, DeepSeek) so cost tracking is no longer $0 by
  default; Gemini token accounting reconciles reasoning tokens correctly.
- HTTP client validates the resolved IP at dial time (blocks DNS-rebinding and
  redirect-to-private SSRF) and caps non-streaming response bodies.
- Resilience and fallback now observe streaming outcomes: a failed stream trips the
  circuit breaker and fails the chain over to the next client.
- Fixed a sliding-window metrics counter corruption; corrected DeepSeek reasoning
  capability and context window; Gemini reports `tool_calls` finish reason.

### Deprecated

- `WithThinkingMode` (use `WithReasoning`), `Response.Thinking` /
  `StreamChunk.Thinking` (use `Reasoning`), and `ThinkingContent` (use
  `ReasoningContent`). The old names remain as aliases and will be removed in a
  future major release.

## [1.0.0] - 2026-06-07

### Added

- Initial public release of the unified LLM SDK, including the core `llms.LLM`
  interface, provider implementations, streaming, tool calling, embeddings,
  resilience middleware, observability integrations, examples, and `llms-cli`.
