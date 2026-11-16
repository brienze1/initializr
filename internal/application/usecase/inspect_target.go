package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type InspectTarget interface {
	Inspect(ctx context.Context, request entity.GenerationRequest) (entity.TargetState, error)
}
