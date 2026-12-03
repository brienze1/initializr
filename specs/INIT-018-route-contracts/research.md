# Research: Entrypoint contracts declared once (INIT-018)

All decisions below were settled from the code on `origin/main` `c3d15e6` or by the user during specify. None is open.

## R1 — Where generated routes are declared

- **Decision**: `internal/integration/entrypoint/route/` in the `api` block (`templates/go/blocks/api/…`): `route.go`
  (types), `item.go` (`route.Item(...)`), `health.go` (`route.Health(...)`). One file per controller.
- **Rationale**: the integration entrypoint layer already owns the framework-free pieces routes are made of
  (`adapter.Middleware`, `adapter.MiddlewareContext`, the validators, `dto.RouteRequirement`, controllers). The api
  block (not the server option) owns them, so both servers render the same bytes (SC-002).
- **Alternatives rejected**: routes as methods on the controllers (changes controller files — out of scope);
  routes in `infra/server/router` without framework types (still infra, still per server).

## R2 — Shape of a route

- **Decision**: `route.Route{Method string; Group enums.RouteGroup; Path string; Requirement *dto.RouteRequirement;
  Validations []adapter.Middleware; Handle adapter.Middleware}` plus `route.Handler func(adapter.MiddlewareContext)
  error` implementing `adapter.Middleware`. Method values are `net/http` constants (`http.MethodPost`, …).
- **Rationale**: every existing handler only uses `Locals`, `Context`, `Status(...).JSON(...)` and `SendStatus`
  (read in `item_routes.go.tmpl`, `internal_routes.go.tmpl`, `health_routes.go.tmpl` for both servers) — all already
  on `adapter.MiddlewareContext` (`templates/go/blocks/api/internal/integration/adapter/middleware_context.go.tmpl`).
  So FR-007 holds: no new context method. On gin, `SendStatus` is `AbortWithStatus` where the old handler called
  `c.Status(204)`; the delete handler is the last in its chain and both write a bare 204, so the response is
  identical (locked by `items_crud.feature` on gin gate combinations). `Requirement` is a pointer because health and the internal item read have
  no requirement today (they are not wrapped in `secured`).
- **Alternatives rejected**: a `Secured bool` + value requirement (two fields for one fact); validators as declarative
  specs interpreted by infra (infra would need to know payload/path semantics — the validators already return
  neutral middleware).

## R3 — Group enumeration

- **Decision**: per `enums.md` 2-file rule: `internal/integration/entrypoint/enums/route_group.go`
  (`type RouteGroup string`) and `enums/routegroup/value.go` (`Public = "public"`, `Authenticated = "authenticated"`,
  `Internal = "internal"`). Used only by the entrypoint layer, so it lives there (innermost user).
- **Rationale**: the skills are law; a bare enum in `route/route.go` would break the 2-file rule.

## R4 — Paths and framework normalisation

- **Decision**: routes carry the full path inside their group: `/items`, `/items/:id`, `/health`. The binding
  registers them with `group.Add(method, path, …)` (fiber) / `group.Handle(method, path, …)` (gin). No normalisation.
- **Rationale**: today fiber registers `items.Post("/")` under sub-group `/items` and gin `items.POST("")`; both
  answer `/v1/items`. Registering `/items` directly on the `/v1` group answers the same URLs on both servers (fiber is
  non-strict about the trailing slash as before; gin keeps its redirect behaviour as before). The generated repos'
  own `items_crud.feature` / `items_internal.feature` prove it on every gate combination. Span names stay identical:
  fiber's old registration `/v1/items/` was already trimmed by `spanName` (`fiber_telemetry.go.tmpl`) to
  `POST /v1/items`, which `/v1/items` now yields directly; gin's `FullPath()` gives `/v1/items` both before and after.
  The generated `tracing.feature` (`POST /v1/items`, `GET /v1/items/:id`) locks it.

## R5 — Internal item route

- **Decision**: declared in `route/item.go` with `Group: routegroup.Internal`, `Path: "/items/:id"`, no requirement,
  validation `path.Validate("ITM-06400", vartype.UUID, "id")`.
- **Rationale**: same controller (`ItemController.Get`); one declaration per controller.

## R6 — Router binding

- **Decision**: `FiberRouter` / `GinRouter` take `routes []route.Route` instead of the health/item controllers and the
  payload/path validators; keep `authorizationValidator`, `internalAuthentication`, `middlewares`, `native`,
  `servesApi`. `Route()` keeps the exact INIT-017 order, builds the three groups, and calls one private
  `register(group, routegroup.X)` that binds every route of that group:
  `native.Route(*requirement)` (if requirement and `native.Route != nil`) → authorization validator (if requirement)
  → validations → handle. Public routes are bound before the worker-mode guard; the guard returns before the other
  groups are built — as today. `secured`, `validatePayload`, `validatePath` helpers are replaced by that one method.
- **Rationale**: identical handler chain per route as today (`secured(requirement, validations…, handler)`).

## R7 — Dependency wiring

- **Decision**: `internal/infra/dependency/server/router.go` `GetApp()` passes
  `slices.Concat(route.Health(entrypoint.GetHealthController()), route.Item(entrypoint.GetItemController(),
  entrypoint.GetPayloadValidator(), entrypoint.GetPathValidator()))`. No new getter: route lists are values built
  from getters, not singletons with state (`dependency-injection.md` getters are for constructed dependencies).

