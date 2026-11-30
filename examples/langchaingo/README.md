# Strict JSON request previews through LangChainGo tools.Tool

[Official SocialMediaScraper website](https://socialmediascraper.org/) · [Current OpenAPI](https://socialmediascraper.org/openapi.json) · [20 task guides](https://github.com/aistudio12/socialmediascraper-mcp/blob/724ae6103d7f12b5212e3e60ad5399f2b64fd36e/docs/skills/index.md)

An original, AI-assisted MIT application example. It adapts the published four-operation Go request planner to the real `github.com/tmc/langchaingo/tools.Tool` interface. It does not create an LLM, agent, provider client or MCP connection. The nested module is an example, not a newly released package.

## Build and check

Requires Go 1.24.4+; this example was actually verified with Go 1.27.4 on linux/amd64, then from this directory:

```sh
go mod tidy
go test -race -count=1 -v ./...
go vet ./...
```

The module pins `github.com/tmc/langchaingo v0.1.15` and `github.com/aistudio12/socialmediascraper-go-planner v0.1.0`. Module setup needs network access; runtime previews need no account or key. The separate **LangChainGo strict preview example** workflow resolves dependencies, compiles a race-enabled test binary, then runs that binary in an isolated Linux network namespace without an external network interface. That is a specific test environment, not a production sandbox, and does not measure attempted connections. The [actual public run](https://github.com/aistudio12/socialmediascraper-go-planner/actions/runs/46517395590/job/142196629644) passed four top-level tests, twenty nested cases and one Go example test, with the race detector enabled, followed by `NETWORK_NAMESPACE_CHECKS_OK`. The two Go source files were already byte-for-byte gofmt-stable; committed `go.mod` and `go.sum` match the generated metadata preserved in that successful run. GitHub emitted a Node20-action migration warning; no source test failure was suppressed.

## Call the actual SDK interface

```go
tool, err := preview.New("youtube_profile")
if err != nil { return err }
result, err := tool.Call(ctx, `{"channel_id":"UC_SYNTHETIC_EXAMPLE","idempotency_key":"synthetic-example-001"}`)
```

`New` returns `tools.Tool`. The tool's name is `preview_youtube_profile`; the other names are `preview_instagram_profile`, `preview_tiktok_profile` and `preview_reddit_search`. The operation is fixed when the application creates the tool. Caller JSON cannot select an execution operation or change the origin.

The result is synthetic request-plan JSON containing `request_sent: false` and the underlying plan, not a provider response. Identifiers/search text appear in output, so use non-sensitive synthetic inputs. This example rejects unknown or case-alias fields, repeated top-level field names (including escaped aliases), nulls, invalid types, trailing JSON values, invalid UTF-8 and input over 16 KiB. All supported payloads are flat objects; this is not a general recursive JSON validator.

Required fields besides `idempotency_key` are `channel_id` for YouTube, `handle` for Instagram/TikTok and `query` for Reddit. Instagram permits an optional boolean `trim`, including false; Reddit permits an optional supported `sort`. Other base-package parameters are intentionally outside this adapter. Cancellation is checked before decoding and before returning a plan. No callback handler, model-produced tool selection or agent loop is exercised here.

## Scope and charges

Only four selected GET operations are supported. This is not the separate MCP adapter's 197-operation catalog, a full OpenAPI validator or a live data client. The dated input subset is not self-updating. Review current operation documentation and headers before separately authorized execution, including `x-api-key`, `Idempotency-Key` and optional `x-price-version`. This adapter leaves the optional price-version header unset and does not estimate current prices.

MIT client/planning software is free. Real social-data execution is separate and may require a funded customer account and incur charges. No real user data, key, HTTP sender, retry/pagination behavior, hosted MCP/OAuth, account-wide billing cap or paid result is included or tested. No framework source or competitor example is copied. Preserve `LICENSE`; LangChainGo has its own MIT license and dependency notices.
