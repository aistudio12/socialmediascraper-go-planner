package socialplan

import (
	"net/url"
	"strings"
	"testing"
)

func options() Options { return Options{IdempotencyKey: "synthetic-preview-001"} }

func mustURL(t *testing.T, p Plan, err error) *url.URL {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(p.URL)
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "https" || u.Host != "socialmediascraper.org" || u.User != nil {
		t.Fatal("plan origin changed")
	}
	if p.Method != "GET" || p.SnapshotVersion != SnapshotVersion {
		t.Fatal("incorrect plan metadata")
	}
	if _, present := p.Headers["x-api-key"]; present {
		t.Fatal("planner must not supply credentials")
	}
	return u
}

func TestFourOperations(t *testing.T) {
	for _, name := range []string{"youtube", "instagram", "tiktok", "reddit"} {
		t.Run(name, func(t *testing.T) {
			var p Plan
			var err error
			switch name {
			case "youtube":
				p, err = YouTubeProfile(YouTubeProfileInput{ChannelID: "UC_SYNTHETIC_EXAMPLE"}, options())
			case "instagram":
				p, err = InstagramProfile(InstagramProfileInput{Handle: "synthetic_example"}, options())
			case "tiktok":
				p, err = TikTokProfile(TikTokProfileInput{UserID: "synthetic-id"}, options())
			case "reddit":
				p, err = RedditSearch(RedditSearchInput{Query: "synthetic topic"}, options())
			}
			u := mustURL(t, p, err)
			if !strings.Contains(u.Path, "/"+name+"/") || !strings.HasPrefix(p.OperationID, name+"_") {
				t.Fatal("operation routed to the wrong platform")
			}
		})
	}
}

func TestRequiredInputs(t *testing.T) {
	checks := map[string]func() (Plan, error){
		"youtube":   func() (Plan, error) { return YouTubeProfile(YouTubeProfileInput{}, options()) },
		"instagram": func() (Plan, error) { return InstagramProfile(InstagramProfileInput{Handle: "  "}, options()) },
		"tiktok":    func() (Plan, error) { return TikTokProfile(TikTokProfileInput{}, options()) },
		"reddit":    func() (Plan, error) { return RedditSearch(RedditSearchInput{}, options()) },
	}
	for name, call := range checks {
		t.Run(name, func(t *testing.T) {
			p, err := call()
			if err == nil || p.URL != "" {
				t.Fatal("missing identifiers returned a usable plan")
			}
		})
	}
}

func TestYouTubeIdentifierAlternatives(t *testing.T) {
	for _, in := range []YouTubeProfileInput{
		{ChannelID: "UC_SYNTHETIC_EXAMPLE"},
		{Handle: "synthetic_example"},
		{URL: "https://example.invalid/synthetic-video"},
	} {
		p, err := YouTubeProfile(in, options())
		mustURL(t, p, err)
	}
}

func TestQueryEscaping(t *testing.T) {
	input := "synthetic topic & other=1 + unicode 世界"
	p, err := RedditSearch(RedditSearchInput{Query: input}, options())
	u := mustURL(t, p, err)
	if u.Query().Get("query") != input || u.Query().Get("other") != "" {
		t.Fatal("query value was split or corrupted")
	}
}

func TestFalseVersusOmittedBoolean(t *testing.T) {
	f := false
	p, err := InstagramProfile(InstagramProfileInput{Handle: "synthetic", Trim: &f}, options())
	u := mustURL(t, p, err)
	if u.Query().Get("trim") != "false" {
		t.Fatal("explicit false was lost")
	}
	p, err = InstagramProfile(InstagramProfileInput{Handle: "synthetic"}, options())
	u = mustURL(t, p, err)
	if _, exists := u.Query()["trim"]; exists {
		t.Fatal("nil boolean should be omitted")
	}
}

