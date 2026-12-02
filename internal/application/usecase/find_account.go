package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type FindAccount interface {
	Find(ctx context.Context) (entity.Account, error)
}
