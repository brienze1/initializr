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
            ├── discarded_routes.go     ← discardedRoutes: adapter.Router that registers nothing (worker entrypoint only)
            ├── fiber_routes.go         ← fiberRoutes: adapter.Router bound to a fiber.Router
            ├── native_http.go          ← NativeHttp: framework-native handler lists (Rule 8)
            └── router.go               ← Main router setup & app creation
```

The native handler lists are built in the dependency factory, the only file a team edits to attach native Fiber
handlers:

```
internal/infra/dependency/server/
├── http_native.go                      ← GetNativeHttp() / SetNativeHttp()
└── router.go                           ← GetApp(): builds the router
```

Routes are declared outside the framework, in the integration layer (Rule 4), against the neutral `adapter.Router`
port:

```
internal/integration/
├── adapter/
│   └── router.go                       ← Router: Group, Get, Post, Put, Patch, Delete
└── entrypoint/route/
    ├── route.go                        ← Handler, Groups, Routes
    ├── item.go                         ← Item(controller, authorization, payload, path) Routes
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

All integration-layer middlewares (validators, authorization, CORS, trace, error handler) implement `adapter.Middleware` and are converted to Fiber handlers via `FiberMiddleware()`.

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
**once**, framework-free, in `internal/integration/entrypoint/route/`, one declaration per controller. The router in
`internal/infra/server/router/` never declares a route: it builds the groups, binds each one to the neutral
`adapter.Router` port and hands them to every declaration. Switching the HTTP framework touches only the router, the
binding, the context wrapper and the middleware adapter.

```
internal/integration/
├── adapter/router.go                  ← Router: Group, Get, Post, Put, Patch, Delete
└── entrypoint/route/
    ├── route.go                       ← Handler, Groups, Routes
    ├── item.go                        ← func Item(controller, authorization, payload, path) Routes
    ├── order.go                       ← func Order(controller, ...) Routes
    └── health.go                      ← func Health(controller) Routes

internal/infra/server/router/
├── router.go                          ← FiberRouter(routes, ...): engine, groups, binding
├── fiber_routes.go                    ← fiberRoutes: adapter.Router over a fiber.Router
├── discarded_routes.go                ← discardedRoutes: registers nothing (worker entrypoint only)
└── native_http.go                     ← NativeHttp struct (native handler lists)
```

**The neutral router port** — every verb takes the path and the route's middlewares in run order; the handler is the
last middleware:
```go
// File: internal/integration/adapter/router.go
package adapter

type Router interface {
    Group(prefix string, middlewares ...Middleware) Router
    Get(path string, middlewares ...Middleware)
    Post(path string, middlewares ...Middleware)
    Put(path string, middlewares ...Middleware)
    Patch(path string, middlewares ...Middleware)
    Delete(path string, middlewares ...Middleware)
}
```

**The neutral route types** — `Handler` turns a closure into an `adapter.Middleware`, `Groups` carries the three bound
groups (Rule 9) and `Routes` is what every declaration returns:
```go
// File: internal/integration/entrypoint/route/route.go
package route

import "myproject/internal/integration/adapter"

type Handler func(ctx adapter.MiddlewareContext) error

func (h Handler) Handle(ctx adapter.MiddlewareContext) error {
    return h(ctx)
}

type Groups struct {
    Public        adapter.Router
    Authenticated adapter.Router
    Internal      adapter.Router
}

type Routes interface {
    Register(groups Groups)
}
```

A declaration is a struct holding the controller and the validators it uses, a constructor returning `Routes`, and a
`Register(groups Groups)` method that reads top to bottom: group → verb → path → middlewares in run order → handler
last (Example 2):
```go
func (i *item) Register(groups Groups) {
    items := groups.Authenticated.Group("/items")

    items.Put("/:id",
        i.authorization.Validate(scopeItemsWrite),
        i.path.Validate("ITM-03400", vartype.UUID, "id"),
        i.payload.Validate("ITM-04400", dto.UpdateItem{}),
        Handler(func(ctx adapter.MiddlewareContext) error { ... }))
}
```

- Pick the group from `groups` (`groups.Public`, `groups.Authenticated`, `groups.Internal`) and open a sub-group per
  resource with `Group("/items")`. Paths use `:param` syntax (`/:id`).
