---
name: REST Router & Server (Clean Architecture)
description: This skill should be used when the user asks to "create a router", "add REST routes", "create an HTTP server", "add an endpoint", "create middleware", "create a context wrapper", "add route validation", or mentions anything about routers, HTTP servers, or gin setup in the internal/infra/server/ package.
version: 1.0.0
---

# REST Router & Server — Golang Clean Architecture

The REST router lives in the infrastructure layer and is responsible for framework-specific HTTP handling. Following Clean Architecture, the framework is fully decoupled from the integration layer through a custom context abstraction and middleware adapter pattern. If the framework is swapped, only the infra layer changes — the integration layer remains untouched.

**Framework choice:** Any HTTP framework can be used. The examples below use gin, but the pattern is identical for any framework — only the `infra/server/context/` and `infra/server/middleware/` wrappers change. The integration layer is always framework-free.

---

## Core Rules

### Rule 1: Location & Structure

The router and server infrastructure MUST live in `internal/infra/server/` organized by concern.

```
internal/
└── infra/
    └── server/
        ├── context/                    ← Framework context wrapper (swap point)
        │   └── gin.go                  ← Replace with <framework>.go for another framework
        ├── middleware/                 ← Framework middleware adapter (swap point)
        │   └── gin_middleware.go       ← GinMiddleware, GinHandler, UnhandledErrors
        └── router/                     ← Engine + binding of the integration router (Rule 4)
            ├── gin_routes.go           ← ginRoutes (adapter.Router) and ginRoute (adapter.Route) over gin.IRouter
            ├── public_only_routes.go   ← publicOnlyRoutes: registers only public routes (worker entrypoint only)
            ├── native_http.go          ← NativeHttp: framework-native handler lists (Rule 8)
            └── router.go               ← Engine setup, then routes.Register(r.bind(app))
```

The native handler lists are built in the dependency factory, the only file a team edits to attach native gin
handlers:

```
internal/infra/dependency/server/
├── http_native.go                      ← GetNativeHttp() / SetNativeHttp()
└── router.go                           ← GetApp(): builds the integration router and the gin router
```

Routes — and the groups they live in — are declared outside the framework, in the integration layer (Rule 4), against
the neutral `adapter.Router` port:

```
internal/integration/
├── adapter/router.go                   ← Handler, Router (Group, Get, Post, Put, Patch, Delete), Route (WithMiddlewares, Handle)
└── entrypoint/route/
    ├── route.go                        ← Routes: Register(router adapter.Router)
    ├── router.go                       ← Router(...) Routes: the groups, their middlewares and the declarations on each
    ├── item.go                         ← Item(controller, scope, payload, path) Routes — registered on /v1
    ├── item_internal.go                ← ItemInternal(controller, path) Routes — registered on /internal/v1
    └── health.go                       ← Health(controller) Routes — registered on the app root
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

**Framework context wrapper** (gin example — replace with another framework's wrapper as needed) — `internal/infra/server/context/gin.go`:
```go
package context

import (
    "bytes"
    "context"
    "io"
    "net/http"

    "github.com/gin-gonic/gin"

    "myproject/internal/integration/adapter"
)

type ginCtx struct {
    ctx    *gin.Context
    status int
}

func Gin(ctx *gin.Context) adapter.MiddlewareContext {
    return &ginCtx{ctx: ctx, status: http.StatusOK}
}

func (g *ginCtx) Get(key string, defaultValue ...string) string {
    if value := g.ctx.GetHeader(key); value != "" {
        return value
    }
    if len(defaultValue) > 0 {
        return defaultValue[0]
    }
    return ""
}

func (g *ginCtx) Locals(key any, value ...any) any {
    if len(value) > 0 {
        g.ctx.Set(key, value[0])
        return value[0]
    }
    stored, _ := g.ctx.Get(key)
    return stored
}

func (g *ginCtx) Next() error {
    pending := len(g.ctx.Errors)
    g.ctx.Next()
    if len(g.ctx.Errors) == pending {
        return nil
    }
    err := g.ctx.Errors.Last().Err
    g.ctx.Errors = g.ctx.Errors[:pending]
    return err
}

func (g *ginCtx) Status(status int) adapter.MiddlewareContext {
    g.status = status
    return g
}

func (g *ginCtx) JSON(data any, cType ...string) error {
    if len(cType) > 0 {
        g.ctx.Header("Content-Type", cType[0])
    }
    g.ctx.AbortWithStatusJSON(g.status, data)
    return nil
}

func (g *ginCtx) Context() context.Context        { return g.ctx.Request.Context() }
func (g *ginCtx) SetContext(ctx context.Context)  { g.ctx.Request = g.ctx.Request.WithContext(ctx) }
func (g *ginCtx) PathParam(s string) string       { return g.ctx.Param(s) }
func (g *ginCtx) Set(header string, value string) { g.ctx.Header(header, value) }

func (g *ginCtx) Body() []byte {
    body, err := io.ReadAll(g.ctx.Request.Body)
    if err != nil {
        return nil
    }
    g.ctx.Request.Body = io.NopCloser(bytes.NewReader(body))
    return body
}

func (g *ginCtx) Method(override ...string) string {
    if len(override) > 0 {
        g.ctx.Request.Method = override[0]
    }
    return g.ctx.Request.Method
}

func (g *ginCtx) Written() bool {
    return g.ctx.Writer.Written()
}

