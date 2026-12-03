---
description: "Task list for INIT-017 — framework-native HTTP seam"
---

# Tasks: Framework-native HTTP middleware and engine hooks as a dependency getter

**Input**: `specs/INIT-017-native-http-seam/` — [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/native-http.md](contracts/native-http.md), [quickstart.md](quickstart.md)

**Tests**: MANDATORY (constitution IV, BDD-first). Red scenarios come first; `/create-tests` writes T003–T009.

**Organization**: grouped by user story; inside each story, work follows the CLAUDE.md block order (Tests → Integration·In
→ Infrastructure → Tests green → Skills). Template paths are under `templates/go/`; "both servers" means the same
change in `options/server/gin/` and `options/server/fiber/` with each framework's own types.

## Format: `[ID] [P?] [Story] Description`

---

## Phase 1: Setup

- [x] T001 Branch `init-017` from a freshly fetched `origin/main` (already done by `/spec-task`); confirm `make bdd-fast` is green before any change
- [x] T002 Load the Tests block skills (`bdd-testing.md`, `bdd-feature-files.md`, `bdd-step-definitions.md`, `testing-setup.md`, `mock-generic.md`) before writing the red scenarios

---

## Phase 2: Foundational — red scenarios (BDD-first)

**Purpose**: every scenario below must be run and proven red before implementation starts.

