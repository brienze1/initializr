package adapter

import (
	"context"

	"github.com/brienze1/initializr/internal/integration/entrypoint/dto"
)

type UpgradeController interface {
	Handle(ctx context.Context, request dto.UpgradeRequest) (*dto.UpgradeResponse, error)
}