func (g *ginCtx) SendStatus(status int) error {
    g.ctx.AbortWithStatus(status)
    return nil
}
```

How the wrapper maps the contract onto `*gin.Context`:

- **`Next()` returns only the errors raised further down the chain.** gin's own `c.Next()` returns nothing; errors travel in `c.Errors`. The wrapper remembers how many errors were already recorded, runs the rest of the chain, and returns the newest error only if one was added downstream — then removes it from `c.Errors`, so the caller now owns it (see Rule 3, *Error flow*).
- **`Status()` stores the status; `JSON()` writes it.** gin sets the status at write time (`c.JSON(status, body)`), so `ctx.Status(code).JSON(body)` keeps the chained shape. `SendStatus()` writes a body-less status and aborts the chain.
- **`Context()` / `SetContext()` use `c.Request.Context()`**, so values stored by a middleware (the correlation id from the trace middleware) reach every handler that reads `c.Request.Context()`.
- **`Body()` restores the request body** after reading it, so the body can be read more than once along the chain.
- **`Locals()` maps to `c.Set` / `c.Get`.** A value a native gin handler stores with `c.Set` is readable through
  `Locals(key)` (Rule 8, *Moving native locals into the request context*).
- **`Written()` reports `c.Writer.Written()`** — true once a response has been written (for example by a native handler
  that called `c.AbortWithStatusJSON`). The error handler uses it to never overwrite a written response.

The query and form validators below also read `Query` and `FormParam` (and file uploads `FormFile`). When a route first needs one of them, add the method to `MiddlewareContext` and delegate it in `ginCtx` to `c.Query`, `c.PostForm` and `c.FormFile`.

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

**gin middleware adapter** — `internal/infra/server/middleware/gin_middleware.go`:
```go
package middleware

import (
    "github.com/gin-gonic/gin"

    "myproject/internal/infra/server/context"
    "myproject/internal/integration/adapter"
)

func GinMiddleware(middleware adapter.Middleware) gin.HandlerFunc {
    return GinHandler(func(ginCtx *gin.Context) error {
        return middleware.Handle(context.Gin(ginCtx))
    })
}

func GinHandler(handler func(ginCtx *gin.Context) error) gin.HandlerFunc {
    return func(ginCtx *gin.Context) {
        if err := handler(ginCtx); err != nil {
            _ = ginCtx.Error(err)
            ginCtx.Abort()
        }
    }
}

func UnhandledErrors() gin.HandlerFunc {
    return func(ginCtx *gin.Context) {
        ginCtx.Next()
        if len(ginCtx.Errors) > 0 && !ginCtx.Writer.Written() {
            ginCtx.String(500, ginCtx.Errors.Last().Error())
        }
    }
}
```

All integration-layer middlewares (validators, authentication, scope, CORS, trace, error handler) implement `adapter.Middleware` and are converted to gin handlers via `GinMiddleware()`. Route handlers are neutral `adapter.Handler` functions (Rule 4), passed to the route builder's `Handle`, which appends them after the route's middlewares; they are converted with `GinMiddleware()` like any other middleware.

#### Error flow

The integration contract is error-returning: `Handle(ctx) error`, `ctx.Next() error`. gin handlers (`gin.HandlerFunc`) return nothing. The adapter rebuilds the error-returning chain on top of gin:

1. **Raising** — `GinHandler` runs a `func(*gin.Context) error`. A non-nil error is recorded with `c.Error(err)` and the chain is stopped with `c.Abort()`, so no later handler runs — exactly like returning an error from a handler stops the chain. `GinMiddleware` is `GinHandler` around `middleware.Handle(context.Gin(c))`, so middlewares and route handlers (both bound through `GinMiddleware`) raise errors the same way.
2. **Receiving** — a middleware calls `ctx.Next()`. `ginCtx.Next()` runs the rest of the chain and returns the error recorded downstream (if any), removing it from `c.Errors`. The middleware receives it as a plain return value, just as if the next handler had returned it.
3. **Propagating** — a middleware that returns the error from `ctx.Next()` (trace, CORS, validators) has it recorded again by its own `GinHandler`, so it keeps travelling up to the next `ctx.Next()` caller.
4. **Handling** — the error handler middleware calls `ctx.Next()`, gets the error and maps it with the `ErrorHandler` (which logs it). If `ctx.Written()` is true — a handler already wrote a response, then also recorded an error — it returns `nil` without writing; otherwise it writes `ctx.Status(code).JSON(dto)`. Because `ginCtx.Next()` already removed the error from `c.Errors`, a handled error never reaches anything above it.
5. **Unhandled** — an error that nothing handled (raised outside the `/v1` group, or above the error handler) stays in `c.Errors`. `UnhandledErrors()` sits near the top of the chain and, after everything ran, writes `500` with the error text if no response was written yet. It plays the role of the framework's default error handler; gin has none of its own.

Because the error handler only sees `adapter.MiddlewareContext`, the same integration code works unchanged on any framework whose adapter reproduces this flow.

---

### Rule 4: Routes Are Declared in the Integration Layer — the Router Only Binds Them

Every route — group, verb, path, the middlewares it runs (scope, path/query/payload validation) and the handler that
calls the controller — is declared **once**, framework-free, in `internal/integration/entrypoint/route/`. The groups
themselves, and the middlewares each group runs, are declared there too, in the integration router `route/router.go`.
A declaration reads top to bottom like the request it serves:
**group → verb → path → `WithMiddlewares(...)` in run order → `Handle(handler)`**. The router in
`internal/infra/server/router/` never declares a route or a group: it builds the gin engine, binds it to the neutral
`adapter.Router` port and calls `Register` on the integration router once. Switching the HTTP framework touches only
the router, the binding, the context wrapper and the middleware adapter.

```
internal/integration/
├── adapter/router.go                  ← Handler, Router, Route
└── entrypoint/route/
    ├── route.go                       ← Routes: Register(router adapter.Router)
    ├── router.go                      ← func Router(health, item, itemInternal, <group middlewares>) Routes
    ├── item.go                        ← func Item(controller, scope, payload, path) Routes
    ├── item_internal.go               ← func ItemInternal(controller, path) Routes
    ├── order.go                       ← func Order(controller, ...) Routes
    └── health.go                      ← func Health(controller) Routes

