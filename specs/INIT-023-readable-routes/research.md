# Research: Readable framework-free routes

## R1. How a declaration receives its groups

- **Decision**: `type Routes interface { Register(groups Groups) }`, with `Groups{Public, Authenticated, Internal
  adapter.Router}`. `route.Health(...)` and `route.Item(...)` return a `Routes`, and the dependency getter passes
  `[]route.Routes` to the router.
- **Rationale**: dependencies are injected at construction, as INIT-018 did and as the DI skill requires, while the
  groups only exist once the binding has built the engine. The infra router builds the groups and calls `Register`.
- **Alternatives**: `func Item(groups Groups, deps...)` called from the getter needs the engine inside the
  dependency getter, which mixes binding and wiring. The infra router creating routes itself is the pre-INIT-018
  style, with framework types in the routes.

## R2. Authorization as a middleware, native hook kept

- **Decision**: `AuthorizationValidator.Validate(scope string, tags ...string) Middleware`. The returned value also
  implements `adapter.AuthorizationMiddleware { Middleware; Requirement() dto.RouteRequirement }`. While converting a
  route's middlewares, the binding type-asserts each one against that interface and inserts
  `NativeHttp.Route(requirement)` right before it.
- **Rationale**: route files stay one-argument-per-middleware, as the user asked, and today's order (native →
  authorization) and inputs (scope and tags) are preserved. An interface assertion is not `reflect`, which
  `@native_http_seam` forbids in the router.
- **Alternatives**: a separate `Requirement` field or wrapper struct is what the user rejected. Dropping the
  per-route native hook breaks INIT-017.

## R3. Root path of a sub-group

- **Decision**: `items.Post("", ...)`.
- **Rationale**: gin joins `/v1` + `/items` + `/` into `/v1/items/`, and with `RedirectTrailingSlash` a request to
  `/v1/items` answers `301`. `""` registers `/v1/items` on gin, and fiber's group join gives the same.

## R4. Worker-only mode

- **Decision**: in worker mode the binding passes `Groups{Public: <real>, Authenticated: discarded, Internal:
  discarded}`, where the discarded router (rendered only with `worker`) registers nothing and returns itself from
  `Group`. On fiber, the `RTE-01404` catch-all `Use` is installed **after** `Register`, so `/health` is matched
  first. On gin, `NoRoute` is order-independent.
- **Rationale**: route declarations stay mode-agnostic, and the URLs answered are exactly today's.

## R5. Group-level middlewares through the port

- **Decision**: `adapter.Router.Group(prefix, middlewares...)` converts middlewares with the same native-aware
  conversion. The three top-level groups keep being built in infra with `Use`, in today's order (neutral group
  middleware, then native group handlers, then the internal API-key check).
- **Rationale**: one conversion path. Route declarations can scope a middleware to a sub-group without framework
  code.

## R6. Lockfiles

- **Decision**: no module change is expected, since no new import exists outside existing packages. `make
  templates-gomod` is re-run only as a check, and the gate's `go mod tidy` proves it.
