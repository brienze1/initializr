package adapter

import (
	"context"

	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
)

type GenerateController interface {
	Handle(ctx context.Context, request dto.GenerateRequest) (*dto.GenerateResponse, error)
}
