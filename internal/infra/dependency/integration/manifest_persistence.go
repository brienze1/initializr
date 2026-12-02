package integration

import (
	"sync"

	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/persistence"
)

var manifestPersistenceOnce sync.Once
var manifestPersistenceInstance adapter.ManifestPersistence

func GetManifestPersistence() adapter.ManifestPersistence {
	if manifestPersistenceInstance == nil {
		manifestPersistenceOnce.Do(func() {
			manifestPersistenceInstance = persistence.NewManifestPersistence()
		})
	}
	return manifestPersistenceInstance
}
