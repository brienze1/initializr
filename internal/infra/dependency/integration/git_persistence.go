package integration

import (
	"sync"

	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/persistence"
)

var gitPersistenceOnce sync.Once
var gitPersistenceInstance adapter.GitPersistence

func GetGitPersistence() adapter.GitPersistence {
	if gitPersistenceInstance == nil {
		gitPersistenceOnce.Do(func() {
			gitPersistenceInstance = persistence.NewGitPersistence()
		})
	}
	return gitPersistenceInstance
}
