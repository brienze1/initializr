package adapter

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type ListCatalogService interface {
	List(ctx context.Context) (entity.Catalog, error)
}