- [x] T003 [P] Create `test/integration/features/generate/generate_native_http.feature` (`@all @native_http`): for `--server fiber` and `--server gin` (outline), the generated repo has `internal/infra/server/router/native_http.go` containing `type NativeHttp struct` and the server's own handler type (`gin.HandlerFunc` / `fiber.Handler`, the other absent), `internal/infra/dependency/server/http_native.go` containing `func GetNativeHttp() router.NativeHttp` and `func SetNativeHttp(native router.NativeHttp)`, `internal/infra/dependency/server/router.go` containing `GetNativeHttp()`, `internal/integration/entrypoint/middleware/context_from_locals.go` containing `NewContextFromLocalsMiddleware` and `LocalFromContext`, `internal/integration/entrypoint/dto/route_requirement.go` still containing `Scope string` and `Tags  []string`, no `reflect` in the new files, `test/integration/features/native/native_http.feature` exists, and `.claude/skills/rest-router.md` contains the six-step order heading text `Native HTTP order`; default generation's `http_native.go` does not contain `Telemetry`
- [x] T004 [P] Update `test/integration/features/generate/generate_otel.feature` outline at line 54: `internal/infra/dependency/server/http_native.go` should contain `middleware.<handler>()` and `internal/infra/server/router/router.go` should not contain `Telemetry`
- [x] T005 [P] Add `@replacing_a_client_native` to `test/integration/features/generate/generate_replacing_a_client.feature`: default and `--auth none` repos' `.claude/skills/replacing-a-client.md` contain `## Framework-native middleware and engine setup`, `internal/infra/dependency/server/http_native.go`, `GetNativeHttp() router.NativeHttp`, `SetNativeHttp`, `--auth none` and `GetAuthorizationValidator`; and do not contain `Add your platform's middleware`
- [x] T006 [P] Create the generated feature `templates/go/blocks/api/test/integration/features/native/native_http.feature.tmpl` (`@all @native_http`) with the Background of `items_internal.feature.tmpl` (jwt token / http-client stub templated the same way, then `POST /v1/items` and save `item_id`) and the five scenarios of plan.md (`@native_http_global`, `@native_http_authenticated`, `@native_http_route`, `@native_http_context`, `@native_http_disabled`) using only the steps `Given the native HTTP example is enabled`, `the header contains the key "…" with "…"`, `I call …`, `the status returned should be …`, `the response should contain the field "code" equal to "…"`, `the response header "…" should be "…"`, `the response header "…" should not exist`
- [x] T007 [P] Update `test/integration/features/gate/seam.feature`: expected `git status` lines become `internal/infra/dependency/database/main_db.go`, `internal/infra/dependency/database/rabbitmq.go`, `internal/infra/dependency/messaging/rabbitmq_item_events.go`, `internal/infra/dependency/telemetry/tracer_provider.go`, `internal/infra/dependency/server/http_native.go`; the scope guard becomes `git status --porcelain --untracked-files=all -- . :!internal/infra/dependency` → empty; scenario title names the native HTTP seam
- [x] T008 Replace the seam testdata for both servers: delete `test/integration/testdata/seam/{gin,fiber}/internal/infra/server/middleware/header_check.go` and `test/integration/testdata/seam/{gin,fiber}/internal/infra/dependency/server/router.go`; add `test/integration/testdata/seam/{gin,fiber}/internal/infra/dependency/server/http_native.go` (module `github.com/acme/orders`) whose `GetNativeHttp` body holds the inline auth check (403 only for `X-Example-Blocked: true`) in `Authenticated` and `Internal`, the engine hook installing an inline tracing middleware (decision R7: `otel.Tracer`, propagator extract, span stored in the request context, named `METHOD route` after the next handler, `/health` skipped), and a `Route` rule rejecting with 403 only when `X-Example-Deny-Scope` equals `requirement.Scope`
- [x] T009 Run `make bdd-fast TAG=@native_http`, `TAG=@otel`, `TAG=@replacing_a_client` and `make bdd TAG=@seam` (gate_full scenario) and record that the new/changed scenarios fail for the expected reason (files/sections missing)

**Checkpoint**: all new scenarios red.

---

## Phase 3: User Story 2 — default generation behaves exactly as before (P1) 🎯 foundation of the seam

**Goal**: the struct, getter and router consumption exist with a default that reproduces today's behaviour.

**Independent test**: `make bdd TAG=@gate` green with no generated scenario changed; T004 green.

### Integration·In (load `controllers.md`, `error-handler.md`, `dtos.md`, `adapters.md` + baseline)

- [x] T010 [US2] Add `Written() bool` to `templates/go/blocks/api/internal/integration/adapter/middleware_context.go.tmpl`
- [x] T011 [US2] In `templates/go/blocks/api/internal/integration/entrypoint/middleware/error_handler.go.tmpl`, after `e.errorHandler.Handle(...)` return `nil` without writing when `ctx.Written()` is true

### Infrastructure (load `dependency-injection.md`, `properties.md`, `rest-router.md` + baseline)

- [x] T012 [P] [US2] Implement `Written()` in `templates/go/options/server/gin/internal/infra/server/context/gin.go.tmpl` (`g.ctx.Writer.Written()`) and `templates/go/options/server/fiber/internal/infra/server/context/fiber.go.tmpl` (`len(f.ctx.Response().Body()) > 0`)
- [x] T013 [P] [US2] Add `UnhandledErrors(c *fiber.Ctx, err error) error` to `templates/go/options/server/fiber/internal/infra/server/middleware/fiber_middleware.go.tmpl` (return `nil` when the body is already written, else `fiber.DefaultErrorHandler(c, err)`)
- [x] T014 [P] [US2] Create `templates/go/options/server/gin/internal/infra/server/router/native_http.go.tmpl` and `templates/go/options/server/fiber/internal/infra/server/router/native_http.go.tmpl` with the `NativeHttp` struct and field doc comments exactly as in contracts/native-http.md
- [x] T015 [US2] Rewrite `templates/go/options/server/gin/internal/infra/server/router/router.go.tmpl`: add `native NativeHttp` field and `GinRouter` parameter (after `middlewares`, before `servesApi`); `Route()` applies recovery → `Engine` (nil-checked) → `Global` → `UnhandledErrors()` → CORS → health → worker early return → `/v1` with `r.middlewares` + `native.Authenticated` → `/internal/v1` with `r.middlewares` + `native.Internal` + internal API key; remove the `[[if has "otel"]]` telemetry line; replace `authenticate` with `secured(requirement dto.RouteRequirement, handlers ...gin.HandlerFunc) []gin.HandlerFunc` (cloned `native.Route(requirement)` when non-nil, then the authorization validator, then `handlers`)
- [x] T016 [US2] Same for `templates/go/options/server/fiber/internal/infra/server/router/router.go.tmpl` with `FiberRouter`, `fiber.New(fiber.Config{DisableStartupMessage: true, ErrorHandler: middleware.UnhandledErrors})`, one `Use(h)` per native handler (fiber `Use` with no handler panics), `secured(...) []fiber.Handler`
- [x] T017 [P] [US2] Change every authenticated route in `templates/go/options/server/gin/internal/infra/server/router/item_routes.go.tmpl` and `templates/go/options/server/fiber/internal/infra/server/router/item_routes.go.tmpl` to `items.<METHOD>(path, r.secured(dto.RouteRequirement{…}, <validators>, <handler>)...)`, keeping every requirement, validator and error code
- [x] T018 [P] [US2] Create `templates/go/options/server/gin/internal/infra/dependency/server/http_native.go.tmpl` and `templates/go/options/server/fiber/internal/infra/dependency/server/http_native.go.tmpl`: `nativeHttpOnce sync.Once`, `nativeHttpInstance *router.NativeHttp`, `GetNativeHttp()` building the default literal with all five fields (`Engine` = telemetry `app.Use(middleware.<Gin|Fiber>Telemetry())` `[[if has "otel"]]`, no-op func otherwise; lists `nil`; `Route` returning `nil`), `SetNativeHttp` assigning only; doc comment "edit only this body to attach framework-native middleware"
- [x] T019 [US2] Pass `GetNativeHttp()` to the router in `templates/go/options/server/gin/internal/infra/dependency/server/router.go.tmpl` and `templates/go/options/server/fiber/internal/infra/dependency/server/router.go.tmpl`
- [x] T020 [US2] Generate fiber and gin repos (± `otel`, ± worker), run `make sort-imports`, `go build ./...`, `make bdd` in each; then `make templates-gomod` and confirm no diff in `templates/go/modules/`

**Checkpoint**: T004 green; generated suites unchanged and green.

---

## Phase 4: User Story 3 — locals reach the request context (P2)

**Goal**: a neutral way for controllers to read values native handlers stored.

**Independent test**: generated `@native_http_context` green on both servers (run in Phase 5's T025).

Integration·In (load `controllers.md`, `error-handler.md`, `dtos.md`, `adapters.md` + baseline):

- [x] T021 [US3] Create `templates/go/blocks/api/internal/integration/entrypoint/middleware/context_from_locals.go.tmpl`: unexported `type localsKey string`; `NewContextFromLocalsMiddleware(keys ...string) adapter.Middleware` whose `Handle` copies each non-nil `ctx.Locals(key)` into `ctx.SetContext(context.WithValue(ctx.Context(), localsKey(key), value))` then returns `ctx.Next()`; `LocalFromContext(ctx context.Context, key string) any`.

---

## Phase 5: User Story 1 — attach native middleware by editing one getter (P1)

**Goal**: the generated example and the seam test prove all four native behaviours.

**Independent test**: generated `@native_http` green on both servers; `@seam` green.

### Tests block (load the Tests skills again)

- [x] T022 [US1] In `templates/go/blocks/api/test/integration/steps/when_http_steps_test.go.tmpl` store `httpResponse.Header` in `response` (new `headers http.Header` field in `templates/go/base/test/integration/steps/step_definitions_test.go.tmpl`); in `templates/go/blocks/api/test/integration/steps/then_response_steps_test.go.tmpl` add steps `^the response header "([^"]*)" should be "([^"]*)"$` and `^the response header "([^"]*)" should not exist$`
- [x] T023 [P] [US1] Create `templates/go/options/server/gin/test/integration/steps/native_http_example_test.go.tmpl` and `templates/go/options/server/fiber/test/integration/steps/native_http_example_test.go.tmpl`: `nativeHttpExample(base router.NativeHttp, armed *atomic.Bool) router.NativeHttp` keeping `base.Engine`, appending the Global (incl. the `X-Native-Global-Reject` path)/Authenticated/Route handlers of decision R6 (each passes through when `armed` is false; the authenticated reject writes `403 {"code":"NATIVE-01403"}` and also records `c.Error` (gin) / returns an error (fiber); the tenant local is followed by the wrapped `NewContextFromLocalsMiddleware("tenant")`, which runs on every request even when unarmed so the missing-local path is exercised; the route rule reads `LocalFromContext`); the step `^the native HTTP example is enabled$` (`registerGivenNativeHttpSteps`) lives in the shared `templates/go/blocks/api/test/integration/steps/given_native_http_steps_test.go.tmpl`
- [x] T024 [US1] In `templates/go/base/test/integration/steps/step_definitions_test.go.tmpl`: add `nativeArmed atomic.Bool` to `testUtils`, call `server.SetNativeHttp(nativeHttpExample(server.GetNativeHttp(), &test.nativeArmed))` in `newTestUtils` before the app starts, `t.nativeArmed.Store(false)` in `before()`, register `registerGivenNativeHttpSteps`
- [x] T025 [US1] Make T006's generated feature green on fiber and gin (default, `--auth none`, `--entrypoint api,worker`, `--with otel,http-client`); `make sort-imports`, `make validate` in each generated repo
- [x] T026 [US1] Make T003 and T007/T008 (`make bdd TAG=@seam`) green for both servers

