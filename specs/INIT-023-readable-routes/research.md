# Research: Readable framework-free routes

The first iteration (a `Groups` struct handed to every declaration, authorization per route, variadic verbs) was
replaced after the owner's code review. R1 to R3 record the new decisions; R4 to R7 still hold.

## R1. Where groups are built and what a declaration receives

- **Decision**: a framework-free integration router, `route/router.go` (`route.Router(...) Routes`), registers health
  on the app and builds `/v1` and `/internal/v1` with their middlewares. Each controller declaration implements
  `Routes { Register(router adapter.Router) }` and receives only the router it lives on (`item.Register(v1)`,
  `itemInternal.Register(internal)`).
- **Rationale**: the owner could not tell what `groups.Authenticated` meant from a route file. The old Fiber router
  read top-down: groups with their middleware in one place, and each route file got its parent router. The
  internal item route moves to its own declaration because it lives on another router.
- **Alternatives**: a `Groups` struct (rejected in review); groups built in infra (rejected: you would read the group
  setup in framework code).

## R2. Authentication inherited, scope per route

- **Decision**: authentication is a `/v1` group middleware. The jwt version validates the token exactly as today and
  stores the parsed token in the request context. `ScopeValidator.Validate(scope, tags...)` returns a middleware that
  reads the token's `scope` claim from the context and implements `adapter.ScopeMiddleware` (`Requirement()`).
  `--auth none` gives pass-through versions of both.
- **Rationale**: decided by the owner. A middleware every route uses is inherited from the group, and a route only
  adds what it needs. Error codes are unchanged: `AUT-01401`, `AUT-02401` and `AUT-04503` from authentication,
  `AUT-03403` from scope.
- **Consequence**: on fiber, group middleware also runs for unmatched paths, so an unknown `/v1/...` path without a
  token answers `401` instead of `404`. That path is not a served route and no scenario covers it. On gin, group
  handlers wrap matched routes only, so nothing changes.

## R3. Mandatory handler

- **Decision**: verbs return an `adapter.Route` builder: `WithMiddlewares(...)` then `Handle(handler)`. The route is
  registered only in `Handle`, and handlers are named methods with the `adapter.Handler` signature.
- **Rationale**: Go variadics cannot force the handler last. With the builder, a route without a handler is never
  served, and the run order reads left to right. The owner chose the builder and asked for explicit method names.

## R4. Native group handlers and the native per-route hook

- **Decision**: the binding keeps a map from top-level group prefix to native list (`"/v1"` →
  `NativeHttp.Authenticated`, `"/internal/v1"` → `NativeHttp.Internal`) and appends that list after the group's own
  middleware when the group is created; nested groups get none. When converting a middleware list, the binding inserts
  `NativeHttp.Route(requirement)` before each `adapter.ScopeMiddleware` (interface type assertion, no `reflect`).
- **Rationale**: the integration router shows only what the app does (code review). Native group handlers now run
  after authentication, consistent with the per-route native hook.
- **Alternatives considered**: carrying native lists through the integration router as a wrapped middleware
  (`router.Native(...)`) — rejected in code review as unreadable.

## R5. Root path of a sub-group

- **Decision**: `items.Post("")`. Under a gin group, `"/"` registers a trailing-slash path that answers `301` for the
  bare path.

## R6. Worker-only mode

- **Decision**: in worker mode the binding hands the integration router a `publicOnlyRoutes` app (`worker` only). It
  registers root routes (health) and returns a router that registers nothing from `Group`. Fiber installs the
  `RTE-01404` catch-all after registration, and gin keeps `NoRoute`. The integration router stays mode-agnostic.

## R7. Lockfiles

- **Decision**: no new module imports. `make gate-full` re-runs `go mod tidy` in every generated combination.
