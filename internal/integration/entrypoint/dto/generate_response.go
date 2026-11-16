package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type GenerateResponse struct {
	TargetDir    string   `json:"targetDir"`
	Language     string   `json:"language"`
	Entrypoint   string   `json:"entrypoint"`
	Integrations []string `json:"integrations"`
	Created      []string `json:"created"`
	Overwritten  []string `json:"overwritten"`
	DryRun       bool     `json:"dryRun"`
	FileCount    int      `json:"-"`
}

func NewGenerateResponse(result entity.GenerationResult) GenerateResponse {
	return GenerateResponse{
		TargetDir:    result.TargetDir,
		Language:     result.Language,
		Entrypoint:   result.Entrypoint,
		Integrations: nonNil(result.Integrations),
		Created:      nonNil(result.Created),
		Overwritten:  nonNil(result.Overwritten),
		DryRun:       result.DryRun,
		FileCount:    result.FileCount(),
	}
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
