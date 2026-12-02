package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type RestoreTarget interface {
	Restore(ctx context.Context, target entity.TargetState, files []entity.GeneratedFile, cause error) error
}
