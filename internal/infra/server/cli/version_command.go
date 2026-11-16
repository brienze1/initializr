package cli

import (
	"github.com/spf13/cobra"

	"github.com/brienze1/initializr/internal/infra/properties"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
)

func newVersionCommand(root *rootCommand) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the initializr version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			build := properties.Properties().Build
			response := dto.NewVersionResponse(build.Version, build.Commit, build.Date)
			root.exitCode = root.presenter.success(cmd.Name(), response, versionText(response))
			return nil
		},
	}
}
