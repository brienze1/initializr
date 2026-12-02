package controller

import (
	"context"

	appAdapter "github.com/brienze1/initializr/internal/application/adapter"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
	"github.com/brienze1/initializr/internal/integration/entrypoint/validator"
	"github.com/brienze1/initializr/pkg/logger"
)

type generate struct {
	errorHandler    adapter.ErrorHandler
	generateProject appAdapter.GenerateProjectService
}

func NewGenerate(errorHandler adapter.ErrorHandler, generateProject appAdapter.GenerateProjectService) adapter.GenerateController {
	return &generate{errorHandler: errorHandler, generateProject: generateProject}
}

func (g *generate) Handle(ctx context.Context, request dto.GenerateRequest) (response *dto.GenerateResponse, err error) {
	logger.Info(ctx, "Started", request)

	defer func(ctx context.Context, request any) {
		if recovered := recover(); recovered != nil {
			err = handlePanic(ctx, request, recovered)
		}
		if err != nil {
			response, err = nil, g.errorHandler.Handle(ctx, err, request)
		}
	}(ctx, request)

	if err = validator.CustomValidator().Struct("INIT-02400", &request); err != nil {
		return nil, err
	}

	result, err := g.generateProject.Generate(ctx, request.ToEntity(), request.PublicationRequest.ToEntity())
	if err != nil {
		return nil, err
	}
	generateResponse := dto.NewGenerateResponse(result)

	logger.Info(ctx, "Finished", generateResponse)
	return &generateResponse, nil
}
