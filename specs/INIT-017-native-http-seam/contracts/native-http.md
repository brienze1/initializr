# Contract — the native HTTP seam in a generated repository

This is the public contract a team edits. Paths are relative to the generated repository.

## Type (router package, one per server)

`internal/infra/server/router/native_http.go`

```go
// gin
type NativeHttp struct {
	Engine        func(app *gin.Engine)                                    // applied once, right after recovery
	Global        []gin.HandlerFunc                                        // every route, including /health
	Authenticated []gin.HandlerFunc                                        // the /v1 group, after the neutral group middleware
	Internal      []gin.HandlerFunc                                        // the /internal/v1 group, after the neutral group middleware, before the API-key check
	Route         func(requirement dto.RouteRequirement) []gin.HandlerFunc // each route that declares a requirement, before the authorization validator
}

// fiber — identical shape
type NativeHttp struct {
	Engine        func(app *fiber.App)
	Global        []fiber.Handler
	Authenticated []fiber.Handler
	Internal      []fiber.Handler
	Route         func(requirement dto.RouteRequirement) []fiber.Handler
}
```

`dto.RouteRequirement` stays `struct { Scope string; Tags []string }` (plain values only).

A nil `Engine` or `Route` means "nothing to apply"; nil lists apply nothing.

## Getter (the only file a team edits)

`internal/infra/dependency/server/http_native.go`

| | |
|---|---|
| Function | `GetNativeHttp() router.NativeHttp` (singleton, `sync.Once`) |
| Test hook | `SetNativeHttp(native router.NativeHttp)` — assigns only, never builds |
| Default | `Engine` installs the default telemetry middleware with `otel`, a no-op otherwise; lists empty; `Route` returns nil |
| Consumed by | `GetApp()` in `internal/infra/dependency/server/router.go`, passed to `router.GinRouter(...)` / `router.FiberRouter(...)` |

## Order applied by the router

Within each list, handlers run in slice order.

1. recovery
2. `Engine(app)`
3. `Global`
4. built-in global middleware — unhandled errors (gin middleware; fiber app error handler), CORS
5. per group — neutral middleware (trace, error handler), then `Authenticated` (`/v1`) or `Internal`
   (`/internal/v1`, followed by the internal API-key check). `/health` is in neither group.
6. per route with a declared requirement — `Route(requirement)`, then the neutral authorization validator, path and
   payload validation, then the handler.

## Native handler rules

- `Route(requirement)` handlers run **before** the authorization validator: they may see unauthenticated requests and
  must not trust an identity unless an earlier group handler (`Authenticated`) established it.
- With `--auth none` the `/v1` group is open until an authentication handler is attached (a native one in
  `Authenticated`/`Route`, or a neutral one returned by `GetAuthorizationValidator`).
- To reject, write the response (gin `c.AbortWithStatusJSON` / `c.AbortWithStatus`; fiber
  `return c.Status(…).JSON(…)` / `c.SendStatus(…)`). A response already written is never overwritten, even if the
  handler also records (gin `c.Error`) or returns (fiber) an error; the error is still logged by the neutral error
  handler.
- An error returned/recorded *without* writing a response is answered by the neutral error handling as today
  (inside a group: mapped by the error handler, unknown errors → 500 `UNK-00500`).
- Values stored in framework locals (gin `c.Set`, fiber `c.Locals`) are readable through
  `adapter.MiddlewareContext.Locals(key)`.

## Locals → request context (neutral)

`internal/integration/entrypoint/middleware/context_from_locals.go`

```go
func NewContextFromLocalsMiddleware(keys ...string) adapter.Middleware // copies each present local into the request context
func LocalFromContext(ctx context.Context, key string) any              // reads it back; nil when absent
```

Place it after the native handler that sets the local, wrapped for the framework:
`middleware.GinMiddleware(integrationMiddleware.NewContextFromLocalsMiddleware("caller"))`
(fiber: `middleware.FiberMiddleware(...)`). Controllers read `middleware.LocalFromContext(ctx, "caller")`.

## Neutral context addition

`adapter.MiddlewareContext` gains `Written() bool` — true once the response has been written (gin
`Writer.Written()`, fiber: non-empty response body).
