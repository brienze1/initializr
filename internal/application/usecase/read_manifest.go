package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type ReadManifest interface {
	Read(ctx context.Context, dir string) (entity.Manifest, error)
}
