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
        └── router/                     ← Route definitions
            ├── item_routes.go          ← Routes for item controller
            ├── internal_routes.go      ← Routes for the internal group
            ├── health_routes.go        ← Health route
            ├── native_http.go          ← NativeHttp: framework-native handler lists (Rule 8)
            └── router.go               ← Main router setup & app creation
```

The native handler lists are built in the dependency factory, the only file a team edits to attach native gin
handlers:

```
internal/infra/dependency/server/
├── http_native.go                      ← GetNativeHttp() / SetNativeHttp()
└── router.go                           ← GetApp(): builds the router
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
    g.ctx.JSON(g.status, data)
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

All integration-layer middlewares (validators, authorization, CORS, trace, error handler) implement `adapter.Middleware` and are converted to gin handlers via `GinMiddleware()`. Route handlers are written as `func(c *gin.Context) error` and converted via `GinHandler()`.

#### Error flow

The integration contract is error-returning: `Handle(ctx) error`, `ctx.Next() error`. gin handlers (`gin.HandlerFunc`) return nothing. The adapter rebuilds the error-returning chain on top of gin:

1. **Raising** — `GinHandler` runs a `func(*gin.Context) error`. A non-nil error is recorded with `c.Error(err)` and the chain is stopped with `c.Abort()`, so no later handler runs — exactly like returning an error from a handler stops the chain. `GinMiddleware` is `GinHandler` around `middleware.Handle(context.Gin(c))`, so middlewares and route handlers raise errors the same way.
2. **Receiving** — a middleware calls `ctx.Next()`. `ginCtx.Next()` runs the rest of the chain and returns the error recorded downstream (if any), removing it from `c.Errors`. The middleware receives it as a plain return value, just as if the next handler had returned it.
3. **Propagating** — a middleware that returns the error from `ctx.Next()` (trace, CORS, validators) has it recorded again by its own `GinHandler`, so it keeps travelling up to the next `ctx.Next()` caller.
4. **Handling** — the error handler middleware calls `ctx.Next()`, gets the error and maps it with the `ErrorHandler` (which logs it). If `ctx.Written()` is true — a handler already wrote a response, then also recorded an error — it returns `nil` without writing; otherwise it writes `ctx.Status(code).JSON(dto)`. Because `ginCtx.Next()` already removed the error from `c.Errors`, a handled error never reaches anything above it.
5. **Unhandled** — an error that nothing handled (raised outside the `/v1` group, or above the error handler) stays in `c.Errors`. `UnhandledErrors()` sits near the top of the chain and, after everything ran, writes `500` with the error text if no response was written yet. It plays the role of the framework's default error handler; gin has none of its own.

Because the error handler only sees `adapter.MiddlewareContext`, the same integration code works unchanged on any framework whose adapter reproduces this flow.

---

### Rule 4: Router Must Be Broken Into Separate Route Files

The router MUST be broken into separate files per controller/domain. A single monolithic router file is forbidden — it becomes unmanageable at scale.

```
internal/infra/server/router/
├── router.go              ← Main setup: gin.New(), native lists, global middleware, group creation
├── native_http.go         ← NativeHttp struct (native handler lists)
├── item_routes.go         ← func (r *router) registerItemRoutes(v1 *gin.RouterGroup)
├── order_routes.go        ← func (r *router) registerOrderRoutes(v1 *gin.RouterGroup)
├── internal_routes.go     ← func (r *router) registerInternalRoutes(internal *gin.RouterGroup)
└── health_routes.go       ← func (r *router) registerHealthRoutes(public *gin.RouterGroup)
```

