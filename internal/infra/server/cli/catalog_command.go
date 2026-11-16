package cli

import (
	"github.com/spf13/cobra"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
)

func newCatalogCommand(root *rootCommand) *cobra.Command {
	return &cobra.Command{
		Use:   "catalog",
		Short: "List the languages and blocks that can be generated",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			response, err := entrypoint.GetCatalogController().Handle(cmd.Context())
			if err != nil {
				return err
			}
			root.exitCode = root.presenter.success(cmd.Name(), response, catalogText(response))
			return nil
		},
	}
}
