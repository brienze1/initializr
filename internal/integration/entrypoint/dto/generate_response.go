package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type GenerateResponse struct {
	TargetDir    string            `json:"targetDir"`
	Language     string            `json:"language"`
	Entrypoint   string            `json:"entrypoint"`
	Integrations []string          `json:"integrations"`
	Options      map[string]string `json:"options"`
	Created      []string          `json:"created"`
	Overwritten  []string          `json:"overwritten"`
	Git          *GitResult        `json:"git,omitempty"`
	GitHub       *GitHubResult     `json:"github,omitempty"`
	DryRun       bool              `json:"dryRun"`
	FileCount    int               `json:"-"`
}

func NewGenerateResponse(result entity.GenerationResult) GenerateResponse {
	return GenerateResponse{
		TargetDir:    result.TargetDir,
		Language:     result.Language,
		Entrypoint:   result.Entrypoint,
		Integrations: nonNil(result.Integrations),
		Options:      nonNilOptions(result.Options),
		Created:      nonNil(result.Created),
		Overwritten:  nonNil(result.Overwritten),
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