**Main router file** — creates the app, applies the native lists and global middleware in the order of Rule 8, creates
the groups (Rule 9) and calls route registrars:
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

    public := app.Group("")
    r.registerHealthRoutes(public)

    authenticated := app.Group("/v1", slices.Concat(r.middlewares, r.native.Authenticated)...)
    r.registerItemRoutes(authenticated)
    r.registerOrderRoutes(authenticated)

    internal := app.Group("/internal/v1", slices.Concat(r.middlewares, r.native.Internal, []gin.HandlerFunc{r.internalAuthentication})...)
    r.registerInternalRoutes(internal)

    return app
}
```

- `gin.New()` (not `gin.Default()`) — no default logger or recovery; the chain is built explicitly.
- `HandleMethodNotAllowed = true` — a known path with the wrong method answers `405`, not `404`.
- `gin.RecoveryWithWriter(io.Discard)` — panic recovery without writing stack traces to stderr; logging goes through `pkg/logger`.
- `Route()` returns `http.Handler` — the infra layer serves it with the standard `http.Server`.

**Individual route file** — focused on one controller's routes:
```go
// File: internal/infra/server/router/item_routes.go
func (r *router) registerItemRoutes(v1 *gin.RouterGroup) {
    items := v1.Group("/items")

    items.POST("", r.secured(dto.RouteRequirement{Scope: scopeItemsWrite},
        r.validatePayload("ITM-01400", dto.CreateItem{}),
        middleware.GinHandler(func(c *gin.Context) error {
            request := c.MustGet("CreateItem").(*dto.CreateItem)
            response, err := r.itemController.Create(c.Request.Context(), *request)
            if err != nil {
                return err
            }
            c.JSON(http.StatusCreated, response)
            return nil
        }))...)

    items.GET("/:id", r.secured(dto.RouteRequirement{Scope: scopeItemsRead},
        r.validatePath("ITM-02400", vartype.UUID, "id"),
        middleware.GinHandler(func(c *gin.Context) error {
            response, err := r.itemController.Get(c.Request.Context(), c.MustGet("id").(string))
            if err != nil {
                return err
            }
            c.JSON(http.StatusOK, response)
            return nil
        }))...)
}
```

- Every route that declares a `dto.RouteRequirement` is wrapped in `r.secured(requirement, handlers...)` and spread with
  `...`: it returns the native `Route(requirement)` handlers, the authorization validator, then the given handlers.
- Collection routes use `""`, not `"/"`: gin matches `/v1/items` exactly and would otherwise redirect it to `/v1/items/`.
- Handlers pass `c.Request.Context()` to controllers — it carries what `SetContext` stored (correlation id).
- Handlers respond with `c.JSON(status, body)` or `c.Status(status)` and return `nil`; failures are returned as errors and reach the error handler through `GinHandler`.

---

### Rule 5: Validation in Routes via Middleware Chain

Routes validate input by chaining middleware before the handler. Validators parse and validate input, storing the result in `ctx.Locals()` for the handler to use (read in the handler with `c.MustGet()`).

**Helper methods on the router** (delegate to `GinMiddleware`; `secured` prepends the native `Route(requirement)`
handlers and the authorization validator to the route's own handlers):
```go
func (r *router) secured(requirement dto.RouteRequirement, handlers ...gin.HandlerFunc) []gin.HandlerFunc {
    var native []gin.HandlerFunc
    if r.native.Route != nil {
        native = r.native.Route(requirement)
    }
    return slices.Concat(native, []gin.HandlerFunc{middleware.GinMiddleware(r.authorizationValidator.Validate(requirement))}, handlers)
}

func (r *router) validatePayload(errorCode string, entity any) gin.HandlerFunc {
    return middleware.GinMiddleware(r.payloadValidator.Validate(errorCode, entity))
}

func (r *router) validatePath(errorCode string, varType enums.VarType, param string) gin.HandlerFunc {
    return middleware.GinMiddleware(r.pathValidator.Validate(errorCode, varType, param))
}
```

A router that also validates query parameters receives an `adapter.QueryValidator` (Rule 7) in `GinRouter` and adds a
`validateQuery` helper the same way:

```go
func (r *router) validateQuery(errorCode string, varType enums.VarType, param string, defaultVal ...any) gin.HandlerFunc {
    return middleware.GinMiddleware(r.queryValidator.Validate(errorCode, varType, param, defaultVal...))
}
```

**Route chain**: native `Route(requirement)` → scope → path/query validation → payload validation → handler
```go
items.PUT("/:id", r.secured(dto.RouteRequirement{Scope: scopeItemsWrite},
    r.validatePath("ITM-03400", vartype.UUID, "id"),
    r.validatePayload("ITM-04400", dto.UpdateItem{}),
    middleware.GinHandler(func(c *gin.Context) error {
        request := c.MustGet("UpdateItem").(*dto.UpdateItem)
        response, err := r.itemController.Update(c.Request.Context(), c.MustGet("id").(string), *request)
        if err != nil {
            return err
        }
        c.JSON(http.StatusOK, response)
        return nil
    }))...)
