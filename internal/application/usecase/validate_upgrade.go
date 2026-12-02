package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type ValidateUpgrade interface {
	Validate(ctx context.Context, plan entity.UpgradePlan) error
}
