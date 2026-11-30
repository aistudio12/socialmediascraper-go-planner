package einopreview

import (
	"context"
	"errors"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func (t Tool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	if ctx == nil {
		return nil, errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	params := map[string]*schema.ParameterInfo{
		"idempotency_key": {Type: schema.String, Required: true, Desc: "Non-secret request identifier, 8-128 permitted ASCII characters"},
	}
	switch t.operation {
	case "youtube_profile":
		params["channel_id"] = &schema.ParameterInfo{Type: schema.String, Required: true, Desc: "Synthetic channel ID"}
	case "instagram_profile":
		params["handle"] = &schema.ParameterInfo{Type: schema.String, Required: true, Desc: "Synthetic public handle"}
		params["trim"] = &schema.ParameterInfo{Type: schema.Boolean}
	case "tiktok_profile":
		params["handle"] = &schema.ParameterInfo{Type: schema.String, Required: true, Desc: "Synthetic public handle"}
	case "reddit_search":
		params["query"] = &schema.ParameterInfo{Type: schema.String, Required: true, Desc: "Synthetic search text"}
		params["sort"] = &schema.ParameterInfo{Type: schema.String, Enum: []string{"relevance", "new", "top", "comment_count"}}
	default:
		return nil, errors.New("unsupported preview operation")
	}
	return &schema.ToolInfo{
		Name: t.Name(), Desc: t.Description(), ParamsOneOf: schema.NewParamsOneOfByParams(params),
	}, nil
}

func (t Tool) InvokableRun(ctx context.Context, argumentsInJSON string, _ ...tool.Option) (string, error) {
	return t.Call(ctx, argumentsInJSON)
}

// NewNode registers only local preview tools. No aliases, fallback executor,
// argument-rewriting handler, model or API execution tool is configured.
func NewNode(ctx context.Context) (*compose.ToolsNode, error) {
	if ctx == nil {
		return nil, errors.New("context is required")
	}
	registered := make([]tool.BaseTool, 0, 4)
	for _, operation := range []string{"youtube_profile", "instagram_profile", "tiktok_profile", "reddit_search"} {
		item, err := New(operation)
		if err != nil {
			return nil, err
		}
		registered = append(registered, item)
	}
	return compose.NewToolNode(ctx, &compose.ToolsNodeConfig{Tools: registered})
}
