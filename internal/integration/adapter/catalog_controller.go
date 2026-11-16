package adapter

import (
	"context"

	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
)

type CatalogController interface {
	Handle(ctx context.Context) (*dto.CatalogResponse, error)
}
