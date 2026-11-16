package integration

import (
	"sync"

	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/persistence"
)

var targetPersistenceOnce sync.Once
var targetPersistenceInstance adapter.TargetPersistence

func GetTargetPersistence() adapter.TargetPersistence {
	if targetPersistenceInstance == nil {
		targetPersistenceOnce.Do(func() {
			targetPersistenceInstance = persistence.NewTargetPersistence()
		})
	}
	return targetPersistenceInstance
}
