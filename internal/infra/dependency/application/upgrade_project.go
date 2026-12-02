package application

import (
	"sync"

	"github.com/brienze1/initializr/internal/application/adapter"
	"github.com/brienze1/initializr/internal/application/service"
	"github.com/brienze1/initializr/internal/infra/dependency/integration"
)

var upgradeProjectServiceOnce sync.Once
var upgradeProjectServiceInstance adapter.UpgradeProjectService

func GetUpgradeProjectService() adapter.UpgradeProjectService {
	if upgradeProjectServiceInstance == nil {
		upgradeProjectServiceOnce.Do(func() {
			upgradeProjectServiceInstance = service.NewUpgradeProjectService(
				integration.GetManifestPersistence(),
				integration.GetGenerationValidator(),
				integration.GetProjectRenderer(),
				integration.GetTargetPersistence(),
				integration.GetVersionPersistence(),
				integration.GetUpgradeValidator(),
				integration.GetManifestPersistence(),
				integration.GetTargetPersistence(),
				integration.GetTargetPersistence(),
			)
		})
	}
	return upgradeProjectServiceInstance
}
