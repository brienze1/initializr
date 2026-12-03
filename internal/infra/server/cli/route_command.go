package cli

import (
	"encoding/json"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/brienze1/initializr/internal/integration/entrypoint/enums/inputkind"
	"github.com/brienze1/initializr/internal/integration/entrypoint/route"
)

const listHelpSuffix = ", comma-separated or repeated"

func newRouteCommand(root *rootCommand, command route.Command) *cobra.Command {
	positional := positionalInputs(command.Inputs)
	cobraCommand := &cobra.Command{
		Use:   commandUse(command.Name, positional),
		Short: command.Description,
		Args:  commandArgs(len(positional)),
		RunE: func(cmd *cobra.Command, args []string) error {
			arguments, err := commandArguments(cmd.Flags(), command.Inputs, positional, args)
			if err != nil {
				return err
			}
			response, err := command.Handle(cmd.Context(), arguments)
			if err != nil {
				return err
			}
			root.exitCode = root.presenter.success(cmd.Name(), response, routeText(response))
			return nil
		},
	}
	for _, input := range command.Inputs {
		addFlag(cobraCommand.Flags(), input)
	}
	return cobraCommand
}

func positionalInputs(inputs []route.Input) []route.Input {
	var positional []route.Input
	for _, input := range inputs {
		if input.Positional {
			positional = append(positional, input)
		}
	}
	return positional
}

func commandUse(name string, positional []route.Input) string {
	use := name
	for _, input := range positional {
		use += " <" + input.Name + ">"
	}
	return use
}

func commandArgs(positional int) cobra.PositionalArgs {
	if positional == 0 {
		return cobra.NoArgs
	}
	return cobra.MaximumNArgs(positional)
}

func addFlag(flags *pflag.FlagSet, input route.Input) {
	if input.Flag == "" {
		return
	}
	switch input.Kind {
	case inputkind.Flag:
		flags.Bool(input.Flag, false, input.Help)
	case inputkind.List:
		flags.StringSlice(input.Flag, nil, input.Help+listHelpSuffix)
	default:
		flags.String(input.Flag, "", input.Help)
	}
}

func commandArguments(flags *pflag.FlagSet, inputs, positional []route.Input, args []string) (json.RawMessage, error) {
	arguments := map[string]any{}
	for index, value := range args {
		arguments[positional[index].Name] = value
	}
	for _, input := range inputs {
		if input.Flag == "" || !flags.Changed(input.Flag) {
			continue
		}
		value, err := flagValue(flags, input)
		if err != nil {
			return nil, err
		}
		arguments[input.Name] = value
	}
	return json.Marshal(arguments)
}

func flagValue(flags *pflag.FlagSet, input route.Input) (any, error) {
	switch input.Kind {
	case inputkind.Flag:
		return flags.GetBool(input.Flag)
	case inputkind.List:
		return flags.GetStringSlice(input.Flag)
	default:
		return flags.GetString(input.Flag)
	}
}
