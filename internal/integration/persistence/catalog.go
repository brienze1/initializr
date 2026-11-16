package persistence

import (
	"context"
	"encoding/json"
	"io/fs"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/persistence/model"
	"github.com/brienze1/initializr/pkg/errs"
	"github.com/brienze1/initializr/pkg/logger"
)

const catalogPattern = "templates/*/catalog.json"

type catalogPersistence struct {
	templates fs.FS
}

func NewCatalogPersistence(templates fs.FS) adapter.CatalogPersistence {
	return &catalogPersistence{templates: templates}
}

func (c *catalogPersistence) Read(ctx context.Context) (entity.Catalog, error) {
	logger.Debug(ctx, "Started")

	paths, err := fs.Glob(c.templates, catalogPattern)
	if err != nil {
		return entity.Catalog{}, errs.InternalServerError(err, "INIT-04500", "failed to list catalogs")
	}

	languages := make([]entity.Language, 0, len(paths))
	for _, path := range paths {
		content, err := fs.ReadFile(c.templates, path)
		if err != nil {
			return entity.Catalog{}, errs.InternalServerError(err, "INIT-05500", "failed to read catalog "+path)
		}
		var language model.Language
		if err := json.Unmarshal(content, &language); err != nil {
			return entity.Catalog{}, errs.InternalServerError(err, "INIT-06500", "failed to parse catalog "+path)
		}
		languages = append(languages, language.ToEntity())
	}
	catalog := entity.Catalog{Languages: languages}

	logger.Debug(ctx, "Finished", catalog)
	return catalog, nil
}