internal/infra/server/router/
├── router.go                          ← GinRouter(routes, native): engine, then routes.Register(r.bind(app))
├── gin_routes.go                      ← ginRoutes / ginRoute: adapter.Router and adapter.Route over gin.IRouter
├── public_only_routes.go              ← publicOnlyRoutes: registers only public routes (worker entrypoint only)
└── native_http.go                     ← NativeHttp struct (native handler lists)
```

**The neutral router port** — a router opens sub-groups with their own middlewares; each verb returns a `Route`
builder that collects middlewares and is registered only by `Handle`:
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

**A route is registered only by `Handle`** — the handler is mandatory. `items.Post("").WithMiddlewares(...)` without
`.Handle(...)` registers nothing.

**The declaration contract** — every declaration, and the integration router itself, implements `Routes`:
```go
// File: internal/integration/entrypoint/route/route.go
package route

import "myproject/internal/integration/adapter"

type Routes interface {
    Register(router adapter.Router)
}
```

**The integration router** — the only place that knows the groups. It registers the public declarations on the app
root, opens `/v1` and `/internal/v1` with their group middlewares in run order, and hands each declaration only the
router it lives on:
```go
// File: internal/integration/entrypoint/route/router.go
func (r *router) Register(app adapter.Router) {
    r.health.Register(app)

    v1 := app.Group("/v1", r.trace, r.errorHandler, r.authentication)
    r.item.Register(v1)

    internal := app.Group("/internal/v1", r.trace, r.errorHandler, r.apiKey)
    r.itemInternal.Register(internal)
}
```

- A declaration is a struct holding its dependencies (the controller and the validators it uses), a constructor
  returning `Routes`, and a `Register(<group> adapter.Router)` method naming the router it receives
  (`Register(v1 adapter.Router)`, `Register(internal adapter.Router)`) — never a framework type, never a group it
  does not live on. Routes of one controller that live on different groups are separate declarations (`item.go` on
  `/v1`, `item_internal.go` on `/internal/v1`).
- Open the resource sub-group (`items := v1.Group("/items")`), then one builder chain per route. Paths use `:param`
  syntax (`"/:id"`).
- **A sub-group's root path is `""`, never `"/"`**: under a gin group `"/"` registers `/v1/items/`, and `/v1/items`
  then answers `301` (`RedirectTrailingSlash`).
- **Authentication is a group middleware; the scope is a route middleware.** `/v1` runs the authentication middleware
  for every route; each route adds `i.scope.Validate(scope)` or `i.scope.Validate(scope, "step-up")` first in its
  `WithMiddlewares(...)`. Public and internal routes take no scope.
- **Route handlers are inline closures** inside `Handle(func(ctx adapter.MiddlewareContext) error { ... })`, never
  named methods passed by reference: a handler is called from exactly one place, so it is written inline at its
  caller (architecture principle 12) and the declaration reads top to bottom — group → verb → path → middlewares →
  handler body. A named function stays only when two or more routes share it: `getItem(ctx, controller)`, declared
  once and called from the closures of the `/v1` and the internal `GET /:id`.
- Handlers use only `adapter.MiddlewareContext`: read validated values with `ctx.Locals(...)`, pass `ctx.Context()` to
  the controller (it carries what `SetContext` stored, e.g. the correlation id), return controller errors unchanged
  (the error handler middleware maps them) and answer with `ctx.Status(status).JSON(body)` or `ctx.SendStatus(status)`.
- The path validator stores the parameter as a plain `string`: `ctx.Locals("id").(string)`.
- Scope constants and error codes live next to the routes that use them.

**Binding** — the infra router builds the engine (Rule 8) and binds it once; `ginRoutes` implements `adapter.Router`
over `gin.IRouter` and `ginRoute` implements the `adapter.Route` builder. `bind` hands the root `ginRoutes` the native
`Route` function and the native group lists keyed by top-level prefix (`"/v1"` → `NativeHttp.Authenticated`,
`"/internal/v1"` → `NativeHttp.Internal`). `Group` appends the matching native list **after** the group's converted
middlewares, so native group handlers run after authentication or the API-key check; child routers get no native
lists, so a nested `Group("/items")` never repeats them. `handlers` converts a list of middlewares in order and,
immediately before every middleware that implements `adapter.ScopeMiddleware` (an interface type assertion — no
reflection), inserts the native `Route(requirement)` handlers for that middleware's `Requirement()`. The integration
router never sees a native handler — `route/router.go` shows only what the app does:
```go
func (r *router) bind(app gin.IRouter) adapter.Router {
    return &ginRoutes{
        router: app,
        native: r.native.Route,
        groups: map[string][]gin.HandlerFunc{
            "/v1":          r.native.Authenticated,
            "/internal/v1": r.native.Internal,
        },
    }
}
```

```go
// File: internal/infra/server/router/gin_routes.go
package router

import (
    "slices"

    "github.com/gin-gonic/gin"

    "myproject/internal/infra/server/middleware"
    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/dto"
)

type ginRoutes struct {
    router gin.IRouter
    native func(requirement dto.RouteRequirement) []gin.HandlerFunc
    groups map[string][]gin.HandlerFunc // native group handlers, keyed by top-level group prefix
}

