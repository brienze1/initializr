---
description: "Task list for INIT-018 — entrypoint contracts declared once, framework binding in infra"
---

# Tasks: Entrypoint contracts declared once, framework binding stays in infrastructure

**Input**: `specs/INIT-018-route-contracts/` — [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/http-routes.md](contracts/http-routes.md),
[contracts/cli-contract.md](contracts/cli-contract.md), [quickstart.md](quickstart.md)

**Tests**: MANDATORY (constitution IV, BDD-first). Red scenarios come first; `/create-tests` writes T003–T009.

**Organization**: grouped by user story; inside each story, work follows the CLAUDE.md block order (Integration·In →
Infrastructure → Tests green → Skills). Template paths are under `templates/go/`; "both servers" means the same change
in `options/server/fiber/` and `options/server/gin/` with each framework's own types. After every batch of Go
changes: `make sort-imports`.

## Format: `[ID] [P?] [Story] Description`

---

## Phase 1: Setup

- [ ] T001 Branch `init-018` from a freshly fetched `origin/main` (done by `/spec-task`); run `make bdd-fast` on the untouched branch → green baseline
- [ ] T002 Load the Tests block skills (`bdd-testing.md`, `bdd-feature-files.md`, `bdd-step-definitions.md`, `testing-setup.md`, `mock-generic.md`) before writing the red scenarios

---

## Phase 2: Foundational — red scenarios (BDD-first)

**Purpose**: every scenario below is run and proven red before implementation starts. Only existing generic steps are used (plan.md lists them); no step definition changes.

- [ ] T003 [P] Create `test/integration/features/generate/generate_routes.feature` (`@all @generate_routes`): Scenario Outline over `--server fiber|gin` (dir `out`): files `out/internal/integration/entrypoint/route/route.go`, `route/item.go`, `route/health.go`, `out/internal/integration/entrypoint/enums/route_group.go`, `enums/routegroup/value.go` exist; `no file under "out/internal/integration" should match "gin-gonic|gofiber"`; paths `out/internal/infra/server/router/item_routes.go`, `internal_routes.go`, `health_routes.go` do not exist; `out/internal/infra/server/router/router.go` contains `route.Route`; `route/item.go` contains `step-up`, `items:read`, `items:write`, `ITM-01400`, `ITM-02400`, `ITM-03400`, `ITM-04400`, `ITM-05400`, `ITM-06400`, `routegroup.Internal`; `out/internal/infra/dependency/server/router.go` contains `route.Item(` and `route.Health(`
- [ ] T004 [P] In the same file add `@generate_routes_identical`: generate `--server fiber --dir fiber` and `--server gin --dir gin`, compare the files under `fiber/internal/integration/entrypoint/route` with the same relative path under `gin/internal/integration/entrypoint/route` both ways → no differences
- [ ] T005 [P] In the same file add `@generate_routes_skills` (outline over both servers): `out/.claude/skills/controllers.md` and `out/.claude/skills/rest-router.md` contain `internal/integration/entrypoint/route/`; `rest-router.md` does not contain `item_routes.go`; `out/.claude/skills/architecture.md` contains `route/`
- [ ] T006 [P] Update `test/integration/features/generate/generate_auth.feature` `@auth_route_groups`: replace the `internal_routes.go` existence line with `out/internal/integration/entrypoint/route/item.go` contains `routegroup.Internal`, and the `item_routes.go` `step-up` line with `out/internal/integration/entrypoint/route/item.go` contains `step-up`
- [ ] T007 [P] Create `test/integration/features/generate/generate_help.feature` (`@all @generate_help`): `initializr new --help` exits 0 and its stdout contains, per Scenario Outline row, every flag of contracts/cli-contract.md with its terminal help (`--with` → `integration blocks, comma-separated or repeated`; `--github` → `implies git; token from GH_TOKEN or GITHUB_TOKEN`; `--visibility` → `visibility of the GitHub repository: private or public (default private)`; the rest verbatim) and the usage line `initializr new <language> [flags]`; `initializr catalog --help` stdout contains `List the languages, blocks and block options that can be generated`
- [ ] T008 [P] Update `test/integration/features/mcp/mcp_server.feature` `@mcp_server_tools`: add example rows `auth`, `server`, `dbSchema` (`type` = `string`); add Scenario Outline `The new tool describes the <property> input` asserting `result.tools.1.inputSchema.properties.<property>.description` equals the agent text of contracts/cli-contract.md for all 15 inputs (`dir` with its agent note, `with` = `integration blocks`); assert `result.tools.0.description` and `result.tools.1.description` equal the two tool descriptions of the contract
- [ ] T009 [P] Update `test/integration/features/mcp/mcp_generate.feature`: `@mcp_generate_flat_options` — `{"language":"go","name":"orders","module":"github.com/acme/orders","dir":"{{root}}/out","server":"gin","auth":"none"}` → no `isError`, `result.structuredContent.result.options.server` = `gin`, `options.auth` = `none`, `out/go.mod` contains `github.com/gin-gonic/gin`; `@mcp_generate_option_conflict` — `"server":"gin","options":{"server":"fiber"}` → `result.isError` = `true`, `result.structuredContent.error.class` = `invalid_input`, `error.code` = `INIT-05400`, `error.field` = `server`, path `out` does not exist; `@mcp_generate_option_equal` — `"server":"gin","options":{"server":"gin"}` → no `isError`, `options.server` = `gin`
- [ ] T010 Run `make bdd-fast TAG=@generate_routes`, `TAG=@auth_route_groups`, `TAG=@generate_help`, `TAG=@mcp_server_tools`, `TAG=@mcp_generate` and record that each new/changed scenario fails for the expected reason (files missing, texts differ, unknown inputs rejected)

