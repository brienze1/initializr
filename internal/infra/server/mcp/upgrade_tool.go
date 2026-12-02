package mcp

import (
	"context"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
)

const upgradeToolName = "upgrade"

var upgradeInputDescriptions = map[string]string{
	"dir":    "the generated repository to upgrade (default the server's working directory); prefer absolute paths",
	"dryRun": "report what would change without writing anything",
	"force":  "overwrite or remove managed files that were modified locally (CLAUDE.md without its initializr markers is never touched)",
}

func registerUpgradeTool(server *sdk.Server) error {
	schema, err := upgradeInputSchema()
	if err != nil {
		return err
	}
	server.AddTool(&sdk.Tool{
		Name:        upgradeToolName,
		Description: "Bring a generated repository's skills, commands, Spec Kit files and CLAUDE.md block up to this initializr version (same as `initializr upgrade`). Application code and go.mod are never touched.",
		InputSchema: schema,
	}, validatePayload(upgradeToolName, "INIT-05400", handleUpgrade))
	return nil
}

func upgradeInputSchema() (*jsonschema.Schema, error) {
	schema, err := jsonschema.For[dto.UpgradeRequest](nil)
	if err != nil {
		return nil, err
	}
	schema.Required = nil
	for name, property := range schema.Properties {
		property.Description = upgradeInputDescriptions[name]
	}
	return schema, nil
}

func handleUpgrade(ctx context.Context, request dto.UpgradeRequest) (*sdk.CallToolResult, error) {
	response, err := entrypoint.GetUpgradeController().Handle(ctx, request)
	if err != nil {
		return failure(ctx, upgradeToolName, err, request)
	}
	return success(upgradeToolName, response)
}
