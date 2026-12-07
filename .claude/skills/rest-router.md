---
name: REST Router & Server (Clean Architecture)
description: This skill should be used when the user asks to "create a router", "add REST routes", "create an HTTP server", "add an endpoint", "create middleware", "create a context wrapper", "add route validation", or mentions anything about routers, HTTP servers, or HTTP framework (Fiber) setup in the internal/infra/server/ package.
version: 1.0.0
---

# REST Router & Server — Golang Clean Architecture

The REST router lives in the infrastructure layer and is responsible for framework-specific HTTP handling. Following Clean Architecture, the framework is fully decoupled from the integration layer through a custom context abstraction and middleware adapter pattern. If the framework is swapped, only the infra layer changes — the integration layer remains untouched.

**Framework choice:** Any HTTP framework can be used. The examples below use Fiber, but the pattern is identical for any framework — only the `infra/server/context/` and `infra/server/middleware/` wrappers change. The integration layer is always framework-free.

---

## Core Rules

### Rule 1: Location & Structure

The router and server infrastructure MUST live in `internal/infra/server/` organized by concern.

```
internal/
└── infra/
    └── server/
        ├── context/                    ← Framework context wrapper (swap point)
        │   └── fiber.go               ← Replace with <framework>.go for another framework
        ├── middleware/                 ← Framework middleware adapter (swap point)
        │   └── fiber_middleware.go     ← FiberMiddleware, UnhandledErrors
        └── router/                     ← Binds the declared routes (Rule 4)
            ├── fiber_routes.go         ← fiberRoutes (adapter.Router) + fiberRoute (adapter.Route builder)
            ├── native_http.go          ← NativeHttp: framework-native handler lists (Rule 8)
            ├── public_only_routes.go   ← publicOnlyRoutes, discardedRoutes, discardedRoute (worker entrypoint only)
            └── router.go               ← Engine setup, then Register on the bound app
```

The native handler lists are built in the dependency factory, the only file a team edits to attach native Fiber
handlers:

```
internal/infra/dependency/server/
├── http_native.go                      ← GetNativeHttp() / SetNativeHttp()
└── router.go                           ← GetApp(): builds the integration router and the Fiber router
```

Routes — and the groups with their middlewares — are declared outside the framework, in the integration layer
(Rule 4), against the neutral `adapter.Router` port:

```
internal/integration/
├── adapter/
│   └── router.go                       ← Handler, Router (Group, Get, Post, Put, Patch, Delete), Route (WithMiddlewares, Handle)
└── entrypoint/route/
    ├── route.go                        ← Routes
    ├── router.go                       ← Router(...) Routes: the groups and their middlewares
    ├── item.go                         ← Item(controller, scope, payload, path) Routes
    ├── item_internal.go                ← ItemInternal(controller, path) Routes
    └── health.go                       ← Health(controller) Routes
```

---

### Rule 2: Framework Decoupling — Custom Context

The framework's context MUST be wrapped in a custom context that implements the `adapter.MiddlewareContext` interface. This interface lives in the integration layer and is framework-agnostic.

**Integration adapter interface** — `internal/integration/adapter/middleware_context.go`:
> **Note:** Code examples in this skill follow the comments skill — no comments inside function bodies (see `comments.md`). Explanations live in the prose around them.

```go
package adapter

import "context"

type MiddlewareContext interface {
    Get(key string, defaultValue ...string) string
    Locals(key any, value ...any) any
    Next() error
    Status(status int) MiddlewareContext
    JSON(data any, cType ...string) error
    Context() context.Context
    SetContext(ctx context.Context)
    Body() []byte
    Method(override ...string) string
    PathParam(s string) string
    Set(header string, value string)
    SendStatus(status int) error
    Written() bool
}
```

