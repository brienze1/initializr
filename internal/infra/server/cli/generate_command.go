package cli

import (
	"github.com/spf13/cobra"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
)

const (
	optionAuth     = "auth"
	optionDbSchema = "db-schema"
	optionServer   = "server"
)

type generateFlags struct {
	name       string
	module     string
	dir        string
	entrypoint string
	server     string
	auth       string
	github     string
	visibility string
	dbSchema   string
	with       []string
	dryRun     bool
	force      bool
	git        bool
}

func newGenerateCommand(root *rootCommand) *cobra.Command {
	flags := &generateFlags{}
	command := &cobra.Command{
		Use:   "new <language>",
		Short: "Generate a new repository",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			request := dto.NewGenerateRequest(languageArg(args), flags.name, flags.module, flags.dir, flags.entrypoint, flags.with, flags.options(cmd), flags.dryRun, flags.force, dto.NewPublicationRequest(flags.git, flags.github, flags.visibility))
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
	command.Flags().StringVar(&flags.entrypoint, "entrypoint", "", "entrypoint blocks, comma-separated (default api), e.g. api,worker")
	command.Flags().StringSliceVar(&flags.with, "with", nil, "integration blocks, comma-separated or repeated")
	command.Flags().StringVar(&flags.auth, optionAuth, "", "authentication of the api's authenticated route group: jwt or none (default jwt)")
	command.Flags().StringVar(&flags.dbSchema, optionDbSchema, "", "who owns each database schema: external or owned, for all instances or per instance (orders=owned,catalog=external); default external")
	command.Flags().StringVar(&flags.server, optionServer, "", "HTTP server of the api entrypoint: fiber or gin (default fiber)")
	command.Flags().BoolVar(&flags.dryRun, "dry-run", false, "list the files without writing anything")
	command.Flags().BoolVar(&flags.force, "force", false, "generate into a non-empty directory")
	command.Flags().BoolVar(&flags.git, "git", false, "initialize a git repository on main with one commit of the generated files")
	command.Flags().StringVar(&flags.github, "github", "", "create the GitHub repository owner/name and push main (implies --git; token from GH_TOKEN or GITHUB_TOKEN)")
	command.Flags().StringVar(&flags.visibility, "visibility", "", "visibility of the --github repository: private or public (default private)")
	return command
}

func (g *generateFlags) options(cmd *cobra.Command) map[string]string {
	options := map[string]string{}
	for name, value := range map[string]string{optionAuth: g.auth, optionDbSchema: g.dbSchema, optionServer: g.server} {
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
