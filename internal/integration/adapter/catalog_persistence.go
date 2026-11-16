package adapter

import "github.com/brienze1/initializr/internal/application/usecase"

type CatalogPersistence interface {
	usecase.ReadCatalog
}
