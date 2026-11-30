package einopreview

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func syntheticCall(name, id, args string) schema.ToolCall {
	return schema.ToolCall{ID: id, Type: "function", Function: schema.FunctionCall{Name: name, Arguments: args}}
}

func TestActualEinoSchemas(t *testing.T) {
	for _, op := range []string{"youtube_profile", "instagram_profile", "tiktok_profile", "reddit_search"} {
		t.Run(op, func(t *testing.T) {
			item, err := New(op)
			if err != nil {
				t.Fatal(err)
			}
			info, err := item.Info(context.Background())
			if err != nil || info.Name != "preview_"+op || !strings.Contains(info.Desc, "sends no request") {
				t.Fatal("incorrect actual SDK tool metadata")
			}
			js, err := info.ToJSONSchema()
			if err != nil || js == nil || len(js.Required) != 2 {
				t.Fatal("required parameters not converted")
			}
			data, err := json.Marshal(js)
			if err != nil || !strings.Contains(string(data), `"idempotency_key"`) ||
				(op == "instagram_profile" && !strings.Contains(string(data), `"boolean"`)) ||
				(op == "reddit_search" && !strings.Contains(string(data), `"comment_count"`)) {
				t.Fatal("converted SDK schema lost fields or enum")
			}
		})
	}
}

func TestToolsNodeFourSyntheticCalls(t *testing.T) {
	node, err := NewNode(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	calls := []schema.ToolCall{
		syntheticCall("preview_youtube_profile", "synthetic-call-1", `{"channel_id":"UC_SYNTHETIC_EXAMPLE","idempotency_key":"synthetic-eino-001"}`),
		syntheticCall("preview_instagram_profile", "synthetic-call-2", `{"handle":"synthetic_example","trim":false,"idempotency_key":"synthetic-eino-002"}`),
		syntheticCall("preview_tiktok_profile", "synthetic-call-3", `{"handle":"synthetic example","idempotency_key":"synthetic-eino-003"}`),
		syntheticCall("preview_reddit_search", "synthetic-call-4", `{"query":"synthetic café & demo","sort":"new","idempotency_key":"synthetic-eino-004"}`),
	}
	// Hand-built assistant message: no model was invoked to produce these calls.
	out, err := node.Invoke(context.Background(), schema.AssistantMessage("", calls))
	if err != nil || len(out) != len(calls) {
		t.Fatalf("expected four actual SDK tool messages: %v", err)
	}
	for i, message := range out {
		if message.Role != schema.Tool || message.ToolCallID != calls[i].ID || message.ToolName != calls[i].Function.Name {
			t.Fatal("SDK lost tool identity/correlation")
		}
		var result struct {
			RequestSent *bool `json:"request_sent"`
			Plan        struct {
				URL string `json:"url"`
			} `json:"plan"`
		}
		if json.Unmarshal([]byte(message.Content), &result) != nil || result.RequestSent == nil || *result.RequestSent ||
			!strings.HasPrefix(result.Plan.URL, "https://socialmediascraper.org/v1/") {
			t.Fatal("unexpected synthetic plan output")
		}
	}
	if !strings.Contains(out[1].Content, "trim=false") || !strings.Contains(out[2].Content, "synthetic+example") ||
		!strings.Contains(out[3].Content, "synthetic+caf%C3%A9+%26+demo") {
		t.Fatal("SDK invocation changed input semantics")
	}
}

func TestNodeRejectsInvalidArguments(t *testing.T) {
	node, err := NewNode(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, args string }{
		{"duplicate", `{"handle":"one","handle":"two","idempotency_key":"synthetic-eino-005"}`},
		{"escaped_duplicate", `{"handle":"one","\u0068andle":"two","idempotency_key":"synthetic-eino-005"}`},
		{"case_alias", `{"Handle":"synthetic","idempotency_key":"synthetic-eino-005"}`},
		{"key_input", `{"handle":"synthetic","api_key":"not-real-secret","idempotency_key":"synthetic-eino-005"}`},
		{"null", `{"handle":null,"idempotency_key":"synthetic-eino-005"}`},
		{"wrong_type", `{"handle":17,"idempotency_key":"synthetic-eino-005"}`},
		{"trailing_object", `{"handle":"synthetic","idempotency_key":"synthetic-eino-005"} {}`},
		{"array", `[]`},
		{"missing_identifier", `{"idempotency_key":"synthetic-eino-005"}`},
		{"invalid_idempotency", `{"handle":"synthetic","idempotency_key":"short"}`},
		{"oversized", strings.Repeat(" ", maxInput+1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := node.Invoke(context.Background(), schema.AssistantMessage("", []schema.ToolCall{
				syntheticCall("preview_tiktok_profile", "synthetic-invalid-call", tc.args),
			}))
			if err == nil || len(out) != 0 || strings.Contains(err.Error(), "not-real-secret") {
				t.Fatal("invalid input produced output or leaked rejected value")
			}
		})
	}
}

func TestNodeRoleNameAndCancellation(t *testing.T) {
	node, err := NewNode(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, message := range []*schema.Message{
		schema.UserMessage("synthetic user message"),
		schema.AssistantMessage("", nil),
		schema.AssistantMessage("", []schema.ToolCall{syntheticCall("execute_request", "synthetic-unknown-call", `{}`)}),
	} {
		if out, err := node.Invoke(context.Background(), message); err == nil || len(out) != 0 {
			t.Fatal("invalid SDK role/name/call list accepted")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if out, err := node.Invoke(ctx, schema.AssistantMessage("", []schema.ToolCall{
		syntheticCall("preview_youtube_profile", "synthetic-cancelled-call", `{"channel_id":"UC_SYNTHETIC_EXAMPLE","idempotency_key":"synthetic-eino-006"}`),
	})); err == nil || len(out) != 0 {
		t.Fatal("cancelled SDK call produced a plan")
	}
}

type observedTool struct {
	tool.InvokableTool
	attempts  atomic.Int32
	successes atomic.Int32
}

func (o *observedTool) InvokableRun(ctx context.Context, args string, opts ...tool.Option) (string, error) {
	o.attempts.Add(1)
	out, err := o.InvokableTool.InvokableRun(ctx, args, opts...)
	if err == nil {
		o.successes.Add(1)
	}
	return out, err
}

func TestBatchErrorDoesNotUndoOtherPreview(t *testing.T) {
	item, _ := New("youtube_profile")
	observed := &observedTool{InvokableTool: item}
	node, err := compose.NewToolNode(context.Background(), &compose.ToolsNodeConfig{Tools: []tool.BaseTool{observed}})
	if err != nil {
		t.Fatal(err)
	}
	out, err := node.Invoke(context.Background(), schema.AssistantMessage("", []schema.ToolCall{
		syntheticCall("preview_youtube_profile", "synthetic-batch-valid", `{"channel_id":"UC_SYNTHETIC_EXAMPLE","idempotency_key":"synthetic-eino-007"}`),
		syntheticCall("preview_youtube_profile", "synthetic-batch-invalid", `{"idempotency_key":"synthetic-eino-008"}`),
	}))
	if err == nil || len(out) != 0 || observed.attempts.Load() != 2 || observed.successes.Load() != 1 {
		t.Fatal("unexpected actual SDK batch error behavior")
	}
	// A returned batch error is not a transaction rollback. These tools only plan.
}