```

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

The infra layer converts them: `middleware.GinMiddleware(integrationMiddleware.NewCorsMiddleware())`

---

### Rule 7: Validator Adapter Interfaces Live in the Integration Layer

The validators (authorization, payload, path, query, form, file type) are implemented in
`internal/integration/entrypoint/middleware/`, so their adapter interfaces live in `internal/integration/adapter/` —
the implementing layer owns the adapter (`adapters.md` Rule 2), and integration code never imports infrastructure
(`architecture.md` dependency rule). The router in `infra/server/router/` depends on these integration adapters.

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
    Global        []gin.HandlerFunc                                        // every route, including /health
    Authenticated []gin.HandlerFunc                                        // the /v1 group, after the neutral group middleware
    Internal      []gin.HandlerFunc                                        // the /internal/v1 group, before the internal API-key check
    Route         func(requirement dto.RouteRequirement) []gin.HandlerFunc // each route that declares a requirement, before authorization
}
```

A nil `Engine` or `Route` applies nothing; nil lists apply nothing. The router applies everything in this order:

1. **Recovery** — `gin.RecoveryWithWriter(io.Discard)`.
2. **`Engine(app)`** — applied once on the `*gin.Engine`. With telemetry enabled the default `Engine` in `GetNativeHttp()`
   installs the telemetry middleware; otherwise it is a no-op.
3. **`Global`** — every route, including `/health`.
4. **Built-in global middleware** — `middleware.UnhandledErrors()` (answers `500` for errors nothing handled), then
   CORS (`middleware.GinMiddleware(integrationMiddleware.NewCorsMiddleware())`).
5. **Per group** — the neutral group middleware (trace, error handler), then `Authenticated` on `/v1`, or `Internal` on
   `/internal/v1` followed by the internal API-key check. `/health` is in neither group.
6. **Per route with a declared requirement** — `Route(requirement)`, then the authorization validator, path/query
   validation, payload validation, then the handler (`r.secured`, Rule 5).

Within each list, handlers run in slice order.

In the router the group middlewares arrive already converted (`r.middlewares`, see Example 1), in the order the
dependency factory lists them (see Example 4); the native lists arrive as `r.native` from `GetNativeHttp()`.

#### Native handler rules

- **To reject, write the response** — `c.AbortWithStatusJSON(status, body)` or `c.AbortWithStatus(status)`.
- **A written response is never overwritten**, even if the handler also records an error with `c.Error(err)`: the
  error handler still maps (logs) the error, sees `ctx.Written()` and returns without writing; `UnhandledErrors()`
  skips a written response too.
- **An error without a written response is handled as before** — inside a group it is mapped by the error handler;
  elsewhere `UnhandledErrors()` answers `500`.
- **`Route(requirement)` handlers run before the authorization validator**: they may see unauthenticated requests and
  must not trust an identity unless an `Authenticated` handler established it.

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

Every router exposes exactly three groups, created in `Route()`, so a team can plug in its own authentication — and
its own native gin handlers — without touching the router, controllers, DTOs or routes:

| Group | Prefix | Authentication | Attachment point |
|---|---|---|---|
| `public` | none | none | — (health checks, nothing that reads or writes data) |
| `authenticated` | `/v1` | per route, from `entrypoint.GetAuthorizationValidator()` | the getter: return your `adapter.AuthorizationValidator` |
| `internal` | `/internal/v1` | API-key header (`INTERNAL_API_KEY_HEADER` / `INTERNAL_API_KEY`), from `entrypoint.GetInternalAuthentication()` | the getter: return your `adapter.Middleware` |

Native gin handlers attach through the `router.NativeHttp` returned by `GetNativeHttp()` in
`internal/infra/dependency/server/http_native.go` — the only file a team edits for them (order in Rule 8):

