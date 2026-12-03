# Contract: generated API route declarations

Applies to every generated repo with the `api` entrypoint, both servers. Behaviour (URLs, status codes, bodies, error
codes, scopes, tags, handler order) is **unchanged**; this contract fixes where and how it is declared.

## Package `internal/integration/entrypoint/route` (api block, server-independent)

```go
type Handler func(ctx adapter.MiddlewareContext) error   // implements adapter.Middleware

type Route struct {
	Method      string                // net/http method constant
	Group       enums.RouteGroup      // routegroup.Public | Authenticated | Internal
	Path        string                // full path inside the group, ":param" syntax
	Requirement *dto.RouteRequirement // nil = no native per-route handlers, no authorization validator
	Validations []adapter.Middleware  // run in order after authorization
	Handle      adapter.Middleware    // the route.Handler calling the controller
}
```

Enum `enums.RouteGroup` (`enums/route_group.go`) with values in `enums/routegroup/value.go`:
`Public = "public"` (mounted at `""`), `Authenticated = "authenticated"` (`/v1`), `Internal = "internal"`
(`/internal/v1`).

## Declarations

`route.Health(controller adapter.HealthController) []Route`

| Method | Group | Path | Requirement | Validations | Answer |
|---|---|---|---|---|---|
| GET | public | `/health` | — | — | `response.StatusCode()` + JSON (db or worker); 200 + JSON otherwise |

`route.Item(controller adapter.ItemController, payload adapter.PayloadValidator, path adapter.PathValidator) []Route`
— constants `scopeItemsRead = "items:read"`, `scopeItemsWrite = "items:write"` in `item.go`.

| Method | Group | Path | Requirement | Validations | Answer |
|---|---|---|---|---|---|
| POST | authenticated | `/items` | `items:write` | payload `ITM-01400` `dto.CreateItem{}` | 201 + item |
| GET | authenticated | `/items` | `items:read` | — | 200 + items |
| GET | authenticated | `/items/:id` | `items:read` | path `ITM-02400` uuid `id` | 200 + item |
| PUT | authenticated | `/items/:id` | `items:write` | path `ITM-03400` uuid `id`, payload `ITM-04400` `dto.UpdateItem{}` | 200 + item |
| DELETE | authenticated | `/items/:id` | `items:write`, tags `step-up` | path `ITM-05400` uuid `id` | 204 |
| GET | internal | `/items/:id` | — | path `ITM-06400` uuid `id` | 200 + item |

Handlers read validated values with `ctx.Locals("CreateItem" | "UpdateItem" | "id")`, call the controller with
`ctx.Context()`, return controller errors unchanged, and answer with `ctx.Status(code).JSON(body)` or
`ctx.SendStatus(http.StatusNoContent)`.

## Binding (`internal/infra/server/router/router.go`, per server)

- Constructor: `FiberRouter(routes []route.Route, authorizationValidator adapter.AuthorizationValidator,
  internalAuthentication adapter.Middleware, middlewares []adapter.Middleware, native NativeHttp[, servesApi bool])`
  (gin: `GinRouter`, same parameters).
- `Route()` order unchanged from INIT-017: recover → `native.Engine` → `native.Global` → (gin: unhandled errors) →
  CORS → public group + its routes → [worker mode: 404 `RTE-01404` guard, return] → `/v1` with neutral middlewares +
  `native.Authenticated` + its routes → `/internal/v1` with neutral middlewares + `native.Internal` + internal
  authentication + its routes.
- Per route chain: `native.Route(*Requirement)` (when Requirement != nil and `native.Route != nil`) → authorization
  validator `Validate(*Requirement)` (when Requirement != nil) → each validation → `Handle`; each neutral middleware
  wrapped with `FiberMiddleware` / `GinMiddleware`.
- Files removed: `internal/infra/server/router/{item,internal,health}_routes.go`.
- Wiring: `GetApp()` passes `slices.Concat(route.Health(...), route.Item(...))`.
