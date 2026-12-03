package cli

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/brienze1/initializr/internal/infra/dependency/entrypoint"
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
	root.command.PersistentPreRunE = root.validateOutput
	root.command.AddCommand(
		newRouteCommand(root, route.Catalog(entrypoint.GetCatalogController())),
		newRouteCommand(root, route.Generate(entrypoint.GetGenerateController())),
		newMcpCommand(root),
		newVersionCommand(root),
	)
	return root
}

func (r *rootCommand) Execute(ctx context.Context, args []string) int {
	r.command.SetArgs(args)
	r.presenter.output = outputFromArgs(args)
	executed, err := r.command.ExecuteContextC(ctx)
	if err == nil {
		return r.exitCode
	}
	return r.presenter.failure(commandName(executed), r.asBaseError(ctx, err, args))
}

func (r *rootCommand) validateOutput(_ *cobra.Command, _ []string) error {
	if !slices.Contains([]string{outputText, outputJSON}, r.presenter.output) {
		r.presenter.output = outputText
		return errs.BadRequestError("output must be text or json", "INIT-04400", errs.ErrorDetails{Attribute: "output", Messages: []string{"must be text or json"}})
	}
	return nil
}

func (r *rootCommand) asBaseError(ctx context.Context, err error, args []string) errs.BaseError {
	var baseErr errs.BaseError
	if errors.As(err, &baseErr) {
		return baseErr
	}
	handled := entrypoint.GetErrorHandler().Handle(ctx, errs.BadRequestError(err.Error(), "INIT-05400"), args)
	if errors.As(handled, &baseErr) {
		return baseErr
	}
	return errs.InternalServerError(handled, "INIT-11500", "unexpected error")
}

func commandName(command *cobra.Command) string {
	if command == nil {
		return rootCommandName
	}
	return command.Name()
}

func outputFromArgs(args []string) string {
	for index, arg := range args {
		value, found := strings.CutPrefix(arg, "--output=")
		if !found {
			value, found = strings.CutPrefix(arg, "-o=")
		}
		if !found && (arg == "-o" || arg == "--output") && index+1 < len(args) {
			value, found = args[index+1], true
		}
		if found && value == outputJSON {
			return outputJSON
		}
	}
	return outputText
}
