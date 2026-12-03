package server

import (
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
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
				Engine:        func(app *gin.Engine) { app.Use(tracing()) },
				Global:        nil,
				Authenticated: []gin.HandlerFunc{headerCheck},
				Internal:      []gin.HandlerFunc{headerCheck},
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

func headerCheck(c *gin.Context) {
	if c.GetHeader(blockedHeader) == "true" {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	c.Next()
}

func denyScope(requirement dto.RouteRequirement) []gin.HandlerFunc {
	return []gin.HandlerFunc{func(c *gin.Context) {
		if c.GetHeader(denyScopeHeader) == requirement.Scope {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Next()
	}}
}

func tracing() gin.HandlerFunc {
	tracer := otel.Tracer(tracerName)
	return func(c *gin.Context) {
		if c.Request.URL.Path == healthPath {
			c.Next()
			return
		}
		ctx := otel.GetTextMapPropagator().Extract(c.Request.Context(), propagation.HeaderCarrier(c.Request.Header))
		ctx, span := tracer.Start(ctx, c.Request.Method, trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
		span.SetName(spanName(c.Request.Method, c.FullPath()))
	}
}

func spanName(method, route string) string {
	if len(route) > 1 {
		route = strings.TrimSuffix(route, "/")
	}
	return strings.TrimSpace(method + " " + route)
}
