# Data Model: Readable framework-free routes

There is no persisted data. These are the generated code-level types (integration layer unless noted).

| Type | Package | Shape | Notes |
|---|---|---|---|
| `Router` | `internal/integration/adapter` | `Group(prefix string, middlewares ...Middleware) Router`; `Get/Post/Put/Patch/Delete(path string) Route` | Neutral port, implemented by the infra bindings |
| `Route` | `internal/integration/adapter` | `WithMiddlewares(middlewares ...Middleware) Route`; `Handle(handler Handler)` | Registered only by `Handle` |
| `Handler` | `internal/integration/adapter` | `func(ctx MiddlewareContext) error` | Route handlers are named methods with this signature |
| `ScopeValidator` | `internal/integration/adapter` | `Validate(scope string, tags ...string) Middleware` | Replaces `AuthorizationValidator` |
| `ScopeMiddleware` | `internal/integration/adapter` | `Middleware` + `Requirement() dto.RouteRequirement` | What `Validate` returns; the binding detects it |
| `RouteRequirement` | `internal/integration/entrypoint/dto` | `Scope string`, `Tags []string` | Unchanged |
| `Routes` | `internal/integration/entrypoint/route` | `Register(router adapter.Router)` | Implemented by `health`, `item`, `itemInternal` and the top-level `router` |
| `router` | `internal/integration/entrypoint/route` | health, item, itemInternal declarations + trace, error handler, native group, authentication and API-key middlewares | `route.Router(...)`; builds the groups |
| authentication | `internal/integration/entrypoint/middleware` | `Authentication(listJwk)` (jwt) / `OpenAuthentication()` (none) `adapter.Middleware` | Puts the token's claims into the request context |
| scope | `internal/integration/entrypoint/middleware` | `Scope()` (jwt) / `OpenScope()` (none) `adapter.ScopeValidator` | Reads the claims from the context |
| `fiberRoutes` / `ginRoutes` | `internal/infra/server/router` | wraps `fiber.Router` / `*gin.RouterGroup` and `NativeHttp.Route` | Infra implementation of `adapter.Router` / `adapter.Route` |
| `Native(handlers...)` | `internal/infra/server/router` | `adapter.Middleware` holding framework handlers | Expanded by the binding; how native group lists reach the integration router |
| `publicOnlyRoutes` | `internal/infra/server/router` | `adapter.Router` that registers root routes and discards groups | `worker` only |

Removed: `route.Route`, `route.Groups`, `route.Handler`, `enums.RouteGroup`, `routegroup.{Public,Authenticated,Internal}`,
`adapter.AuthorizationValidator`, `adapter.AuthorizationMiddleware`.