type ginRoute struct {
    routes      *ginRoutes
    register    func(path string, handlers ...gin.HandlerFunc) gin.IRoutes
    path        string
    middlewares []adapter.Middleware
}

func (g *ginRoutes) Group(prefix string, middlewares ...adapter.Middleware) adapter.Router {
    handlers := append(g.handlers(middlewares), g.groups[prefix]...)
    return &ginRoutes{router: g.router.Group(prefix, handlers...), native: g.native}
}

func (g *ginRoutes) Get(path string) adapter.Route {
    return &ginRoute{routes: g, register: g.router.GET, path: path}
}

func (g *ginRoutes) Post(path string) adapter.Route {
    return &ginRoute{routes: g, register: g.router.POST, path: path}
}

func (g *ginRoutes) Put(path string) adapter.Route {
    return &ginRoute{routes: g, register: g.router.PUT, path: path}
}

func (g *ginRoutes) Patch(path string) adapter.Route {
    return &ginRoute{routes: g, register: g.router.PATCH, path: path}
}

func (g *ginRoutes) Delete(path string) adapter.Route {
    return &ginRoute{routes: g, register: g.router.DELETE, path: path}
}

func (g *ginRoutes) handlers(middlewares []adapter.Middleware) []gin.HandlerFunc {
    handlers := make([]gin.HandlerFunc, 0, len(middlewares))
    for _, routeMiddleware := range middlewares {
        if scope, isScope := routeMiddleware.(adapter.ScopeMiddleware); isScope && g.native != nil {
            handlers = append(handlers, g.native(scope.Requirement())...)
        }
        handlers = append(handlers, middleware.GinMiddleware(routeMiddleware))
    }
    return handlers
}

func (r *ginRoute) WithMiddlewares(middlewares ...adapter.Middleware) adapter.Route {
    r.middlewares = append(r.middlewares, middlewares...)
    return r
}

func (r *ginRoute) Handle(handler adapter.Handler) {
    r.register(r.path, r.routes.handlers(append(slices.Clone(r.middlewares), handler))...)
}
```

With the worker entrypoint, a worker-only process serves no API: the router registers the integration router on
`publicOnlyRoutes{Router: r.bind(app)}` — public routes register normally, while every `Group(...)` returns
`discardedRoutes{}`, whose routes (`discardedRoute{}`) register nothing — and answers every other path with
`RTE-01404` from `app.NoRoute`:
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

Adding a controller's routes means adding `route/<name>.go`, a field and constructor parameter in `route/router.go`
registering it on its group, and passing it in `GetApp()` (Example 5) — the infra router does not change.

---

### Rule 5: Validation in Routes via Middleware Chain

Routes validate input with middlewares passed to `WithMiddlewares(...)`, built from the validators injected into the
route declaration. Validators parse and validate input and store the result in `ctx.Locals()` for the handler to use.

**Route chain** (the arguments, in run order): scope (authenticated routes only) → path/query validation → payload
validation, then the handler in `Handle`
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

A route that validates query parameters receives an `adapter.QueryValidator` (Rule 7) as a dependency of its route
declaration and passes `i.query.Validate("ITM-07400", vartype.Int, "page", 1)` in its `WithMiddlewares(...)`;
`GetApp()` passes `entrypoint.GetQueryValidator()`.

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
            ├── authentication.go    ← JWT validation; stores the parsed token in the request context (/v1 group)
            ├── scope_validator.go   ← Per-route scope check against the stored token
            ├── api_key.go           ← Internal API-key check (/internal/v1 group)
            ├── context_from_locals.go ← Copies native locals into the request context
            └── error_handler.go     ← Error formatting
```

With `--auth none`, `authentication.go` and `scope_validator.go` are replaced by the pass-throughs
`open_authentication.go` (`NewOpenAuthenticationMiddleware()`) and `open_scope_validator.go` (`OpenScopeValidator()`).

The infra layer converts them: `middleware.GinMiddleware(integrationMiddleware.NewCorsMiddleware())`

---

### Rule 7: Validator Adapter Interfaces Live in the Integration Layer

The validators (scope, payload, path, query, form, file type) are implemented in
`internal/integration/entrypoint/middleware/`, so their adapter interfaces live in `internal/integration/adapter/` —
the implementing layer owns the adapter (`adapters.md` Rule 2), and integration code never imports infrastructure
(`architecture.md` dependency rule). The neutral `Router`/`Route` ports (Rule 4) live there too, implemented in infra by
`ginRoutes`/`ginRoute`. The route declarations and the router in `infra/server/router/` depend on these integration
adapters.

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

The middleware returned by `ScopeValidator.Validate` also implements `adapter.ScopeMiddleware`: its `Requirement()`
returns the `dto.RouteRequirement{Scope, Tags}` it was built with, which is how the binding finds the requirement to
hand to the native `Route(requirement)` handlers (Rule 8). Authentication needs no adapter of its own: it is a plain
`adapter.Middleware` returned by `entrypoint.GetAuthentication()`.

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

Teams attach their own gin handlers (a header check, a request-id stamp, an authentication handler) through the
`router.NativeHttp` lists — never by editing the router. The struct lives in `internal/infra/server/router/native_http.go`:

