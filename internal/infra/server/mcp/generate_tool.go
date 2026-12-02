package mcp

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
	"github.com/brienze1/initializr/pkg/errs"
)

const generateToolName = "new"

var generateInputDescriptions = map[string]string{
	"language":   "language to generate, e.g. go (see the catalog tool)",
	"name":       "project name (lowercase letters, digits and dashes)",
	"module":     "Go module path, e.g. github.com/acme/orders",
	"dir":        "target directory (default ./<name>); relative paths resolve against the server's working directory, so prefer absolute paths",
	"entrypoint": "entrypoint block (default api)",
	"with":       "integration blocks, e.g. [\"postgres\", \"redis\"]",
	"options":    "block options by name, e.g. {\"server\": \"gin\", \"auth\": \"none\"} (see the catalog tool for each block's options)",
	"dryRun":     "list the files without writing anything",
	"force":      "generate into a non-empty directory",
}

func registerGenerateTool(server *sdk.Server) error {
	schema, err := generateInputSchema()
	if err != nil {
		return err
	}
	server.AddTool(&sdk.Tool{
		Name:        generateToolName,
		Description: "Generate a new repository (same as `initializr new`). Errors carry the CLI error contract so the call can be corrected and retried.",
		InputSchema: schema,
	}, handleGenerate)
	return nil
}

func generateInputSchema() (*jsonschema.Schema, error) {
	schema, err := jsonschema.For[dto.GenerateRequest](nil)
	if err != nil {
		return nil, err
	}
	schema.Required = nil
	for name, property := range schema.Properties {
		property.Description = generateInputDescriptions[name]
	}
	return schema, nil
}

func handleGenerate(ctx context.Context, request *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
	generateRequest, err := decodeGenerateRequest(request.Params.Arguments)
	if err != nil {
		return failure(ctx, generateToolName, errs.BadRequestError(err.Error(), "INIT-05400"), request.Params.Arguments)
	}
	response, err := entrypoint.GetGenerateController().Handle(ctx, generateRequest)
	if err != nil {
		return failure(ctx, generateToolName, err, generateRequest)
	}
	return success(generateToolName, response)
}

func decodeGenerateRequest(arguments json.RawMessage) (dto.GenerateRequest, error) {
	var request dto.GenerateRequest
	if len(bytes.TrimSpace(arguments)) == 0 || bytes.Equal(bytes.TrimSpace(arguments), []byte("null")) {
		return request, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(arguments))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&request)
	return request, err
}