- **A sub-group's root path is `""`, never `"/"`** — `items.Post("", ...)` serves `/v1/items`; `"/"` registers a
  different, trailing-slash path that some servers redirect instead of serving.
- **Authorization is a middleware like any other**: `i.authorization.Validate(scope)` or
  `i.authorization.Validate(scope, "step-up")`, always **first** among the route's middlewares. Public and internal
  routes take no authorization — they get neither the native `Route(requirement)` handlers nor a scope check.
- **The same handler for two routes is a method helper declared once** (`func (i *item) getItem() Handler`) and
  registered twice (`items.Get("/:id", ..., i.getItem())` and `internal.Get("/:id", ..., i.getItem())`).
- Handlers use only `adapter.MiddlewareContext`: read validated values with `ctx.Locals(...)`, pass `ctx.Context()` to
  the controller (it carries what `SetContext` stored, e.g. the correlation id), return controller errors unchanged
  (the error handler middleware maps them) and answer with `ctx.Status(status).JSON(body)` or `ctx.SendStatus(status)`.
- The path validator stores the parameter as a plain `string`: `ctx.Locals("id").(string)`.
- A route constructor receives the controller and the validators it uses as parameters — never a framework type.
- Scope constants and error codes live next to the routes that use them.

**Binding** — `fiberRoutes` implements `adapter.Router` over a `fiber.Router`. While converting a route's middlewares it
inserts the native `Route(requirement)` handlers (Rule 8) immediately before every middleware that implements
`adapter.AuthorizationMiddleware` — a plain interface type assertion, no reflection:
```go
// File: internal/infra/server/router/fiber_routes.go
package router

import (
    "github.com/gofiber/fiber/v2"

    "myproject/internal/infra/server/middleware"
    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/dto"
)

type fiberRoutes struct {
    router fiber.Router
    native func(requirement dto.RouteRequirement) []fiber.Handler
}

func (f *fiberRoutes) Group(prefix string, middlewares ...adapter.Middleware) adapter.Router {
    return &fiberRoutes{router: f.router.Group(prefix, f.handlers(middlewares)...), native: f.native}
}

func (f *fiberRoutes) Get(path string, middlewares ...adapter.Middleware) {
    f.router.Get(path, f.handlers(middlewares)...)
}

func (f *fiberRoutes) Post(path string, middlewares ...adapter.Middleware) {
    f.router.Post(path, f.handlers(middlewares)...)
}

func (f *fiberRoutes) Put(path string, middlewares ...adapter.Middleware) {
    f.router.Put(path, f.handlers(middlewares)...)
}

func (f *fiberRoutes) Patch(path string, middlewares ...adapter.Middleware) {
    f.router.Patch(path, f.handlers(middlewares)...)
}

func (f *fiberRoutes) Delete(path string, middlewares ...adapter.Middleware) {
    f.router.Delete(path, f.handlers(middlewares)...)
}

func (f *fiberRoutes) handlers(middlewares []adapter.Middleware) []fiber.Handler {
    handlers := make([]fiber.Handler, 0, len(middlewares))
    for _, routeMiddleware := range middlewares {
        if authorization, isAuthorization := routeMiddleware.(adapter.AuthorizationMiddleware); isAuthorization && f.native != nil {
            handlers = append(handlers, f.native(authorization.Requirement())...)
        }
        handlers = append(handlers, middleware.FiberMiddleware(routeMiddleware))
    }
    return handlers
}
```

The router binds each group with `r.bind(...)` and calls `Register(groups)` on every declaration (Example 1):
```go
func (r *router) register(groups route.Groups) {
    for _, declared := range r.routes {
        declared.Register(groups)
    }
}

func (r *router) bind(group fiber.Router) adapter.Router {
    return &fiberRoutes{router: group, native: r.native.Route}
}
```

Adding a controller's routes means adding `route/<name>.go` and passing its declaration in `GetApp()` (Example 4) — the
router does not change.

---

### Rule 5: Validation in Routes via Middleware Chain

Routes validate input with middlewares passed to the verb, built from the validators injected into the route
constructor. Validators parse and validate input and store the result in `ctx.Locals()` for the handler to use.

**Route chain**: native `Route(requirement)` → authorization → path/query validation → payload validation → handler
```go
items.Put("/:id",
    i.authorization.Validate(scopeItemsWrite),
    i.path.Validate("ITM-03400", vartype.UUID, "id"),
    i.payload.Validate("ITM-04400", dto.UpdateItem{}),
    Handler(func(ctx adapter.MiddlewareContext) error { ... }))
```