```go
// File: internal/infra/server/router/native_http.go
package router

import (
    "github.com/gin-gonic/gin"

    "myproject/internal/integration/entrypoint/dto"
)

// NativeHttp holds framework-native handlers. Within each list, handlers run in slice order.
type NativeHttp struct {
    Engine        func(app *gin.Engine)                                    // applied once, right after recovery
    Route         func(requirement dto.RouteRequirement) []gin.HandlerFunc // each route with a scope check, right before it
    Global        []gin.HandlerFunc                                        // every route, including /health
    Authenticated []gin.HandlerFunc                                        // the /v1 group, after authentication
    Internal      []gin.HandlerFunc                                        // the /internal/v1 group, after the API-key check
}
```

A nil `Engine` or `Route` applies nothing; nil lists apply nothing. All of them are applied by the infra router and
its binding (`bind`, Rule 4) — the integration router in `route/router.go` never receives a native handler.
Everything runs in this order:

1. **Recovery** — `gin.RecoveryWithWriter(io.Discard)`.
2. **`Engine(app)`** — applied once on the `*gin.Engine`. With telemetry enabled the default `Engine` in `GetNativeHttp()`
   installs the telemetry middleware; otherwise it is a no-op.
3. **`Global`** — every route, including `/health`.
4. **Built-in global middleware** — `middleware.UnhandledErrors()` (answers `500` for errors nothing handled), then
   CORS (`middleware.GinMiddleware(integrationMiddleware.NewCorsMiddleware())`).
5. **Per group** — the group middlewares declared in `route/router.go` (trace, error handler, then the authentication
   middleware on `/v1` or the internal API-key check on `/internal/v1`), then the native group list the binding
   appends after them: `Authenticated` on `/v1`, `Internal` on `/internal/v1`. `/health` is in neither group.
6. **Per route** — the route's middlewares in the order passed to `WithMiddlewares(...)`, then the handler from
   `Handle`: for an authenticated route `Route(requirement)`, then the scope check, then path/query validation and
   payload validation. The binding (`ginRoutes.handlers`, Rule 4) inserts the `Route(requirement)` handlers immediately
   before every middleware that implements `adapter.ScopeMiddleware`, using its `Requirement()`; routes without a scope
   middleware (public, internal) get no `Route` handlers.

Within each list, handlers run in slice order.

#### Native handler rules

- **To reject, write the response** — `c.AbortWithStatusJSON(status, body)` or `c.AbortWithStatus(status)`.
- **A written response is never overwritten**, even if the handler also records an error with `c.Error(err)`: the
  error handler still maps (logs) the error, sees `ctx.Written()` and returns without writing; `UnhandledErrors()`
  skips a written response too.
- **An error without a written response is handled as before** — inside a group it is mapped by the error handler;
  elsewhere `UnhandledErrors()` answers `500`.
- **`Route(requirement)` handlers run after authentication and before the scope check**: on `/v1` the token has already
  been validated, so they can trust the identity; the route's scope has not been checked yet.

```go
func requireHeader(c *gin.Context) {
    if c.GetHeader("X-Example") == "" {
        c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "missing X-Example header"})
        return
    }
    c.Next()
}
```

#### Moving native locals into the request context

A value a native handler stores with `c.Set` is readable through `adapter.MiddlewareContext.Locals(key)`. To hand it to
controllers, place the neutral `NewContextFromLocalsMiddleware` right after the native handler, in the same native
list, wrapped for gin:

```go
Authenticated: []gin.HandlerFunc{
    stampCaller,
    middleware.GinMiddleware(integrationMiddleware.NewContextFromLocalsMiddleware("caller")),
},
```

`NewContextFromLocalsMiddleware(keys ...string)` copies each present local into the request context. Controllers read it
back with `middleware.LocalFromContext(ctx, "caller")` (the integration middleware package; `nil` when absent) — they
never import gin.

---

### Rule 9: Three Route Groups With Attachment Points

Every API exposes exactly three groups, declared in the integration router `route/router.go` (Rule 4), so a team can
plug in its own authentication — and its own native gin handlers — without touching the router, controllers, DTOs or
routes:

| Group | Prefix | Declared in `route/router.go` as | Authentication | Attachment point |
|---|---|---|---|---|
| public | none | `app` (the root router) | none | — (health checks, nothing that reads or writes data) |
| authenticated | `/v1` | `v1 := app.Group("/v1", ...)` | the group middleware from `entrypoint.GetAuthentication()`, plus a per-route `i.scope.Validate(scope)` from `entrypoint.GetScopeValidator()` | the getters: return your `adapter.Middleware` / `adapter.ScopeValidator` |
| internal | `/internal/v1` | `internal := app.Group("/internal/v1", ...)` | API-key header (`INTERNAL_API_KEY_HEADER` / `INTERNAL_API_KEY`), from `entrypoint.GetInternalAuthentication()` | the getter: return your `adapter.Middleware` |

Native gin handlers attach through the `router.NativeHttp` returned by `GetNativeHttp()` in
`internal/infra/dependency/server/http_native.go` — the only file a team edits for them (order in Rule 8):

| Attachment point | Applies to |
|---|---|
| `Engine` | the `*gin.Engine`, once, right after recovery |
| `Global` | every route, including `/health` |
| `Authenticated` | the `/v1` group, after trace, the error handler and authentication |
| `Internal` | the `/internal/v1` group, after trace, the error handler and the API-key check |
| `Route(requirement)` | each route with a scope middleware, right before it (after authentication) |

The infra router only builds the engine and binds it; the groups are opened by `route/router.go`:

```go
func (r *router) Route() http.Handler {
    gin.SetMode(gin.ReleaseMode)
    app := gin.New()
    app.HandleMethodNotAllowed = true
    app.Use(gin.RecoveryWithWriter(io.Discard))
    if r.native.Engine != nil {
        r.native.Engine(app)
    }
    app.Use(r.native.Global...)
    app.Use(middleware.UnhandledErrors())
    app.Use(middleware.GinMiddleware(integrationMiddleware.NewCorsMiddleware()))

    r.routes.Register(r.bind(app))
    return app
}
```

