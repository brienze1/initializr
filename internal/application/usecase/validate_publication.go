package usecase

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
)

type ValidatePublication interface {
	Validate(ctx context.Context, publication entity.PublicationRequest) (entity.PublicationRequest, error)
	CheckTarget(ctx context.Context, publication entity.PublicationRequest, target entity.TargetState) error
}
