package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type ValidateGeneration interface {
	Validate(ctx context.Context, request entity.GenerationRequest) (entity.GenerationRequest, error)
}
