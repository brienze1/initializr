package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type CommitProject interface {
	Commit(ctx context.Context, target entity.TargetState, files []entity.GeneratedFile) (string, error)
}
