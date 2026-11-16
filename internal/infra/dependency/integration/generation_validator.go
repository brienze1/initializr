package integration

import (
	"sync"

	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/validation"
)

var generationValidatorOnce sync.Once
var generationValidatorInstance adapter.GenerationValidator

func GetGenerationValidator() adapter.GenerationValidator {
	if generationValidatorInstance == nil {
		generationValidatorOnce.Do(func() {
			generationValidatorInstance = validation.NewGenerationValidator(GetCatalogPersistence())
		})
	}
	return generationValidatorInstance
}
