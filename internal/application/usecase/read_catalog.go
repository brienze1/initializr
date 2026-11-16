package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type ReadCatalog interface {
	Read(ctx context.Context) (entity.Catalog, error)
}
