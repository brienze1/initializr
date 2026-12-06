# Tasks: Readable framework-free routes — group, verb, middlewares

**Input**: `specs/INIT-023-readable-routes/` (spec.md, plan.md, research.md, data-model.md, contracts/http-routes.md)

**Tests**: BDD-first is mandatory in this repo (constitution IV). initializr's own scenarios are written red first.
Behaviour is proven by the generated repos' unchanged suites through the gates.

All template paths are under `templates/go/`. Blocks follow `CLAUDE.md` (path inside the template → block).

## Phase 1: Setup

- [x] T001 Confirm the branch is `init-023` off a freshly fetched `origin/main` and `make build` passes (repo root)

## Phase 2: Foundational (Tests block, red first)

- [x] T002 Rewrite `test/integration/features/generate/generate_routes.feature` per plan.md "BDD coverage": `@generate_routes_declared`, `@generate_routes_contract`, `@generate_routes_removed`, `@generate_routes_identical`, `@generate_routes_skills`, plus the new `@generate_routes_binding`
- [x] T003 [P] Change `@auth_route_groups` in `test/integration/features/generate/generate_auth.feature` from `routegroup.Internal` to `groups.Internal`
- [x] T004 Run `make bdd TAG=@generate_routes` and `make bdd TAG=@auth_route_groups`, and record that the new assertions fail (red)

## Phase 3: User Story 1 — Read a route top to bottom (P1) 🎯 MVP

Done in iteration 1 (variadic verbs, `Groups`, per-route authorization) and superseded by the code review rework
below. The boxes stay ticked for what shipped; the rework tasks follow.

- [x] T005–T019 [US1] First iteration: neutral router port, declarations, bindings, getters (commit `fdd2c88`)

### Rework after code review (spec Clarifications, second session)

Tests block first (red):

- [x] T040 [US1] Update `test/integration/features/generate/generate_routes.feature` for the reworked shape (integration router, builder, named handlers, group authentication, scope middleware, `Native`, `publicOnlyRoutes`) and `generate_auth.feature` `@auth_route_groups`, then run `make bdd TAG=@generate_routes` and record red

Integration·In block:

- [x] T041 [US1] Rewrite `templates/go/blocks/api/internal/integration/adapter/router.go.tmpl` (`Router`, `Route`, `Handler`) and replace `authorization_validator.go.tmpl` with `scope_validator.go.tmpl` (`ScopeValidator`, `ScopeMiddleware`)
- [x] T042 [US1] Rewrite `templates/go/blocks/api/internal/integration/entrypoint/route/route.go.tmpl` (`Routes`), add `router.go.tmpl` and `item_internal.go.tmpl`, rewrite `item.go.tmpl` and `health.go.tmpl` in builder style with named handlers
- [x] T043 [US1] Split `templates/go/options/auth/jwt/internal/integration/entrypoint/middleware/authorization.go.tmpl` into `authentication.go.tmpl` (token → context) and `scope_validator.go.tmpl` (scope from context); rewrite `templates/go/options/auth/none/.../open_authentication.go.tmpl` (pass-through authentication + scope)

Infrastructure block:

- [x] T044 [US1] Rewrite `templates/go/options/server/{fiber,gin}/internal/infra/server/router/{router,fiber_routes|gin_routes}.go.tmpl`, add `native.go.tmpl`, replace `discarded_routes.go.tmpl` with `public_only_routes.go.tmpl` (`worker` only)
- [x] T045 [US1] Replace `templates/go/options/auth/{jwt,none}/internal/infra/dependency/entrypoint/authorization_validator.go.tmpl` with `authentication.go.tmpl` (`GetAuthentication`) and `scope_validator.go.tmpl` (`GetScopeValidator`); rewrite `templates/go/options/server/{fiber,gin}/internal/infra/dependency/server/router.go.tmpl` to build `route.Router(...)`
- [x] T046 [US1] Run `make sort-imports`, build and vet the 6 sample combinations, run `make bdd TAG=@generate_routes` until green

## Phase 4: User Story 2 — Behaviour is unchanged (P1)

- [x] T047 [US2] Run each sample combination's own `make validate` and `make bdd` (fiber/gin × jwt/none, both worker variants)
- [x] T048 [US2] Regenerate `test/integration/testdata/golden/default.{files,sha256}`, then run `make bdd TAG=@golden`
- [ ] T049 [US2] Run `make validate` (6-combination `@gate`) until green

## Phase 5: User Story 3 — Native per-route hook keeps working (P2)

- [x] T050 [US3] The generated `native/native_http.feature` passes for fiber and gin through `make validate` / `make gate-full`, unchanged

## Phase 6: User Story 4 — The skills teach the new shape (P2)

- [x] T051 [P] [US4] Rewrite the route sections of `templates/go/claude/skills/options/server/fiber/rest-router.md` and `templates/go/claude/skills/options/server/gin/rest-router.md` for the reworked shape
- [x] T052 [P] [US4] Update `templates/go/claude/skills/blocks/api/controllers.md`, `templates/go/claude/skills/core/dependency-injection.md`, `templates/go/claude/skills/core/replacing-a-client.md.tmpl`
- [x] T053 [US4] Run `make sync-skills`, then `make bdd TAG=@generate_routes_skills` and `make bdd TAG=@skill_drift`

## Phase 7: Polish & Cross-Cutting

- [x] T054 Grep `templates/`, `.claude/`, `README.md` and `docs/` for `routegroup`, `route.Route`, `Groups`, `AuthorizationValidator`, `AuthorizationMiddleware` and fix every stale reference to generated code
- [x] T055 Run `make gate-full` until green
- [x] T056 Build the binary, regenerate the review sandbox and hand it to the owner for code review before the PR merges
- [ ] T057 Run `/refactor-diff` until clean
- [ ] T058 [US1] Code review: drop the native group middleware from `route/router.go`; the fiber/gin binding attaches
  `NativeHttp.Authenticated` / `Internal` to the `/v1` / `/internal/v1` groups after their middleware; delete
  `native.go.tmpl`; update both `rest-router.md`, `dependency-injection.md`, `replacing-a-client.md.tmpl`; re-run the
  gates and hand a fresh sandbox to the owner

## Dependencies

- T040 (red) comes before T041–T046. Integration·In (T041–T043) comes before Infrastructure (T044–T045).
- US2–US4 need T046. Skills (T051–T053) can run alongside T047–T049.
- T056 (owner review) comes before the PR merge.
