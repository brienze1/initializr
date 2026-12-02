package server

import (
	"sync"

	"github.com/gofiber/fiber/v2"

	"github.com/acme/orders/internal/infra/dependency/entrypoint"
	platformMiddleware "github.com/acme/orders/internal/infra/server/middleware"
	"github.com/acme/orders/internal/infra/server/router"
	"github.com/acme/orders/internal/integration/adapter"
	"github.com/acme/orders/internal/integration/entrypoint/middleware"
)

var appOnce sync.Once
var appInstance *fiber.App

func GetApp() *fiber.App {
	if appInstance == nil {
		appOnce.Do(func() {
			appInstance = router.FiberRouter(
				entrypoint.GetHealthController(),
				entrypoint.GetItemController(),
				entrypoint.GetAuthorizationValidator(),
				entrypoint.GetPayloadValidator(),
				entrypoint.GetPathValidator(),
				entrypoint.GetInternalAuthentication(),
				[]adapter.Middleware{
					middleware.NewTraceMiddleware(),
					middleware.NewErrorHandlerMiddleware(entrypoint.GetErrorHandler()),
					platformMiddleware.NewHeaderCheck(),
				},
			).Route()
		})
	}
	return appInstance
}
