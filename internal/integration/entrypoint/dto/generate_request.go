package dto

import (
	"maps"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type GenerateRequest struct {
	Options    map[string]string `json:"options"`
	Language   string            `json:"language" validate:"required"`
	Name       string            `json:"name" validate:"required"`
	Module     string            `json:"module" validate:"required"`
	Dir        string            `json:"dir"`
	Entrypoint string            `json:"entrypoint"`
	Runtime    string            `json:"runtime"`
	With       []string          `json:"with"`
	PublicationRequest
	DryRun bool `json:"dryRun"`
	Force  bool `json:"force"`
}

func (g GenerateRequest) ToEntity() entity.GenerationRequest {
	return entity.GenerationRequest{
		Name:         entity.ProjectName{Value: g.Name},
		Module:       entity.ModulePath{Value: g.Module},
		Language:     g.Language,
		TargetDir:    g.Dir,
		Entrypoint:   g.Entrypoint,
		Runtime:      g.Runtime,
		Integrations: append([]string{}, g.With...),
		Options:      maps.Clone(g.Options),
		DryRun:       g.DryRun,
		Force:        g.Force,
	}
}
