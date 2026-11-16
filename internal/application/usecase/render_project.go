package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type RenderProject interface {
	Render(ctx context.Context, request entity.GenerationRequest) ([]entity.GeneratedFile, error)
}