**Checkpoint**: all new scenarios red; pre-existing scenarios still green.

---

## Phase 3: User Story 1 — Read and add API routes without framework code (P1) 🎯 MVP

**Goal**: routes declared in `internal/integration/entrypoint/route/`, router binds them, per-controller route files gone.

**Independent Test**: T003–T006 green; `make bdd TAG=@gate` green.

### Integration·In (load `controllers.md`, `error-handler.md`, `dtos.md`, `adapters.md`, `enums.md`, `comments.md`, `naming-conventions.md`, `architecture.md`)

- [ ] T011 [P] [US1] Create `templates/go/blocks/api/internal/integration/entrypoint/enums/route_group.go.tmpl` (`package enums`, `type RouteGroup string`) and `templates/go/blocks/api/internal/integration/entrypoint/enums/routegroup/value.go.tmpl` (`Public RouteGroup = "public"`, `Authenticated = "authenticated"`, `Internal = "internal"`)
- [ ] T012 [P] [US1] Create `templates/go/blocks/api/internal/integration/entrypoint/route/route.go.tmpl`: `type Handler func(ctx adapter.MiddlewareContext) error` with `func (h Handler) Handle(ctx adapter.MiddlewareContext) error { return h(ctx) }`, and `type Route struct { Method string; Group enums.RouteGroup; Path string; Requirement *dto.RouteRequirement; Validations []adapter.Middleware; Handle adapter.Middleware }`
- [ ] T013 [US1] Create `templates/go/blocks/api/internal/integration/entrypoint/route/item.go.tmpl`: consts `scopeItemsRead = "items:read"`, `scopeItemsWrite = "items:write"`; `func Item(controller adapter.ItemController, payload adapter.PayloadValidator, path adapter.PathValidator) []Route` returning the 6 routes of contracts/http-routes.md in that order; handlers ported from `options/server/fiber/internal/infra/server/router/item_routes.go.tmpl` + `internal_routes.go.tmpl` using `ctx.Locals("CreateItem").(*dto.CreateItem)`, `ctx.Locals("UpdateItem").(*dto.UpdateItem)`, `ctx.Locals("id").(string)`, `ctx.Context()`, `ctx.Status(http.StatusCreated|http.StatusOK).JSON(response)`, `ctx.SendStatus(http.StatusNoContent)`; methods `http.MethodPost|Get|Put|Delete`
- [ ] T014 [US1] Create `templates/go/blocks/api/internal/integration/entrypoint/route/health.go.tmpl`: `func Health(controller adapter.HealthController) []Route` with one public `GET /health` route; keep the three variants of `options/server/fiber/internal/infra/server/router/health_routes.go.tmpl` (`.Databases` or `worker` → `ctx.Status(response.StatusCode()).JSON(response)`; otherwise `ctx.Status(http.StatusOK).JSON(controller.Check(ctx.Context()))`)