The middlewares run in the order they are passed, so the order written is the order executed. A route that validates
query parameters receives an `adapter.QueryValidator` (Rule 7) as a parameter of its route constructor and passes
`i.query.Validate("ITM-07400", vartype.Int, "page", 1)` before the handler; `GetApp()` passes
`entrypoint.GetQueryValidator()`.

---

### Rule 6: Middlewares Live in Integration Layer

Custom middlewares (CORS, trace, authorization, error handler) MUST live in `internal/integration/entrypoint/middleware/`. They implement `adapter.Middleware` and use `adapter.MiddlewareContext` — no framework imports.

```
internal/
└── integration/
    └── entrypoint/
        └── middleware/
            ├── cors.go              ← CORS headers
            ├── trace.go             ← Correlation ID extraction/generation
            ├── authorization.go     ← JWT validation & scope checking
            ├── context_from_locals.go ← Copies native locals into the request context
            └── error_handler.go     ← Error formatting
```

The infra layer converts them: `middleware.FiberMiddleware(integrationMiddleware.NewCorsMiddleware())`

---

### Rule 7: Validator Adapter Interfaces Live in the Integration Layer

The validators (authorization, payload, path, query, form, file type) are implemented in
`internal/integration/entrypoint/middleware/`, so their adapter interfaces live in `internal/integration/adapter/` —
the implementing layer owns the adapter (`adapters.md` Rule 2), and integration code never imports infrastructure
(`architecture.md` dependency rule). The router in `infra/server/router/` depends on these integration adapters. The
same holds for the `Router` port (Rule 4): routes are declared in the integration layer, so it owns the port and the
infra binding implements it.

```go
// File: internal/integration/adapter/router.go
package adapter

type Router interface {
    Group(prefix string, middlewares ...Middleware) Router
    Get(path string, middlewares ...Middleware)
    Post(path string, middlewares ...Middleware)
    Put(path string, middlewares ...Middleware)
    Patch(path string, middlewares ...Middleware)
    Delete(path string, middlewares ...Middleware)
}
```

```go
// File: internal/integration/adapter/authorization_validator.go
package adapter

import "myproject/internal/integration/entrypoint/dto"

type AuthorizationValidator interface {
    Validate(scope string, tags ...string) Middleware
}

type AuthorizationMiddleware interface {
    Middleware
    Requirement() dto.RouteRequirement
}
```

