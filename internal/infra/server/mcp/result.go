package mcp

import (
	"encoding/json"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func toolResult(envelope any, isError bool) (*sdk.CallToolResult, error) {
	encoded, err := json.Marshal(envelope)
	if err != nil {
		return nil, err
	}
	return &sdk.CallToolResult{
		Content:           []sdk.Content{&sdk.TextContent{Text: string(encoded)}},
		StructuredContent: envelope,
		IsError:           isError,
	}, nil
}