### Infrastructure (load `dependency-injection.md`, `properties.md`, `rest-router.md`, `comments.md`, `naming-conventions.md`)

- [ ] T015 [US1] Rewrite `templates/go/options/server/fiber/internal/infra/server/router/router.go.tmpl`: fields `routes []route.Route`, `authorizationValidator`, `internalAuthentication`, `middlewares`, `native`[, `servesApi`]; constructor `FiberRouter(routes []route.Route, authorizationValidator adapter.AuthorizationValidator, internalAuthentication adapter.Middleware, middlewares []adapter.Middleware, native NativeHttp[, servesApi bool])`; `Route()` keeps the INIT-017 order and calls `r.register(public, routegroup.Public)` before the worker guard, `r.register(authenticated, routegroup.Authenticated)`, `r.register(internal, routegroup.Internal)`; `register(group fiber.Router, routeGroup enums.RouteGroup)` adds each matching route with `group.Add(route.Method, route.Path, r.handlers(route)...)`; `handlers(route)` = `native.Route(*route.Requirement)` (requirement set and `native.Route != nil`) + `FiberMiddleware(authorizationValidator.Validate(*route.Requirement))` (requirement set) + `FiberMiddleware` of each validation + `FiberMiddleware(route.Handle)`; remove `secured`, `validatePayload`, `validatePath`
- [ ] T016 [US1] Rewrite `templates/go/options/server/gin/internal/infra/server/router/router.go.tmpl` the same way with `*gin.RouterGroup`, `gin.HandlerFunc`, `GinMiddleware` and `group.Handle(route.Method, route.Path, ...)`; keep `HandleMethodNotAllowed`, recovery, `UnhandledErrors`, `NoRoute` worker guard
- [ ] T017 [P] [US1] Delete `templates/go/options/server/fiber/internal/infra/server/router/{item,internal,health}_routes.go.tmpl` and `templates/go/options/server/gin/internal/infra/server/router/{item,internal,health}_routes.go.tmpl`
- [ ] T018 [US1] Update `templates/go/options/server/{fiber,gin}/internal/infra/dependency/server/router.go.tmpl`: `GetApp()` passes `slices.Concat(route.Health(entrypoint.GetHealthController()), route.Item(entrypoint.GetItemController(), entrypoint.GetPayloadValidator(), entrypoint.GetPathValidator()))`, then authorization validator, internal authentication, middleware list, `GetNativeHttp()`[, run mode]
- [ ] T019 [US1] Run `make templates-gomod` and confirm `git status templates/go/modules` is clean (only stdlib imports added); run `make bdd-fast TAG=@generate_routes` and `TAG=@auth_route_groups` → green

**Checkpoint**: US1 scenarios green.

---

## Phase 4: User Story 2 — Generated services behave exactly as before (P1)

**Goal**: every generated combination green with unchanged generated feature files.

**Independent Test**: `make bdd` (`@gate`), `make gate-full`, `@seam` green.

- [ ] T020 [US2] Regenerate the golden files `test/integration/testdata/golden/default.files` and `default.sha256` from `new go --name orders --module github.com/acme/orders` (procedure in CLAUDE.md "Working on templates"); confirm the diff is limited to the removed `*_routes.go`, the new `route/` and `enums/route_group*` files, `router.go` (both), `dependency/server/router.go` and the edited skills
- [ ] T021 [US2] Run `make bdd` (incl. `@gate`, 6 combinations) → green, with no change under `templates/go/blocks/*/test/integration/features/`
- [ ] T022 [US2] Run `make gate-full` and `make bdd TAG=@seam` → green (gin combinations, worker mode 404 `RTE-01404`, native order)

**Checkpoint**: behaviour preserved on every combination.

---

## Phase 5: User Story 3 — One contract for the terminal and for agents (P2)

**Goal**: `new`/`catalog` declared once in `internal/integration/entrypoint/route/`; cobra and MCP bind them; flat MCP option inputs.

**Independent Test**: T007–T009 green; every `@mcp`, `@catalog`, `@generate`, `@remote` scenario green.

