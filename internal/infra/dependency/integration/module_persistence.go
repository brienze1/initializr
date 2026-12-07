package integration

import (
	"sync"

	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/persistence"
)

var modulePersistenceOnce sync.Once
var modulePersistenceInstance adapter.ModulePersistence

func GetModulePersistence() adapter.ModulePersistence {
	if modulePersistenceInstance == nil {
		modulePersistenceOnce.Do(func() {
			modulePersistenceInstance = persistence.NewModulePersistence()
		})
	}
	return modulePersistenceInstance
}