- **Authentication and scope are separate middlewares.** The `/v1` group middleware validates the token
  (`AUT-01401` missing bearer token, `AUT-02401` invalid token, `AUT-04503` invalid key set) and stores the parsed
  token in the request context. Each authenticated route passes its scope first in `WithMiddlewares(...)` —
  `i.scope.Validate(scopeItemsWrite)`, or `i.scope.Validate(scopeItemsWrite, "step-up")` with tags — which checks the
  stored token (`AUT-03403`). The scope middleware carries the `dto.RouteRequirement{Scope, Tags}`; the binding reads
  it through `adapter.ScopeMiddleware.Requirement()` and hands it to the native `Route(requirement)`. The default scope
  check enforces `Scope` and ignores `Tags`; a stricter middleware — or a native `Route` handler — reads `Tags` to
  enforce extra rules on specific routes. Internal and health routes take no scope. Never branch on tags in a
  controller.
- **Replacing authentication is a getter change.** The authentication middleware and the scope validator are each
  built in exactly one dependency getter, and the routes only see the adapter interfaces. With `--auth none` the
  getters return `middleware.NewOpenAuthenticationMiddleware()` and `middleware.OpenScopeValidator()`, pass-throughs documented as the slot
  to fill — `OpenScopeValidator()` still returns an `adapter.ScopeMiddleware`, so native `Route(requirement)` handlers keep
  firing (or attach a native authentication handler to `Authenticated`/`Route` in `GetNativeHttp()`); no route,
  controller or test changes when you fill it.
- **Adding platform middleware is a `GetNativeHttp()` change**, never a router edit: put the handler in the list that
  matches where it must run.
- **The internal key is compared in constant time** and an empty configured key rejects every call (secure default).
- Group middlewares (trace, error handler) apply to `/v1` and `/internal/v1` alike; the authentication or internal
  guard runs after them so its errors get the standard error DTO, and the native group list runs after the guard, so
  native group handlers can trust the identity.

## Pre-Built Validator Implementations

These validators are ready to copy into any new project. They live in `internal/integration/entrypoint/middleware/` and implement `adapter.Middleware`. A generated repo ships the payload and path validators; the query, form and file type validators are added when a route first needs them, together with their adapter interface, a validator dependency on the route declaration (Rule 5) and the `MiddlewareContext` methods they read (Rule 2).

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

### Authentication (JWT validation, `/v1` group middleware)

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

When the token's key id is unknown, the key set is reloaded once (`refresh = true`) before the token is rejected.

---

### Scope Validator (per-route scope check)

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

With `--auth none` the getters return the pass-throughs from `open_authentication.go` and `open_scope_validator.go` instead. `OpenScopeValidator()` still
keeps the requirement and returns it from `Requirement()`, so native `Route(requirement)` handlers keep firing and
filling the slot changes no route:

```go
// File: internal/integration/entrypoint/middleware/open_authentication.go
package middleware

import "myproject/internal/integration/adapter"

type openAuthenticationMiddleware struct{}

func NewOpenAuthenticationMiddleware() adapter.Middleware {
    return &openAuthenticationMiddleware{}
}

func (o *openAuthenticationMiddleware) Handle(ctx adapter.MiddlewareContext) error {
    return ctx.Next()
}
```

```go
// File: internal/integration/entrypoint/middleware/open_scope_validator.go
package middleware

import (
    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/dto"
)

type openScopeValidator struct{}

type openScopeValidatorHandler struct {
    requirement dto.RouteRequirement
}

func OpenScopeValidator() adapter.ScopeValidator {
    return &openScopeValidator{}
}

func (o *openScopeValidator) Validate(scope string, tags ...string) adapter.Middleware {
    return &openScopeValidatorHandler{requirement: dto.RouteRequirement{Scope: scope, Tags: tags}}
}

func (o *openScopeValidatorHandler) Requirement() dto.RouteRequirement {
    return o.requirement
}

func (o *openScopeValidatorHandler) Handle(ctx adapter.MiddlewareContext) error {
    return ctx.Next()
}
```

## Code Examples

### Example 1 — Main router file (engine and binding only)

```go
// File: internal/infra/server/router/router.go
package router

import (
    "io"
    "net/http"

    "github.com/gin-gonic/gin"

    "myproject/internal/infra/server/middleware"
    "myproject/internal/integration/adapter"
    integrationMiddleware "myproject/internal/integration/entrypoint/middleware"
    "myproject/internal/integration/entrypoint/route"
)

type router struct {
    routes route.Routes
    native NativeHttp
}

func GinRouter(
    routes route.Routes,
    native NativeHttp,
) *router {
    return &router{
        routes: routes,
        native: native,
    }
}

func (r *router) Route() http.Handler {
    gin.SetMode(gin.ReleaseMode)
    app := gin.New()
    app.HandleMethodNotAllowed = true
    app.Use(gin.RecoveryWithWriter(io.Discard))
    if r.native.Engine != nil {
        r.native.Engine(app)
    }
    app.Use(r.native.Global...)
    app.Use(middleware.UnhandledErrors())
    app.Use(middleware.GinMiddleware(integrationMiddleware.NewCorsMiddleware()))

    r.routes.Register(r.bind(app))
    return app
}

func (r *router) bind(app gin.IRouter) adapter.Router {
    return &ginRoutes{
        router: app,
        native: r.native.Route,
        groups: map[string][]gin.HandlerFunc{
            "/v1":          r.native.Authenticated,
            "/internal/v1": r.native.Internal,
        },
    }
}
```

