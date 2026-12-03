package mcp

import (
	"context"
	"errors"
	"io"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
	"github.com/brienze1/initializr/internal/infra/properties"
	"github.com/brienze1/initializr/internal/integration/entrypoint/route"
)

const serverName = "initializr"

func Serve(ctx context.Context) error {
	server := sdk.NewServer(&sdk.Implementation{Name: serverName, Version: properties.Properties().Build.Version}, nil)
	registerRouteTool(server, route.Catalog(entrypoint.GetCatalogController()))
	registerRouteTool(server, route.Generate(entrypoint.GetGenerateController()))
	if err := server.Run(ctx, &sdk.StdioTransport{}); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}
