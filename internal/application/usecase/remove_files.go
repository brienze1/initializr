package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type RemoveFiles interface {
	Remove(ctx context.Context, target entity.TargetState, paths []string) error
}
