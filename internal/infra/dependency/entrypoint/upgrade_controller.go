package entrypoint

import (
	"sync"

	"github.com/brienze1/initializr/internal/infra/dependency/application"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/entrypoint/controller"
)

var upgradeControllerOnce sync.Once
var upgradeControllerInstance adapter.UpgradeController

func GetUpgradeController() adapter.UpgradeController {
	if upgradeControllerInstance == nil {
		upgradeControllerOnce.Do(func() {
			upgradeControllerInstance = controller.NewUpgrade(GetErrorHandler(), application.GetUpgradeProjectService())
		})
	}
	return upgradeControllerInstance
}