**Checkpoint**: US1 delivered.

---

## Phase 6: User Story 4 — documentation and skills (P3)

**Goal**: generated skills explain the seam, the order and auth replacement; the platform-middleware router advice is gone.

**Independent test**: T005 and T003's skill assertions green; `@skill_drift` green; `@vendor_neutrality` green.

- [x] T027 [P] [US4] In `templates/go/claude/skills/core/replacing-a-client.md.tmpl`: add `## Framework-native middleware and engine setup` (table: File `internal/infra/dependency/server/http_native.go`, Function `GetNativeHttp() router.NativeHttp`, Returns the five-part struct of the selected server, Test hook `SetNativeHttp`), a short order summary pointing to `rest-router.md`, the locals → context path, the two warnings of contracts/native-http.md (per-route handlers run before the authorization validator; `--auth none` leaves `/v1` open until an authentication handler is attached), slice order within a list, and "Bringing your own authentication" with the two options (`--auth none` + `Authenticated`/`Internal`/`Route`; or keep `--auth jwt` and return a pass-through from `GetAuthorizationValidator`); rewrite the `## Authenticated route group middleware` paragraph to cover neutral `adapter.Middleware` only and point native/platform middleware to the new section (drop "Add your platform's middleware")
- [x] T028 [P] [US4] In `templates/go/claude/skills/options/server/gin/rest-router.md` and `templates/go/claude/skills/options/server/fiber/rest-router.md`: replace Rule 8 with "Native HTTP order" (the six steps of contracts/native-http.md), add `Written()` to the `MiddlewareContext` listing and the context wrapper example, document `secured(...)` in Rule 5, the native handler rules (write to reject; no overwrite) and `NewContextFromLocalsMiddleware` / `LocalFromContext`; update the router example code to match T015/T016
- [x] T029 [P] [US4] In `templates/go/claude/skills/core/dependency-injection.md` list `internal/infra/dependency/server/http_native.go` (`GetNativeHttp`/`SetNativeHttp`) next to the server getter; in `templates/go/claude/skills/core/architecture.md` add `native_http.go` under `server/router/`
- [x] T030 [US4] Run `make sync-skills`; `make bdd-fast TAG=@skill_drift`, `TAG=@replacing_a_client`, `TAG=@vendor_neutrality` green

