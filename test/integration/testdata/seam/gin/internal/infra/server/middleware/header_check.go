package middleware

import (
	"net/http"

	"github.com/acme/orders/internal/integration/adapter"
)

const blockedHeader = "X-Platform-Blocked"

type headerCheck struct{}

func NewHeaderCheck() adapter.Middleware {
	return &headerCheck{}
}

func (h *headerCheck) Handle(ctx adapter.MiddlewareContext) error {
	if ctx.Get(blockedHeader) == "true" {
		return ctx.SendStatus(http.StatusForbidden)
	}
	return ctx.Next()
}
