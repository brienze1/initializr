package cli

import (
	"github.com/spf13/cobra"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
)

const (
	optionAuth   = "auth"
	optionServer = "server"
)

type generateFlags struct {
	name       string
	module     string
	dir        string
	entrypoint string
	server     string
	auth       string
	with       []string
	dryRun     bool
	force      bool
}

func newGenerateCommand(root *rootCommand) *cobra.Command {
	flags := &generateFlags{}
	command := &cobra.Command{
		Use:   "new <language>",
		Short: "Generate a new repository",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			request := dto.NewGenerateRequest(languageArg(args), flags.name, flags.module, flags.dir, flags.entrypoint, flags.with, flags.options(cmd), flags.dryRun, flags.force)
			response, err := entrypoint.GetGenerateController().Handle(cmd.Context(), request)
			if err != nil {
				return err
			}
			root.exitCode = root.presenter.success(cmd.Name(), response, generateText(response))
			return nil
		},
	}
	command.Flags().StringVar(&flags.name, "name", "", "project name (lowercase letters, digits and dashes)")
	command.Flags().StringVar(&flags.module, "module", "", "Go module path, e.g. github.com/acme/orders")
	command.Flags().StringVar(&flags.dir, "dir", "", "target directory (default ./<name>)")
	command.Flags().StringVar(&flags.entrypoint, "entrypoint", "", "entrypoint block (default api)")
	command.Flags().StringSliceVar(&flags.with, "with", nil, "integration blocks, comma-separated or repeated")
	command.Flags().StringVar(&flags.auth, optionAuth, "", "authentication of the api's authenticated route group: jwt or none (default jwt)")
	command.Flags().StringVar(&flags.server, optionServer, "", "HTTP server of the api entrypoint: fiber or gin (default fiber)")
	command.Flags().BoolVar(&flags.dryRun, "dry-run", false, "list the files without writing anything")
	command.Flags().BoolVar(&flags.force, "force", false, "generate into a non-empty directory")
	return command
}

func (g *generateFlags) options(cmd *cobra.Command) map[string]string {
	options := map[string]string{}
	for name, value := range map[string]string{optionAuth: g.auth, optionServer: g.server} {
		if cmd.Flags().Changed(name) {
			options[name] = value
		}
	}
	return options
}

func languageArg(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}
