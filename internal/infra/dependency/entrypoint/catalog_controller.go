package entrypoint

import (
	"sync"

	"github.com/brienze1/initializr/internal/infra/dependency/application"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/entrypoint/controller"
)

var catalogControllerOnce sync.Once
var catalogControllerInstance adapter.CatalogController

func GetCatalogController() adapter.CatalogController {
	if catalogControllerInstance == nil {
		catalogControllerOnce.Do(func() {
			catalogControllerInstance = controller.NewCatalog(GetErrorHandler(), application.GetListCatalogService())
		})
	}
	return catalogControllerInstance
}
