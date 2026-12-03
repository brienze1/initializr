# Research — INIT-017 native HTTP seam

All findings are read from `origin/main` @ `2e29681`. Every decision below is final.

## R1 — Where the `NativeHttp` type lives

- **Decision**: the struct type is declared in the router package,
  `internal/infra/server/router/native_http.go` (`router.NativeHttp`), one file per server option. The getter file
  `internal/infra/dependency/server/http_native.go` holds `GetNativeHttp() router.NativeHttp` and
  `SetNativeHttp(native router.NativeHttp)`.
- **Rationale**: `internal/infra/dependency/server/router.go` already imports `internal/infra/server/router` (it calls
  `router.GinRouter(...)`/`router.FiberRouter(...)`). If the type lived in the dependency package the router would
  have to import it back — an import cycle. Declaring the type next to its consumer and building it in the getter is
  exactly how every other getter returns a type owned elsewhere (e.g. `GetTracerProvider() trace.TracerProvider`).
  The seam test still edits only the getter body.
- **Alternatives**: a type in `internal/infra/dependency/server` (cycle — rejected); a new package
  `internal/infra/server/native` (an extra package for one struct — rejected, the router package is its only reader).

## R2 — Default getter body (behaviour preserved)

- Today gin does `app.Use(middleware.GinTelemetry())` and fiber `app.Use(middleware.FiberTelemetry())` right after
  recovery, only `[[if has "otel"]]` (`options/server/*/internal/infra/server/router/router.go.tmpl`).
- **Decision**: with `otel` the default `Engine` is `func(app *gin.Engine) { app.Use(middleware.GinTelemetry()) }`
  (fiber: `func(app *fiber.App) { app.Use(middleware.FiberTelemetry()) }`); without `otel` it is a no-op
  `func(*gin.Engine) {}`. `Global`, `Authenticated`, `Internal` are `nil`; `Route` is
  `func(dto.RouteRequirement) []gin.HandlerFunc { return nil }`. Every field is written out in the default literal so
  a reader sees all five slots. The router still treats a nil `Engine`/`Route` as absent (a team may zero them).
- Because `Engine` runs right after recovery, telemetry keeps exactly today's position (before CORS, unhandled
  errors and groups), so the existing `@tracing_*` scenarios are unaffected.

## R3 — Applying the five parts in the router (order of the issue)

- **gin** (`router.Route()`): `gin.New()` → `app.Use(gin.RecoveryWithWriter(io.Discard))` → `Engine(app)` →
  `app.Use(native.Global...)` (gin accepts an empty variadic) → `UnhandledErrors()` → CORS → health group →
  (worker-mode early return) → `/v1` group with `r.middlewares` then `native.Authenticated` → `/internal/v1` group
  with `r.middlewares`, `native.Internal`, then the internal API-key middleware.
- **fiber**: `fiber.New(config)` → `recover.New()` → `Engine(app)` → each `native.Global` handler with its own
  `app.Use(h)` (fiber v2 `Use` with no handler panics, so the router loops instead of spreading) → CORS → health →
  (worker early return) → groups as for gin, each handler added with `group.Use(h)` in a loop.
- **Per route**: today routes call `r.authenticate(requirement)` as one handler argument. Go cannot spread a slice in
  the middle of a variadic call, so each authenticated route becomes
  `items.POST("", r.secured(requirement, r.validatePayload(...), handler)...)`, where
  `secured(requirement, handlers...)` returns `native.Route(requirement)` (cloned; nothing if `Route` is nil) + the
  authorization validator + `handlers`. gin `POST(path, ...HandlerFunc)` and fiber v2 `Post(path, ...Handler)` both
  take a variadic list. `r.authenticate` is folded into `secured` (no dead helper). Internal and health routes
  declare no requirement, so the per-route rule is not consulted for them.

## R4 — A response a native handler already wrote is never overwritten

- gin: `GinHandler`/`ginCtx.Next()` hand errors recorded with `c.Error` to the neutral error-handler middleware,
  which today always writes `ctx.Status(code).JSON(dto)`. A native gin handler doing `c.AbortWithStatusJSON(403, …)`
  plus `c.Error(err)` (or `c.AbortWithError(403, err)`) would get a second body appended. `UnhandledErrors()` already
  checks `Writer.Written()`.
- fiber: a native handler that writes and returns an error reaches the error-handler middleware inside groups, and
  fiber's default app `ErrorHandler` outside groups (it would replace the body with the error text).
- **Decision**:
  1. Add `Written() bool` to `adapter.MiddlewareContext` (integration, framework-free). gin: `c.Writer.Written()`;
     fiber: `len(c.Response().Body()) > 0`.
  2. The neutral error-handler middleware still maps (and so logs) the error, then returns `nil` without writing when
     `ctx.Written()` is true.
  3. fiber gets an app-level `ErrorHandler` in `internal/infra/server/middleware/fiber_middleware.go`
     (`UnhandledErrors(c *fiber.Ctx, err error) error`): if the body is already written return `nil`, else delegate
     to `fiber.DefaultErrorHandler` — identical to today for every default path (nothing in the default code writes
     before returning an error).
- **Alternatives**: dropping the error inside `ginCtx.Next()` (loses the log line, gin-only — rejected).

## R5 — Native locals readable through the neutral context (issue item 3)

- gin: `ginCtx.Locals(key)` reads `c.Get(key)` — the same store `c.Set` writes. fiber: `fiberCtx.Locals(key)` is
  `c.Locals(key)` — the same store a native `c.Locals(key, v)` writes. **Verified for both; no change needed.**
