# Tasks: Readable framework-free routes — group, verb, middlewares

**Input**: `specs/INIT-023-readable-routes/` (spec.md, plan.md, research.md, data-model.md, contracts/http-routes.md)

**Tests**: BDD-first is mandatory in this repo (constitution IV). initializr's own scenarios are written red first.
Behaviour is proven by the generated repos' unchanged suites through the gates.

All template paths are under `templates/go/`. Blocks follow `CLAUDE.md` (path inside the template → block).

## Phase 1: Setup

- [ ] T001 Confirm the branch is `init-023` off a freshly fetched `origin/main` and `make build` passes (repo root)

## Phase 2: Foundational (Tests block, red first)

- [ ] T002 Rewrite `test/integration/features/generate/generate_routes.feature` per plan.md "BDD coverage": `@generate_routes_declared`, `@generate_routes_contract`, `@generate_routes_removed`, `@generate_routes_identical`, `@generate_routes_skills`, plus the new `@generate_routes_binding`
- [ ] T003 [P] Change `@auth_route_groups` in `test/integration/features/generate/generate_auth.feature` from `routegroup.Internal` to `groups.Internal`
- [ ] T004 Run `make bdd TAG=@generate_routes` and `make bdd TAG=@auth_route_groups`, and record that the new assertions fail (red)

## Phase 3: User Story 1 — Read a route top to bottom (P1) 🎯 MVP

**Goal**: route declarations in group + verb + middlewares form, framework-free and identical for both servers.
**Independent test**: `@generate_routes_declared`, `@generate_routes_contract`, `@generate_routes_identical` green.

Integration·In block (load `controllers.md`, `error-handler.md`, `dtos.md`, `adapters.md` + baseline):

- [ ] T005 [P] [US1] Create `templates/go/blocks/api/internal/integration/adapter/router.go.tmpl` with the `Router` interface (`Group`, `Get`, `Post`, `Put`, `Patch`, `Delete`) from data-model.md
- [ ] T006 [P] [US1] Change `templates/go/blocks/api/internal/integration/adapter/authorization_validator.go.tmpl` to `Validate(scope string, tags ...string) Middleware` and add `AuthorizationMiddleware` (`Middleware` + `Requirement() dto.RouteRequirement`)
- [ ] T007 [US1] Rewrite `templates/go/blocks/api/internal/integration/entrypoint/route/route.go.tmpl`: delete `type Route`, keep `Handler`, add `Groups` and `Routes`
- [ ] T008 [US1] Rewrite `templates/go/blocks/api/internal/integration/entrypoint/route/health.go.tmpl` as a `health` struct whose `Register` calls `groups.Public.Get("/health", ...)` (the `.Databases` / `worker` conditionals in the handler body stay as they are)
- [ ] T009 [US1] Rewrite `templates/go/blocks/api/internal/integration/entrypoint/route/item.go.tmpl` exactly as contracts/http-routes.md: an `item` struct holding controller, authorization, payload and path, `func Item(controller, authorization, payload, path) Routes`, and the `getItem()` method shared by the authenticated and internal GET
- [ ] T010 [US1] Delete `templates/go/blocks/api/internal/integration/entrypoint/enums/route_group.go.tmpl` and `templates/go/blocks/api/internal/integration/entrypoint/enums/routegroup/value.go.tmpl`
- [ ] T011 [P] [US1] Change `templates/go/options/auth/jwt/internal/integration/entrypoint/middleware/authorization.go.tmpl`: `Validate(scope, tags...)` builds a handler holding `dto.RouteRequirement{Scope, Tags}`, checks `requirement.Scope`, and adds `Requirement()`
- [ ] T012 [P] [US1] Change `templates/go/options/auth/none/internal/integration/entrypoint/middleware/open_authentication.go.tmpl` the same way (pass-through handler with `Requirement()`)

Infrastructure block (load `dependency-injection.md`, `properties.md`, `rest-router.md` + baseline):

- [ ] T013 [P] [US1] Create `templates/go/options/server/fiber/internal/infra/server/router/fiber_routes.go.tmpl`: `fiberRoutes{router fiber.Router; native func(dto.RouteRequirement) []fiber.Handler}` implementing `adapter.Router`. Its `handlers()` inserts `native(requirement)` before each `adapter.AuthorizationMiddleware` and wraps each middleware with `middleware.FiberMiddleware`
- [ ] T014 [P] [US1] Create `templates/go/options/server/gin/internal/infra/server/router/gin_routes.go.tmpl`, the same over `*gin.RouterGroup` with `middleware.GinMiddleware`
- [ ] T015 [US1] Rewrite `templates/go/options/server/fiber/internal/infra/server/router/router.go.tmpl`: take `[]route.Routes` (no authorization validator), build the three groups as today, and call `Register(route.Groups{...})` on each declaration
- [ ] T016 [US1] Rewrite `templates/go/options/server/gin/internal/infra/server/router/router.go.tmpl` the same way
- [ ] T017 [P] [US1] Change `templates/go/options/server/fiber/internal/infra/dependency/server/router.go.tmpl` to pass `[]route.Routes{route.Health(..), route.Item(GetItemController(), GetAuthorizationValidator(), GetPayloadValidator(), GetPathValidator())}` (one argument per line, golines 150) and drop the validator argument
- [ ] T018 [P] [US1] Change `templates/go/options/server/gin/internal/infra/dependency/server/router.go.tmpl` the same way
- [ ] T019 [US1] Run `make sort-imports` and `make bdd TAG=@generate_routes_declared` (then `_contract`, `_identical`, `_binding`, `_removed`) until green

