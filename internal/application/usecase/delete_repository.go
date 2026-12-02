package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type DeleteRepository interface {
	Delete(ctx context.Context, repository entity.RemoteRepository, cause error) error
}
