package preview

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestSDKToolCalls(t *testing.T) {
	for _, tc := range []struct {
		op, payload, query string
	}{
		{"youtube_profile", `{"channel_id":"UC_SYNTHETIC_EXAMPLE","idempotency_key":"synthetic-go-001"}`, "channel_id=UC_SYNTHETIC_EXAMPLE"},
		{"instagram_profile", `{"handle":"synthetic_example","trim":false,"idempotency_key":"synthetic-go-002"}`, "trim=false"},
		{"tiktok_profile", `{"handle":"synthetic example","idempotency_key":"synthetic-go-003"}`, "handle=synthetic+example"},
		{"reddit_search", `{"query":"synthetic café & demo","sort":"new","idempotency_key":"synthetic-go-004"}`, "query=synthetic+caf%C3%A9+%26+demo"},
	} {
		t.Run(tc.op, func(t *testing.T) {
			tool, err := New(tc.op)
			if err != nil {
				t.Fatal(err)
			}
			if tool.Name() != "preview_"+tc.op || !strings.Contains(tool.Description(), "sends no request") {
				t.Fatal("incorrect SDK tool metadata")
			}
			out, err := tool.Call(context.Background(), tc.payload)
			if err != nil {
				t.Fatal(err)
			}
			var result struct {
				RequestSent *bool `json:"request_sent"`
				Plan        struct {
					OperationID string            `json:"operation_id"`
					URL         string            `json:"url"`
					Headers     map[string]string `json:"headers"`
				} `json:"plan"`
			}
			if json.Unmarshal([]byte(out), &result) != nil || result.RequestSent == nil || *result.RequestSent ||
				result.Plan.OperationID != tc.op || !strings.Contains(result.Plan.URL, tc.query) ||
				!strings.HasPrefix(result.Plan.URL, "https://socialmediascraper.org/v1/") ||
				result.Plan.Headers["Idempotency-Key"] == "" || result.Plan.Headers["x-api-key"] != "" {
				t.Fatal("unexpected request metadata")
			}
		})
	}
}

func TestRejectAmbiguousJSON(t *testing.T) {
	tool, _ := New("tiktok_profile")
	valid := `{"handle":"synthetic","idempotency_key":"synthetic-go-005"}`
	for _, tc := range []struct{ name, input string }{
		{"duplicate", `{"handle":"first","handle":"second","idempotency_key":"synthetic-go-005"}`},
		{"escaped_duplicate", `{"handle":"first","\u0068andle":"second","idempotency_key":"synthetic-go-005"}`},
		{"unknown", `{"handle":"synthetic","idempotency_key":"synthetic-go-005","unknown-key-secret":"not-real"}`},
		{"credential_field", `{"handle":"synthetic","idempotency_key":"synthetic-go-005","api_key":"not-real"}`},
		{"case_alias", `{"Handle":"synthetic","idempotency_key":"synthetic-go-005"}`},
		{"null", `{"handle":null,"idempotency_key":"synthetic-go-005"}`},
		{"wrong_type", `{"handle":42,"idempotency_key":"synthetic-go-005"}`},
		{"nested", `{"handle":{"a":1},"idempotency_key":"synthetic-go-005"}`},
		{"array", `[]`},
		{"top_null", `null`},
		{"incomplete", `{"handle":`},
		{"trailing", valid + ` {}`},
		{"missing_handle", `{"idempotency_key":"synthetic-go-005"}`},
		{"bad_key", `{"handle":"synthetic","idempotency_key":"short"}`},
		{"large", strings.Repeat(" ", maxInput) + valid},
		{"invalid_utf8", string([]byte{0xff})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := tool.Call(context.Background(), tc.input)
			if err == nil || out != "" || strings.Contains(err.Error(), "unknown-key-secret") || strings.Contains(err.Error(), "not-real") {
				t.Fatal("expected safe rejection without output")
			}
		})
	}
}

func TestOperationAndContextBoundaries(t *testing.T) {
	if _, err := New("execute_request"); err == nil {
		t.Fatal("execution tool must not exist")
	}
	tool, _ := New("reddit_search")
	if out, err := tool.Call(context.Background(), `{"query":"synthetic","sort":"bad","idempotency_key":"synthetic-go-006"}`); err == nil || out != "" {
		t.Fatal("invalid sort accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if out, err := tool.Call(ctx, "deliberately invalid"); !errors.Is(err, context.Canceled) || out != "" {
		t.Fatal("cancellation must be observed before decoding")
	}
	if out, err := tool.Call(nil, `{}`); err == nil || out != "" {
		t.Fatal("nil context accepted")
	}
}

func TestConcurrentCalls(t *testing.T) {
	tool, _ := New("instagram_profile")
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			payload := fmt.Sprintf(`{"handle":"synthetic_%d","trim":false,"idempotency_key":"synthetic-concurrent-%03d"}`, i, i)
			out, err := tool.Call(context.Background(), payload)
			if err != nil || !strings.Contains(out, fmt.Sprintf("synthetic_%d", i)) || !strings.Contains(out, `"request_sent":false`) {
				t.Error("concurrent call failed")
			}
		}(i)
	}
	wg.Wait()
}

func ExampleNew() {
	tool, err := New("youtube_profile")
	if err != nil {
		panic(err)
	}
	result, err := tool.Call(context.Background(), `{"channel_id":"UC_SYNTHETIC_EXAMPLE","idempotency_key":"synthetic-example-001"}`)
	if err != nil {
		panic(err)
	}
	fmt.Println(tool.Name(), strings.Contains(result, `"request_sent":false`))
	// Output: preview_youtube_profile true
}
