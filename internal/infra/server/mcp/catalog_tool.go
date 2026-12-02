package mcp

import (
	"context"
	"encoding/json"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
)

const catalogToolName = "catalog"

func registerCatalogTool(server *sdk.Server) {
	server.AddTool(&sdk.Tool{
		Name:        catalogToolName,
		Description: "List the languages, blocks and block options initializr can generate (same result as `initializr catalog -o json`).",
		InputSchema: json.RawMessage(`{"type":"object"}`),
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true},
	}, handleCatalog)
}

func handleCatalog(ctx context.Context, _ *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
	response, err := entrypoint.GetCatalogController().Handle(ctx)
	if err != nil {
		return failure(ctx, catalogToolName, err, nil)
	}
	return success(catalogToolName, response)
}
