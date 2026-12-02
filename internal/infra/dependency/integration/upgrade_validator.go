package integration

import (
	"sync"

	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/validation"
)

var upgradeValidatorOnce sync.Once
var upgradeValidatorInstance adapter.UpgradeValidator

func GetUpgradeValidator() adapter.UpgradeValidator {
	if upgradeValidatorInstance == nil {
		upgradeValidatorOnce.Do(func() {
			upgradeValidatorInstance = validation.NewUpgradeValidator()
		})
	}
	return upgradeValidatorInstance
}