**Framework context wrapper** (Fiber example — replace with another framework's wrapper as needed) — `internal/infra/server/context/fiber.go`:
```go
package context

import (
    "context"

    "github.com/gofiber/fiber/v2"

    "myproject/internal/integration/adapter"
)

type fiberCtx struct {
    ctx *fiber.Ctx
}

func Fiber(ctx *fiber.Ctx) adapter.MiddlewareContext {
    return &fiberCtx{ctx: ctx}
}

func (f *fiberCtx) Get(key string, defaultValue ...string) string {
    return f.ctx.Get(key, defaultValue...)
}
func (f *fiberCtx) Locals(key any, value ...any) any     { return f.ctx.Locals(key, value...) }
func (f *fiberCtx) Next() error                          { return f.ctx.Next() }
func (f *fiberCtx) JSON(data any, cType ...string) error { return f.ctx.JSON(data, cType...) }
func (f *fiberCtx) Context() context.Context             { return f.ctx.UserContext() }
func (f *fiberCtx) SetContext(ctx context.Context)       { f.ctx.SetUserContext(ctx) }
func (f *fiberCtx) Body() []byte                         { return f.ctx.Body() }
func (f *fiberCtx) Method(override ...string) string     { return f.ctx.Method(override...) }
func (f *fiberCtx) PathParam(s string) string            { return f.ctx.Params(s) }
func (f *fiberCtx) Set(header string, value string)      { f.ctx.Set(header, value) }
func (f *fiberCtx) SendStatus(status int) error          { return f.ctx.SendStatus(status) }
func (f *fiberCtx) Written() bool                        { return len(f.ctx.Response().Body()) > 0 }

func (f *fiberCtx) Status(status int) adapter.MiddlewareContext {
    f.ctx = f.ctx.Status(status)
    return f
}
```

How the wrapper maps the contract onto `*fiber.Ctx`:

- **`Context()` / `SetContext()` use Fiber's user context** (`UserContext()` / `SetUserContext()`), so values stored by a middleware (the correlation id from the trace middleware) reach every handler that reads `c.UserContext()`.
- **`Locals()`, `Next()`, `Status()`, `JSON()` and `SendStatus()` delegate directly** — Fiber's own handlers already return `error`, so no error plumbing is needed. A value a native Fiber handler stores with `c.Locals` is readable through `Locals(key)` (Rule 8, *Moving native locals into the request context*).
- **`Written()` reports a non-empty response body** (`len(c.Response().Body()) > 0`) — true once a response has been written, for example by a native handler that returned `c.Status(...).JSON(...)`. The error handler and `UnhandledErrors` use it to never overwrite a written response.

The query and form validators below also read `Query` and `FormParam` (and file uploads `FormFile`). When a route first needs one of them, add the method to `MiddlewareContext` and delegate it in `fiberCtx` to `c.Query`, `c.FormValue` and `c.FormFile`.

This way, swapping the framework means only replacing `infra/server/context/` and `infra/server/middleware/` — the entire integration layer (controllers, middlewares, validators) stays untouched. For example, another framework's wrapper would implement the same `MiddlewareContext` interface delegating to that framework's request context type.

---

### Rule 3: Framework Decoupling — Middleware Adapter

Custom middleware (from the integration layer) must be converted to framework-specific handlers via a middleware adapter.

**Integration middleware interface** — `internal/integration/adapter/middleware.go`:
```go
package adapter

type Middleware interface {
    Handle(ctx MiddlewareContext) error
}
```

**Fiber middleware adapter** — `internal/infra/server/middleware/fiber_middleware.go`:
```go
package middleware

import (
    "github.com/gofiber/fiber/v2"

    "myproject/internal/infra/server/context"
    "myproject/internal/integration/adapter"
)

func FiberMiddleware(middleware adapter.Middleware) fiber.Handler {
    return func(fiberCtx *fiber.Ctx) error {
        return middleware.Handle(context.Fiber(fiberCtx))
    }
}

func UnhandledErrors(fiberCtx *fiber.Ctx, err error) error {
    if context.Fiber(fiberCtx).Written() {
        return nil
    }
    return fiber.DefaultErrorHandler(fiberCtx, err)
}
```

All integration-layer middlewares (validators, authentication, scope, API key, CORS, trace, error handler) implement `adapter.Middleware` and are converted to Fiber handlers via `FiberMiddleware()`.

#### Error flow

- **Handling** — the error handler middleware calls `ctx.Next()`, gets the error and maps it with the `ErrorHandler`
  (which logs it). If `ctx.Written()` is true — a handler already wrote a response, then also returned an error — it
  returns `nil` without writing; otherwise it writes `ctx.Status(code).JSON(dto)`.
- **Unhandled** — an error that nothing handled (raised outside the `/v1` group, or above the error handler) reaches the
  app's `ErrorHandler`, `middleware.UnhandledErrors`, installed with
  `fiber.New(fiber.Config{DisableStartupMessage: true, ErrorHandler: middleware.UnhandledErrors})`. It skips a written
  response and otherwise delegates to `fiber.DefaultErrorHandler`.

---

### Rule 4: Routes Are Declared in the Integration Layer — the Router Only Binds Them

Every route's contract — group, verb, path, middlewares and the handler that calls the controller — is declared
**once**, framework-free, in `internal/integration/entrypoint/route/`. The groups themselves, with their middlewares,
are declared there too, by the integration router (`route/router.go`). The Fiber router in
`internal/infra/server/router/` never declares a route or a group: it builds the engine, binds the app to the neutral
`adapter.Router` port and calls `Register` once. Switching the HTTP framework touches only the Fiber router, the
binding, the context wrapper and the middleware adapter.

```
internal/integration/
├── adapter/router.go                  ← Handler, Router, Route
└── entrypoint/route/
    ├── route.go                       ← Routes
    ├── router.go                      ← func Router(health, item, itemInternal, trace, ...) Routes
    ├── item.go                        ← func Item(controller, scope, payload, path) Routes
    ├── item_internal.go               ← func ItemInternal(controller, path) Routes
    ├── order.go                       ← func Order(controller, ...) Routes
    └── health.go                      ← func Health(controller) Routes

internal/infra/server/router/
├── router.go                          ← FiberRouter(routes, native): engine, then routes.Register(r.bind(app))
├── fiber_routes.go                    ← fiberRoutes / fiberRoute: adapter.Router / adapter.Route over a fiber.Router
├── public_only_routes.go              ← publicOnlyRoutes: only the public routes (worker entrypoint only)
└── native_http.go                     ← NativeHttp struct (native handler lists)
```

**The neutral router port** — a verb returns an `adapter.Route` builder; `WithMiddlewares` adds the route's middlewares
in run order and `Handle` registers the route with its handler last:
```go
// File: internal/integration/adapter/router.go
package adapter

type Handler func(ctx MiddlewareContext) error

func (h Handler) Handle(ctx MiddlewareContext) error {
    return h(ctx)
}

type Router interface {
    Group(prefix string, middlewares ...Middleware) Router
    Get(path string) Route
    Post(path string) Route
    Put(path string) Route
    Patch(path string) Route
    Delete(path string) Route
}

type Route interface {
    WithMiddlewares(middlewares ...Middleware) Route
    Handle(handler Handler)
}
```

**The neutral route type** — every declaration, and the integration router itself, is a `Routes`:
```go
// File: internal/integration/entrypoint/route/route.go
package route

import "myproject/internal/integration/adapter"

type Routes interface {
    Register(router adapter.Router)
}
```

**The integration router** — holds every declaration and the group middlewares, and reads like the route table:
health on the app, `/v1` with trace, error handler and authentication, and `/internal/v1` with trace, error handler
and the API-key check (Example 1). It shows only what the app does — native group handlers never appear here; the
binding appends them (see *Binding* below):
```go
func (r *router) Register(app adapter.Router) {
    r.health.Register(app)

    v1 := app.Group("/v1", r.trace, r.errorHandler, r.authentication)
    r.item.Register(v1)

    internal := app.Group("/internal/v1", r.trace, r.errorHandler, r.apiKey)
    r.itemInternal.Register(internal)
}
```

A declaration is a struct holding the controller and the validators it uses, a constructor returning `Routes`, a
`Register` method that receives **only the router it lives on** (`item.Register(v1)`, `itemInternal.Register(internal)`)
and one `Handle(...)` closure per route. `Register` reads top to bottom: group → verb → path → middlewares in run order
→ handler body (Example 2):
```go
func (i *item) Register(v1 adapter.Router) {
    items := v1.Group("/items")

    items.Put("/:id").
        WithMiddlewares(
            i.scope.Validate(scopeItemsWrite),
            i.path.Validate("ITM-03400", vartype.UUID, "id"),
            i.payload.Validate("ITM-04400", dto.UpdateItem{}),
        ).
        Handle(func(ctx adapter.MiddlewareContext) error {
            response, err := i.controller.Update(ctx.Context(), ctx.Locals("id").(string), *ctx.Locals("UpdateItem").(*dto.UpdateItem))
            if err != nil {
                return err
            }
            return ctx.Status(http.StatusOK).JSON(response)
        })
}
```

- Open a sub-group per resource with `Group("/items")`. Paths use `:param` syntax (`/:id`). Routes of one controller
  that live on different groups are separate declarations (`item.go` on `/v1`, `item_internal.go` on `/internal/v1`).
- **A route is registered only by `Handle`** — the handler is mandatory. `items.Post("")` or
  `items.Post("").WithMiddlewares(...)` without `Handle` registers nothing.
- **A sub-group's root path is `""`, never `"/"`** — `items.Post("").Handle(...)` serves `/v1/items`; `"/"`
  registers a different, trailing-slash path that some servers redirect instead of serving.
- **Route handlers are inline closures** inside `Handle(func(ctx adapter.MiddlewareContext) error { ... })`, never
  named methods passed by reference: a handler is called from exactly one place, so it is written inline at its
  caller (architecture principle 12) and the declaration reads top to bottom — group → verb → path → middlewares →
  handler body. A named function stays only when two or more routes share it: `getItem(ctx, controller)`, declared
  once and called from the closures of the `/v1` and the internal `GET /:id`.
- **The scope check is a middleware like any other**: `i.scope.Validate(scope)` or
  `i.scope.Validate(scope, "step-up")`, always **first** among a `/v1` route's middlewares. Token validation is not a
  route concern: it is the `/v1` group's authentication middleware. Public and internal routes take no scope check —
  they get neither the native `Route(requirement)` handlers nor a scope middleware.
- **The same handler for two declarations is a function declared once** (`getItem(ctx, controller)`) and called from
  each declaration's `Handle` closure.
- Handlers use only `adapter.MiddlewareContext`: read validated values with `ctx.Locals(...)`, pass `ctx.Context()` to
  the controller (it carries what `SetContext` stored, e.g. the correlation id), return controller errors unchanged
  (the error handler middleware maps them) and answer with `ctx.Status(status).JSON(body)` or `ctx.SendStatus(status)`.
- The path validator stores the parameter as a plain `string`: `ctx.Locals("id").(string)`.
- A route constructor receives the controller and the validators it uses as parameters — never a framework type.
- Scope constants and error codes live next to the routes that use them.

**Binding** — `fiberRoutes` implements `adapter.Router` over a `fiber.Router` and `fiberRoute` implements the
`adapter.Route` builder. `Group` converts the group's middlewares and then appends the native group handlers bound
for that prefix (`groups`: `NativeHttp.Authenticated` for `/v1`, `NativeHttp.Internal` for `/internal/v1`); child
routers get no `groups`, so a nested `Group("/items")` never repeats them. While converting middlewares, `handlers`
inserts the native `Route(requirement)` handlers (Rule 8) immediately before every middleware that implements
`adapter.ScopeMiddleware` — a plain interface type assertion, no reflection:
```go
// File: internal/infra/server/router/fiber_routes.go
package router

import (
    "slices"

    "github.com/gofiber/fiber/v2"

    "myproject/internal/infra/server/middleware"
    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/dto"
)

type fiberRoutes struct {
    router fiber.Router
    native func(requirement dto.RouteRequirement) []fiber.Handler
    groups map[string][]fiber.Handler // native group handlers, keyed by top-level group prefix
}

type fiberRoute struct {
    routes      *fiberRoutes
    register    func(path string, handlers ...fiber.Handler) fiber.Router
    path        string
    middlewares []adapter.Middleware
}

func (f *fiberRoutes) Group(prefix string, middlewares ...adapter.Middleware) adapter.Router {
    handlers := append(f.handlers(middlewares), f.groups[prefix]...)
    return &fiberRoutes{router: f.router.Group(prefix, handlers...), native: f.native}
}

func (f *fiberRoutes) Get(path string) adapter.Route {
    return &fiberRoute{routes: f, register: f.router.Get, path: path}
}

func (f *fiberRoutes) Post(path string) adapter.Route {
    return &fiberRoute{routes: f, register: f.router.Post, path: path}
}

func (f *fiberRoutes) Put(path string) adapter.Route {
    return &fiberRoute{routes: f, register: f.router.Put, path: path}
}

func (f *fiberRoutes) Patch(path string) adapter.Route {
    return &fiberRoute{routes: f, register: f.router.Patch, path: path}
}

func (f *fiberRoutes) Delete(path string) adapter.Route {
    return &fiberRoute{routes: f, register: f.router.Delete, path: path}
}

func (f *fiberRoutes) handlers(middlewares []adapter.Middleware) []fiber.Handler {
    handlers := make([]fiber.Handler, 0, len(middlewares))
    for _, routeMiddleware := range middlewares {
        if scope, isScope := routeMiddleware.(adapter.ScopeMiddleware); isScope && f.native != nil {
            handlers = append(handlers, f.native(scope.Requirement())...)
        }
        handlers = append(handlers, middleware.FiberMiddleware(routeMiddleware))
    }
    return handlers
}

func (r *fiberRoute) WithMiddlewares(middlewares ...adapter.Middleware) adapter.Route {
    r.middlewares = append(r.middlewares, middlewares...)
    return r
}

func (r *fiberRoute) Handle(handler adapter.Handler) {
    r.register(r.path, r.routes.handlers(append(slices.Clone(r.middlewares), handler))...)
}
```

The Fiber router binds the app once — with the `Route` function and the native group lists — and hands it to the
integration router (Example 1):
```go
func (r *router) bind(app fiber.Router) adapter.Router {
    return &fiberRoutes{
        router: app,
        native: r.native.Route,
        groups: map[string][]fiber.Handler{
            "/v1":          r.native.Authenticated,
            "/internal/v1": r.native.Internal,
        },
    }
}
```

Adding a controller's routes means adding `route/<name>.go`, a field and parameter on the integration router, the
`Register` call on the group it lives on, and passing its declaration in `GetApp()` (Example 4) — the Fiber router does
not change.

---

### Rule 5: Validation in Routes via Middleware Chain

Routes validate input with the middlewares passed to `WithMiddlewares`, built from the validators injected into the
route constructor. Validators parse and validate input and store the result in `ctx.Locals()` for the handler to use.

**Route chain**: native `Route(requirement)` → scope → path/query validation → payload validation → handler
```go
items.Put("/:id").
    WithMiddlewares(
        i.scope.Validate(scopeItemsWrite),
        i.path.Validate("ITM-03400", vartype.UUID, "id"),
        i.payload.Validate("ITM-04400", dto.UpdateItem{}),
    ).
    Handle(func(ctx adapter.MiddlewareContext) error {
        response, err := i.controller.Update(ctx.Context(), ctx.Locals("id").(string), *ctx.Locals("UpdateItem").(*dto.UpdateItem))
        if err != nil {
            return err
        }
        return ctx.Status(http.StatusOK).JSON(response)
    })
```

The middlewares run in the order they are passed, so the order written is the order executed; the handler passed to
`Handle` always runs last. A route that validates query parameters receives an `adapter.QueryValidator` (Rule 7) as a
parameter of its route constructor and passes `i.query.Validate("ITM-07400", vartype.Int, "page", 1)` to
`WithMiddlewares`; `GetApp()` passes `entrypoint.GetQueryValidator()`.

---

### Rule 6: Middlewares Live in Integration Layer

Custom middlewares (CORS, trace, authentication, scope, API key, error handler) MUST live in `internal/integration/entrypoint/middleware/`. They implement `adapter.Middleware` and use `adapter.MiddlewareContext` — no framework imports.

```
internal/
└── integration/
    └── entrypoint/
        └── middleware/
            ├── cors.go              ← CORS headers
            ├── trace.go             ← Correlation ID extraction/generation
            ├── authentication.go    ← JWT validation (the /v1 group middleware)
            ├── scope_validator.go   ← Per-route scope check (adapter.ScopeValidator)
            ├── api_key.go           ← Internal API-key check (the /internal/v1 group middleware)
            ├── context_from_locals.go ← Copies native locals into the request context
            └── error_handler.go     ← Error formatting
```

The infra layer converts them: `middleware.FiberMiddleware(integrationMiddleware.NewCorsMiddleware())`

---

### Rule 7: Validator Adapter Interfaces Live in the Integration Layer

The validators (scope, payload, path, query, form, file type) are implemented in
`internal/integration/entrypoint/middleware/`, so their adapter interfaces live in `internal/integration/adapter/` —
the implementing layer owns the adapter (`adapters.md` Rule 2), and integration code never imports infrastructure
(`architecture.md` dependency rule). The router in `infra/server/router/` depends on these integration adapters. The
same holds for the `Router` port (Rule 4): routes are declared in the integration layer, so it owns the port and the
infra binding implements it.

```go
// File: internal/integration/adapter/router.go
package adapter

type Handler func(ctx MiddlewareContext) error

func (h Handler) Handle(ctx MiddlewareContext) error {
    return h(ctx)
}

type Router interface {
    Group(prefix string, middlewares ...Middleware) Router
    Get(path string) Route
    Post(path string) Route
    Put(path string) Route
    Patch(path string) Route
    Delete(path string) Route
}

type Route interface {
    WithMiddlewares(middlewares ...Middleware) Route
    Handle(handler Handler)
}
```

```go
// File: internal/integration/adapter/scope_validator.go
package adapter

import "myproject/internal/integration/entrypoint/dto"

type ScopeValidator interface {
    Validate(scope string, tags ...string) Middleware
}

type ScopeMiddleware interface {
    Middleware
    Requirement() dto.RouteRequirement
}
```

Every middleware a `ScopeValidator` returns also implements `adapter.ScopeMiddleware`: `Requirement()` hands back the
`dto.RouteRequirement{Scope, Tags}` built from the `Validate` arguments, which is how the binding finds the requirement
for the native `Route(requirement)` handlers (Rule 8). Authentication is a plain `adapter.Middleware` (the `/v1` group
middleware) and needs no adapter interface of its own.

```go
// File: internal/integration/adapter/payload_validator.go
package adapter

type PayloadValidator interface {
    Validate(errCode string, entity any) Middleware
}
```

```go
// File: internal/integration/adapter/query_validator.go
package adapter

import "myproject/internal/integration/entrypoint/enums"

type QueryValidator interface {
    Validate(errCode string, varType enums.VarType, param string, defaultVal ...any) Middleware
}
```

The implementations live in `internal/integration/entrypoint/middleware/` and return `adapter.Middleware`.

---

### Rule 8: Native HTTP order

Teams attach their own Fiber handlers (a header check, a request-id stamp, an authentication handler) through the
`router.NativeHttp` lists — never by editing the router. The struct lives in `internal/infra/server/router/native_http.go`:

```go
// File: internal/infra/server/router/native_http.go
package router

import (
    "github.com/gofiber/fiber/v2"

    "myproject/internal/integration/entrypoint/dto"
)

// NativeHttp holds framework-native handlers. Within each list, handlers run in slice order.
type NativeHttp struct {
    Engine        func(app *fiber.App)                                   // applied once, right after recovery
    Route         func(requirement dto.RouteRequirement) []fiber.Handler // each route with a scope check, right before it
    Global        []fiber.Handler                                        // every route, including /health
    Authenticated []fiber.Handler                                        // the /v1 group, after authentication
    Internal      []fiber.Handler                                        // the /internal/v1 group, after the API-key check
}
```

A nil `Engine` or `Route` applies nothing; nil lists apply nothing. The router applies everything in this order:

1. **Recovery** — `recover.New()`.
2. **`Engine(app)`** — applied once on the `*fiber.App`. With telemetry enabled the default `Engine` in `GetNativeHttp()`
   installs the telemetry middleware; otherwise it is a no-op.
3. **`Global`** — every route, including `/health`.
4. **Built-in global middleware** — unhandled errors (the app error handler, `middleware.UnhandledErrors`, set in
   `fiber.Config`), then CORS (`middleware.FiberMiddleware(integrationMiddleware.NewCorsMiddleware())`).
5. **Per group** — the group middlewares declared by the integration router (Rule 9): trace, error handler, then
   authentication on `/v1` or the internal API-key check on `/internal/v1`; then the native group list the binding
   appends for that prefix — `Authenticated` on `/v1`, `Internal` on `/internal/v1`. `/health` is in neither group.
6. **Per route** — the route's middlewares in the order they were passed to `WithMiddlewares`: for a route with a scope
   check, `Route(requirement)` then the scope middleware, then path/query validation, payload validation, then the
   handler passed to `Handle`. The binding (`fiberRoutes.handlers`, Rule 4) inserts the `Route(requirement)` handlers
   immediately before every middleware that implements `adapter.ScopeMiddleware`, reading the requirement from its
   `Requirement()`; routes without a scope check get no `Route` handlers.

Within each list, handlers run in slice order.

The group middlewares reach the integration router as `adapter.Middleware` values, in the order the dependency factory
passes them to `route.Router(...)` (Example 4). The native lists never reach the integration layer: they arrive at the
Fiber router as `r.native` from `GetNativeHttp()`; `Engine` and `Global` are applied on the app, and `bind` hands
`Route` and the `Authenticated` / `Internal` lists (keyed by `/v1` and `/internal/v1`) to `fiberRoutes`, whose `Group`
appends the list after that group's middlewares.

#### Native handler rules

- **To reject, write the response** — `return c.Status(status).JSON(body)` or `return c.SendStatus(status)`.
- **A written response is never overwritten**, even if the handler also returns an error: the error handler still
  maps (logs) the error, sees `ctx.Written()` and returns without writing; `UnhandledErrors` skips a written response
  too.
- **An error without a written response is handled as before** — inside a group it is mapped by the error handler;
  elsewhere `UnhandledErrors` delegates to `fiber.DefaultErrorHandler`.
- **Native group handlers run after authentication / the API-key check**: an `Authenticated` handler can trust the
  identity the `/v1` authentication established; an `Internal` handler runs only for calls that passed the API key.
- **`Route(requirement)` handlers run after authentication and before the scope check**: on `/v1` the group's
  authentication has already validated the token, so they can trust the identity it established, but the route's scope
  has not been checked yet.

```go
func requireHeader(c *fiber.Ctx) error {
    if c.Get("X-Example") == "" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "missing X-Example header"})
    }
    return c.Next()
}
```

#### Moving native locals into the request context

A value a native handler stores with `c.Locals` is readable through `adapter.MiddlewareContext.Locals(key)`. To hand it
to controllers, place the neutral `NewContextFromLocalsMiddleware` right after the native handler, in the same native
list, wrapped for Fiber:

```go
Authenticated: []fiber.Handler{
    stampCaller,
    middleware.FiberMiddleware(integrationMiddleware.NewContextFromLocalsMiddleware("caller")),
},
```

`NewContextFromLocalsMiddleware(keys ...string)` copies each present local into the request context. Controllers read it
back with `middleware.LocalFromContext(ctx, "caller")` (the integration middleware package; `nil` when absent) — they
never import Fiber.

---

### Rule 9: Three Route Groups With Attachment Points

Every API exposes exactly three groups, declared by the integration router (`route/router.go`, Rule 4) — the public
app, `/v1` and `/internal/v1` — so a team can plug in its own authentication — and its own native Fiber handlers —
without touching the routers, controllers, DTOs or routes:

| Group | Prefix | Group middlewares, in order | Authentication | Attachment point |
|---|---|---|---|---|
| public | none | none | none | — (health checks, nothing that reads or writes data) |
| authenticated | `/v1` | trace, error handler, authentication, then native `Authenticated` (appended by the binding) | the group's authentication middleware from `entrypoint.GetAuthentication()`; per route, the scope middleware `i.scope.Validate(scope)` from `entrypoint.GetScopeValidator()` | the getters: return your `adapter.Middleware` / `adapter.ScopeValidator` |
| internal | `/internal/v1` | trace, error handler, API key, then native `Internal` (appended by the binding) | API-key header (`INTERNAL_API_KEY_HEADER` / `INTERNAL_API_KEY`), from `entrypoint.GetInternalAuthentication()` | the getter: return your `adapter.Middleware` |

Native Fiber handlers attach through the `router.NativeHttp` returned by `GetNativeHttp()` in
`internal/infra/dependency/server/http_native.go` — the only file a team edits for them (order in Rule 8):

| Attachment point | Applies to |
|---|---|
| `Engine` | the `*fiber.App`, once, right after recovery |
| `Global` | every route, including `/health` |
| `Authenticated` | the `/v1` group, after trace, error handler and authentication |
| `Internal` | the `/internal/v1` group, after trace, error handler and the API-key check |
| `Route(requirement)` | each route with a scope middleware, immediately before it (after authentication) |

```go
func (r *router) Register(app adapter.Router) {
    r.health.Register(app)

    v1 := app.Group("/v1", r.trace, r.errorHandler, r.authentication)
    r.item.Register(v1)

    internal := app.Group("/internal/v1", r.trace, r.errorHandler, r.apiKey)
    r.itemInternal.Register(internal)
}
```

- **Authentication is the `/v1` group middleware; the scope is a per-route middleware.** With `--auth jwt`,
  `middleware.NewAuthenticationMiddleware(listJwk)` validates the bearer token (`AUT-01401` missing, `AUT-02401` invalid,
  `AUT-04503` unusable key set) and stores the parsed token in the request context; `i.scope.Validate(scope)` on each
  route reads it and rejects a missing scope with `AUT-03403`.
- **Route requirements are middleware arguments.** Every `/v1` route passes its scope (and optional tags) to the scope
  middleware: `i.scope.Validate(scopeItemsWrite)` or `i.scope.Validate(scopeItemsWrite, "step-up")`. The middleware
  exposes them as a `dto.RouteRequirement{Scope, Tags}` through `Requirement()`, which the binding hands to the native
  `Route(requirement)`. The default scope middleware enforces `Scope` and ignores `Tags`; a stricter middleware — or a
  native `Route` handler — reads `Tags` to enforce extra rules on specific routes. Internal and health routes take no
  scope middleware. Never branch on tags in a controller.
- **Replacing authentication is a getter change.** The middlewares are built in exactly one dependency getter each and
  the routes only see the adapter interfaces. With `--auth none` the getters return pass-throughs
  (`middleware.NewOpenAuthenticationMiddleware()` and `middleware.OpenScopeValidator()`, whose middleware still reports its `Requirement()`
  and then calls `ctx.Next()`) and are documented as the slot to fill (or attach a native authentication handler to
  `Authenticated`/`Route` in `GetNativeHttp()`); no route, controller or test changes when you fill them.
- **Adding platform middleware is a `GetNativeHttp()` change**, never a router edit: put the handler in the list that
  matches where it must run.
- **The internal key is compared in constant time** and an empty configured key rejects every call (secure default).
- Group middlewares (trace, error handler) apply to `/v1` and `/internal/v1` alike; authentication or the internal
  guard, and then the native group list, run after them so their errors get the standard error DTO.
- **The route file shows only what the app does.** `route/router.go` lists the neutral group middlewares only; the
  native `Authenticated` / `Internal` lists are attached by the binding (`bind` keys them by `/v1` and `/internal/v1`),
  never passed through the integration layer.
- **Worker-only mode** (generated with a worker entrypoint, running in worker mode): `FiberRouter` receives a
  `servesApi` flag; when it is false, `Route()` registers through `publicOnlyRoutes{Router: r.bind(app)}` — its `Group`
  returns `discardedRoutes{}`, whose verbs return a `discardedRoute{}` that registers nothing — so only the routes
  declared on the app itself (health) are bound, and then installs the `RTE-01404` catch-all with `app.Use` after
  `Register`. The declarations and the integration router do not change between modes.

```go
// File: internal/infra/server/router/public_only_routes.go
package router

import "myproject/internal/integration/adapter"

type publicOnlyRoutes struct {
    adapter.Router
}

type discardedRoutes struct{}

type discardedRoute struct{}

func (publicOnlyRoutes) Group(string, ...adapter.Middleware) adapter.Router {
    return discardedRoutes{}
}

func (d discardedRoutes) Group(string, ...adapter.Middleware) adapter.Router {
    return d
}

func (discardedRoutes) Get(string) adapter.Route {
    return discardedRoute{}
}

func (discardedRoutes) Post(string) adapter.Route {
    return discardedRoute{}
}

func (discardedRoutes) Put(string) adapter.Route {
    return discardedRoute{}
}

func (discardedRoutes) Patch(string) adapter.Route {
    return discardedRoute{}
}

func (discardedRoutes) Delete(string) adapter.Route {
    return discardedRoute{}
}

func (d discardedRoute) WithMiddlewares(...adapter.Middleware) adapter.Route {
    return d
}

func (discardedRoute) Handle(adapter.Handler) {}
```

```go
    if !r.servesApi {
        r.routes.Register(publicOnlyRoutes{Router: r.bind(app)})
        app.Use(func(c *fiber.Ctx) error {
            return c.Status(fiber.StatusNotFound).JSON(errs.NotFoundError("route not served in worker mode", "RTE-01404").ToDto(""))
        })
        return app
    }
```

## Pre-Built Validator Implementations

These validators are ready to copy into any new project. They live in `internal/integration/entrypoint/middleware/` and implement `adapter.Middleware`. A generated repo ships the payload and path validators; the query, form and file type validators are added when a route first needs them, together with their adapter interface, a validator parameter on the route constructor (Rule 5) and the `MiddlewareContext` methods they read (Rule 2).

### VarType Enum (used by query, path, and form validators)

```go
// File: internal/integration/entrypoint/enums/var_type.go
package enums

type VarType string
```

```go
// File: internal/integration/entrypoint/enums/vartype/value.go
package vartype

import "myproject/internal/integration/entrypoint/enums"

const (
    Date                      enums.VarType = "date"
    String                    enums.VarType = "string"
    UUID                      enums.VarType = "uuid"
    CommaDelimitedStringArray enums.VarType = "comma_delimited_string_array"
    Int                       enums.VarType = "int"
    Bool                      enums.VarType = "bool"
    Float64                   enums.VarType = "float64"
    Any                       enums.VarType = "any"
)
```

---

### Validator Adapter Interfaces

```go
// File: internal/integration/adapter/scope_validator.go
package adapter

import "myproject/internal/integration/entrypoint/dto"

type ScopeValidator interface {
    Validate(scope string, tags ...string) Middleware
}

type ScopeMiddleware interface {
    Middleware
    Requirement() dto.RouteRequirement
}
```

```go
// File: internal/integration/adapter/payload_validator.go
package adapter

type PayloadValidator interface {
    Validate(errorCode string, entity any) Middleware
}
```

```go
// File: internal/integration/adapter/query_validator.go
package adapter

import "myproject/internal/integration/entrypoint/enums"

type QueryValidator interface {
    Validate(errorCode string, variable enums.VarType, name string, defaultVal ...any) Middleware
}
```

```go
// File: internal/integration/adapter/path_validator.go
package adapter

import "myproject/internal/integration/entrypoint/enums"

type PathValidator interface {
    Validate(errorCode string, variable enums.VarType, name string) Middleware
}
```

```go
// File: internal/integration/adapter/form_validator.go
package adapter

import "myproject/internal/integration/entrypoint/enums"

type FormValidator interface {
    Validate(errorCode string, variable enums.VarType, name string, defaultValOpt ...any) Middleware
}
```

```go
// File: internal/integration/adapter/file_type_validator.go
package adapter

import "myproject/internal/integration/entrypoint/enums"

type FileTypeValidator interface {
    Validate(errorCode string, file string, fileType ...enums.FileType) Middleware
}
```

The `usecase.ListJwk` contract returns the raw key set (`ListJwk(ctx context.Context, refresh bool) ([]byte, error)`) — use case
signatures carry domain types and primitives only (`usecases.md` Rule 4), so parsing into `jwk.Set` happens here, in the
integration layer.

---

### Payload Validator (JSON body parsing + struct validation)

```go
// File: internal/integration/entrypoint/middleware/payload_validator.go
package middleware

import (
    "encoding/json"
    "errors"
    "reflect"

    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/validator"
    "myproject/pkg/errs"
)

type payloadValidator struct {
    validator validator.Validate
}

type payloadValidatorHandler struct {
    validator validator.Validate
    entity    reflect.Type
    errorCode string
}

func PayloadValidator() adapter.PayloadValidator {
    return &payloadValidator{
        validator: validator.CustomValidator(),
    }
}

func (p *payloadValidator) Validate(errorCode string, entity any) adapter.Middleware {
    var entityType reflect.Type
    if entity != nil {
        entityType = reflect.TypeOf(entity)
    }
    return &payloadValidatorHandler{
        validator: validator.CustomValidator(),
        entity:    entityType,
        errorCode: errorCode,
    }
}

func (p *payloadValidatorHandler) Handle(ctx adapter.MiddlewareContext) error {
    if p.entity == nil {
        return ctx.Next()
    }

    entity := reflect.New(p.entity).Interface()
    err := json.Unmarshal(ctx.Body(), entity)
    if err != nil {
        var mappedErr errs.BaseError
        if errors.As(err, &mappedErr) {
            return err
        }
        return errs.BadRequestError("Invalid request body", p.errorCode)
    }

    err = p.validator.Struct(p.errorCode, entity)
    if err != nil {
        return err
    }

    ctx.Locals(p.entity.Name(), entity)

    return ctx.Next()
}
```

---

### Query Validator (query param parsing with type conversion)

```go
// File: internal/integration/entrypoint/middleware/query_validator.go
package middleware

import (
    "encoding/json"
    "fmt"
    "reflect"
    "strconv"
    "strings"
    "time"

    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/enums"
    "myproject/internal/integration/entrypoint/enums/vartype"
    "myproject/pkg/errs"
    "github.com/google/uuid"
)

type queryValidator struct{}

type queryValidatorHandler struct {
    defaultVal   any
    errorCode    string
    variableType enums.VarType
    name         string
}

func QueryValidator() adapter.QueryValidator {
    return &queryValidator{}
}

func (q *queryValidator) Validate(errorCode string, variable enums.VarType, name string, defaultValOpt ...any) adapter.Middleware {
    var defaultVal any
    if len(defaultValOpt) > 0 {
        defaultVal = defaultValOpt[0]
    }

    return &queryValidatorHandler{
        errorCode:    errorCode,
        variableType: variable,
        name:         name,
        defaultVal:   defaultVal,
    }
}

func (q *queryValidatorHandler) Handle(ctx adapter.MiddlewareContext) error {
    if q.name == "" {
        return ctx.Next()
    }

    queryValue := ctx.Query(q.name)

    if queryValue == "" {
        ctx.Locals(q.name, typedValue(q.variableType, q.defaultVal))
        return ctx.Next()
    }

    entity, err := q.parseAndValidateQueryValue(queryValue)
    if err != nil {
        return err
    }

    if isNilOrZero(entity) {
        ctx.Locals(q.name, typedValue(q.variableType, q.defaultVal))
    } else {
        ctx.Locals(q.name, entity)
    }

    return ctx.Next()
}

func (q *queryValidatorHandler) parseAndValidateQueryValue(val string) (any, error) {
    errorDetails := errs.ErrorDetails{
        Attribute: q.name,
        Messages:  []string{"INVALID_VALUE"},
    }

    switch q.variableType {
    case vartype.String:
        return &val, nil
    case vartype.UUID:
        if _, err := uuid.Parse(val); err != nil {
            return nil, errs.BadRequestError(
                fmt.Sprintf("Invalid value for query parameter '%s': must be a valid UUID", q.name),
                q.errorCode, errorDetails,
            )
        }
        return &val, nil
    case vartype.CommaDelimitedStringArray:
        if val == "" {
            return []string{}, nil
        }
        return strings.Split(val, ","), nil
    case vartype.Int:
        parsed, err := strconv.Atoi(val)
        if err != nil {
            return nil, errs.BadRequestError(
                fmt.Sprintf("Invalid value for query parameter '%s': must be a valid integer", q.name),
                q.errorCode, errorDetails,
            )
        }
        if q.name == "page" || q.name == "limit" {
            if parsed < 1 {
                return nil, errs.BadRequestError(
                    fmt.Sprintf("Invalid value for query parameter '%s': must be greater than 0", q.name),
                    q.errorCode, errorDetails,
                )
            }
            if q.name == "limit" && parsed > 1000 {
                return nil, errs.BadRequestError(
                    fmt.Sprintf("Invalid value for query parameter '%s': must not exceed 1000", q.name),
                    q.errorCode, errorDetails,
                )
            }
        }
        return &parsed, nil
    case vartype.Bool:
        parsed, err := strconv.ParseBool(val)
        if err != nil {
            return nil, errs.BadRequestError(
                fmt.Sprintf("Invalid value for query parameter '%s': must be a valid boolean (true, false, 1, 0)", q.name),
                q.errorCode, errorDetails,
            )
        }
        return &parsed, nil
    case vartype.Float64:
        parsed, err := strconv.ParseFloat(val, 64)
        if err != nil {
            return nil, errs.BadRequestError(
                fmt.Sprintf("Invalid value for query parameter '%s': must be a valid number", q.name),
                q.errorCode, errorDetails,
            )
        }
        return &parsed, nil
    case vartype.Date:
        parsed, err := time.Parse("2006-01-02", val)
        if err != nil {
            return nil, errs.BadRequestError(
                fmt.Sprintf("Invalid value for query parameter '%s': must be a valid date (YYYY-MM-DD)", q.name),
                q.errorCode, errorDetails,
            )
        }
        return &parsed, nil
    default:
        var obj any
        if err := json.Unmarshal([]byte(val), &obj); err != nil {
            return nil, errs.BadRequestError(
                fmt.Sprintf("Invalid value for query parameter '%s': must be valid JSON", q.name),
                q.errorCode, errorDetails,
            )
        }
        return obj, nil
    }
}

func isNilOrZero(value any) bool {
    return value == nil || reflect.ValueOf(value).IsZero()
}

func typedValue(t enums.VarType, val any) any {
    if val != nil {
        v := reflect.ValueOf(val)
        ptr := reflect.New(v.Type())
        ptr.Elem().Set(v)
        return ptr.Interface()
    }

    switch t {
    case vartype.String, vartype.UUID:
        var v *string
        return v
    case vartype.Int:
        var v *int
        return v
    case vartype.Bool:
        var v *bool
        return v
    case vartype.Float64:
        var v *float64
        return v
    case vartype.Date:
        var v *time.Time
        return v
    default:
        return nil
    }
}
```

---

### Path Validator (path param parsing & validation)

```go
// File: internal/integration/entrypoint/middleware/path_validator.go
package middleware

import (
    "github.com/google/uuid"

    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/enums"
    "myproject/internal/integration/entrypoint/enums/vartype"
    "myproject/pkg/errs"
)

type pathValidator struct{}

type pathValidatorHandler struct {
    variableType enums.VarType
    name         string
    errorCode    string
}

func PathValidator() adapter.PathValidator {
    return &pathValidator{}
}

func (p *pathValidator) Validate(errorCode string, variable enums.VarType, name string) adapter.Middleware {
    return &pathValidatorHandler{errorCode: errorCode, variableType: variable, name: name}
}

func (p *pathValidatorHandler) Handle(ctx adapter.MiddlewareContext) error {
    value := ctx.PathParam(p.name)
    if p.variableType == vartype.UUID {
        if _, err := uuid.Parse(value); err != nil {
            return errs.BadRequestError("invalid path variable "+p.name, p.errorCode, errs.ErrorDetails{Attribute: p.name, Messages: []string{"must be a valid UUID"}})
        }
    }
    ctx.Locals(p.name, value)
    return ctx.Next()
}
```

The path value is stored as a plain `string` (route handlers read `ctx.Locals("id").(string)`). To validate another
`vartype`, add its check before `ctx.Locals`.

---

### Form Validator (form param parsing)

```go
// File: internal/integration/entrypoint/middleware/form_validator.go
package middleware

import (
    "encoding/json"
    "errors"
    "reflect"
    "strconv"
    "strings"

    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/enums"
    "myproject/internal/integration/entrypoint/enums/vartype"
)

type formValidator struct{}

type formValidatorHandler struct {
    defaultVal   any
    variableType enums.VarType
    name         string
    errorCode    string
}

func FormValidator() adapter.FormValidator {
    return &formValidator{}
}

func (f *formValidator) Validate(errorCode string, variable enums.VarType, name string, defaultValOpt ...any) adapter.Middleware {
    var defaultVal any
    if len(defaultValOpt) > 0 {
        defaultVal = defaultValOpt[0]
    }

    return &formValidatorHandler{
        errorCode:    errorCode,
        variableType: variable,
        name:         name,
        defaultVal:   defaultVal,
    }
}

func (f *formValidatorHandler) Handle(ctx adapter.MiddlewareContext) error {
    if f.name == "" {
        return ctx.Next()
    }

    formValue := ctx.FormParam(f.name)
    var entity any
    switch f.variableType {
    case vartype.CommaDelimitedStringArray:
        if formValue != "" {
            entity = strings.Split(formValue, ",")
        } else {
            entity = []string{}
        }
    case vartype.String:
        entity = formValue
    case vartype.Int:
        var err error
        entity, err = strconv.Atoi(formValue)
        if err != nil {
            entity = nil
        }
    case vartype.Bool:
        var err error
        entity, err = strconv.ParseBool(formValue)
        if err != nil {
            entity = nil
        }
    case vartype.Float64:
        var err error
        entity, err = strconv.ParseFloat(formValue, 64)
        if err != nil {
            entity = nil
        }
    default:
        err := json.Unmarshal([]byte(formValue), entity)
        if err != nil {
            entity = nil
        }
    }

    if entity == nil || reflect.ValueOf(entity).IsZero() {
        if f.defaultVal == nil {
            return errors.New("invalid form variable")
        } else {
            ctx.Locals(f.name, f.defaultVal)
        }
    } else {
        ctx.Locals(f.name, entity)
    }

    return ctx.Next()
}
```

---

### Authentication & Scope (JWT)

Authentication and the scope check are two middlewares. `NewAuthenticationMiddleware(listJwk)` is the `/v1` group middleware: it
validates the bearer token and stores the parsed token in the request context. `ScopeValidator()` is the
`adapter.ScopeValidator`: `Validate(scope, tags...)` returns a middleware that implements both `adapter.Middleware` and
`adapter.ScopeMiddleware` — it keeps the `dto.RouteRequirement{Scope, Tags}` built from its arguments, returns it from
`Requirement()` (so the binding can run the native `Route(requirement)` handlers right before it, Rule 8) and checks
the scope against the token authentication stored. Any replacement — including the `--auth none` pass-throughs
`NewOpenAuthenticationMiddleware()` and `OpenScopeValidator()` — keeps that contract.

```go
// File: internal/integration/entrypoint/middleware/authentication.go
package middleware

import (
    "context"
    "strings"
    "time"

    "<the JWT library>/jwk"
    "<the JWT library>/jws"
    "<the JWT library>/jwt"

    "myproject/internal/application/usecase"
    "myproject/internal/infra/properties"
    "myproject/internal/integration/adapter"
    "myproject/pkg/errs"
    "myproject/pkg/timeutils"
)

const acceptableClockSkew = 30 * time.Second

type tokenKey struct{}

type authenticationMiddleware struct {
    listJwk usecase.ListJwk
}

func NewAuthenticationMiddleware(listJwk usecase.ListJwk) adapter.Middleware {
    return &authenticationMiddleware{listJwk: listJwk}
}

func (a *authenticationMiddleware) Handle(ctx adapter.MiddlewareContext) error {
    rawToken, found := strings.CutPrefix(ctx.Get("Authorization"), "Bearer ")
    if !found || rawToken == "" {
        return errs.UnauthorizedError("missing bearer token", "AUT-01401")
    }
    keySet, err := a.keySetFor(ctx.Context(), rawToken)
    if err != nil {
        return err
    }
    token, err := jwt.Parse([]byte(rawToken), parseOptions(keySet)...)
    if err != nil {
        return errs.UnauthorizedError("invalid token", "AUT-02401")
    }
    ctx.SetContext(context.WithValue(ctx.Context(), tokenKey{}, token))
    return ctx.Next()
}

func (a *authenticationMiddleware) keySetFor(ctx context.Context, rawToken string) (jwk.Set, error) {
    keySet, err := a.loadKeySet(ctx, false)
    if err != nil {
        return nil, err
    }
    keyId := tokenKeyId(rawToken)
    if _, known := keySet.LookupKeyID(keyId); known || keyId == "" {
        return keySet, nil
    }
    return a.loadKeySet(ctx, true)
}

func (a *authenticationMiddleware) loadKeySet(ctx context.Context, refresh bool) (jwk.Set, error) {
    raw, err := a.listJwk.ListJwk(ctx, refresh)
    if err != nil {
        return nil, err
    }
    keySet, err := jwk.Parse(raw)
    if err != nil {
        return nil, errs.ServerError("invalid key set", "AUT-04503", 503)
    }
    return keySet, nil
}

func tokenKeyId(rawToken string) string {
    message, err := jws.Parse([]byte(rawToken))
    if err != nil || len(message.Signatures()) == 0 {
        return ""
    }
    return message.Signatures()[0].ProtectedHeaders().KeyID()
}

func parseOptions(keySet jwk.Set) []jwt.ParseOption {
    options := []jwt.ParseOption{
        jwt.WithKeySet(keySet),
        jwt.WithValidate(true),
        jwt.WithAcceptableSkew(acceptableClockSkew),
        jwt.WithClock(jwt.ClockFunc(timeutils.Now)),
    }
    if issuer := properties.Properties().Auth.Issuer; issuer != "" {
        options = append(options, jwt.WithIssuer(issuer))
    }
    if audience := properties.Properties().Auth.Audience; audience != "" {
        options = append(options, jwt.WithAudience(audience))
    }
    return options
}
```

```go
// File: internal/integration/entrypoint/middleware/scope_validator.go
package middleware

import (
    "slices"
    "strings"

    "<the JWT library>/jwt"

    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/dto"
    "myproject/pkg/errs"
)

type scopeValidator struct{}

type scopeValidatorHandler struct {
    requirement dto.RouteRequirement
}

func ScopeValidator() adapter.ScopeValidator {
    return &scopeValidator{}
}

func (s *scopeValidator) Validate(scope string, tags ...string) adapter.Middleware {
    return &scopeValidatorHandler{requirement: dto.RouteRequirement{Scope: scope, Tags: tags}}
}

func (s *scopeValidatorHandler) Requirement() dto.RouteRequirement {
    return s.requirement
}

func (s *scopeValidatorHandler) Handle(ctx adapter.MiddlewareContext) error {
    token, authenticated := ctx.Context().Value(tokenKey{}).(jwt.Token)
    if !authenticated || !hasScope(token, s.requirement.Scope) {
        return errs.ForbiddenError("missing scope "+s.requirement.Scope, "AUT-03403")
    }
    return ctx.Next()
}

func hasScope(token jwt.Token, scope string) bool {
    claim, found := token.Get("scope")
    if !found {
        return false
    }
    scopes, isString := claim.(string)
    return isString && slices.Contains(strings.Fields(scopes), scope)
}
```

---

## Code Examples

### Example 1 — Routers (the integration router declares the groups, the Fiber router binds)

```go
// File: internal/integration/entrypoint/route/router.go
package route

import "myproject/internal/integration/adapter"

type router struct {
    health         Routes
    item           Routes
    itemInternal   Routes
    trace          adapter.Middleware
    errorHandler   adapter.Middleware
    authentication adapter.Middleware
    apiKey         adapter.Middleware
}

func Router(
    health Routes,
    item Routes,
    itemInternal Routes,
    trace adapter.Middleware,
    errorHandler adapter.Middleware,
    authentication adapter.Middleware,
    apiKey adapter.Middleware,
) Routes {
    return &router{
        health:         health,
        item:           item,
        itemInternal:   itemInternal,
        trace:          trace,
        errorHandler:   errorHandler,
        authentication: authentication,
        apiKey:         apiKey,
    }
}

func (r *router) Register(app adapter.Router) {
    r.health.Register(app)

    v1 := app.Group("/v1", r.trace, r.errorHandler, r.authentication)
    r.item.Register(v1)

    internal := app.Group("/internal/v1", r.trace, r.errorHandler, r.apiKey)
    r.itemInternal.Register(internal)
}
```

```go
// File: internal/infra/server/router/router.go
package router

import (
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/recover"

    "myproject/internal/infra/server/middleware"
    "myproject/internal/integration/adapter"
    integrationMiddleware "myproject/internal/integration/entrypoint/middleware"
    "myproject/internal/integration/entrypoint/route"
)

type router struct {
    routes route.Routes
    native NativeHttp
}

func FiberRouter(
    routes route.Routes,
    native NativeHttp,
) *router {
    return &router{
        routes: routes,
        native: native,
    }
}

func (r *router) Route() *fiber.App {
    app := fiber.New(fiber.Config{DisableStartupMessage: true, ErrorHandler: middleware.UnhandledErrors})
    app.Use(recover.New())
    if r.native.Engine != nil {
        r.native.Engine(app)
    }
    for _, handler := range r.native.Global {
        app.Use(handler)
    }
    app.Use(middleware.FiberMiddleware(integrationMiddleware.NewCorsMiddleware()))

    r.routes.Register(r.bind(app))
    return app
}

func (r *router) bind(app fiber.Router) adapter.Router {
    return &fiberRoutes{
        router: app,
        native: r.native.Route,
        groups: map[string][]fiber.Handler{
            "/v1":          r.native.Authenticated,
            "/internal/v1": r.native.Internal,
        },
    }
}
```

The Fiber router only builds the engine (recovery, native `Engine`, native `Global`, CORS) and calls `Register` once
on the bound app; it receives neither the group middlewares nor any validator, and `bind` attaches the native
`Authenticated` / `Internal` lists to their groups. `fiberRoutes` (Rule 4) completes the
binding. With a worker entrypoint, `FiberRouter` also takes a `servesApi bool` and `Route()` registers through
`publicOnlyRoutes` when it is false (Rule 9).

---

### Example 2 — Route declarations of a controller

```go
// File: internal/integration/entrypoint/route/item.go
package route

import (
    "net/http"

    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/dto"
    "myproject/internal/integration/entrypoint/enums/vartype"
)

const (
    scopeItemsRead  = "items:read"
    scopeItemsWrite = "items:write"
)

type item struct {
    controller adapter.ItemController
    scope      adapter.ScopeValidator
    payload    adapter.PayloadValidator
    path       adapter.PathValidator
}

func Item(controller adapter.ItemController, scope adapter.ScopeValidator, payload adapter.PayloadValidator, path adapter.PathValidator) Routes {
    return &item{controller: controller, scope: scope, payload: payload, path: path}
}

func (i *item) Register(v1 adapter.Router) {
    items := v1.Group("/items")

    items.Post("").
        WithMiddlewares(i.scope.Validate(scopeItemsWrite), i.payload.Validate("ITM-01400", dto.CreateItem{})).
        Handle(func(ctx adapter.MiddlewareContext) error {
            response, err := i.controller.Create(ctx.Context(), *ctx.Locals("CreateItem").(*dto.CreateItem))
            if err != nil {
                return err
            }
            return ctx.Status(http.StatusCreated).JSON(response)
        })

    items.Get("").
        WithMiddlewares(i.scope.Validate(scopeItemsRead)).
        Handle(func(ctx adapter.MiddlewareContext) error {
            response, err := i.controller.List(ctx.Context())
            if err != nil {
                return err
            }
            return ctx.Status(http.StatusOK).JSON(response)
        })

    items.Get("/:id").
        WithMiddlewares(i.scope.Validate(scopeItemsRead), i.path.Validate("ITM-02400", vartype.UUID, "id")).
        Handle(func(ctx adapter.MiddlewareContext) error {
            return getItem(ctx, i.controller)
        })

    items.Put("/:id").
        WithMiddlewares(
            i.scope.Validate(scopeItemsWrite),
            i.path.Validate("ITM-03400", vartype.UUID, "id"),
            i.payload.Validate("ITM-04400", dto.UpdateItem{}),
        ).
        Handle(func(ctx adapter.MiddlewareContext) error {
            response, err := i.controller.Update(ctx.Context(), ctx.Locals("id").(string), *ctx.Locals("UpdateItem").(*dto.UpdateItem))
            if err != nil {
                return err
            }
            return ctx.Status(http.StatusOK).JSON(response)
        })

    items.Delete("/:id").
        WithMiddlewares(i.scope.Validate(scopeItemsWrite, "step-up"), i.path.Validate("ITM-05400", vartype.UUID, "id")).
        Handle(func(ctx adapter.MiddlewareContext) error {
            if err := i.controller.Delete(ctx.Context(), ctx.Locals("id").(string)); err != nil {
                return err
            }
            return ctx.SendStatus(http.StatusNoContent)
        })
}

func getItem(ctx adapter.MiddlewareContext, controller adapter.ItemController) error {
    response, err := controller.Get(ctx.Context(), ctx.Locals("id").(string))
    if err != nil {
        return err
    }
    return ctx.Status(http.StatusOK).JSON(response)
}
```

The same controller's internal routes are a separate declaration, registered on the `/internal/v1` group:

```go
// File: internal/integration/entrypoint/route/item_internal.go
package route

import (
    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/enums/vartype"
)

type itemInternal struct {
    controller adapter.ItemController
    path       adapter.PathValidator
}

func ItemInternal(controller adapter.ItemController, path adapter.PathValidator) Routes {
    return &itemInternal{controller: controller, path: path}
}

func (i *itemInternal) Register(internal adapter.Router) {
    items := internal.Group("/items")

    items.Get("/:id").
        WithMiddlewares(i.path.Validate("ITM-06400", vartype.UUID, "id")).
        Handle(func(ctx adapter.MiddlewareContext) error {
            return getItem(ctx, i.controller)
        })
}
```

`getItem(ctx, controller)` is the handler logic shared by the `/v1` and the internal `GET /:id` — declared once, called
from each declaration's `Handle` closure. The sub-groups' root paths are `""`, the scope middleware is always the first middleware
of a `/v1` route, and the internal route takes none.

---

### Example 3 — Health route declaration

```go
// File: internal/integration/entrypoint/route/health.go
package route

import (
    "net/http"

    "myproject/internal/integration/adapter"
)

type health struct {
    controller adapter.HealthController
}

func Health(controller adapter.HealthController) Routes {
    return &health{controller: controller}
}

func (h *health) Register(app adapter.Router) {
    app.Get("/health").Handle(func(ctx adapter.MiddlewareContext) error {
        return ctx.Status(http.StatusOK).JSON(h.controller.Check(ctx.Context()))
    })
}
```

The health route is registered on the app itself, outside `/v1`: it skips trace, error handling, authentication and
the scope check. It calls `adapter.HealthController.Check(ctx)` like any other controller; `Check` cannot fail, so it
returns no error.

---

### Example 4 — Dependency wiring & server start

The router is built once by the infra dependency factory: `GetApp()` builds the integration router with
`route.Router(...)` — every declaration (`route.Health(...)`, `route.Item(...)`, `route.ItemInternal(...)`) from the
entrypoint getters, then the group middlewares in pipeline order: trace, error handler, authentication from
`entrypoint.GetAuthentication()` and the API-key check from `entrypoint.GetInternalAuthentication()`. The item
declaration receives the scope validator from `entrypoint.GetScopeValidator()` with the other validators. The native
lists go to the Fiber router only, as `GetNativeHttp()`.

```go
// File: internal/infra/dependency/server/router.go
package server

import (
    "sync"

    "github.com/gofiber/fiber/v2"

    "myproject/internal/infra/dependency/entrypoint"
    "myproject/internal/infra/server/router"
    "myproject/internal/integration/entrypoint/middleware"
    "myproject/internal/integration/entrypoint/route"
)

var appOnce sync.Once
var appInstance *fiber.App

func GetApp() *fiber.App {
    if appInstance == nil {
        appOnce.Do(func() {
            appInstance = router.FiberRouter(
                route.Router(
                    route.Health(entrypoint.GetHealthController()),
                    route.Item(
                        entrypoint.GetItemController(),
                        entrypoint.GetScopeValidator(),
                        entrypoint.GetPayloadValidator(),
                        entrypoint.GetPathValidator(),
                    ),
                    route.ItemInternal(entrypoint.GetItemController(), entrypoint.GetPathValidator()),
                    middleware.NewTraceMiddleware(),
                    middleware.NewErrorHandlerMiddleware(entrypoint.GetErrorHandler()),
                    entrypoint.GetAuthentication(),
                    entrypoint.GetInternalAuthentication(),
                ),
                GetNativeHttp(),
            ).Route()
        })
    }
    return appInstance
}
```

With a worker entrypoint the call gains a last argument,
`properties.Properties().Application.RunMode != worker.ModeWorker` (the `servesApi` flag).

The native lists are built in their own getter — the only file a team edits to attach native Fiber handlers. With
telemetry enabled the default `Engine` installs the telemetry middleware; without it, `Engine` is
`func(*fiber.App) {}`. `SetNativeHttp` is the test hook: it assigns the received value and never builds.

```go
// File: internal/infra/dependency/server/http_native.go
package server

import (
    "sync"

    "github.com/gofiber/fiber/v2"

    "myproject/internal/infra/server/middleware"
    "myproject/internal/infra/server/router"
    "myproject/internal/integration/entrypoint/dto"
)

var nativeHttpOnce sync.Once
var nativeHttpInstance *router.NativeHttp

// GetNativeHttp builds the framework-native HTTP pieces. Edit only this body to attach your own.
func GetNativeHttp() router.NativeHttp {
    if nativeHttpInstance == nil {
        nativeHttpOnce.Do(func() {
            nativeHttpInstance = &router.NativeHttp{
                Engine:        func(app *fiber.App) { app.Use(middleware.FiberTelemetry()) },
                Global:        nil,
                Authenticated: nil,
                Internal:      nil,
                Route:         func(dto.RouteRequirement) []fiber.Handler { return nil },
            }
        })
    }
    return *nativeHttpInstance
}

func SetNativeHttp(native router.NativeHttp) {
    nativeHttpOnce.Do(func() {})
    nativeHttpInstance = &native
}
```

The application starts the Fiber app:

```go
// File: internal/infra/application.go
package application

import (
    "context"

    "myproject/internal/infra/dependency/server"
    "myproject/internal/infra/properties"
    "myproject/pkg/logger"
)

func Start() error {
    ctx := context.Background()
    port := properties.Properties().Application.Port
    logger.Info(ctx, "Starting application", map[string]any{"port": port})
    return server.GetApp().Listen(":" + port)
}
```

---

## Architecture Diagram

```
┌──────────────────────────────────────────────────────────┐
│ Infrastructure Layer (infra/server/)                      │
│                                                           │
│  router/          → builds the engine, binds the app as   │
│                     adapter.Router (fiberRoutes)          │
│  context/fiber.go → Wraps fiber.Ctx → MiddlewareContext   │
│  middleware/      → FiberMiddleware(), UnhandledErrors()  │
│                                                           │
│  ⬇ depends on (via FiberMiddleware adapter)               │
├──────────────────────────────────────────────────────────┤
│ Integration Layer (integration/entrypoint/)               │
│                                                           │
│  adapter/          → Middleware, MiddlewareContext,       │
│                      Router and validator interfaces      │
│  route/             → router.go (groups) + Register per   │
│                       declaration                         │
│  middleware/        → Authentication, Scope, CORS, etc.   │
│  validator/         → Custom validation rules             │
│  controller/        → Business endpoint handlers          │
│                                                           │
│  ⬇ depends on (via application adapters)                  │
├──────────────────────────────────────────────────────────┤
│ Application Layer                                         │
│  Service → UseCase → Domain                               │
└──────────────────────────────────────────────────────────┘

Key: Integration layer has ZERO framework imports.
     Only infra layer imports the HTTP framework.
```

---

## Anti-Patterns

### Anti-Pattern 1 — Framework types in integration layer (FORBIDDEN)

```go
// BAD — middleware importing Fiber
import "github.com/gofiber/fiber/v2"

func (m *corsMiddleware) Handle(c *fiber.Ctx) error { ... }

// GOOD — uses framework-agnostic MiddlewareContext
func (m *corsMiddleware) Handle(ctx adapter.MiddlewareContext) error { ... }
```

---

### Anti-Pattern 2 — Routes declared in framework code (FORBIDDEN)

```go
// BAD — the route contract lives in the router, written against Fiber, one file per controller
func (r *router) registerItemRoutes(v1 fiber.Router) { ... }

// GOOD — declared once, framework-free, in internal/integration/entrypoint/route/item.go;
// the Fiber router only binds the app and calls Register on the integration router
func (i *item) Register(v1 adapter.Router) { ... }
```

---

### Anti-Pattern 3 — Validation in handler instead of middleware chain (FORBIDDEN)

```go
// BAD — inline parsing and validation in the handler
items.Post("/", func(c *fiber.Ctx) error {
    var request dto.CreateItem
    if err := c.BodyParser(&request); err != nil {
        return err
    }
    if err := validate.Struct(&request); err != nil {
        return err
    }
    ...
})

// GOOD — validation as a middleware before the handler; the handler reads the already-validated DTO
items.Post("").
    WithMiddlewares(i.scope.Validate(scopeItemsWrite), i.payload.Validate("ITM-01400", dto.CreateItem{})).
    Handle(func(ctx adapter.MiddlewareContext) error {
        response, err := i.controller.Create(ctx.Context(), *ctx.Locals("CreateItem").(*dto.CreateItem))
        if err != nil {
            return err
        }
        return ctx.Status(http.StatusCreated).JSON(response)
    })
```

---

### Anti-Pattern 4 — Controllers importing Fiber (FORBIDDEN)

```go
// BAD — controller depends on framework
import "github.com/gofiber/fiber/v2"

func (c *itemController) Create(ctx *fiber.Ctx) error { ... }

// GOOD — controller uses context.Context, receives DTOs
func (c *itemController) Create(ctx context.Context, request dto.CreateItem) (*dto.Item, error) { ... }
```

---

### Anti-Pattern 5 — Scope or validations as route fields / a requirement struct instead of middleware arguments (FORBIDDEN)

```go
// BAD — a field struct per route; the requirement and the validations are data the router reassembles into a chain
type itemRoute struct {
    method      string
    path        string
    scope       dto.RouteRequirement
    validations []adapter.Middleware
    handle      adapter.Middleware
}

// GOOD — the scope check and validations are middleware arguments, in run order, handler last
items.Delete("/:id").
    WithMiddlewares(i.scope.Validate(scopeItemsWrite, "step-up"), i.path.Validate("ITM-05400", vartype.UUID, "id")).
    Handle(func(ctx adapter.MiddlewareContext) error {
        if err := i.controller.Delete(ctx.Context(), ctx.Locals("id").(string)); err != nil {
            return err
        }
        return ctx.SendStatus(http.StatusNoContent)
    })
```

The binding recovers the requirement from the middleware itself (`adapter.ScopeMiddleware.Requirement()`), so no route
ever carries it as a separate value.

---

### Anti-Pattern 6 — Registering a route without `Handle` (FORBIDDEN)

```go
// BAD — no handler: the builder is discarded and nothing is registered
items.Get("/:id").
    WithMiddlewares(i.scope.Validate(scopeItemsRead), i.path.Validate("ITM-02400", vartype.UUID, "id"))

// GOOD — Handle is the call that registers the route, with its handler last
items.Get("/:id").
    WithMiddlewares(i.scope.Validate(scopeItemsRead), i.path.Validate("ITM-02400", vartype.UUID, "id")).
    Handle(func(ctx adapter.MiddlewareContext) error {
        return getItem(ctx, i.controller)
    })
```

---

## Quick Reference Checklist

When creating or reviewing router infrastructure, verify every item:

- [ ] Framework context wrapped in custom context implementing `adapter.MiddlewareContext`
- [ ] `FiberMiddleware()` adapter converts `adapter.Middleware` → `fiber.Handler`
- [ ] Integration layer has ZERO framework imports (no HTTP framework packages)
- [ ] Routes declared in `internal/integration/entrypoint/route/`, one declaration per controller area (struct + constructor returning `Routes` + `Register(router adapter.Router)` receiving only the router it lives on + one inline `Handle(func(ctx adapter.MiddlewareContext) error { ... })` closure per route), no framework import
- [ ] Groups and their middlewares declared by the integration router (`route/router.go`, `func (r *router) Register(app adapter.Router)`): health on the app, `/v1` (trace, error handler, authentication), `/internal/v1` (trace, error handler, API key); no native handlers in it
- [ ] Declarations read group → verb → path → `WithMiddlewares(...)` in run order → `Handle(handler)`; every route ends with `Handle`; a sub-group's root path is `""`, never `"/"`
- [ ] Fiber router only builds the engine (recovery, `Engine`, `Global`, CORS) and calls `r.routes.Register(...)` with the bound `adapter.Router` (`r.bind(app)` when the worker also binds public-only routes, the literal otherwise) — no route or group code in infra
- [ ] `fiberRoutes` / `fiberRoute` implement `adapter.Router` / `adapter.Route`; `bind` keys the native `Authenticated` / `Internal` lists by `/v1` / `/internal/v1` and `Group` appends them after the group's middlewares (child routers get none); `handlers` inserts `Route(requirement)` before every `adapter.ScopeMiddleware`
- [ ] In worker-only mode the routes register through `publicOnlyRoutes` and the `RTE-01404` catch-all is installed after `Register`
- [ ] Token validation is the `/v1` group authentication middleware; `/v1` routes pass `i.scope.Validate(scope[, tags...])` as their first middleware; public and internal routes take none
- [ ] Validation via middlewares built from injected validators (payload, path; query once a route needs it), passed before the handler
- [ ] Route handlers are inline closures (architecture principle 12); handler logic shared by two declarations is one function (`getItem(ctx, controller)`) called from each declaration's closure
- [ ] Validated data accessed via `ctx.Locals()` in route handlers
- [ ] Custom middlewares live in `integration/entrypoint/middleware/`
- [ ] Validator adapter interfaces live in `integration/adapter/` (the implementing layer)
- [ ] Error codes passed to validators for consistent error responses
- [ ] Native HTTP order: recovery → `Engine` → `Global` → unhandled errors (app error handler) → CORS → trace → error handler → authentication + `Authenticated` / API-key check + `Internal` → `Route(requirement)` → scope → validation → handler
- [ ] Native Fiber handlers attached only in `GetNativeHttp()` (`internal/infra/dependency/server/http_native.go`), never by editing the router
- [ ] Error handler and `UnhandledErrors` never overwrite a response already written (`ctx.Written()`)
- [ ] Follows the comments skill — no inline comments, no unnecessary Go doc comments (see comments.md)
