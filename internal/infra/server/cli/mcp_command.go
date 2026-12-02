package cli

import (
	"github.com/spf13/cobra"

	"github.com/brienze1/initializr/internal/infra/server/mcp"
)

func newMcpCommand(root *rootCommand) *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Serve initializr to AI agents as an MCP server over stdio",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := mcp.Serve(cmd.Context()); err != nil {
				return err
			}
			root.exitCode = exitSuccess
			return nil
		},
	}
}
