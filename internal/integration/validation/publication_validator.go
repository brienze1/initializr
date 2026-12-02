package validation

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/pkg/errs"
	"github.com/brienze1/initializr/pkg/logger"
)

type publicationValidator struct{}

func NewPublicationValidator() adapter.PublicationValidator {
	return &publicationValidator{}
}

func (p *publicationValidator) Validate(ctx context.Context, publication entity.PublicationRequest) (entity.PublicationRequest, error) {
	logger.Debug(ctx, "Started", publication)

	if fieldErrors := publication.Validate(); len(fieldErrors) > 0 {
		return entity.PublicationRequest{}, errs.BadRequestError(fieldErrors[0].Message, "INIT-40400", toErrorDetails(fieldErrors)...)
	}

	logger.Debug(ctx, "Finished", publication)
	return publication, nil
}

func (p *publicationValidator) CheckTarget(ctx context.Context, publication entity.PublicationRequest, target entity.TargetState) error {
	logger.Debug(ctx, "Started", publication, target)

	if publication.ConflictsWith(target) {
		return errs.ConflictError("target directory is already a git repository; --git needs a directory without .git", "INIT-40409", errs.ErrorDetails{Attribute: entity.FieldGit, Messages: []string{"already a git repository"}})
	}

	logger.Debug(ctx, "Finished", publication, target)
	return nil
}
