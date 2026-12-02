package service

import (
	"context"

	"github.com/brienze1/initializr/internal/application/adapter"
	"github.com/brienze1/initializr/internal/application/usecase"
	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/pkg/logger"
)

type generateProject struct {
	validateGeneration usecase.ValidateGeneration
	inspectTarget      usecase.InspectTarget
	renderProject      usecase.RenderProject
	writeProject       usecase.WriteProject
}

func NewGenerateProjectService(
	validateGeneration usecase.ValidateGeneration,
	inspectTarget usecase.InspectTarget,
	renderProject usecase.RenderProject,
	writeProject usecase.WriteProject,
) adapter.GenerateProjectService {
	return &generateProject{
		validateGeneration: validateGeneration,
		inspectTarget:      inspectTarget,
		renderProject:      renderProject,
		writeProject:       writeProject,
	}
}

func (g *generateProject) Generate(ctx context.Context, request entity.GenerationRequest) (entity.GenerationResult, error) {
	logger.Info(ctx, "Started", request)

	request.Normalize()
	request, err := g.validateGeneration.Validate(ctx, request)
	if err != nil {
		return entity.GenerationResult{}, err
	}

	target, err := g.inspectTarget.Inspect(ctx, request)
	if err != nil {
		return entity.GenerationResult{}, err
	}

	files, err := g.renderProject.Render(ctx, request)
	if err != nil {
		return entity.GenerationResult{}, err
	}

	plan := entity.GenerationPlan{Request: request, Files: files}
	if request.ShouldWrite() {
		if err := g.writeProject.Write(ctx, target, files); err != nil {
			return entity.GenerationResult{}, err
		}
	}
	result := plan.ResultFor(target)

	logger.Info(ctx, "Finished", request, result)
	return result, nil
}
