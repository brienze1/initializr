package integration

import (
	"sync"

	"github.com/brienze1/initializr/internal/infra/dependency/http"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/webservice"
)

var gitHubWebserviceOnce sync.Once
var gitHubWebserviceInstance adapter.GitHubWebservice

func GetGitHubWebservice() adapter.GitHubWebservice {
	if gitHubWebserviceInstance == nil {
		gitHubWebserviceOnce.Do(func() {
			gitHubWebserviceInstance = webservice.NewGitHubWebservice(http.GetHttpClient())
		})
	}
	return gitHubWebserviceInstance
}
