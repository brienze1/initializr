# Data Model: Readable framework-free routes

There is no persisted data. These are the generated code-level types (integration layer unless noted).

| Type | Package | Shape | Notes |
|---|---|---|---|
| `Router` | `internal/integration/adapter` | `Group(prefix string, middlewares ...Middleware) Router`; `Get/Post/Put/Patch/Delete(path string, middlewares ...Middleware)` | Neutral port, implemented by the infra bindings |
| `AuthorizationValidator` | `internal/integration/adapter` | `Validate(scope string, tags ...string) Middleware` | Was `Validate(dto.RouteRequirement)` |
| `AuthorizationMiddleware` | `internal/integration/adapter` | `Middleware` + `Requirement() dto.RouteRequirement` | What `Validate` returns; the binding detects it |
| `RouteRequirement` | `internal/integration/entrypoint/dto` | `Scope string`, `Tags []string` | Unchanged |
| `Handler` | `internal/integration/entrypoint/route` | `func(ctx adapter.MiddlewareContext) error` with `Handle` | Unchanged |
| `Groups` | `internal/integration/entrypoint/route` | `Public`, `Authenticated`, `Internal adapter.Router` | Replaces the `RouteGroup` enum |
| `Routes` | `internal/integration/entrypoint/route` | `Register(groups Groups)` | Returned by `route.Health`, `route.Item` |
| `fiberRoutes` / `ginRoutes` | `internal/infra/server/router` | wraps `fiber.Router` / `*gin.RouterGroup` and `NativeHttp.Route` | Infra implementation of `adapter.Router` |
| `discardedRoutes` | `internal/infra/server/router` | no-op `adapter.Router` | `worker` only |

Removed: `route.Route`, `enums.RouteGroup`, `routegroup.{Public,Authenticated,Internal}`.
