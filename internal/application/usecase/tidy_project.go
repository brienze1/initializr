package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type TidyProject interface {
	Tidy(ctx context.Context, target entity.TargetState) []entity.Warning
}
