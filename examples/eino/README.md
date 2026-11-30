# Eino ToolsNode request-preview example

[Official SocialMediaScraper website](https://socialmediascraper.org/) · [Current OpenAPI](https://socialmediascraper.org/openapi.json) · [20 task guides](https://github.com/aistudio12/socialmediascraper-mcp/blob/724ae6103d7f12b5212e3e60ad5399f2b64fd36e/docs/skills/index.md)

Original AI-assisted MIT application code maintained by SocialMediaScraper. It registers four local request-preview tools with the real Eino `compose.ToolsNode`, invokes it with explicitly synthetic assistant tool-call messages, and checks the resulting SDK tool messages and correlation IDs. No model generated those messages. No agent, model provider, API key or HTTP executor is created.

## Install and check

Requires Go 1.24.4+; actually verified on Ubuntu linux/amd64 with Go 1.26.11 and Go 1.27.4. The workflow selects the Go 1.26 branch. From this directory:

```sh
go mod tidy
go test -race -count=1 -v ./...
go vet ./...
```

Dependencies are pinned to `github.com/cloudwego/eino v0.9.23` and the published `github.com/aistudio12/socialmediascraper-go-planner v0.1.0`. Module setup needs network access. The separate **Eino ToolsNode preview example** workflow compiles a race-enabled test binary, then runs it in an isolated Linux network namespace without an external network interface. That test environment is not a production sandbox or a connection-attempt counter. [Go 1.26.11 run](https://github.com/aistudio12/socialmediascraper-go-planner/actions/runs/46520947175/job/142209240607) and [Go 1.27.4 run](https://github.com/aistudio12/socialmediascraper-go-planner/actions/runs/46519951809/job/142205709321) both passed five top-level tests and fifteen nested cases with race instrumentation, plus go vet, ending with `EINO_NAMESPACE_CHECKS_OK`. Go 1.27.4 emitted a Sonic/ast warning and fell back to encoding/json; the Go 1.26.11 run did not emit that fallback warning. No performance or optimized-codec benchmark is claimed. The three Go source files and resolved go.mod/go.sum are byte-identical in both preserved CI artifacts. GitHub also reported Node20 action migration.

## Actual SDK path

`NewNode(ctx)` returns a real Eino `*compose.ToolsNode`. Its inventory contains only:

- `preview_youtube_profile`: channel_id and idempotency_key.
- `preview_instagram_profile`: handle, optional boolean trim, and idempotency_key.
- `preview_tiktok_profile`: handle and idempotency_key.
- `preview_reddit_search`: query, optional supported sort, and idempotency_key.

Each tool implements `tool.InvokableTool`. `Info` builds an actual `schema.ToolInfo`; Eino converts it through `ToJSONSchema`. The execution hook receives the original JSON string and performs its own strict validation. Advertised schema metadata is not a substitute for that validation.

`TestToolsNodeFourSyntheticCalls` builds a `schema.AssistantMessage` with four synthetic `schema.ToolCall` values and calls `node.Invoke`. The output must contain four `schema.Tool` messages with the original `ToolCallID` and correct `ToolName`. Their content is JSON request metadata with `request_sent: false`, not a provider response or fetched social data.

The strict flat-JSON validator is explicitly reused from [our own MIT LangChainGo example](https://github.com/aistudio12/socialmediascraper-go-planner/tree/ce3110d4e7ec1603705696ff4e237f3ac3c3327c/examples/langchaingo); this Eino adapter does not depend on LangChainGo. It rejects duplicate/escaped-alias fields, unknown/case-alias fields, nulls, wrong types, trailing values, invalid UTF-8 and input over 16 KiB. It is not a general recursive JSON validator. Reports contain supplied identifiers/search text: use synthetic, non-sensitive values.

## Batch errors are not rollback

The mixed-batch test gives Eino one valid preview and one invalid preview through an observed tool wrapper. It checks the actual invocation counts and returned error/output. Do not infer that a batch error undoes other work just because the node returns no output. These tools only construct metadata; they have no external effects to undo. This example is not an execution authorization, transaction or billing-control layer.

Other checks cover SDK schema conversion, boolean preservation, Unicode encoding, invalid arguments propagated through `ToolsNode`, unsupported tool names, invalid message roles, empty call lists and cancelled contexts. Streaming, durable/interrupted tasks, aliases, argument rewriting, middleware and model selection are outside scope. No framework source or competitor example is copied.

## Dated scope and charges

This adapter covers a narrow input subset of **four selected GET operations**, not the separate MCP catalog's 197 operations. It does not fetch or refresh the provider schema. Matching version labels do not guarantee live request metadata matches the snapshot. Before any separately authorized execution, inspect current authentication, idempotency, prices and optional `x-price-version`. This example omits that optional header and makes no current-price estimate.

MIT preview software is free. Live social-data requests are a separate paid service requiring a customer's own authorized, funded account. No provider key, real profile payload, LLM, hosted MCP/OAuth, data retrieval, pagination, retry, account-wide spending cap or paid response is included or tested. This is an application example, not a native Eino integration approval. Preserve `LICENSE`; Eino and its dependencies retain their separate licenses and notices.