Every middleware an `AuthorizationValidator` returns also implements `AuthorizationMiddleware`: `Requirement()` hands
back the `dto.RouteRequirement{Scope, Tags}` built from the `Validate` arguments, which is how the binding finds the
requirement for the native `Route(requirement)` handlers (Rule 8).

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
    Route         func(requirement dto.RouteRequirement) []fiber.Handler // each route that declares a requirement, before authorization
    Global        []fiber.Handler                                        // every route, including /health
    Authenticated []fiber.Handler                                        // the /v1 group, after the neutral group middleware
    Internal      []fiber.Handler                                        // the /internal/v1 group, before the internal API-key check
}
```

A nil `Engine` or `Route` applies nothing; nil lists apply nothing. The router applies everything in this order:

1. **Recovery** — `recover.New()`.
2. **`Engine(app)`** — applied once on the `*fiber.App`. With telemetry enabled the default `Engine` in `GetNativeHttp()`
   installs the telemetry middleware; otherwise it is a no-op.
3. **`Global`** — every route, including `/health`.
4. **Built-in global middleware** — unhandled errors (the app error handler, `middleware.UnhandledErrors`, set in
   `fiber.Config`), then CORS (`middleware.FiberMiddleware(integrationMiddleware.NewCorsMiddleware())`).
5. **Per group** — the neutral group middleware (trace, error handler), then `Authenticated` on `/v1`, or `Internal` on
   `/internal/v1` followed by the internal API-key check. `/health` is in neither group.
6. **Per route** — the route's middlewares in the order they were passed: for a route with an authorization,
   `Route(requirement)` then the authorization middleware, then path/query validation, payload validation, then the
   handler. The binding (`fiberRoutes.handlers`, Rule 4) inserts the `Route(requirement)` handlers immediately before
   every middleware that implements `adapter.AuthorizationMiddleware`, reading the requirement from its
   `Requirement()`; routes without an authorization get no `Route` handlers.

Within each list, handlers run in slice order.

In the router the group middlewares arrive already converted (`r.middlewares`, see Example 1), in the order the
dependency factory lists them as `[]adapter.Middleware` (see Example 4); the native lists arrive as `r.native` from
`GetNativeHttp()`.

#### Native handler rules

- **To reject, write the response** — `return c.Status(status).JSON(body)` or `return c.SendStatus(status)`.
- **A written response is never overwritten**, even if the handler also returns an error: the error handler still
  maps (logs) the error, sees `ctx.Written()` and returns without writing; `UnhandledErrors` skips a written response
  too.
- **An error without a written response is handled as before** — inside a group it is mapped by the error handler;
  elsewhere `UnhandledErrors` delegates to `fiber.DefaultErrorHandler`.
- **`Route(requirement)` handlers run before the authorization validator**: they may see unauthenticated requests and
  must not trust an identity unless an `Authenticated` handler established it.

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

Every router exposes exactly three groups, created in `Route()` and handed to the declarations as the fields of
`route.Groups` (`Public`, `Authenticated`, `Internal`, each an `adapter.Router`), so a team can plug in its own
authentication — and its own native Fiber handlers — without touching the router, controllers, DTOs or routes:

| Group | `route.Groups` field | Prefix | Authentication | Attachment point |
|---|---|---|---|---|
| `public` | `Public` | none | none | — (health checks, nothing that reads or writes data) |
| `authenticated` | `Authenticated` | `/v1` | per route, the `i.authorization.Validate(scope)` middleware from `entrypoint.GetAuthorizationValidator()` | the getter: return your `adapter.AuthorizationValidator` |
| `internal` | `Internal` | `/internal/v1` | API-key header (`INTERNAL_API_KEY_HEADER` / `INTERNAL_API_KEY`), from `entrypoint.GetInternalAuthentication()` | the getter: return your `adapter.Middleware` |

Native Fiber handlers attach through the `router.NativeHttp` returned by `GetNativeHttp()` in
`internal/infra/dependency/server/http_native.go` — the only file a team edits for them (order in Rule 8):

| Attachment point | Applies to |
|---|---|
| `Engine` | the `*fiber.App`, once, right after recovery |
| `Global` | every route, including `/health` |
| `Authenticated` | the `/v1` group, after the neutral group middleware |
| `Internal` | the `/internal/v1` group, after the neutral group middleware, before the API-key check |
| `Route(requirement)` | each route with an authorization middleware, immediately before it |

```go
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

    groups := route.Groups{Public: r.bind(app.Group(""))}

    authenticated := app.Group("/v1")
    for _, handler := range slices.Concat(r.middlewares, r.native.Authenticated) {
        authenticated.Use(handler)
    }
    groups.Authenticated = r.bind(authenticated)

    internal := app.Group("/internal/v1")
    for _, handler := range slices.Concat(r.middlewares, r.native.Internal, []fiber.Handler{r.internalAuthentication}) {
        internal.Use(handler)
    }
    groups.Internal = r.bind(internal)

    r.register(groups)
    return app
}
```

- **Route requirements are middleware arguments.** Every authenticated route passes its scope (and optional tags) to
  the authorization middleware: `i.authorization.Validate(scopeItemsWrite)` or
  `i.authorization.Validate(scopeItemsWrite, "step-up")`. The middleware exposes them as a
  `dto.RouteRequirement{Scope, Tags}` through `Requirement()`, which the binding hands to the native
  `Route(requirement)`. The default JWT validator enforces `Scope` and ignores `Tags`; a stricter middleware — or a
  native `Route` handler — reads `Tags` to enforce extra rules on specific routes. Internal and health routes take no
  authorization middleware. Never branch on tags in a controller.
- **Replacing authentication is a getter change.** The middleware is built in exactly one dependency getter and the
  routes only see the adapter interface. With `--auth none` the getter returns a pass-through
  (`middleware.OpenAuthentication()`, whose middleware still reports its `Requirement()` and then calls `ctx.Next()`)
  and is documented as the slot to fill (or attach a native authentication handler to `Authenticated`/`Route` in
  `GetNativeHttp()`); no route, controller or test changes when you fill it.
- **Adding platform middleware is a `GetNativeHttp()` change**, never a router edit: put the handler in the list that
  matches where it must run.
- **The internal key is compared in constant time** and an empty configured key rejects every call (secure default).
- Group middlewares (trace, error handler) apply to `authenticated` and `internal` alike; the `Internal` native list
  and then the internal guard run after them so their errors get the standard error DTO.
- **Worker-only mode** (generated with a worker entrypoint, running in worker mode): `FiberRouter` receives a
  `servesApi` flag; when it is false, `Route()` sets `groups.Authenticated` and `groups.Internal` to `discardedRoutes{}`
  — an `adapter.Router` that registers nothing — calls `r.register(groups)` so only the public routes are bound, and
  then installs the `RTE-01404` catch-all with `app.Use` after them. The declarations do not change between modes.

```go
// File: internal/infra/server/router/discarded_routes.go
package router

