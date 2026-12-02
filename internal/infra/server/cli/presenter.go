package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
	"github.com/brienze1/initializr/internal/integration/entrypoint/enums/errorclass"
	"github.com/brienze1/initializr/pkg/errs"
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
	return exitSuccess
}

func (p *presenter) failure(command string, err errs.BaseError) int {
	response := dto.NewErrorResponse(err)
	if p.output == outputJSON {
		writeJSON(p.stderr, dto.NewErrorEnvelope(command, response))
	} else {
		fmt.Fprintf(p.stderr, "error [%s] %s%s\n", response.Code, response.Message, fieldSuffix(response.Field))
	}
	return exitCodeFor(errorclass.GetErrorClass(err.StatusCode()))
}

func writeJSON(writer io.Writer, value any) {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(value)
}

func fieldSuffix(field string) string {
	if field == "" {
		return ""
	}
	return " (field: " + field + ")"
}

func catalogText(response *dto.CatalogResponse) func(io.Writer) {
	return func(writer io.Writer) {
		for _, language := range response.Languages {
			fmt.Fprintf(writer, "%s (%s)\n", language.Name, language.Id)
			table := tabwriter.NewWriter(writer, 0, 0, 2, ' ', 0)
			fmt.Fprintln(table, "ID\tKIND\tSTATUS\tDESCRIPTION")
			for _, block := range language.Blocks {
				fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", block.Id, block.Kind, block.Status, block.Description)
			}
			_ = table.Flush()
			optionsText(writer, language.Blocks)
		}
	}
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
		fmt.Fprintf(writer, "Committed %s on %s\n", shortCommit(response.Git.Commit), response.Git.Branch)
	}
	if response.GitHub != nil && response.DryRun {
		fmt.Fprintf(writer, "Would create %s repository %s\n", response.GitHub.Visibility, response.GitHub.Repository)
	}
	if response.GitHub != nil && response.GitHub.Pushed {
		fmt.Fprintf(writer, "Pushed to %s\n", response.GitHub.URL)
	}
}

func shortCommit(commit string) string {
	return commit[:min(len(commit), shortCommitLength)]
}

func versionText(response dto.VersionResponse) func(io.Writer) {
	return func(writer io.Writer) {
		fmt.Fprintf(writer, "initializr %s (commit %s, built %s)\n", response.Version, response.Commit, response.Date)
	}
}

func upgradeText(response *dto.UpgradeResponse) func(io.Writer) {
	return func(writer io.Writer) {
		if response.UpToDate {
			fmt.Fprintf(writer, "%s is up to date (initializr %s)\n", response.TargetDir, response.ToVersion)
			return
		}
		verb := "Upgraded"
		if response.DryRun {
			verb = "Would upgrade"
		}
		fmt.Fprintf(writer, "%s %s from %s to %s: %d created, %d updated, %d removed, %d skipped\n",
			verb, response.TargetDir, response.FromVersion, response.ToVersion,
			len(response.Created), len(response.Updated), len(response.Removed), len(response.Skipped))
		table := tabwriter.NewWriter(writer, 0, 0, 2, ' ', 0)
		for _, change := range []struct {
			kind  string
			paths []string
		}{{"created", response.Created}, {"updated", response.Updated}, {"removed", response.Removed}} {
			for _, path := range change.paths {
				fmt.Fprintf(table, "  %s\t%s\n", change.kind, path)
			}
		}
		for _, skipped := range response.Skipped {
			fmt.Fprintf(table, "  skipped\t%s (%s)\n", skipped.Path, skipped.Reason)
		}
		_ = table.Flush()
	}
}
