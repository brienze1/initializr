package application

import (
	"sync"

	"github.com/brienze1/initializr/internal/application/adapter"
	"github.com/brienze1/initializr/internal/application/service"
	"github.com/brienze1/initializr/internal/infra/dependency/integration"
)

var generateProjectServiceOnce sync.Once
var generateProjectServiceInstance adapter.GenerateProjectService

func GetGenerateProjectService() adapter.GenerateProjectService {
	if generateProjectServiceInstance == nil {
		generateProjectServiceOnce.Do(func() {
			generateProjectServiceInstance = service.NewGenerateProjectService(
				integration.GetGenerationValidator(),
				integration.GetPublicationValidator(),
				integration.GetTargetPersistence(),
				integration.GetProjectRenderer(),
				integration.GetVersionPersistence(),
				integration.GetManifestPersistence(),
				integration.GetTargetPersistence(),
				integration.GetTargetPersistence(),
				integration.GetGitHubWebservice(),
				integration.GetGitHubWebservice(),
				integration.GetGitHubWebservice(),
				integration.GetGitHubWebservice(),
				integration.GetGitPersistence(),
				integration.GetGitPersistence(),
			)
		})
	}
	return generateProjectServiceInstance
}
