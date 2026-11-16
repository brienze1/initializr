package service

import (
	"context"

	"github.com/brienze1/initializr/internal/application/adapter"
	"github.com/brienze1/initializr/internal/application/usecase"
	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/pkg/logger"
)

type listCatalog struct {
	readCatalog usecase.ReadCatalog
}

func NewListCatalogService(readCatalog usecase.ReadCatalog) adapter.ListCatalogService {
	return &listCatalog{readCatalog: readCatalog}
}

func (l *listCatalog) List(ctx context.Context) (entity.Catalog, error) {
	logger.Info(ctx, "Started")

	catalog, err := l.readCatalog.Read(ctx)
	if err != nil {
		return entity.Catalog{}, err
	}

	logger.Info(ctx, "Finished", catalog)
	return catalog, nil
}
