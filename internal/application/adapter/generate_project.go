package adapter

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type GenerateProjectService interface {
	Generate(ctx context.Context, request entity.GenerationRequest) (entity.GenerationResult, error)
}
