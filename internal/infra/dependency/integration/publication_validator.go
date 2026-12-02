package integration

import (
	"sync"

	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/validation"
)

var publicationValidatorOnce sync.Once
var publicationValidatorInstance adapter.PublicationValidator

func GetPublicationValidator() adapter.PublicationValidator {
	if publicationValidatorInstance == nil {
		publicationValidatorOnce.Do(func() {
			publicationValidatorInstance = validation.NewPublicationValidator()
		})
	}
	return publicationValidatorInstance
}
