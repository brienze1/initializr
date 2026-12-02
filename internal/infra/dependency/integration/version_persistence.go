package integration

import (
	"sync"

	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/persistence"
)

var versionPersistenceOnce sync.Once
var versionPersistenceInstance adapter.VersionPersistence

func GetVersionPersistence() adapter.VersionPersistence {
	if versionPersistenceInstance == nil {
		versionPersistenceOnce.Do(func() {
			versionPersistenceInstance = persistence.NewVersionPersistence()
		})
	}
	return versionPersistenceInstance
}
