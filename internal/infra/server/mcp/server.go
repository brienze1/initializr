package mcp

import (
	"context"
	"errors"
	"io"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brienze1/initializr/internal/infra/properties"
)

const serverName = "initializr"

func Serve(ctx context.Context) error {
	server := sdk.NewServer(&sdk.Implementation{Name: serverName, Version: properties.Properties().Build.Version}, nil)
	registerCatalogTool(server)
	if err := registerGenerateTool(server); err != nil {
		return err
	}
	if err := registerUpgradeTool(server); err != nil {
		return err
	}
	if err := server.Run(ctx, &sdk.StdioTransport{}); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}
