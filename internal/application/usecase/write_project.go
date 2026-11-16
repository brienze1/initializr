package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type WriteProject interface {
	Write(ctx context.Context, target entity.TargetState, files []entity.GeneratedFile) error
}
