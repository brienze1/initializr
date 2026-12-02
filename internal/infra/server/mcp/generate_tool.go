package mcp

import (
	"context"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
)

const generateToolName = "new"

var generateInputDescriptions = map[string]string{
	"language":   "language to generate, e.g. go (see the catalog tool)",
	"name":       "project name (lowercase letters, digits and dashes)",
	"module":     "Go module path, e.g. github.com/acme/orders",
	"dir":        "target directory (default ./<name>); relative paths resolve against the server's working directory, so prefer absolute paths",
	"entrypoint": "entrypoint blocks, comma-separated (default api), e.g. api,worker",
	"with":       "integration blocks, e.g. [\"postgres\", \"redis\"]",
	"options":    "block options by name, e.g. {\"server\": \"gin\", \"auth\": \"none\"} (see the catalog tool for each block's options)",
	"dryRun":     "list the files without writing anything",
	"force":      "generate into a non-empty directory",
	"git":        "initialize a git repository on main with one commit of the generated files",
	"github":     "create the GitHub repository owner/name and push main (implies git; the server reads the token from GH_TOKEN or GITHUB_TOKEN)",
	"visibility": "visibility of the github repository: private (default) or public",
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
	}, validatePayload(generateToolName, "INIT-05400", handleGenerate))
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

func handleGenerate(ctx context.Context, request dto.GenerateRequest) (*sdk.CallToolResult, error) {
	response, err := entrypoint.GetGenerateController().Handle(ctx, request)
	if err != nil {
		return failure(ctx, generateToolName, err, request)
	}
	return success(generateToolName, response)
}