The infra router knows no group, no route and no authentication: it builds the engine and registers the integration
router once on the bound app.

With the worker entrypoint, `GinRouter` also receives `servesApi bool`. When the process serves no API, `Route()`
registers the integration router on `publicOnlyRoutes` (Rule 4) and answers every other path with `RTE-01404`:
```go
    if !r.servesApi {
        r.routes.Register(publicOnlyRoutes{Router: r.bind(app)})
        app.NoRoute(func(c *gin.Context) {
            c.JSON(http.StatusNotFound, errs.NotFoundError("route not served in worker mode", "RTE-01404").ToDto(""))
        })
        return app
    }

    r.routes.Register(r.bind(app))
    return app
```

---

### Example 2 — The integration router (groups and their middlewares)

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

Groups and their middlewares are read here, top to bottom: `/v1` runs trace, the error handler and authentication;
`/internal/v1` runs trace, the error handler and the API-key check. Each declaration receives only the router it lives
on. Native group handlers are not listed here: the binding appends them after these middlewares (Rule 4).

---

### Example 3 — Route declarations of a controller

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

The collection routes use `""` as their path, so they answer `/v1/items` exactly. The internal routes of the same
controller are a separate declaration, registered on `/internal/v1`; it shares the handler through `getItem`:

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

---

### Example 4 — Health route declaration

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

The health route is registered on the app root by the integration router, outside `/v1`: it skips trace, error
handling, authentication and scope. It calls `adapter.HealthController.Check(ctx)` like any other controller; `Check`
cannot fail, so it returns no error.

---

### Example 5 — Dependency wiring & server start

The router is built once by the infra dependency factory: `GetApp()` builds the integration router `route.Router(...)`
from every declaration (`route.Health(...)`, `route.Item(...)`, `route.ItemInternal(...)`) and the group middlewares in
run order — trace, error handler, `entrypoint.GetAuthentication()` for `/v1` and
`entrypoint.GetInternalAuthentication()` for `/internal/v1` — and hands it to `router.GinRouter` with `GetNativeHttp()`,
whose lists the binding applies.

```go
// File: internal/infra/dependency/server/router.go
package server

import (
    "net/http"
    "sync"

    "myproject/internal/infra/dependency/entrypoint"
    "myproject/internal/infra/server/router"
    "myproject/internal/integration/entrypoint/middleware"
    "myproject/internal/integration/entrypoint/route"
)

var appOnce sync.Once
var appInstance http.Handler

func GetApp() http.Handler {
    if appInstance == nil {
        appOnce.Do(func() {
            appInstance = router.GinRouter(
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

With the worker entrypoint the factory passes one more argument after `GetNativeHttp()`:
`properties.Properties().Application.RunMode != worker.ModeWorker` (Example 1, `servesApi`).

The native lists are built in their own getter — the only file a team edits to attach native gin handlers. With
telemetry enabled the default `Engine` installs the telemetry middleware; without it, `Engine` is
`func(*gin.Engine) {}`. `SetNativeHttp` is the test hook: it assigns the received value and never builds.

```go
// File: internal/infra/dependency/server/http_native.go
package server