- **Decision (locals → request context)**: a generic neutral middleware in
  `internal/integration/entrypoint/middleware/context_from_locals.go`:
  `NewContextFromLocalsMiddleware(keys ...string) adapter.Middleware` copies every present local into the request
  context (`ctx.SetContext(context.WithValue(ctx.Context(), localsKey(key), value))`, typed unexported key, missing
  locals skipped), and `LocalFromContext(ctx context.Context, key string) any` reads it back. Controllers call
  `LocalFromContext(ctx, "caller")` without importing the framework. Because native group handlers run *after* the
  neutral group list, a team places it after its native handler, wrapped: gin
  `middleware.GinMiddleware(integrationMiddleware.NewContextFromLocalsMiddleware("caller"))` in the same native list
  (fiber: `middleware.FiberMiddleware(...)`). gin's `SetContext` replaces `c.Request`; fiber's sets the user context —
  both are what the routes pass to controllers (`c.Request.Context()`, `c.UserContext()`).
- It is not wired by default (default behaviour unchanged); the generated BDD example uses it, so `deadcode -test`
  sees it reachable.

## R6 — Generated BDD example (one app per process)

- `test/integration/steps/step_definitions_test.go` starts the app once (`serverInit.Do`) and builds dependencies
  once (`testInit.Do`). **Decision**: in `newTestUtils`, before the app starts, the suite calls
  `server.SetNativeHttp(nativeHttpExample(server.GetNativeHttp(), &test.nativeArmed))`, which keeps the default
  `Engine` (telemetry with `otel`) and appends example handlers that act only while `test.nativeArmed` (an
  `atomic.Bool`) is true. `before()` disarms it; the step `Given the native HTTP example is enabled` arms it.
- Example handlers (server-specific file `test/integration/steps/native_http_example_test.go`, generic names only):
  - Global: sets response header `X-Native-Global: on`; with `X-Native-Global-Reject: true` it writes
    `403 {"code":"NATIVE-03403"}` and signals the error (gin `c.Error` + abort, fiber returns an error) — exercises the
    out-of-group guard (fiber app `ErrorHandler`).
  - Authenticated: missing `X-Native-Tenant` → writes `403 {"code":"NATIVE-01403"}` **and** signals the error the
    framework's usual way (gin `c.Error`, fiber returns an error) — this is what exercises R4; otherwise stores the
    header value in locals under `tenant`; followed by the wrapped `NewContextFromLocalsMiddleware("tenant")`.
  - Route: for a requirement tagged `step-up` without `X-Native-Step-Up: true` → `403 {"code":"NATIVE-02403"}`;
    otherwise sets `X-Native-Scope: <requirement.Scope>` and
    `X-Native-Tenant-Seen: <LocalFromContext(request context, "tenant")>`.
- New generic response steps: `the response header "<name>" should be "<value>"` and
  `the response header "<name>" should not exist` (the `response` struct gains the headers).

## R7 — initializr seam test (decided with the user)

- Today `features/gate/seam.feature` copies `testdata/seam/<server>/…` including
  `internal/infra/server/middleware/header_check.go` and a modified `internal/infra/dependency/server/router.go`, and
  allows changes under `internal/infra/dependency`, `internal/infra/server` and `cmd`.
- **Decision**: remove `header_check.go` and the modified `router.go` from the testdata; add
  `internal/infra/dependency/server/http_native.go` whose getter body holds (a) an inline native auth check on the
  authenticated and internal groups that rejects only requests carrying `X-Example-Blocked: true`, (b) an engine hook
  that installs the team's own inline tracing middleware — server spans started through the global telemetry API
  (`otel.Tracer`, propagator extract), named `METHOD route`, `/health` skipped — instead of the default telemetry
  (user decision), and (c) a per-route rule that rejects only requests whose `X-Example-Deny-Scope` equals the route's
  scope. The inline tracing middleware starts the span with the extracted parent, stores it in the request context
  (gin `c.Request = c.Request.WithContext(ctx)`, fiber `c.SetUserContext(ctx)`) so publish spans join the same trace
  (`@tracing_publish`), calls the next handler, then names the span from the matched route (gin `c.FullPath()`,
  fiber `c.Route().Path` read after `c.Next()`) and ends it. The scenario asserts the new file is in `git status` and that
  `git status --porcelain --untracked-files=all -- . :!internal/infra/dependency` is empty, then the full
  `make bdd` and `make check-imports` pass.
- The inline tracing uses only modules the `otel` atom already locks (`go.opentelemetry.io/otel`, `/trace`,
  `/propagation`), so no lockfile change is needed for the seam.

## R8 — Skills, docs and initializr scenarios touched

- `templates/go/claude/skills/core/replacing-a-client.md.tmpl`: new "## Framework-native middleware and engine setup"
  table + the two auth-replacement options; the "Add your platform's middleware … to the list passed to the router"
  paragraph is rewritten to point at the native section (section header "## Authenticated route group middleware"
  stays — `@replacing_a_client_default` asserts it).
- `templates/go/claude/skills/options/server/{fiber,gin}/rest-router.md`: Rule 8 becomes the six-step order; the
  `MiddlewareContext` listing gains `Written()`; the locals → context path is documented.
- `templates/go/claude/skills/core/dependency-injection.md`: the server dependency folder lists `http_native.go`.
- `templates/go/claude/skills/core/architecture.md`: the `server/router/` tree shows `native_http.go`.
- `make sync-skills` mirrors the default (fiber) variants into `.claude/skills/`.
- `features/generate/generate_otel.feature` `@…` outline (line 54) asserts the telemetry call in `router.go`; it moves
  to `internal/infra/dependency/server/http_native.go`.
- Golden (`test/integration/testdata/golden/default.{files,sha256}`) is regenerated on purpose.
