package application

import (
	"sync"

	"github.com/brienze1/initializr/internal/application/adapter"
	"github.com/brienze1/initializr/internal/application/service"
	"github.com/brienze1/initializr/internal/infra/dependency/integration"
)

var listCatalogServiceOnce sync.Once
var listCatalogServiceInstance adapter.ListCatalogService

func GetListCatalogService() adapter.ListCatalogService {
	if listCatalogServiceInstance == nil {
		listCatalogServiceOnce.Do(func() {
			listCatalogServiceInstance = service.NewListCatalogService(integration.GetCatalogPersistence())
		})
	}
	return listCatalogServiceInstance
}
