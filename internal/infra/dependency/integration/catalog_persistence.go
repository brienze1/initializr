package integration

import (
	"sync"

	"github.com/brienze1/initializr/internal/infra/dependency/assets"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/persistence"
)

var catalogPersistenceOnce sync.Once
var catalogPersistenceInstance adapter.CatalogPersistence

func GetCatalogPersistence() adapter.CatalogPersistence {
	if catalogPersistenceInstance == nil {
		catalogPersistenceOnce.Do(func() {
			catalogPersistenceInstance = persistence.NewCatalogPersistence(assets.GetTemplates())
		})
	}
	return catalogPersistenceInstance
}
