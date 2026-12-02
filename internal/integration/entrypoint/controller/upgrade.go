package controller

import (
	"context"

	appAdapter "github.com/brienze1/initializr/internal/application/adapter"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
	"github.com/brienze1/initializr/internal/integration/entrypoint/validator"
	"github.com/brienze1/initializr/pkg/logger"
)

type upgrade struct {
	errorHandler   adapter.ErrorHandler
	upgradeProject appAdapter.UpgradeProjectService
}

func NewUpgrade(errorHandler adapter.ErrorHandler, upgradeProject appAdapter.UpgradeProjectService) adapter.UpgradeController {
	return &upgrade{errorHandler: errorHandler, upgradeProject: upgradeProject}
}

func (u *upgrade) Handle(ctx context.Context, request dto.UpgradeRequest) (response *dto.UpgradeResponse, err error) {
	logger.Info(ctx, "Started", request)

	defer func(ctx context.Context, request any) {
		if recovered := recover(); recovered != nil {
			err = handlePanic(ctx, request, recovered)
		}
		if err != nil {
			response, err = nil, u.errorHandler.Handle(ctx, err, request)
		}
	}(ctx, request)

	if err = validator.CustomValidator().Struct("INIT-02400", &request); err != nil {
		return nil, err
	}

	result, err := u.upgradeProject.Upgrade(ctx, request.ToEntity())
	if err != nil {
		return nil, err
	}
	upgradeResponse := dto.NewUpgradeResponse(result)

	logger.Info(ctx, "Finished", upgradeResponse)
	return &upgradeResponse, nil
}
