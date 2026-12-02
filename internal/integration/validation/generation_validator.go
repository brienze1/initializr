package validation

import (
	"context"

	"golang.org/x/mod/module"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/pkg/errs"
	"github.com/brienze1/initializr/pkg/logger"
)

type generationValidator struct {
	catalogPersistence adapter.CatalogPersistence
}

func NewGenerationValidator(catalogPersistence adapter.CatalogPersistence) adapter.GenerationValidator {
	return &generationValidator{catalogPersistence: catalogPersistence}
}

func (g *generationValidator) Validate(ctx context.Context, request entity.GenerationRequest) (entity.GenerationRequest, error) {
	logger.Debug(ctx, "Started", request)

	catalog, err := g.catalogPersistence.Read(ctx)
	if err != nil {
		return entity.GenerationRequest{}, err
	}

	moduleIsValid := module.CheckPath(request.Module.Value) == nil
	if fieldErrors := request.Validate(catalog, moduleIsValid); len(fieldErrors) > 0 {
		return entity.GenerationRequest{}, errs.BadRequestError(fieldErrors[0].Message, "INIT-01400", toErrorDetails(fieldErrors)...)
	}
	language, _ := catalog.FindLanguage(request.Language)
	request.ResolveOptions(language)

	logger.Debug(ctx, "Finished", request)
	return request, nil
}

func toErrorDetails(fieldErrors []entity.FieldError) []errs.ErrorDetails {
	details := make([]errs.ErrorDetails, 0, len(fieldErrors))
	for _, fieldError := range fieldErrors {
		details = append(details, errs.ErrorDetails{Attribute: fieldError.Field, Messages: []string{fieldError.Message}})
	}
	return details
}