| Attachment point | Applies to |
|---|---|
| `Engine` | the `*gin.Engine`, once, right after recovery |
| `Global` | every route, including `/health` |
| `Authenticated` | the `/v1` group, after the neutral group middleware |
| `Internal` | the `/internal/v1` group, after the neutral group middleware, before the API-key check |
| `Route(requirement)` | each route that declares a requirement, before the authorization validator |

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

    public := app.Group("")
    r.registerHealthRoutes(public)

    authenticated := app.Group("/v1", slices.Concat(r.middlewares, r.native.Authenticated)...)
    r.registerItemRoutes(authenticated)

    internal := app.Group("/internal/v1", slices.Concat(r.middlewares, r.native.Internal, []gin.HandlerFunc{r.internalAuthentication})...)
    r.registerInternalRoutes(internal)

    return app
}
```

- **Route requirements.** Every authenticated route declares a `dto.RouteRequirement{Scope, Tags}` and the router
  passes it to `r.secured`, which hands it to the native `Route(requirement)` and to the authorization validator:
  `r.secured(dto.RouteRequirement{Scope: scopeItemsWrite, Tags: []string{"step-up"}}, handlers...)`. The default JWT
  validator enforces `Scope` and ignores `Tags`; a stricter middleware — or a native `Route` handler — reads `Tags` to
  enforce extra rules on specific routes. Internal and health routes declare no requirement and do not use `secured`.
  Never branch on tags in a controller.
- **Replacing authentication is a getter change.** The middleware is built in exactly one dependency getter and the
  router only sees the adapter interface. With `--auth none` the getter returns a pass-through and is documented as
  the slot to fill (or attach a native authentication handler to `Authenticated`/`Route` in `GetNativeHttp()`); no
  route, controller or test changes when you fill it.
- **Adding platform middleware is a `GetNativeHttp()` change**, never a router edit: put the handler in the list that
  matches where it must run.
- **The internal key is compared in constant time** and an empty configured key rejects every call (secure default).
- Group middlewares (trace, error handler) apply to `authenticated` and `internal` alike; the `Internal` native list
  and then the internal guard run after them so their errors get the standard error DTO.

## Pre-Built Validator Implementations

These validators are ready to copy into any new project. They live in `internal/integration/entrypoint/middleware/` and implement `adapter.Middleware`. A generated repo ships the payload and path validators; the query, form and file type validators are added when a route first needs them, together with their adapter interface, the router helper (Rule 5) and the `MiddlewareContext` methods they read (Rule 2).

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

type AuthorizationValidator interface {
    Validate(requirement dto.RouteRequirement) Middleware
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

The path value is stored as a plain `string` (handlers read `c.MustGet("id").(string)`). To validate another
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

```go
// File: internal/integration/entrypoint/middleware/authorization.go
package middleware

import (
    "strings"

    "myproject/internal/application/usecase"
    "myproject/internal/integration/adapter"
    "myproject/pkg/errs"
    "<the JWT library>/jwk" // the JWT library's key-set package
    "<the JWT library>/jwt" // the JWT library's token package
)

type authorizationValidator struct {
    listJwkUseCase usecase.ListJwk
}

type authorizationValidatorHandler struct {
    listJwkUseCase usecase.ListJwk
    scope          string
}

func Authorization(listJwkUseCase usecase.ListJwk) adapter.AuthorizationValidator {
    return &authorizationValidator{
        listJwkUseCase: listJwkUseCase,
    }
}

