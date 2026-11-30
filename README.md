# SocialMediaScraper Go request planner

Provider-authored with AI assistance. An original MIT, standard-library-only Go package that constructs **offline request metadata for four selected SocialMediaScraper operations**. It does not make HTTP requests, accept API keys, read environment variables, fetch social data, or implement the full 197-operation API.

[Website](https://socialmediascraper.org/) · [API documentation](https://socialmediascraper.org/docs/) · [Current pricing](https://socialmediascraper.org/pricing/)

## Install

Requires Go 1.22+:

```sh
go get github.com/aistudio12/socialmediascraper-go-planner@v0.1.0
```

Version v0.1.0 is an initial, experimental four-operation planner. The API can change in later versions; pin a version in your own project.

## A first synthetic preview

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"

    socialplan "github.com/aistudio12/socialmediascraper-go-planner"
)

func main() {
    plan, err := socialplan.YouTubeProfile(
        socialplan.YouTubeProfileInput{ChannelID: "UC_SYNTHETIC_EXAMPLE"},
        socialplan.Options{IdempotencyKey: "synthetic-preview-001"},
    )
    if err != nil {
        log.Fatal(err)
    }
    raw, err := json.MarshalIndent(plan, "", "  ")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(string(raw))
}
```

The result is a proposed GET URL, non-secret request headers, operation identifier and dated schema label. It is not a retrieved profile or a successful API response. `UC_SYNTHETIC_EXAMPLE` is a synthetic identifier. Merely running this example sends no request to SocialMediaScraper.

## Supported inputs

| Constructor | Route | Required input | Optional input |
| --- | --- | --- | --- |
| `YouTubeProfile` | `/v1/youtube/profile` | At least one of `ChannelID`, `Handle`, `URL` | `CacheMaxAge` |
| `InstagramProfile` | `/v1/instagram/profile` | `Handle` | `Trim`, `CacheMaxAge` |
| `TikTokProfile` | `/v1/tiktok/profile` | `Handle` or `UserID` | `CacheMaxAge` |
| `RedditSearch` | `/v1/reddit/search` | `Query` | `Filter`, `Sort`, `Timeframe`, `Trim`, `After` |

Only these four GET operations are implemented. Other routes, POST bodies, response decoding, hosted MCP and API execution are outside this package. Go field names map to exact REST query names such as `channel_id` and `user_id`; do not infer a different request schema from prose examples.

`CacheMaxAge` accepts `1d`, `3d`, `7d`, `14d`, or `30d`. Reddit filters are `posts` / `comments`; sorts are `relevance`, `new`, `top`, `comment_count`; timeframes are `all`, `day`, `week`, `month`, `year`. An empty optional enum is omitted. Required identifiers must not be whitespace-only; this is an additional conservative planner rule, not a promise about the production API's identifier validation.

`Trim` is a `*bool`: nil omits the parameter, while a pointer to false retains `trim=false`. For example:

```go
trim := false
plan, err := socialplan.InstagramProfile(
    socialplan.InstagramProfileInput{Handle: "synthetic_example", Trim: &trim},
    socialplan.Options{IdempotencyKey: "synthetic-instagram-001"},
)
```

`After` is an explicit Reddit pagination cursor. The package does not fetch another page automatically. `net/url` encodes values, so spaces, Unicode and ampersands remain part of one query value rather than becoming extra parameters.

## Idempotency, price pins and errors

Every plan requires an 8–128 character idempotency key using ASCII letters, digits, `_`, `.`, `:`, or `-`. A retry of the same logical request should keep its key; changed inputs and another page are another logical request. This package constructs metadata only and does not enforce retries, deduplication or account spending.

`Options.PriceVersion` optionally includes `x-price-version`. Empty leaves it unset. Supply a version only after checking the current service documentation; the synthetic test pin is not a production price version. Visible ASCII without whitespace is accepted, at most 128 characters; CR/LF is rejected before becoming a header value. This validation does not verify that the server recognizes a particular version.

Missing required inputs, invalid enums and malformed request metadata return an error and an empty plan. Error messages do not echo input values. The exported `Plan` is ordinary mutable data, not a signed request or a security boundary.

## Data fees and test boundaries

The package is free MIT source. Real social data is a separate prepaid service requiring a customer's own `x-api-key`, explicit execution and appropriate `Idempotency-Key`. No data fee is charged by this package because it has no execution function. If you build an HTTP execution layer, you are responsible for credentials, current pricing, approval, timeouts and response handling. Do not put keys into URLs, examples or this repository. Unknown timeouts do not prove that an executed request was free.

The input definitions were checked against the dated `2026-11-23.2` OpenAPI snapshot. The same version label can have different bytes; a later observed contract adds optional `x-price-version` headers. This planner deliberately supports that optional header but does not automatically sync the API. It does not estimate costs or implement an account-wide billing cap. Check [the current OpenAPI](https://socialmediascraper.org/openapi.json) before real execution.

Numeric rate limits, CORS, SLA, live paid responses and source-content availability are not independently verified here. No customer or private social data is bundled. This is social-data request planning, not posting to social networks or generating images/video.

## Development

```sh
go test -race -count=1 -v ./...
go vet ./...
```

Tests cover four operation routes, required alternatives, query escaping, explicit false versus omission, enums, page cursors, idempotency boundaries, optional price-pin validation, independent header maps and the executable Go documentation example. The [actual Ubuntu CI run](https://github.com/aistudio12/socialmediascraper-go-planner/actions/runs/46500467598) passed source formatting, module consistency, `go test -race` and `go vet` on Go 1.27.4. The tested runtime source commit is `982b89fffd7f004c7d83669d4151b68d6ba8b4c0`. No social-data request or paid API call was made. Later README/CI-only changes do not change the tested planner code. The manual CI job also contains a fresh-consumer registry-install check, which is only run after the tagged version is available.

The source was formatted using the official Go Playground's normal Format control. No Share button or published Playground snippet was created as part of formatting.

For broader workflow context, see the separate [20 scenario guides](https://github.com/aistudio12/socialmediascraper-mcp/blob/724ae6103d7f12b5212e3e60ad5399f2b64fd36e/docs/skills/index.md), the Python MCP adapter and the actual [SocialMediaScraper documentation](https://socialmediascraper.org/docs/). Installing instructions or a planner does not retrieve data.

## License

MIT; see LICENSE. This original package uses the Go standard library and has no third-party module dependencies. It is not affiliated with the Go project, pkg.go.dev, or an endorsement by those services.
