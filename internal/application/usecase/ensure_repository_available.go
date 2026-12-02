package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type EnsureRepositoryAvailable interface {
	EnsureAvailable(ctx context.Context, repository entity.RepositoryName) error
}