func (a *authorizationValidator) Validate(requirement dto.RouteRequirement) adapter.Middleware {
    return &authorizationValidatorHandler{
        listJwkUseCase: a.listJwkUseCase,
        scope:          requirement.Scope,
    }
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
                if a.scope == scopeName.(string) {
                    return true
                }
            }
            return false
        }

        if scopeStr, ok := scopeObject.(string); ok {
            scopes := strings.Split(scopeStr, " ")
            for _, scope := range scopes {
                if a.scope == scope {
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

## Code Examples

### Example 1 — Main router file (setup & delegation)

```go
// File: internal/infra/server/router/router.go
package router

import (
    "io"
    "net/http"
    "slices"

    "github.com/gin-gonic/gin"

    "myproject/internal/infra/server/middleware"
    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/dto"
    "myproject/internal/integration/entrypoint/enums"
    integrationMiddleware "myproject/internal/integration/entrypoint/middleware"
)

type router struct {
    authorizationValidator adapter.AuthorizationValidator
    payloadValidator       adapter.PayloadValidator
    pathValidator          adapter.PathValidator
    healthController       adapter.HealthController
    itemController         adapter.ItemController
    internalAuthentication gin.HandlerFunc
    middlewares            []gin.HandlerFunc
    native                 NativeHttp
}

func GinRouter(
    healthController adapter.HealthController,
    itemController adapter.ItemController,
    authorizationValidator adapter.AuthorizationValidator,
    payloadValidator adapter.PayloadValidator,
    pathValidator adapter.PathValidator,
    internalAuthentication adapter.Middleware,
    middlewares []adapter.Middleware,
    native NativeHttp,
) *router {
    ginMiddlewares := make([]gin.HandlerFunc, 0, len(middlewares))
    for _, groupMiddleware := range middlewares {
        ginMiddlewares = append(ginMiddlewares, middleware.GinMiddleware(groupMiddleware))
    }
    return &router{
        healthController:       healthController,
        itemController:         itemController,
        authorizationValidator: authorizationValidator,
        payloadValidator:       payloadValidator,
        pathValidator:          pathValidator,
        internalAuthentication: middleware.GinMiddleware(internalAuthentication),
        middlewares:            ginMiddlewares,
        native:                 native,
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

    public := app.Group("")
    r.registerHealthRoutes(public)

    authenticated := app.Group("/v1", slices.Concat(r.middlewares, r.native.Authenticated)...)
    r.registerItemRoutes(authenticated)

    internal := app.Group("/internal/v1", slices.Concat(r.middlewares, r.native.Internal, []gin.HandlerFunc{r.internalAuthentication})...)
    r.registerInternalRoutes(internal)

    return app
}

func (r *router) secured(requirement dto.RouteRequirement, handlers ...gin.HandlerFunc) []gin.HandlerFunc {
    var native []gin.HandlerFunc
    if r.native.Route != nil {
        native = r.native.Route(requirement)
    }
    return slices.Concat(native, []gin.HandlerFunc{middleware.GinMiddleware(r.authorizationValidator.Validate(requirement))}, handlers)
}

func (r *router) validatePayload(errorCode string, entity any) gin.HandlerFunc {
    return middleware.GinMiddleware(r.payloadValidator.Validate(errorCode, entity))
}

func (r *router) validatePath(errorCode string, varType enums.VarType, param string) gin.HandlerFunc {
    return middleware.GinMiddleware(r.pathValidator.Validate(errorCode, varType, param))
}
```

A router that also validates query parameters receives an `adapter.QueryValidator` in `GinRouter` and adds the `validateQuery` helper from Rule 5.

---

### Example 2 — Separate route file

```go
// File: internal/infra/server/router/item_routes.go
package router

import (
    "net/http"

    "github.com/gin-gonic/gin"

    "myproject/internal/infra/server/middleware"
    "myproject/internal/integration/entrypoint/dto"
    "myproject/internal/integration/entrypoint/enums/vartype"
)

const (
    scopeItemsRead  = "items:read"
    scopeItemsWrite = "items:write"
)

func (r *router) registerItemRoutes(v1 *gin.RouterGroup) {
    items := v1.Group("/items")

    items.POST("", r.secured(dto.RouteRequirement{Scope: scopeItemsWrite},
        r.validatePayload("ITM-01400", dto.CreateItem{}),
        middleware.GinHandler(func(c *gin.Context) error {
            request := c.MustGet("CreateItem").(*dto.CreateItem)
            response, err := r.itemController.Create(c.Request.Context(), *request)
            if err != nil {
                return err
            }
            c.JSON(http.StatusCreated, response)
            return nil
        }))...)

    items.GET("", r.secured(dto.RouteRequirement{Scope: scopeItemsRead},
        middleware.GinHandler(func(c *gin.Context) error {
            response, err := r.itemController.List(c.Request.Context())
            if err != nil {
                return err
            }
            c.JSON(http.StatusOK, response)
            return nil
        }))...)

    items.GET("/:id", r.secured(dto.RouteRequirement{Scope: scopeItemsRead},
        r.validatePath("ITM-02400", vartype.UUID, "id"),
        middleware.GinHandler(func(c *gin.Context) error {
            response, err := r.itemController.Get(c.Request.Context(), c.MustGet("id").(string))
            if err != nil {
                return err
            }
            c.JSON(http.StatusOK, response)
            return nil
        }))...)

    items.PUT("/:id", r.secured(dto.RouteRequirement{Scope: scopeItemsWrite},
        r.validatePath("ITM-03400", vartype.UUID, "id"),
        r.validatePayload("ITM-04400", dto.UpdateItem{}),
        middleware.GinHandler(func(c *gin.Context) error {
            request := c.MustGet("UpdateItem").(*dto.UpdateItem)
            response, err := r.itemController.Update(c.Request.Context(), c.MustGet("id").(string), *request)
            if err != nil {
                return err
            }
            c.JSON(http.StatusOK, response)
            return nil
        }))...)

    items.DELETE("/:id", r.secured(dto.RouteRequirement{Scope: scopeItemsWrite, Tags: []string{"step-up"}},
        r.validatePath("ITM-05400", vartype.UUID, "id"),
        middleware.GinHandler(func(c *gin.Context) error {
            if err := r.itemController.Delete(c.Request.Context(), c.MustGet("id").(string)); err != nil {
                return err
            }
            c.Status(http.StatusNoContent)
            return nil
        }))...)
}
```

---

### Example 3 — Health route (separate file)

```go
// File: internal/infra/server/router/health_routes.go
package router

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

func (r *router) registerHealthRoutes(public *gin.RouterGroup) {
    public.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, r.healthController.Check(c.Request.Context()))
    })
}
```

The health route is registered on the `public` group, outside `/v1`: it skips trace, error handling and authorization. `Check` cannot fail, so the handler is a plain `gin.HandlerFunc`.

---

### Example 4 — Dependency wiring & server start

The router is built once by the infra dependency factory; the group middlewares are listed in pipeline order (trace, then error handler), and the native lists come from `GetNativeHttp()`.

```go
// File: internal/infra/dependency/server/router.go
package server

import (
    "net/http"
    "sync"

    "myproject/internal/infra/dependency/entrypoint"
    "myproject/internal/infra/server/router"
    "myproject/internal/integration/adapter"
    "myproject/internal/integration/entrypoint/middleware"
)

var appOnce sync.Once
var appInstance http.Handler

func GetApp() http.Handler {
    if appInstance == nil {
        appOnce.Do(func() {
            appInstance = router.GinRouter(
                entrypoint.GetHealthController(),
                entrypoint.GetItemController(),
                entrypoint.GetAuthorizationValidator(),
                entrypoint.GetPayloadValidator(),
                entrypoint.GetPathValidator(),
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
│  router/          → gin routes, validation chains         │
│  context/gin.go   → Wraps gin.Context → MiddlewareContext │
│  middleware/      → GinMiddleware(), GinHandler(),        │
│                     UnhandledErrors()                     │
│                                                           │
│  ⬇ depends on (via GinMiddleware adapter)                 │
├──────────────────────────────────────────────────────────┤
│ Integration Layer (integration/entrypoint/)               │
│                                                           │
│  adapter/          → Middleware, MiddlewareContext and    │
│                      validator interfaces                 │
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

### Anti-Pattern 2 — Monolithic router file (FORBIDDEN)

```go
// BAD — every controller's routes registered in router.go (split them into <name>_routes.go files)
func (r *router) Route() http.Handler {
    app := gin.New()
    app.GET("/v1/items", ...)
    app.POST("/v1/items", ...)
    app.GET("/v1/orders", ...)
    app.POST("/v1/orders", ...)
    app.GET("/v1/payments", ...)
    return app
}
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

// GOOD — validation via middleware chain; the handler reads the already-validated DTO
items.POST("", r.secured(dto.RouteRequirement{Scope: scopeItemsWrite},
    r.validatePayload("ITM-01400", dto.CreateItem{}),
    middleware.GinHandler(func(c *gin.Context) error {
        request := c.MustGet("CreateItem").(*dto.CreateItem)
        ...
    }))...)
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

## Quick Reference Checklist

When creating or reviewing router infrastructure, verify every item:

- [ ] Framework context wrapped in custom context implementing `adapter.MiddlewareContext`
- [ ] `GinMiddleware()` adapter converts `adapter.Middleware` → `gin.HandlerFunc`; route handlers are `func(c *gin.Context) error` wrapped in `GinHandler()`
- [ ] Integration layer has ZERO framework imports (no HTTP framework packages)
- [ ] Router split into separate files per controller/domain
- [ ] Main router file only handles setup, global middleware, and delegation
- [ ] Router has the `public`, `authenticated` and `internal` groups; authenticated routes declare a `dto.RouteRequirement`
- [ ] Routes with a requirement use `r.secured(requirement, handlers...)...`; validation done via middleware chain helpers (`validatePayload`, `validatePath`; `validateQuery` once a route needs it)
- [ ] Validated data accessed via `c.MustGet()` in handlers
- [ ] Custom middlewares live in `integration/entrypoint/middleware/`
- [ ] Validator adapter interfaces live in `integration/adapter/` (the implementing layer)
- [ ] Error codes passed to validators for consistent error responses
- [ ] Native HTTP order: recovery → `Engine` → `Global` → unhandled errors → CORS → trace → error handler → `Authenticated` / `Internal` (+ API-key check) → `Route(requirement)` → authorization → validation → handler
- [ ] Native gin handlers attached only in `GetNativeHttp()` (`internal/infra/dependency/server/http_native.go`), never by editing the router
- [ ] Error handler never overwrites a response already written (`ctx.Written()`)
- [ ] Follows the comments skill — no inline comments, no unnecessary Go doc comments (see comments.md)