### Integration·In (load `controllers.md`, `error-handler.md`, `dtos.md`, `adapters.md`, `enums.md`, `comments.md`, `naming-conventions.md`, `architecture.md`)

- [ ] T023 [P] [US3] Create `internal/integration/entrypoint/enums/input_kind.go` (`type InputKind string`) and `internal/integration/entrypoint/enums/inputkind/value.go` (`Text = "text"`, `Flag = "flag"`, `List = "list"`, `Map = "map"`), mirroring `enums/error_class.go` + `enums/errorclass/`
- [ ] T024 [P] [US3] Create `internal/integration/entrypoint/route/command.go` with `CommandHandler`, `Input`, `Command` exactly as in contracts/cli-contract.md
- [ ] T025 [US3] Create `internal/integration/entrypoint/route/arguments.go`: `decodeArguments[T any](arguments json.RawMessage, inputs []Input, errorCode string) (T, error)` — empty/`null` → zero `T`; unmarshal to `map[string]json.RawMessage`; for each input with `Option != ""` present in the map, read its string, compare with `options[Option]` (conflict → `errs.BadRequestError(input.Name+" conflicts with options."+input.Option, errorCode, errs.ErrorDetails{Attribute: input.Name, Messages: []string{"conflicts with options." + input.Option}})`), set `options[Option]`, delete the flat key; re-encode and strict-decode (`DisallowUnknownFields`) into `T`; any decode error → `errs.BadRequestError(err.Error(), errorCode)` (logic moved from `internal/infra/server/mcp/payload.go`)
- [ ] T026 [P] [US3] Create `internal/integration/entrypoint/route/catalog.go`: `func Catalog(controller adapter.CatalogController) Command` with the values of contracts/cli-contract.md; `Handle` ignores arguments and returns `controller.Handle(ctx)`
- [ ] T027 [US3] Create `internal/integration/entrypoint/route/generate.go`: `func Generate(controller adapter.GenerateController) Command` with the 15 inputs in contract order; `Handle` = `decodeArguments[dto.GenerateRequest](arguments, inputs, "INIT-05400")` then `controller.Handle(ctx, request)`
- [ ] T028 [US3] Delete `NewGenerateRequest` from `internal/integration/entrypoint/dto/generate_request.go` and `NewPublicationRequest` from `internal/integration/entrypoint/dto/publication_request.go` (their only caller, `generate_command.go`, is removed in T030)

### Infrastructure (load `dependency-injection.md`, `properties.md`, `rest-router.md`, `comments.md`, `naming-conventions.md`)

- [ ] T029 [US3] Create `internal/infra/server/cli/route_command.go`: `newRouteCommand(root *rootCommand, command route.Command) *cobra.Command` — `Use` from name + positional inputs, `Short` = description, `Args` = `cobra.MaximumNArgs(n)` or `cobra.NoArgs`, flags per kind with help (+ `, comma-separated or repeated` for List), RunE builds the JSON object (positional when given + `Changed` flags keyed by input `Name`), calls `command.Handle(cmd.Context(), arguments)`, returns errors unchanged, and sets `root.exitCode = root.presenter.success(cmd.Name(), response, routeText(response))`
- [ ] T030 [US3] Delete `internal/infra/server/cli/generate_command.go` and `catalog_command.go`; in `internal/infra/server/cli/root_command.go` register `newRouteCommand(root, route.Catalog(entrypoint.GetCatalogController()))`, `newRouteCommand(root, route.Generate(entrypoint.GetGenerateController()))`, `newMcpCommand(root)`, `newVersionCommand(root)`
- [ ] T031 [US3] Add `routeText(response any) func(io.Writer)` to `internal/infra/server/cli/presenter.go` dispatching `*dto.CatalogResponse` → `catalogText`, `*dto.GenerateResponse` → `generateText`
- [ ] T032 [US3] Create `internal/infra/server/mcp/route_tool.go`: `registerRouteTool(server *sdk.Server, command route.Command)` — description and per-property descriptions per contract (`text + ". " + note`), `ReadOnlyHint`, schema per decision R11 (kinds → JSON types; `{"type":"object"}` when no inputs), handler calls `command.Handle(ctx, request.Params.Arguments)` and maps to `success` / `failure(ctx, command.Name, err, request.Params.Arguments)`
- [ ] T033 [US3] Delete `internal/infra/server/mcp/generate_tool.go`, `catalog_tool.go`, `payload.go`; in `internal/infra/server/mcp/server.go` register `route.Catalog(entrypoint.GetCatalogController())` then `route.Generate(entrypoint.GetGenerateController())` via `registerRouteTool`
- [ ] T034 [US3] Run `make bdd-fast TAG=@generate_help`, `TAG=@mcp`, `TAG=@catalog`, `TAG=@remote`, `TAG=@generate` → green