func TestCacheAge(t *testing.T) {
	for _, age := range []string{"1d", "3d", "7d", "14d", "30d"} {
		t.Run(age, func(t *testing.T) {
			p, err := TikTokProfile(TikTokProfileInput{Handle: "synthetic", CacheMaxAge: age}, options())
			if mustURL(t, p, err).Query().Get("cache_max_age") != age {
				t.Fatal("cache age not retained")
			}
		})
	}
	if _, err := YouTubeProfile(YouTubeProfileInput{Handle: "synthetic", CacheMaxAge: "forever"}, options()); err == nil {
		t.Fatal("invalid cache enum accepted")
	}
}

func TestRedditChoicesAndCursor(t *testing.T) {
	f := false
	in := RedditSearchInput{Query: "synthetic", Filter: "comments", Sort: "comment_count", Timeframe: "week", Trim: &f, After: "synthetic_cursor"}
	p, err := RedditSearch(in, options())
	u := mustURL(t, p, err)
	for k, want := range map[string]string{"filter": "comments", "sort": "comment_count", "timeframe": "week", "trim": "false", "after": "synthetic_cursor"} {
		if u.Query().Get(k) != want {
			t.Fatalf("field %s not preserved", k)
		}
	}
	for _, field := range []string{"filter", "sort", "timeframe"} {
		t.Run(field, func(t *testing.T) {
			bad := RedditSearchInput{Query: "synthetic"}
			switch field {
			case "filter":
				bad.Filter = "bad"
			case "sort":
				bad.Sort = "bad"
			case "timeframe":
				bad.Timeframe = "bad"
			}
			if _, err := RedditSearch(bad, options()); err == nil {
				t.Fatal("invalid enum accepted")
			}
		})
	}
}

func TestIdempotencyValidation(t *testing.T) {
	for _, key := range []string{"", "short", strings.Repeat("a", 129), "example\r\nheader", "example with spaces", "example世界"} {
		if _, err := InstagramProfile(InstagramProfileInput{Handle: "synthetic"}, Options{IdempotencyKey: key}); err == nil {
			t.Fatal("invalid idempotency key accepted")
		}
	}
	for _, key := range []string{strings.Repeat("a", 8), strings.Repeat("a", 128), "preview-001:_."} {
		p, err := InstagramProfile(InstagramProfileInput{Handle: "synthetic"}, Options{IdempotencyKey: key})
		mustURL(t, p, err)
		if p.Headers["Idempotency-Key"] != key {
			t.Fatal("valid idempotency key changed")
		}
	}
}

func TestOptionalPriceVersion(t *testing.T) {
	for _, value := range []string{"bad\r\nInjected: header", "with space", "世界", strings.Repeat("a", 129)} {
		if _, err := InstagramProfile(InstagramProfileInput{Handle: "synthetic"}, Options{IdempotencyKey: "synthetic-001", PriceVersion: value}); err == nil {
			t.Fatal("unsafe header value accepted")
		}
	}
	p, err := InstagramProfile(InstagramProfileInput{Handle: "synthetic"}, Options{IdempotencyKey: "synthetic-001", PriceVersion: "synthetic-price-version"})
	if err != nil || p.Headers["x-price-version"] != "synthetic-price-version" {
		t.Fatal("explicit price pin was lost")
	}
	p, err = InstagramProfile(InstagramProfileInput{Handle: "synthetic"}, options())
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := p.Headers["x-price-version"]; exists {
		t.Fatal("price pin should be optional")
	}
}

func TestPlansDoNotShareHeaders(t *testing.T) {
	a, err := InstagramProfile(InstagramProfileInput{Handle: "synthetic"}, options())
	if err != nil {
		t.Fatal(err)
	}
	b, err := InstagramProfile(InstagramProfileInput{Handle: "synthetic"}, options())
	if err != nil {
		t.Fatal(err)
	}
	a.Headers["Accept"] = "changed"
	if b.Headers["Accept"] != "application/json" {
		t.Fatal("separate plans share mutable state")
	}
}