import "myproject/internal/integration/adapter"

type discardedRoutes struct{}

func (d discardedRoutes) Group(string, ...adapter.Middleware) adapter.Router { return d }
func (discardedRoutes) Get(string, ...adapter.Middleware)                    {}
func (discardedRoutes) Post(string, ...adapter.Middleware)                   {}
func (discardedRoutes) Put(string, ...adapter.Middleware)                    {}
func (discardedRoutes) Patch(string, ...adapter.Middleware)                  {}
func (discardedRoutes) Delete(string, ...adapter.Middleware)                 {}
```

```go
    groups := route.Groups{Public: r.bind(app.Group(""))}
    if !r.servesApi {
        groups.Authenticated = discardedRoutes{}
        groups.Internal = discardedRoutes{}
        r.register(groups)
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
// File: internal/integration/adapter/authorization_validator.go
package adapter

import "myproject/internal/integration/entrypoint/dto"

type AuthorizationValidator interface {
    Validate(scope string, tags ...string) Middleware
}

type AuthorizationMiddleware interface {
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

The `usecase.ListJwk` contract returns the raw key set (`ListJwk(ctx context.Context) ([]byte, error)`) — use case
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

### Authorization Validator (JWT + scope checking)

`Validate(scope, tags...)` returns a middleware that implements both `adapter.Middleware` and
`adapter.AuthorizationMiddleware`: it keeps the `dto.RouteRequirement{Scope, Tags}` built from its arguments and
returns it from `Requirement()`, so the binding can run the native `Route(requirement)` handlers right before it
(Rule 8). Any replacement validator — including the `--auth none` pass-through — keeps that contract.

```go
// File: internal/integration/entrypoint/middleware/authorization.go
package middleware

import (
    "strings"

    "myproject/internal/application/usecase"
    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/dto"
    "myproject/pkg/errs"
    "<the JWT library>/jwk" // the JWT library's key-set package
    "<the JWT library>/jwt" // the JWT library's token package
)

type authorizationValidator struct {
    listJwkUseCase usecase.ListJwk
}

type authorizationValidatorHandler struct {
    listJwkUseCase usecase.ListJwk
    requirement    dto.RouteRequirement
}

func Authorization(listJwkUseCase usecase.ListJwk) adapter.AuthorizationValidator {
    return &authorizationValidator{
        listJwkUseCase: listJwkUseCase,
    }
}

func (a *authorizationValidator) Validate(scope string, tags ...string) adapter.Middleware {
    return &authorizationValidatorHandler{
        listJwkUseCase: a.listJwkUseCase,
        requirement:    dto.RouteRequirement{Scope: scope, Tags: tags},
    }
}

func (a *authorizationValidatorHandler) Requirement() dto.RouteRequirement {
    return a.requirement
}

func (a *authorizationValidatorHandler) Handle(ctx adapter.MiddlewareContext) error {
    base64Jwt := extractToken(ctx.Get("Authorization"))

    keySet, err := a.getKeySet(ctx)
    if err != nil {
        return err
    }

    token, err := a.parseToken(base64Jwt, keySet)
    if err != nil {
        return err
    }

    if !a.isAuthorized(token) {
        return errs.ForbiddenError("forbidden", "FO-00403")
    }

    if clientId, ok := token.Get("client_id"); ok {
        ctx.Locals("client_id", clientId)
    } else {
        return errs.ForbiddenError("forbidden", "FO-02403")
    }
    if userId, ok := token.Get("sub"); ok {
        ctx.Locals("user_id", userId)
    } else {
        return errs.ForbiddenError("forbidden", "FO-03403")
    }

    if roleValue, ok := token.Get("role"); ok {
        ctx.Locals("role", roleValue)
    }

    return ctx.Next()
}

func extractToken(authorizationHeader string) string {
    return strings.Replace(authorizationHeader, "Bearer ", "", 1)
}

func (a *authorizationValidatorHandler) getKeySet(ctx adapter.MiddlewareContext) (jwk.Set, error) {
    rawKeySet, err := a.listJwkUseCase.ListJwk(ctx.Context())
    if err != nil {
        return nil, err
    }
    keySet, err := jwk.Parse(rawKeySet)
    if err != nil {
        return nil, errs.ServerError("invalid key set", "FO-04503", 503)
    }
    return keySet, nil
}

func (a *authorizationValidatorHandler) parseToken(base64Jwt string, keySet jwk.Set) (jwt.Token, error) {
    token, err := jwt.Parse([]byte(base64Jwt), jwt.WithKeySet(keySet))
    if err != nil {
        return nil, errs.UnauthorizedError(err.Error(), "FO-01401")
    }
    return token, nil
}

func (a *authorizationValidatorHandler) isAuthorized(token jwt.Token) bool {
    if scopeObject, ok := token.Get("scope"); ok {
        if scopes, ok := scopeObject.([]any); ok {
            for _, scopeName := range scopes {
                if a.requirement.Scope == scopeName.(string) {
                    return true
                }
            }
            return false
        }

        if scopeStr, ok := scopeObject.(string); ok {
            scopes := strings.Split(scopeStr, " ")
            for _, scope := range scopes {
                if a.requirement.Scope == scope {
                    return true
                }
            }
            return false
        }

        return false
    }
    return false
}
```

---

## Code Examples

### Example 1 — Main router file (binding only)

```go
// File: internal/infra/server/router/router.go
package router

import (
    "slices"

    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/recover"

    "myproject/internal/infra/server/middleware"
    "myproject/internal/integration/adapter"
    integrationMiddleware "myproject/internal/integration/entrypoint/middleware"
    "myproject/internal/integration/entrypoint/route"
)

type router struct {
    routes                 []route.Routes
    internalAuthentication fiber.Handler
    middlewares            []fiber.Handler
    native                 NativeHttp
}

func FiberRouter(
    routes []route.Routes,
    internalAuthentication adapter.Middleware,
    middlewares []adapter.Middleware,
    native NativeHttp,
) *router {
    fiberMiddlewares := make([]fiber.Handler, 0, len(middlewares))
    for _, groupMiddleware := range middlewares {
        fiberMiddlewares = append(fiberMiddlewares, middleware.FiberMiddleware(groupMiddleware))
    }
    return &router{
        routes:                 routes,
        internalAuthentication: middleware.FiberMiddleware(internalAuthentication),
        middlewares:            fiberMiddlewares,
        native:                 native,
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

    groups := route.Groups{Public: r.bind(app.Group(""))}

    authenticated := app.Group("/v1")
    for _, handler := range slices.Concat(r.middlewares, r.native.Authenticated) {
        authenticated.Use(handler)
    }
    groups.Authenticated = r.bind(authenticated)

    internal := app.Group("/internal/v1")
    for _, handler := range slices.Concat(r.middlewares, r.native.Internal, []fiber.Handler{r.internalAuthentication}) {
        internal.Use(handler)
    }
    groups.Internal = r.bind(internal)

    r.register(groups)
    return app
}

func (r *router) register(groups route.Groups) {
    for _, declared := range r.routes {
        declared.Register(groups)
    }
}

func (r *router) bind(group fiber.Router) adapter.Router {
    return &fiberRoutes{router: group, native: r.native.Route}
}
```

The router no longer receives the authorization validator: authorization is a middleware the route declarations
build themselves. `fiberRoutes` (Rule 4) completes the binding. With a worker entrypoint, `FiberRouter` also takes a
`servesApi bool` and `Route()` swaps in `discardedRoutes{}` when it is false (Rule 9).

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
    controller    adapter.ItemController
    authorization adapter.AuthorizationValidator
    payload       adapter.PayloadValidator
    path          adapter.PathValidator
}

func Item(
    controller adapter.ItemController,
    authorization adapter.AuthorizationValidator,
    payload adapter.PayloadValidator,
    path adapter.PathValidator,
) Routes {
    return &item{controller: controller, authorization: authorization, payload: payload, path: path}
}

func (i *item) Register(groups Groups) {
    items := groups.Authenticated.Group("/items")

    items.Post("",
        i.authorization.Validate(scopeItemsWrite),
        i.payload.Validate("ITM-01400", dto.CreateItem{}),
        Handler(func(ctx adapter.MiddlewareContext) error {
            request := ctx.Locals("CreateItem").(*dto.CreateItem)
            response, err := i.controller.Create(ctx.Context(), *request)
            if err != nil {
                return err
            }
            return ctx.Status(http.StatusCreated).JSON(response)
        }))

    items.Get("", i.authorization.Validate(scopeItemsRead),
        Handler(func(ctx adapter.MiddlewareContext) error {
            response, err := i.controller.List(ctx.Context())
            if err != nil {
                return err
            }
            return ctx.Status(http.StatusOK).JSON(response)
        }))

    items.Get("/:id", i.authorization.Validate(scopeItemsRead), i.path.Validate("ITM-02400", vartype.UUID, "id"), i.getItem())

    items.Put("/:id",
        i.authorization.Validate(scopeItemsWrite),
        i.path.Validate("ITM-03400", vartype.UUID, "id"),
        i.payload.Validate("ITM-04400", dto.UpdateItem{}),
        Handler(func(ctx adapter.MiddlewareContext) error {
            request := ctx.Locals("UpdateItem").(*dto.UpdateItem)
            response, err := i.controller.Update(ctx.Context(), ctx.Locals("id").(string), *request)
            if err != nil {
                return err
            }
            return ctx.Status(http.StatusOK).JSON(response)
        }))

    items.Delete("/:id",
        i.authorization.Validate(scopeItemsWrite, "step-up"),
        i.path.Validate("ITM-05400", vartype.UUID, "id"),
        Handler(func(ctx adapter.MiddlewareContext) error {
            if err := i.controller.Delete(ctx.Context(), ctx.Locals("id").(string)); err != nil {
                return err
            }
            return ctx.SendStatus(http.StatusNoContent)
        }))

    internal := groups.Internal.Group("/items")
    internal.Get("/:id", i.path.Validate("ITM-06400", vartype.UUID, "id"), i.getItem())
}

func (i *item) getItem() Handler {
    return func(ctx adapter.MiddlewareContext) error {
        response, err := i.controller.Get(ctx.Context(), ctx.Locals("id").(string))
        if err != nil {
            return err
        }
        return ctx.Status(http.StatusOK).JSON(response)
    }
}
```

`i.getItem()` is the `Handler` shared by the authenticated and the internal `GET /:id` — declared once, registered
twice. The sub-groups' root paths are `""`, the authorization middleware is always the first middleware of an
authenticated route, and the internal route takes none.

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

func (h *health) Register(groups Groups) {
    groups.Public.Get("/health",
        Handler(func(ctx adapter.MiddlewareContext) error {
            return ctx.Status(http.StatusOK).JSON(h.controller.Check(ctx.Context()))
        }))
}
```

The health route is declared in the `public` group, outside `/v1`: it skips trace, error handling and authorization.
It calls `adapter.HealthController.Check(ctx)` like any other controller; `Check` cannot fail, so it returns no error.

---

### Example 4 — Dependency wiring & server start

The router is built once by the infra dependency factory: `GetApp()` lists the route declaration of every controller
(`route.Health(...)`, `route.Item(...)`) as `[]route.Routes`, each built from the entrypoint getters — the item
declaration receives the authorization validator with the other validators; the group middlewares are listed as
`[]adapter.Middleware` in pipeline order (trace, then error handler), and the native lists come from `GetNativeHttp()`.

```go
// File: internal/infra/dependency/server/router.go
package server

import (
    "sync"

    "github.com/gofiber/fiber/v2"

    "myproject/internal/infra/dependency/entrypoint"
    "myproject/internal/infra/server/router"
    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/middleware"
    "myproject/internal/integration/entrypoint/route"
)

var appOnce sync.Once
var appInstance *fiber.App

func GetApp() *fiber.App {
    if appInstance == nil {
        appOnce.Do(func() {
            appInstance = router.FiberRouter(
                []route.Routes{
                    route.Health(entrypoint.GetHealthController()),
                    route.Item(
                        entrypoint.GetItemController(),
                        entrypoint.GetAuthorizationValidator(),
                        entrypoint.GetPayloadValidator(),
                        entrypoint.GetPathValidator(),
                    ),
                },
                entrypoint.GetInternalAuthentication(),
                []adapter.Middleware{
                    middleware.NewTraceMiddleware(),
                    middleware.NewErrorHandlerMiddleware(entrypoint.GetErrorHandler()),
                },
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
│  router/          → builds groups, binds them as          │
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
│  route/             → Register(groups) per controller     │
│  middleware/        → Authorization, CORS, Trace, etc.    │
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
// the router only binds the groups and calls Register on every declaration
func (i *item) Register(groups Groups) { ... }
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
items.Post("",
    i.authorization.Validate(scopeItemsWrite),
    i.payload.Validate("ITM-01400", dto.CreateItem{}),
    Handler(func(ctx adapter.MiddlewareContext) error {
        request := ctx.Locals("CreateItem").(*dto.CreateItem)
        ...
    }))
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

### Anti-Pattern 5 — Authorization or validations as route fields / a requirement struct instead of middleware arguments (FORBIDDEN)

```go
// BAD — a field struct per route; the requirement and the validations are data the router reassembles into a chain
type itemRoute struct {
    method      string
    path        string
    scope       dto.RouteRequirement
    validations []adapter.Middleware
    handle      adapter.Middleware
}

// GOOD — authorization and validations are middleware arguments, in run order, handler last
items.Delete("/:id",
    i.authorization.Validate(scopeItemsWrite, "step-up"),
    i.path.Validate("ITM-05400", vartype.UUID, "id"),
    Handler(func(ctx adapter.MiddlewareContext) error { ... }))
```

The binding recovers the requirement from the middleware itself (`adapter.AuthorizationMiddleware.Requirement()`), so
no route ever carries it as a separate value.

---

## Quick Reference Checklist

When creating or reviewing router infrastructure, verify every item:

- [ ] Framework context wrapped in custom context implementing `adapter.MiddlewareContext`
- [ ] `FiberMiddleware()` adapter converts `adapter.Middleware` → `fiber.Handler`
- [ ] Integration layer has ZERO framework imports (no HTTP framework packages)
- [ ] Routes declared in `internal/integration/entrypoint/route/`, one declaration per controller (struct + constructor returning `Routes` + `Register(groups Groups)`), no framework import
- [ ] Declarations read group → verb → path → middlewares in run order → handler last; a sub-group's root path is `""`, never `"/"`
- [ ] Router only builds the groups, binds each with `r.bind(...)` and calls `Register(groups)` on every declaration — no per-controller route code in infra
- [ ] `fiberRoutes` implements `adapter.Router` and inserts `Route(requirement)` before every `adapter.AuthorizationMiddleware`
- [ ] Router has the `public`, `authenticated` and `internal` groups (`route.Groups`); in worker-only mode `Authenticated`/`Internal` are `discardedRoutes{}` and the `RTE-01404` catch-all is installed after the routes
- [ ] Authenticated routes pass `i.authorization.Validate(scope[, tags...])` as their first middleware; public and internal routes take none
- [ ] Validation via middlewares built from injected validators (payload, path; query once a route needs it), passed before the handler
- [ ] A handler shared by two routes is a method helper declared once (`i.getItem()`) and registered twice
- [ ] Validated data accessed via `ctx.Locals()` in route handlers
- [ ] Custom middlewares live in `integration/entrypoint/middleware/`
- [ ] Validator adapter interfaces live in `integration/adapter/` (the implementing layer)
- [ ] Error codes passed to validators for consistent error responses
- [ ] Native HTTP order: recovery → `Engine` → `Global` → unhandled errors (app error handler) → CORS → trace → error handler → `Authenticated` / `Internal` (+ API-key check) → `Route(requirement)` → authorization → validation → handler
- [ ] Native Fiber handlers attached only in `GetNativeHttp()` (`internal/infra/dependency/server/http_native.go`), never by editing the router
- [ ] Error handler and `UnhandledErrors` never overwrite a response already written (`ctx.Written()`)
- [ ] Follows the comments skill — no inline comments, no unnecessary Go doc comments (see comments.md)
