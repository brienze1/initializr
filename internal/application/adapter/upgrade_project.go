package adapter

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type UpgradeProjectService interface {
	Upgrade(ctx context.Context, request entity.UpgradeRequest) (entity.UpgradeResult, error)
}