## R8 — Health route variants

- **Decision**: `route/health.go.tmpl` keeps today's three variants: with databases or worker → `ctx.Status(response.
  StatusCode()).JSON(response)`; otherwise → `ctx.Status(http.StatusOK).JSON(controller.Check(ctx.Context()))`
  (`dto.Health` has no `StatusCode()` there — read in `dto/health.go.tmpl`).

## R9 — initializr CLI: one contract for cobra and MCP

- **Decision** (user): contracts live in `internal/integration/entrypoint/route/`: `command.go` (`Command`, `Input`,
  `CommandHandler`), `arguments.go` (neutral argument decoding), `generate.go` (`route.Generate(controller)`),
  `catalog.go` (`route.Catalog(controller)`); input kinds as an enum (`enums/input_kind.go`, `enums/inputkind/value.go`:
  `Text`, `Flag`, `List`, `Map`), mirroring the existing `enums/error_class.go` + `enums/errorclass/` pair.
- **Handler shape**: `CommandHandler func(ctx context.Context, arguments json.RawMessage) (any, error)`. Both bindings
  hand the handler JSON arguments keyed by input name: MCP passes `request.Params.Arguments` as received; cobra
  builds a JSON object from the positional argument and every flag the user set (`Flags().Changed`). The handler
  decodes (strict, unknown fields rejected), maps block-option inputs into `options`, and calls the controller.
- **Rationale**: one decode path means one payload error code (`INIT-05400`) and one place for the flat-option rule;
  infra keeps only flag/schema construction and presentation. Passing only changed flags equals today's behaviour
  (unset flags were zero values; option flags were already passed only when changed).
- **Logging detail**: on an MCP failure the error handler now receives the raw arguments (`request.Params.Arguments`)
  instead of the decoded request; the envelope returned to the caller is unchanged.
- **Alternatives rejected**: generic `Command[T]` (cobra/MCP bindings would need per-type instantiation and the
  contract list could not be one slice); keeping the cobra → `dto.NewGenerateRequest` path (two decode paths).

## R10 — Flat block options on MCP

- **Decision** (user: flatten MCP too): inputs `auth`, `server`, `dbSchema` (MCP names; camelCase like `dryRun`) /
  `--auth`, `--server`, `--db-schema` (flags) carry `Option: "auth" | "server" | "db-schema"`. Decoding moves each
  present option input into `options[Option]`. If `options` already holds that key with a different value →
  `errs.BadRequestError("<input> conflicts with options.<option>", "INIT-05400", ErrorDetails{Attribute: <input>,
  Messages: ["conflicts with options.<option>"]})` (class `invalid_input`, exit code 2). Equal values pass.
- **Rationale**: rejecting ambiguity matches the existing strict decoding (unknown fields rejected); the CLI can
  never hit it (it has no `options` flag).

## R11 — MCP schema from the contract

- **Decision**: built in `internal/infra/server/mcp/` from `Command.Inputs` with `jsonschema.Schema`: kind `Text` →
  `{"type":"string"}`, `Flag` → `{"type":"boolean"}`, `List` → `{"type":"array","items":{"type":"string"}}`,
  `Map` → `{"type":"object","additionalProperties":{"type":"string"}}`; object `additionalProperties: false`, no
  `required`. A command with no inputs keeps today's schema `{"type":"object"}` and its handler ignores arguments
  (catalog today never validates arguments). Positional inputs are ordinary properties on MCP.
- **Rationale**: matches every assertion in `mcp_server.feature` (`with.items.type`, `options.additionalProperties.
  type`, `additionalProperties false`, `required` absent).

## R12 — Unified wording

- **Decision**: exact strings in [contracts/cli-contract.md](contracts/cli-contract.md). Terminal help = `Help`
  (+ `, comma-separated or repeated` for `List` inputs). Agent description = `Help` (+ `. ` + `AgentNote` when set).
  Same rule for command descriptions. Where wordings differ today the terminal wording wins, minus terminal-only
  references (`--git` → `git`, `--github` → `GitHub`); the agent-only additions become agent notes.

## R13 — Eager construction of the CLI contracts

- **Decision**: `NewRootCommand` and `mcp.Serve` build `route.Catalog(entrypoint.GetCatalogController())` and
  `route.Generate(entrypoint.GetGenerateController())` when the command tree is built.
- **Rationale**: verified the getter chain does no I/O: `NewCatalogPersistence(templates fs.FS)`,
  `NewTargetPersistence()`, `NewGitPersistence()`, `NewGitHubWebservice(client)` only store dependencies; the GitHub
  token is read at call time (`webservice/github.go` `Find`). `version` therefore still works without side effects.

## R14 — Presentation stays in infra

- **Decision**: `presenter.go` keeps `catalogText`, `generateText`, `versionText`; the route command binding picks the
  renderer by response type (`*dto.CatalogResponse`, `*dto.GenerateResponse`). `dto.NewGenerateRequest` and
  `dto.NewPublicationRequest` lose their only caller (`generate_command.go`) and are deleted.
