package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
	"github.com/brienze1/initializr/internal/infra/properties"
	"github.com/brienze1/initializr/internal/infra/server/mcp"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
	"github.com/brienze1/initializr/internal/integration/entrypoint/enums/errorclass"
	"github.com/brienze1/initializr/internal/integration/entrypoint/route"
	"github.com/brienze1/initializr/pkg/errs"
)

const rootCommandName = "initializr"

type rootCommand struct {
	presenter *presenter
	command   *cobra.Command
	exitCode  int
}

func NewRootCommand(stdout, stderr io.Writer) *rootCommand {
	root := &rootCommand{presenter: &presenter{stdout: stdout, stderr: stderr, output: outputText}}
	root.command = &cobra.Command{
		Use:           rootCommandName,
		Short:         "Generate ready-to-code repositories for humans and AI agents",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return errs.BadRequestError("no command given; run \"initializr --help\" to see the commands", "INIT-03400")
		},
	}
	root.command.SetOut(stdout)
	root.command.SetErr(stderr)
	root.command.PersistentFlags().StringVarP(&root.presenter.output, "output", "o", outputText, "output format: text or json")
	root.command.PersistentPreRunE = func(_ *cobra.Command, _ []string) error {
		if !slices.Contains([]string{outputText, outputJSON}, root.presenter.output) {
			root.presenter.output = outputText
			return errs.BadRequestError("output must be text or json", "INIT-04400", errs.ErrorDetails{Attribute: "output", Messages: []string{"must be text or json"}})
		}
		return nil
	}
	root.command.AddCommand(
		newRouteCommand(root, route.Catalog(entrypoint.GetCatalogController())),
		newRouteCommand(root, route.Generate(entrypoint.GetGenerateController())),
		&cobra.Command{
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
		},
		&cobra.Command{
			Use:   "version",
			Short: "Print the initializr version",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				build := properties.Properties().Build
				response := dto.NewVersionResponse(build.Version, build.Commit, build.Date)
				root.exitCode = root.presenter.success(cmd.Name(), response, func(writer io.Writer) {
					fmt.Fprintf(writer, "initializr %s (commit %s, built %s)\n", response.Version, response.Commit, response.Date)
				})
				return nil
			},
		},
	)
	return root
}

func (r *rootCommand) Execute(ctx context.Context, args []string) int {
	r.command.SetArgs(args)
	r.presenter.output = outputText
	for index, arg := range args {
		value, found := strings.CutPrefix(arg, "--output=")
		if !found {
			value, found = strings.CutPrefix(arg, "-o=")
		}
		if !found && (arg == "-o" || arg == "--output") && index+1 < len(args) {
			value, found = args[index+1], true
		}
		if found && value == outputJSON {
			r.presenter.output = outputJSON
			break
		}
	}
	executed, err := r.command.ExecuteContextC(ctx)
	if err == nil {
		return r.exitCode
	}
	command := rootCommandName
	if executed != nil {
		command = executed.Name()
	}
	var baseErr errs.BaseError
	if !errors.As(err, &baseErr) {
		handled := entrypoint.GetErrorHandler().Handle(ctx, errs.BadRequestError(err.Error(), "INIT-05400"), args)
		if !errors.As(handled, &baseErr) {
			baseErr = errs.InternalServerError(handled, "INIT-11500", "unexpected error")
		}
	}
	response := dto.NewErrorResponse(baseErr)
	if r.presenter.output == outputJSON {
		writeJSON(r.presenter.stderr, dto.NewErrorEnvelope(command, response))
	} else {
		field := ""
		if response.Field != "" {
			field = " (field: " + response.Field + ")"
		}
		fmt.Fprintf(r.presenter.stderr, "error [%s] %s%s\n", response.Code, response.Message, field)
	}
	switch errorclass.GetErrorClass(baseErr.StatusCode()) {
	case errorclass.InvalidInput:
		return 2
	case errorclass.TargetConflict:
		return 3
	case errorclass.Filesystem:
		return 4
	case errorclass.Remote:
		return 5
	default:
		return 1
	}
}
