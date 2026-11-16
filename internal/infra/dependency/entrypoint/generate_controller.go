package entrypoint

import (
	"sync"

	"github.com/brienze1/initializr/internal/infra/dependency/application"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/entrypoint/controller"
)

var generateControllerOnce sync.Once
var generateControllerInstance adapter.GenerateController

func GetGenerateController() adapter.GenerateController {
	if generateControllerInstance == nil {
		generateControllerOnce.Do(func() {
			generateControllerInstance = controller.NewGenerate(GetErrorHandler(), application.GetGenerateProjectService())
		})
	}
	return generateControllerInstance
}
