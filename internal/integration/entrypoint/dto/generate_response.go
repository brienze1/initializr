package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type GenerateResponse struct {
	Options      map[string]string `json:"options"`
	Git          *GitResult        `json:"git,omitempty"`
	GitHub       *GitHubResult     `json:"github,omitempty"`
	TargetDir    string            `json:"targetDir"`
	Language     string            `json:"language"`
	Entrypoint   string            `json:"entrypoint"`
	Runtime      string            `json:"runtime"`
	Integrations []string          `json:"integrations"`
	Created      []string          `json:"created"`
	Overwritten  []string          `json:"overwritten"`
	Warnings     []Warning         `json:"warnings"`
	FileCount    int               `json:"-"`
	DryRun       bool              `json:"dryRun"`
}

func NewGenerateResponse(result entity.GenerationResult) GenerateResponse {
	return GenerateResponse{
		TargetDir:    result.TargetDir,
		Language:     result.Language,
		Entrypoint:   result.Entrypoint,
		Runtime:      result.Runtime,
		Integrations: nonNil(result.Integrations),
		Options:      nonNilOptions(result.Options),
		Created:      nonNil(result.Created),
		Overwritten:  nonNil(result.Overwritten),
		Warnings:     NewWarnings(result.Warnings),
		DryRun:       result.DryRun,
		Git:          NewGitResult(result.Publication),
		GitHub:       NewGitHubResult(result.Publication),
		FileCount:    result.FileCount(),
	}
}

func nonNilOptions(options map[string]string) map[string]string {
	if options == nil {
		return map[string]string{}
	}
	return options
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
