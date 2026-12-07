package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
)

const shortCommitLength = 7

const (
	outputText = "text"
	outputJSON = "json"
)

type presenter struct {
	stdout io.Writer
	stderr io.Writer
	output string
}

func (p *presenter) success(command string, result any, text func(io.Writer)) int {
	if p.output == outputJSON {
		writeJSON(p.stdout, dto.NewSuccessEnvelope(command, result))
		return exitSuccess
	}
	text(p.stdout)
	if response, generated := result.(*dto.GenerateResponse); generated {
		for _, warning := range response.Warnings {
			fmt.Fprintf(p.stderr, "Warning: %s\n", warning.Message)
		}
	}
	return exitSuccess
}

func writeJSON(writer io.Writer, value any) {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(value)
}

func catalogText(response *dto.CatalogResponse) func(io.Writer) {
	return func(writer io.Writer) {
		for _, language := range response.Languages {
			fmt.Fprintf(writer, "%s (%s)\n", language.Name, language.Id)
			table := tabwriter.NewWriter(writer, 0, 0, 2, ' ', 0)
			fmt.Fprintln(table, "ID\tKIND\tSTATUS\tREQUIRES\tDESCRIPTION")
			for _, block := range language.Blocks {
				fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", block.Id, block.Kind, block.Status, requiresText(block.Requires), block.Description)
			}
			_ = table.Flush()
			optionsText(writer, language.Blocks)
		}
	}
}

func requiresText(requires []string) string {
	if len(requires) == 0 {
		return "-"
	}
	return strings.Join(requires, ",")
}

func optionsText(writer io.Writer, blocks []dto.Block) {
	table := tabwriter.NewWriter(writer, 0, 0, 2, ' ', 0)
	header := false
	for _, block := range blocks {
		for _, option := range block.Options {
			if !header {
				fmt.Fprintln(table, "\nBLOCK\tOPTION\tVALUES\tDESCRIPTION")
				header = true
			}
			fmt.Fprintf(table, "%s\t--%s\t%s\t%s\n", block.Id, option.Name, optionValuesText(option), option.Description)
		}
	}
	_ = table.Flush()
}

func optionValuesText(option dto.BlockOption) string {
	values := make([]string, 0, len(option.Values))
	for _, value := range option.Values {
		if value == option.Default {
			value += " (default)"
		}
		values = append(values, value)
	}
	return strings.Join(values, ", ")
}

func generateText(response *dto.GenerateResponse) func(io.Writer) {
	return func(writer io.Writer) {
		if response.DryRun {
			fmt.Fprintf(writer, "Would create %d files in %s\n", len(response.Created), response.TargetDir)
			if len(response.Overwritten) > 0 {
				fmt.Fprintf(writer, "Would overwrite %d files\n", len(response.Overwritten))
			}
			publicationText(writer, response)
			return
		}
		fmt.Fprintf(writer, "Created %d files in %s\n", response.FileCount, response.TargetDir)
		publicationText(writer, response)
		fmt.Fprintf(writer, "\nNext steps:\n  cd %s\n  make setup\n  make bdd\n", response.TargetDir)
	}
}

func publicationText(writer io.Writer, response *dto.GenerateResponse) {
	if response.Git != nil && response.DryRun {
		fmt.Fprintf(writer, "Would commit on %s\n", response.Git.Branch)
	}
	if response.Git != nil && !response.DryRun {
		fmt.Fprintf(writer, "Committed %s on %s\n", response.Git.Commit[:min(len(response.Git.Commit), shortCommitLength)], response.Git.Branch)
	}
	if response.GitHub != nil && response.DryRun {
		fmt.Fprintf(writer, "Would create %s repository %s\n", response.GitHub.Visibility, response.GitHub.Repository)
	}
	if response.GitHub != nil && response.GitHub.Pushed {
		fmt.Fprintf(writer, "Pushed to %s\n", response.GitHub.URL)
	}
}