---

## Phase 7: Polish & cross-cutting

- [x] T031 Regenerate the golden from `new go --name orders --module github.com/acme/orders` into `test/integration/testdata/golden/default.files` and `default.sha256`; confirm the file-list diff is exactly the three new files (`internal/infra/server/router/native_http.go`, `internal/infra/dependency/server/http_native.go`, `internal/integration/entrypoint/middleware/context_from_locals.go`) plus `test/integration/features/native/native_http.feature` and `test/integration/steps/native_http_example_test.go`, and checksum changes only in seam-related files (router, routes, contexts, middleware adapter, error-handler middleware, dependency router getter, test steps, skills)
- [x] T032 `make sort-imports` and `make validate` in initializr
- [x] T033 `make bdd` (incl. `@gate`) and `make gate-full` green
- [x] T034 Self-review against the CLAUDE.md checklist and `/refactor-diff` until clean; grep generated output of every gated combination for company/product/platform-library names (none)

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 (red) → Phase 3 (US2: struct, getter, router — everything else builds on it) → Phase 4 (US3:
  T021 middleware) → Phase 5 (US1 example + seam) → Phase 6 (US4 docs) → Phase 7.
- US1 depends on US2 (the seam must exist) and on T021; US4 depends on the final API names (T014–T019, T021).

## Parallel Opportunities

- T003–T007 (different feature files).
- T012, T013, T014 (different files); T017, T018 after T014.
- T023 gin/fiber files in parallel; T027–T029 skill files in parallel.

## Implementation Strategy

MVP = US2 + US1 (P1): the seam exists, default unchanged, and a team can attach native pieces by editing one getter.
US3 and US4 complete the feature in the same PR; nothing merges until T033 is green.
