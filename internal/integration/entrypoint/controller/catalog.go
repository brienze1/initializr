package controller

import (
	"context"

	appAdapter "github.com/brienze1/initializr/internal/application/adapter"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
	"github.com/brienze1/initializr/pkg/logger"
)

type catalog struct {
	errorHandler adapter.ErrorHandler
	listCatalog  appAdapter.ListCatalogService
}

func NewCatalog(errorHandler adapter.ErrorHandler, listCatalog appAdapter.ListCatalogService) adapter.CatalogController {
	return &catalog{errorHandler: errorHandler, listCatalog: listCatalog}
}

func (c *catalog) Handle(ctx context.Context) (response *dto.CatalogResponse, err error) {
	logger.Info(ctx, "Started")

	defer func(ctx context.Context) {
		if recovered := recover(); recovered != nil {
			err = handlePanic(ctx, nil, recovered)
		}
		if err != nil {
			response, err = nil, c.errorHandler.Handle(ctx, err, nil)
		}
	}(ctx)

	result, err := c.listCatalog.List(ctx)
	if err != nil {
		return nil, err
	}
	catalogResponse := dto.NewCatalogResponse(result)

	logger.Info(ctx, "Finished", catalogResponse)
	return &catalogResponse, nil
}