**Checkpoint**: US3 scenarios green; CLI/MCP compatibility proven by the unchanged scenarios.

---

## Phase 6: User Story 4 — Later code follows the same shape (P3)

**Goal**: skills and docs describe the route package and the binding split.

**Independent Test**: T005 green; `@skill_drift` green.

- [ ] T035 [P] [US4] Update `templates/go/claude/skills/blocks/api/controllers.md`: lines 44, 396, 508 and the adapter section — the infrastructure router binds route declarations from `internal/integration/entrypoint/route/`; controllers stay unchanged; add a short "Routes" section showing `route.Item(...)` with one entry
- [ ] T036 [P] [US4] Update `templates/go/claude/skills/options/server/fiber/rest-router.md`: Rule 1 tree (no `*_routes.go`), Rule 4 rewritten as "Routes are declared in `internal/integration/entrypoint/route/`, one file per controller; the router only binds" with the `Route` type and the `register` binding, Rule 5 validations as the route's `Validations` list, Rule 9 and Examples 1–4 using `route.Route`, Anti-pattern 2 (framework route files), checklist
- [ ] T037 [P] [US4] Same update for `templates/go/claude/skills/options/server/gin/rest-router.md` with gin types
- [ ] T038 [P] [US4] Update `templates/go/claude/skills/core/architecture.md`: tree adds `entrypoint/route/` (→ Skill: controllers / rest-router) and `enums/route_group.go`, router folder lists `router.go` + `native_http.go` only, placement table row "HTTP route declarations → `internal/integration/entrypoint/route/`", request-flow line mentions the route declaration
- [ ] T039 [P] [US4] Update `templates/go/claude/skills/core/dependency-injection.md` around line 137: `GetApp()` composes `route.Health(...)` and `route.Item(...)` from the entrypoint getters and passes them to the router
- [ ] T040 [US4] Update `CLAUDE.md` "How this repo maps onto the layers": commands/tools are declared in `internal/integration/entrypoint/route/` (`route.Generate`, `route.Catalog`) and `internal/infra/server/{cli,mcp}/` only bind them; update `README.md` MCP table (`new` inputs add `auth`, `server`, `dbSchema`)
- [ ] T041 [US4] Run `make sync-skills`, then `make bdd-fast TAG=@skill_drift` and `TAG=@generate_routes_skills` → green

---

## Phase 7: Polish & Cross-Cutting

- [ ] T042 Run `make sort-imports` and `make validate` → green
- [ ] T043 Self-review against the CLAUDE.md review checklist: no framework import under `internal/integration/` (initializr and templates), every new file follows its block skills, no step-definition change, all cascades (callers, factories, golden, skills, README) updated

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 (red) → US1 (Phase 3) → US2 (Phase 4, needs US1) → US3 (Phase 5, independent of US1/US2; may run in parallel after Phase 2) → US4 (Phase 6, needs US1 for template skills and US3 for CLAUDE.md) → Polish.
- Inside US1: T011, T012 → T013, T014 → T015, T016, T017 → T018 → T019.
- Inside US3: T023, T024 → T025 → T026, T027 → T028 → T029–T033 → T034.

## Parallel Examples

- Phase 2: T003–T009 touch different feature files (T004/T005 extend T003's file — write them in one pass).
- US1: T011 ∥ T012; T015 ∥ T016 ∥ T017.
- US4: T035–T039 are different skill files.

## Implementation Strategy

MVP = Phase 2 + US1 + US2 (generated APIs restructured, behaviour proven). Then US3 (CLI/MCP), then US4 (skills/docs),
then Polish. One PR covers all (spec + tests + implementation), merged only on green CI.
