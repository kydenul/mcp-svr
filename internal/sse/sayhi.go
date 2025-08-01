package sse

import (
	"context"

	"github.com/kydenul/log"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type SayHiParams struct {
	Name string `json:"name"`
}

func SayHi(
	ctx context.Context,
	session *mcp.ServerSession,
	param *mcp.CallToolParamsFor[SayHiParams],
) (*mcp.CallToolResultFor[any], error) {
	_, _ = ctx, session

	log.Debugf("%+v", *param)

	return &mcp.CallToolResultFor[any]{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: "Hi, " + param.Arguments.Name,
			},
		},
	}, nil
}
