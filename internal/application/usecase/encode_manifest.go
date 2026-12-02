package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type EncodeManifest interface {
	Encode(ctx context.Context, manifest entity.Manifest) (entity.GeneratedFile, error)
}
