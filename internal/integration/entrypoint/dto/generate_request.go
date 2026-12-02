package dto

import (
	"maps"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type GenerateRequest struct {
	Options     map[string]string  `json:"options"`
	Language    string             `json:"language" validate:"required"`
	Name        string             `json:"name" validate:"required"`
	Module      string             `json:"module" validate:"required"`
	Dir         string             `json:"dir"`
	Entrypoint  string             `json:"entrypoint"`
	With        []string           `json:"with"`
	Publication PublicationRequest `json:"publication"`
	DryRun      bool               `json:"dryRun"`
	Force       bool               `json:"force"`
}

func NewGenerateRequest(language, name, module, dir, entrypoint string, with []string, options map[string]string, dryRun, force bool, publication PublicationRequest) GenerateRequest {
	return GenerateRequest{
		Language:    language,
		Name:        name,
		Module:      module,
		Dir:         dir,
		Entrypoint:  entrypoint,
		With:        append([]string{}, with...),
		Options:     maps.Clone(options),
		DryRun:      dryRun,
		Force:       force,
		Publication: publication,
	}
}

func (g GenerateRequest) ToEntity() entity.GenerationRequest {
	return entity.GenerationRequest{
		Name:         entity.ProjectName{Value: g.Name},
		Module:       entity.ModulePath{Value: g.Module},
		Language:     g.Language,
		TargetDir:    g.Dir,
		Entrypoint:   g.Entrypoint,
		Integrations: append([]string{}, g.With...),
		Options:      maps.Clone(g.Options),
		DryRun:       g.DryRun,
		Force:        g.Force,
	}
}
