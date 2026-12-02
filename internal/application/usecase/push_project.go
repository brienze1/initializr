package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type PushProject interface {
	Push(ctx context.Context, target entity.TargetState, repository entity.RemoteRepository) error
}
