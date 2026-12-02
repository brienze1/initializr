package cli

import (
	"github.com/spf13/cobra"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
)

type upgradeFlags struct {
	dir    string
	dryRun bool
	force  bool
}

func newUpgradeCommand(root *rootCommand) *cobra.Command {
	flags := &upgradeFlags{}
	command := &cobra.Command{
		Use:   "upgrade",
		Short: "Bring a generated repository's skills, commands, Spec Kit files and CLAUDE.md block up to this version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			request := dto.NewUpgradeRequest(flags.dir, flags.dryRun, flags.force)
			response, err := entrypoint.GetUpgradeController().Handle(cmd.Context(), request)
			if err != nil {
				return err
			}
			root.exitCode = root.presenter.success(cmd.Name(), response, upgradeText(response))
			return nil
		},
	}
	command.Flags().StringVar(&flags.dir, "dir", "", "the generated repository to upgrade (default the current directory)")
	command.Flags().BoolVar(&flags.dryRun, "dry-run", false, "report what would change without writing anything")
	command.Flags().BoolVar(&flags.force, "force", false, "overwrite or remove managed files that were modified locally")
	return command
}
