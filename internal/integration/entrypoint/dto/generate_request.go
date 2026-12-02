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
	With       []string          `json:"with"`
	GitHub     string            `json:"github"`
	Visibility string            `json:"visibility"`
	DryRun     bool              `json:"dryRun"`
	Force      bool              `json:"force"`
	Git        bool              `json:"git"`
}

func NewGenerateRequest(language, name, module, dir, entrypoint string, with []string, options map[string]string, dryRun, force bool) GenerateRequest {
	return GenerateRequest{
		Language:   language,
		Name:       name,
		Module:     module,
		Dir:        dir,
		Entrypoint: entrypoint,
		With:       append([]string{}, with...),
		Options:    maps.Clone(options),
		DryRun:     dryRun,
		Force:      force,
	}
}

func (g GenerateRequest) WithPublication(git bool, github, visibility string) GenerateRequest {
	g.Git = git
	g.GitHub = github
	g.Visibility = visibility
	return g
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

func (g GenerateRequest) ToPublicationEntity() entity.PublicationRequest {
	return entity.PublicationRequest{
		Repository: entity.RepositoryName{Value: g.GitHub},
		Visibility: g.Visibility,
		Git:        g.Git,
	}
}