## Phase 4: User Story 2 — Behaviour is unchanged (P1)

**Goal**: every generated suite passes unchanged. **Independent test**: `@gate` and `@gate_full` green.

- [ ] T020 [US2] Create `templates/go/options/server/fiber/internal/infra/server/router/discarded_routes.go.tmpl`, rendered only with `worker` (the whole file is wrapped in `[[if has "worker"]]`): a no-op `adapter.Router` whose `Group` returns itself
- [ ] T021 [US2] Create `templates/go/options/server/gin/internal/infra/server/router/discarded_routes.go.tmpl`, the same
- [ ] T022 [US2] In both `router.go.tmpl`, worker mode (`!r.servesApi`) passes discarded routes for `Authenticated`/`Internal` and calls `register` before the fiber catch-all `app.Use` (`RTE-01404`). Gin keeps `NoRoute`
- [ ] T023 [US2] Regenerate `test/integration/testdata/golden/default.files` and `default.sha256` from a default `new go --name orders --module github.com/acme/orders` (go.mod/go.sum excluded, as today), then run `make bdd TAG=@golden`
- [ ] T024 [US2] Run `make templates-gomod` and confirm `templates/go/modules/` has no diff (no new imports)
- [ ] T025 [US2] Run `make bdd` (6-combination `@gate`) until green

## Phase 5: User Story 3 — Native per-route hook keeps working (P2)

**Goal**: `NativeHttp.Route` still runs before authorization with scope and tags.
**Independent test**: the generated `native/native_http.feature` passes for fiber and gin inside the gate.

- [ ] T026 [US3] Run `make bdd TAG=@native_http`. It passes unchanged: `router.go` and `*_routes.go` use no `reflect`, and `native_http.go` still declares `Route func(requirement dto.RouteRequirement)`
- [ ] T027 [US3] Confirm the generated native example scenarios (`step-up` rejected with `NATIVE-02403`, scope echoed in `X-Native-Scope`) pass in the gin and fiber gate combinations (`make gate-full` covers gin)

## Phase 6: User Story 4 — The skills teach the new shape (P2)

**Goal**: generated skills describe group + verb + middlewares. **Independent test**: `@generate_routes_skills` and
`@skill_drift` green.

Skills are documents; each example inside follows its own block's rules.

- [ ] T028 [P] [US4] Rewrite the route sections of `templates/go/claude/skills/options/server/fiber/rest-router.md`: declarations with `Register(groups Groups)`, authorization as the first middleware, the run order, the `""` root path, the binding (`fiberRoutes`, native-hook insertion before `adapter.AuthorizationMiddleware`), worker discarded routes. Remove `Requirement:`, `Validations:`, `routegroup` and `route.Route`
- [ ] T029 [P] [US4] Same for `templates/go/claude/skills/options/server/gin/rest-router.md`
- [ ] T030 [P] [US4] Update `templates/go/claude/skills/blocks/api/controllers.md` (how a controller is exposed through `route.Item` / `Register`)
- [ ] T031 [P] [US4] Update `templates/go/claude/skills/core/dependency-injection.md` (router getter passes `[]route.Routes` and `route.Item(..., entrypoint.GetAuthorizationValidator(), ...)`)
- [ ] T032 [P] [US4] Update `templates/go/claude/skills/core/replacing-a-client.md.tmpl` (the `AuthorizationValidator` signature)
- [ ] T033 [US4] Run `make sync-skills`, then `make bdd TAG=@generate_routes_skills` and `TAG=@skill_drift`

## Phase 7: Polish & Cross-Cutting

- [ ] T034 Grep the repo (`templates/`, `.claude/`, `README.md`, `docs/`) for `routegroup`, `route.Route`, `Requirement:`, `Validate(dto.RouteRequirement` and fix every remaining reference that describes generated code
- [ ] T035 Run `make validate` and `make gate-full` until green
- [ ] T036 Run `/refactor-diff` until clean

## Dependencies

- Phase 2 (red) before every implementation phase.
- US1 (T005–T019) blocks US2–US4: everything compiles only once the port, declarations and bindings agree.
- US2 T020–T022 can follow T015/T016 directly; T023–T025 need US1 done.
- US3 needs only US1. US4 can run alongside US2/US3 once US1 fixes the shape.
- Polish last.

## Parallel examples

- US1: T005 ∥ T006, T011 ∥ T012, T013 ∥ T014, T017 ∥ T018 (different files, no shared state).
- US4: T028 ∥ T029 ∥ T030 ∥ T031 ∥ T032.

## Implementation strategy

MVP is US1 + US2 together: a readable shape that does not keep behaviour cannot ship, so both P1 stories land before
the PR. US3 and US4 complete the same PR. Each phase ends with its BDD tag green, so the tree stays shippable.