import (
    "sync"

    "github.com/gin-gonic/gin"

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
                Engine:        func(app *gin.Engine) { app.Use(middleware.GinTelemetry()) },
                Global:        nil,
                Authenticated: nil,
                Internal:      nil,
                Route:         func(dto.RouteRequirement) []gin.HandlerFunc { return nil },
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

The application serves the handler with the standard library server:

```go
// File: internal/infra/application.go
package application

import (
    "context"
    "net/http"
    "time"

    "myproject/internal/infra/dependency/server"
    "myproject/internal/infra/properties"
    "myproject/pkg/logger"
)

func Start() error {
    ctx := context.Background()
    port := properties.Properties().Application.Port
    logger.Info(ctx, "Starting application", map[string]any{"port": port})
    httpServer := &http.Server{Addr: ":" + port, Handler: server.GetApp(), ReadHeaderTimeout: 10 * time.Second}
    return httpServer.ListenAndServe()
}
```

Because `GetApp()` returns `http.Handler`, nothing outside `internal/infra/server/` and its factory knows gin is in use — tests can drive the handler with `httptest`.

---

## Architecture Diagram

```
┌──────────────────────────────────────────────────────────┐
│ Infrastructure Layer (infra/server/)                      │
│                                                           │
│  router/          → builds the engine, binds it with      │
│                     ginRoutes (adapter.Router) and calls  │
│                     Register on the integration router    │
│  context/gin.go   → Wraps gin.Context → MiddlewareContext │
│  middleware/      → GinMiddleware(), GinHandler(),        │
│                     UnhandledErrors()                     │
│                                                           │
│  ⬇ depends on (via GinMiddleware adapter)                 │
├──────────────────────────────────────────────────────────┤
│ Integration Layer (integration/entrypoint/)               │
│                                                           │
│  adapter/          → Middleware, MiddlewareContext,       │
│                      Router, Route and validator ports    │
│  route/             → Integration router (groups) and     │
│                       route declarations per controller   │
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
     Only infra layer imports gin.
```

---

## Anti-Patterns

### Anti-Pattern 1 — Framework types in integration layer (FORBIDDEN)

```go
// BAD — middleware importing gin
import "github.com/gin-gonic/gin"

func (m *corsMiddleware) Handle(c *gin.Context) error { ... }

// GOOD — uses framework-agnostic MiddlewareContext
func (m *corsMiddleware) Handle(ctx adapter.MiddlewareContext) error { ... }
```

---

### Anti-Pattern 2 — Routes or groups declared in framework code (FORBIDDEN)

```go
// BAD — the route contract and the groups live in the infra router, written against gin
func (r *router) registerItemRoutes(v1 *gin.RouterGroup) { ... }

// GOOD — groups declared once in internal/integration/entrypoint/route/router.go,
// routes in internal/integration/entrypoint/route/item.go, both against the neutral adapter.Router;
// the infra router only builds the engine and calls Register once
func (r *router) Register(app adapter.Router) { ... }
func (i *item) Register(v1 adapter.Router) { ... }
```

---

### Anti-Pattern 3 — Validation in handler instead of middleware chain (FORBIDDEN)

```go
// BAD — inline binding and validation in the handler
items.POST("", middleware.GinHandler(func(c *gin.Context) error {
    var request dto.CreateItem
    if err := c.ShouldBindJSON(&request); err != nil {
        return err
    }
    if err := validate.Struct(&request); err != nil {
        return err
    }
    ...
}))

// GOOD — validation is a middleware in WithMiddlewares; the handler reads the already-validated DTO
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

### Anti-Pattern 4 — Controllers importing gin (FORBIDDEN)

```go
// BAD — controller depends on framework
import "github.com/gin-gonic/gin"

func (c *itemController) Create(ctx *gin.Context) error { ... }

// GOOD — controller uses context.Context, receives DTOs
func (c *itemController) Create(ctx context.Context, request dto.CreateItem) (*dto.Item, error) { ... }
```

---

### Anti-Pattern 5 — Scope or validations as route fields / a requirement struct instead of middleware arguments (FORBIDDEN)

```go
// BAD — the route is a struct of fields; the router assembles the scope check and validations from them
items := []routeDefinition{
    {method: http.MethodPost, path: "/items", scope: scopeItemsWrite, checks: []adapter.Middleware{...}, handle: create},
}

// GOOD — the scope and validations are plain middlewares, passed in run order; the handler goes to Handle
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

The binding finds the requirement on the scope middleware itself (`adapter.ScopeMiddleware`), so no route carries a
separate requirement value and the infra router never receives the scope validator or the authentication middleware.

---

### Anti-Pattern 6 — `"/"` as a sub-group's root path (FORBIDDEN)

```go
// BAD — registers /v1/items/; /v1/items then answers 301 (RedirectTrailingSlash)
items.Post("/").WithMiddlewares(...).Handle(func(ctx adapter.MiddlewareContext) error { ... })

// GOOD
items.Post("").WithMiddlewares(...).Handle(func(ctx adapter.MiddlewareContext) error { ... })
```

---

### Anti-Pattern 7 — A route without `Handle` (FORBIDDEN)

```go
// BAD — nothing is registered: the route exists only once Handle receives its handler
items.Get("/:id").WithMiddlewares(i.scope.Validate(scopeItemsRead))

// GOOD — the handler is mandatory and always last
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
- [ ] `GinMiddleware()` adapter converts `adapter.Middleware` → `gin.HandlerFunc`; route handlers are neutral `adapter.Handler` closures bound with `GinMiddleware()`
- [ ] Integration layer has ZERO framework imports (no HTTP framework packages)
- [ ] Groups and their middlewares declared only in `internal/integration/entrypoint/route/router.go` (`func (r *router) Register(app adapter.Router)`)
- [ ] Routes declared in `internal/integration/entrypoint/route/`, one declaration per controller and group (struct with its deps, constructor returning `Routes`, `Register` receiving only the router it lives on), no framework import
- [ ] Each route reads verb → path → `WithMiddlewares(...)` in run order → `Handle(handler)`; every route ends in `Handle`; a sub-group's root path is `""`, never `"/"`
- [ ] Route handlers are inline closures inside `Handle(...)` (architecture principle 12); a handler shared by two declarations is a package function (`getItem(ctx, controller)`) called from each closure
- [ ] Infra router only builds the engine and calls `r.routes.Register(...)` with the bound `adapter.Router` (`r.bind(app)` when the worker also binds public-only routes, the literal otherwise) — no groups, no routes, no authentication
- [ ] `/v1` runs the authentication group middleware; authenticated routes pass `i.scope.Validate(scope[, tags...])` first in `WithMiddlewares`; public and internal routes take no scope
- [ ] Validation via middlewares built from injected validators (payload, path; query once a route needs it), passed after the scope
- [ ] Validated data accessed via `ctx.Locals()` in route handlers
- [ ] Custom middlewares live in `integration/entrypoint/middleware/`
- [ ] Validator, `Router` and `Route` adapter interfaces live in `integration/adapter/` (the implementing layer); the scope middleware implements `adapter.ScopeMiddleware`
- [ ] Error codes passed to validators for consistent error responses
- [ ] Native HTTP order: recovery → `Engine` → `Global` → unhandled errors → CORS → trace → error handler → authentication + `Authenticated` / API-key check + `Internal` → `Route(requirement)` (inserted by `ginRoutes` before each `adapter.ScopeMiddleware`) → scope → validation → handler
- [ ] Native gin handlers attached only in `GetNativeHttp()` (`internal/infra/dependency/server/http_native.go`), never by editing the router; `Authenticated`/`Internal` are appended by the binding after the group's authentication / API-key check, never listed in `route/router.go`
- [ ] Error handler never overwrites a response already written (`ctx.Written()`)
- [ ] Follows the comments skill — no inline comments, no unnecessary Go doc comments (see comments.md)
