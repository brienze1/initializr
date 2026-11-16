package entrypoint

import (
	"sync"

	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/entrypoint/controller"
)

var errorHandlerOnce sync.Once
var errorHandlerInstance adapter.ErrorHandler

func GetErrorHandler() adapter.ErrorHandler {
	if errorHandlerInstance == nil {
		errorHandlerOnce.Do(func() {
			errorHandlerInstance = controller.NewErrorHandler()
		})
	}
	return errorHandlerInstance
}
