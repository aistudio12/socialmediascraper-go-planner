// Package einopreview adapts four offline planners to Eino InvokableTool.
// Its strict flat-JSON parser is reused from our own MIT LangChainGo example.
// It does not create an agent, model, HTTP client or credential input.
package einopreview

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"unicode/utf8"

	socialplan "github.com/aistudio12/socialmediascraper-go-planner"
	"github.com/cloudwego/eino/components/tool"
)

const maxInput = 16 * 1024

// Tool has a fixed operation selected by the application, not by JSON input.
type Tool struct{ operation string }

var _ tool.InvokableTool = Tool{}

// New returns a preview-only Tool for one supported, fixed operation.
func New(operation string) (tool.InvokableTool, error) {
	switch operation {
	case "youtube_profile", "instagram_profile", "tiktok_profile", "reddit_search":
		return Tool{operation: operation}, nil
	default:
		return nil, errors.New("unsupported preview operation")
	}
}

func (t Tool) Name() string { return "preview_" + t.operation }

func (t Tool) Description() string {
	fields := map[string]string{
		"youtube_profile":   "channel_id string",
		"instagram_profile": "handle string, optional trim boolean",
		"tiktok_profile":    "handle string",
		"reddit_search":     "query string, optional sort string (relevance, new, top, comment_count)",
	}
	return "Offline request preview only; sends no request and returns no social data. " +
		"Input must be one strict JSON object with idempotency_key (8-128 permitted ASCII characters), " +
		"and these operation-specific fields: " + fields[t.operation] + ". Never supply a provider key."
}

type input struct {
	ChannelID      string `json:"channel_id"`
	Handle         string `json:"handle"`
	Query          string `json:"query"`
	Sort           string `json:"sort"`
	Trim           *bool  `json:"trim"`
	IdempotencyKey string `json:"idempotency_key"`
}

// Call validates strict JSON and context cancellation before making a local plan.
// This narrower example does not implement every parameter of the base package.
func (t Tool) Call(ctx context.Context, text string) (string, error) {
	if ctx == nil {
		return "", errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if len(text) > maxInput || !utf8.ValidString(text) {
		return "", errors.New("input must be valid UTF-8 and at most 16 KiB")
	}
	allowed := map[string]bool{"idempotency_key": true}
	switch t.operation {
	case "youtube_profile":
		allowed["channel_id"] = true
	case "instagram_profile":
		allowed["handle"], allowed["trim"] = true, true
	case "tiktok_profile":
		allowed["handle"] = true
	case "reddit_search":
		allowed["query"], allowed["sort"] = true, true
	default:
		return "", errors.New("unsupported preview operation")
	}
	if err := validateObject(text, allowed); err != nil {
		return "", err
	}
	var in input
	if err := json.Unmarshal([]byte(text), &in); err != nil {
		// Do not echo supplied field values or payloads in validation errors.
		return "", errors.New("incorrect JSON field type")
	}
	opts := socialplan.Options{IdempotencyKey: in.IdempotencyKey}
	var plan socialplan.Plan
	var err error
	switch t.operation {
	case "youtube_profile":
		plan, err = socialplan.YouTubeProfile(socialplan.YouTubeProfileInput{ChannelID: in.ChannelID}, opts)
	case "instagram_profile":
		plan, err = socialplan.InstagramProfile(socialplan.InstagramProfileInput{Handle: in.Handle, Trim: in.Trim}, opts)
	case "tiktok_profile":
		plan, err = socialplan.TikTokProfile(socialplan.TikTokProfileInput{Handle: in.Handle}, opts)
	case "reddit_search":
		plan, err = socialplan.RedditSearch(socialplan.RedditSearchInput{Query: in.Query, Sort: in.Sort}, opts)
	}
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	result, err := json.Marshal(struct {
		RequestSent bool            `json:"request_sent"`
		Plan        socialplan.Plan `json:"plan"`
	}{false, plan})
	return string(result), err
}

func validateObject(text string, allowed map[string]bool) error {
	d := json.NewDecoder(bytes.NewBufferString(text))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return errors.New("input must be one JSON object")
	}
	seen := map[string]bool{}
	for d.More() {
		token, err = d.Token()
		if err != nil {
			return errors.New("invalid JSON object")
		}
		key, ok := token.(string)
		if !ok || !allowed[key] || seen[key] {
			return errors.New("duplicate or unsupported JSON field")
		}
		seen[key] = true
		var raw json.RawMessage
		if d.Decode(&raw) != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return errors.New("invalid or null field value")
		}
	}
	if token, err = d.Token(); err != nil || token != json.Delim('}') {
		return errors.New("invalid JSON object")
	}
	if _, err = d.Token(); err != io.EOF {
		return errors.New("trailing JSON content")
	}
	return nil
}
