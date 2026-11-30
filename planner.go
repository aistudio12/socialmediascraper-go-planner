// Package socialplan constructs offline SocialMediaScraper request plans for four
// selected operations. It does not send requests, read keys or fetch social data.
//
// The input subset follows a dated 2026-11-23.2 OpenAPI snapshot. Consult
// https://socialmediascraper.org/docs/ and current pricing before execution.
package socialplan

import (
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const (
	// Origin is the fixed API origin used in generated plans.
	Origin = "https://socialmediascraper.org"
	// SnapshotVersion identifies the dated input definitions, not the live API.
	SnapshotVersion = "2026-11-23.2"
)

var idempotencyPattern = regexp.MustCompile(`^[A-Za-z0-9_.:-]{8,128}$`)

// Options contains non-secret request metadata. No API-key option is accepted.
type Options struct {
	IdempotencyKey string
	// PriceVersion optionally adds x-price-version. Empty leaves it unset.
	PriceVersion string
}

// Plan is request metadata only. Mutating or sending it is the caller's decision.
// It contains no response data, price estimate or account-wide billing cap.
type Plan struct {
	OperationID     string            `json:"operation_id"`
	Method          string            `json:"method"`
	URL             string            `json:"url"`
	Headers         map[string]string `json:"headers"`
	SnapshotVersion string            `json:"snapshot_version"`
}

// YouTubeProfileInput accepts at least one exact API identifier.
type YouTubeProfileInput struct {
	ChannelID   string
	Handle      string
	URL         string
	CacheMaxAge string
}

// InstagramProfileInput requires Handle. Nil Trim omits the query parameter;
// a non-nil false is retained as trim=false.
type InstagramProfileInput struct {
	Handle      string
	Trim        *bool
	CacheMaxAge string
}

// TikTokProfileInput requires either Handle or UserID.
type TikTokProfileInput struct {
	Handle      string
	UserID      string
	CacheMaxAge string
}

// RedditSearchInput describes one search page. After is an explicit page cursor;
// no automatic pagination happens in this package.
type RedditSearchInput struct {
	Query     string
	Filter    string
	Sort      string
	Timeframe string
	Trim      *bool
	After     string
}

// YouTubeProfile previews GET /v1/youtube/profile without sending it.
func YouTubeProfile(in YouTubeProfileInput, opts Options) (Plan, error) {
	if blank(in.ChannelID) && blank(in.Handle) && blank(in.URL) {
		return Plan{}, errors.New("supply channel_id, handle or url")
	}
	q := url.Values{}
	add(q, "channel_id", in.ChannelID)
	add(q, "handle", in.Handle)
	add(q, "url", in.URL)
	if err := cacheAge(q, in.CacheMaxAge); err != nil {
		return Plan{}, err
	}
	return build("youtube_profile", "/v1/youtube/profile", q, opts)
}

// InstagramProfile previews GET /v1/instagram/profile without sending it.
func InstagramProfile(in InstagramProfileInput, opts Options) (Plan, error) {
	if blank(in.Handle) {
		return Plan{}, errors.New("handle is required")
	}
	q := url.Values{"handle": {in.Handle}}
	addBool(q, "trim", in.Trim)
	if err := cacheAge(q, in.CacheMaxAge); err != nil {
		return Plan{}, err
	}
	return build("instagram_profile", "/v1/instagram/profile", q, opts)
}

// TikTokProfile previews GET /v1/tiktok/profile without sending it.
func TikTokProfile(in TikTokProfileInput, opts Options) (Plan, error) {
	if blank(in.Handle) && blank(in.UserID) {
		return Plan{}, errors.New("supply handle or user_id")
	}
	q := url.Values{}
	add(q, "handle", in.Handle)
	add(q, "user_id", in.UserID)
	if err := cacheAge(q, in.CacheMaxAge); err != nil {
		return Plan{}, err
	}
	return build("tiktok_profile", "/v1/tiktok/profile", q, opts)
}

// RedditSearch previews GET /v1/reddit/search without sending it.
func RedditSearch(in RedditSearchInput, opts Options) (Plan, error) {
	if blank(in.Query) {
		return Plan{}, errors.New("query is required")
	}
	q := url.Values{"query": {in.Query}}
	for _, choice := range []struct {
		name    string
		value   string
		allowed []string
	}{
		{"filter", in.Filter, []string{"posts", "comments"}},
		{"sort", in.Sort, []string{"relevance", "new", "top", "comment_count"}},
		{"timeframe", in.Timeframe, []string{"all", "day", "week", "month", "year"}},
	} {
		if err := enumeration(q, choice.name, choice.value, choice.allowed); err != nil {
			return Plan{}, err
		}
	}
	addBool(q, "trim", in.Trim)
	add(q, "after", in.After)
	return build("reddit_search", "/v1/reddit/search", q, opts)
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

func add(q url.Values, name, value string) {
	if value != "" {
		q.Set(name, value)
	}
}

func addBool(q url.Values, name string, value *bool) {
	if value != nil {
		q.Set(name, strconv.FormatBool(*value))
	}
}

func cacheAge(q url.Values, value string) error {
	return enumeration(q, "cache_max_age", value, []string{"1d", "3d", "7d", "14d", "30d"})
}

func enumeration(q url.Values, name, value string, allowed []string) error {
	if value == "" {
		return nil
	}
	for _, candidate := range allowed {
		if value == candidate {
			q.Set(name, value)
			return nil
		}
	}
	return errors.New("unsupported " + name + "; consult operation documentation")
}

func build(operation, path string, q url.Values, opts Options) (Plan, error) {
	if !idempotencyPattern.MatchString(opts.IdempotencyKey) {
		return Plan{}, errors.New("idempotency key must be 8-128 ASCII letters, digits, _, ., : or -")
	}
	headers := map[string]string{
		"Accept":          "application/json",
		"Idempotency-Key": opts.IdempotencyKey,
	}
	if opts.PriceVersion != "" {
		if len(opts.PriceVersion) > 128 {
			return Plan{}, errors.New("price version is too long")
		}
		for _, ch := range opts.PriceVersion {
			if ch < 33 || ch > 126 {
				return Plan{}, errors.New("price version must contain visible ASCII without whitespace")
			}
		}
		headers["x-price-version"] = opts.PriceVersion
	}
	return Plan{
		OperationID:     operation,
		Method:          "GET",
		URL:             Origin + path + "?" + q.Encode(),
		Headers:         headers,
		SnapshotVersion: SnapshotVersion,
	}, nil
}
