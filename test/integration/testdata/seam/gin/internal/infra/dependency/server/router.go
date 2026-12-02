package server

import (
	"net/http"
	"sync"

	"github.com/acme/orders/internal/infra/dependency/entrypoint"
	platformMiddleware "github.com/acme/orders/internal/infra/server/middleware"
	"github.com/acme/orders/internal/infra/server/router"
	"github.com/acme/orders/internal/integration/adapter"
	"github.com/acme/orders/internal/integration/entrypoint/middleware"
)

var appOnce sync.Once
var appInstance http.Handler

func GetApp() http.Handler {
	if appInstance == nil {
		appOnce.Do(func() {
			appInstance = router.GinRouter(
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
