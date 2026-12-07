package cli

import (
	"encoding/json"
	"io"

	"github.com/spf13/cobra"

	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
	"github.com/brienze1/initializr/internal/integration/entrypoint/enums/inputkind"
	"github.com/brienze1/initializr/internal/integration/entrypoint/route"
)

const listHelpSuffix = ", comma-separated or repeated"

func newRouteCommand(root *rootCommand, command route.Command) *cobra.Command {
	var positional []route.Input
	use := command.Name
	for _, input := range command.Inputs {
		if input.Positional {
			positional = append(positional, input)
			use += " <" + input.Name + ">"
		}
	}
	var positionalArgs cobra.PositionalArgs = cobra.NoArgs
	if len(positional) > 0 {
		positionalArgs = cobra.MaximumNArgs(len(positional))
	}
	cobraCommand := &cobra.Command{
		Use:   use,
		Short: command.Description,
		Args:  positionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			values := map[string]any{}
			for index, value := range args {
				values[positional[index].Name] = value
			}
			flags := cmd.Flags()
			for _, input := range command.Inputs {
				if input.Flag == "" || !flags.Changed(input.Flag) {
					continue
				}
				var value any
				var err error
				switch input.Kind {
				case inputkind.Flag:
					value, err = flags.GetBool(input.Flag)
				case inputkind.List:
					value, err = flags.GetStringSlice(input.Flag)
				default:
					value, err = flags.GetString(input.Flag)
				}
				if err != nil {
					return err
				}
				values[input.Name] = value
			}
			arguments, err := json.Marshal(values)
			if err != nil {
				return err
			}
			response, err := command.Handle(cmd.Context(), arguments)
			if err != nil {
				return err
			}
			text := func(io.Writer) {}
			switch typed := response.(type) {
			case *dto.CatalogResponse:
				text = catalogText(typed)
			case *dto.GenerateResponse:
				text = generateText(typed)
			}
			root.exitCode = root.presenter.success(cmd.Name(), response, text)
			return nil
		},
	}
	flags := cobraCommand.Flags()
	for _, input := range command.Inputs {
		switch {
		case input.Flag == "":
		case input.Kind == inputkind.Flag:
			flags.Bool(input.Flag, false, input.Help)
		case input.Kind == inputkind.List:
			flags.StringSlice(input.Flag, nil, input.Help+listHelpSuffix)
		default:
			flags.String(input.Flag, "", input.Help)
		}
	}
	return cobraCommand
}
