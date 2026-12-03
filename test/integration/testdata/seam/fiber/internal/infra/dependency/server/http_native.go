package server

import (
	"strings"
	"sync"

	"github.com/gofiber/fiber/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"github.com/acme/orders/internal/infra/server/router"
	"github.com/acme/orders/internal/integration/entrypoint/dto"
)

const (
	blockedHeader   = "X-Example-Blocked"
	denyScopeHeader = "X-Example-Deny-Scope"
	healthPath      = "/health"
	tracerName      = "orders/http"
)

var nativeHttpOnce sync.Once
var nativeHttpInstance *router.NativeHttp

func GetNativeHttp() router.NativeHttp {
	if nativeHttpInstance == nil {
		nativeHttpOnce.Do(func() {
			nativeHttpInstance = &router.NativeHttp{
				Engine:        func(app *fiber.App) { app.Use(tracing()) },
				Global:        nil,
				Authenticated: []fiber.Handler{headerCheck},
				Internal:      []fiber.Handler{headerCheck},
				Route:         denyScope,
			}
		})
	}
	return *nativeHttpInstance
}

func SetNativeHttp(native router.NativeHttp) {
	nativeHttpOnce.Do(func() {})
	nativeHttpInstance = &native
}

func headerCheck(c *fiber.Ctx) error {
	if c.Get(blockedHeader) == "true" {
		return c.SendStatus(fiber.StatusForbidden)
	}
	return c.Next()
}

func denyScope(requirement dto.RouteRequirement) []fiber.Handler {
	return []fiber.Handler{func(c *fiber.Ctx) error {
		if c.Get(denyScopeHeader) == requirement.Scope {
			return c.SendStatus(fiber.StatusForbidden)
		}
		return c.Next()
	}}
}

func tracing() fiber.Handler {
	tracer := otel.Tracer(tracerName)
	return func(c *fiber.Ctx) error {
		if c.Path() == healthPath {
			return c.Next()
		}
		carrier := propagation.MapCarrier{}
		c.Request().Header.VisitAll(func(key, value []byte) {
			carrier[strings.ToLower(string(key))] = string(value)
		})
		ctx := otel.GetTextMapPropagator().Extract(c.UserContext(), carrier)
		ctx, span := tracer.Start(ctx, c.Method(), trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()
		c.SetUserContext(ctx)
		err := c.Next()
		span.SetName(spanName(c.Method(), c.Route().Path))
		return err
	}
}

func spanName(method, route string) string {
	if len(route) > 1 {
		route = strings.TrimSuffix(route, "/")
	}
	return strings.TrimSpace(method + " " + route)
}
