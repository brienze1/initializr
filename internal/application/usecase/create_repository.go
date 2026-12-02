package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type CreateRepository interface {
	Create(ctx context.Context, publication entity.PublicationRequest, account entity.Account) (entity.RemoteRepository, error)
}
