# Implementation Plan: Entrypoint contracts declared once, framework binding stays in infrastructure

**Branch**: `init-018` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-018-route-contracts/spec.md` (issue #36)

## Summary

Move every entrypoint contract out of framework code into `internal/integration/entrypoint/route/`, leaving only the
framework binding in infrastructure — in two places:

1. **Generated APIs** (templates, api block + both server options): a neutral `route.Route` type, a `RouteGroup`
   enum and one declaration per controller (`route.Item`, `route.Health`) replace the per-server
   `item_routes.go` / `internal_routes.go` / `health_routes.go`; the gin and fiber routers bind the route list into
   their groups with the unchanged INIT-017 order. Behaviour is byte-for-byte the same; the generated repos' own BDD
   suites prove it on every gate combination.
2. **initializr CLI**: `route.Catalog` / `route.Generate` declare name, description, inputs, help and handler once;
   cobra commands and MCP tools are built from them. Help texts are unified; the MCP `new` tool gains flat
   `auth`/`server`/`dbSchema` inputs (user decision) with a conflict rule against `options`.

Skills (generated + synced) and `CLAUDE.md` describe the new split. Design decisions: [research.md](research.md);
contracts: [contracts/http-routes.md](contracts/http-routes.md), [contracts/cli-contract.md](contracts/cli-contract.md).

## Technical Context

**Language/Version**: Go (initializr and generated repos; versions as pinned in `go.mod` and the lockfiles)

**Primary Dependencies**: cobra, MCP Go SDK + `jsonschema-go` (initializr); fiber v2, gin (generated); godog

**Storage**: N/A

**Testing**: godog BDD — initializr's `test/integration/` (runs the binary, MCP over stdio) and each generated repo's
own suite via the `@gate` / `@gate_full` scenarios

**Target Platform**: macOS/Linux developer machines and GitHub Actions; no Docker

**Project Type**: CLI code generator (+ MCP server) with templates under `templates/go/`

**Performance Goals**: N/A (construction-time wiring; per-request handler chain unchanged)

**Constraints**: generated behaviour identical; framework imports only in `internal/infra/**` and `cmd/**`; no new
`MiddlewareContext` method; existing flag names, MCP input names, exit codes, error codes and envelopes compatible;
no new import → no lockfile change expected (`make templates-gomod` re-run as a check only)

**Scale/Scope**: 7 generated routes × 2 servers × all gate combinations; 2 initializr commands, 15 inputs

## Constitution Check

- [x] **I. Agent-first CLI** — ✅ no prompt added; JSON output, envelopes and exit codes unchanged; entrypoints get
  *thinner* (contracts move to integration, bindings only translate); agents gain the flat option inputs humans had.
- [x] **II. Green on arrival** — ✅ every combination is covered by `@gate` / `@gate_full`; the generated repos' own
  suites are the behaviour proof (unchanged feature files).
- [x] **III. Architecture skills** — ✅ each file placed by layer (table below); enums follow the 2-file rule; work
  ordered by block; framework types stay in infra; skills updated in the same change.
- [x] **IV. BDD-first** — ✅ feature files listed per requirement below, written red first by `/create-tests`; only
  outer boundaries faked; no unit tests.
- [x] **V. Only what was selected** — ✅ route package lives in the `api` block (only rendered with `api`); health
  variants keep their `.Databases` / `worker` conditionals; nothing for unselected blocks.
- [x] **VI. No secrets** — ✅ no credential handling changes; the GitHub token is still read only from env at call
  time.

Post-design re-check: ✅ unchanged — the design adds no surface beyond the three flat MCP inputs.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-018-route-contracts/
├── spec.md · plan.md · research.md · data-model.md · quickstart.md · tasks.md
├── contracts/http-routes.md · contracts/cli-contract.md
└── checklists/
```

### Source Code — changes by block (order of work)

**Generated templates** (block = the path inside the template, per `CLAUDE.md`):

| Block | File | Change |
|---|---|---|
| Integration·In | `templates/go/blocks/api/internal/integration/entrypoint/enums/route_group.go.tmpl` | new — `type RouteGroup string` |
| Integration·In | `templates/go/blocks/api/internal/integration/entrypoint/enums/routegroup/value.go.tmpl` | new — `Public`, `Authenticated`, `Internal` |
| Integration·In | `templates/go/blocks/api/internal/integration/entrypoint/route/route.go.tmpl` | new — `Route`, `Handler` |
| Integration·In | `templates/go/blocks/api/internal/integration/entrypoint/route/item.go.tmpl` | new — `Item(...)`, scope consts, 6 routes |
| Integration·In | `templates/go/blocks/api/internal/integration/entrypoint/route/health.go.tmpl` | new — `Health(...)`, 3 variants |
| Infrastructure | `templates/go/options/server/{fiber,gin}/internal/infra/server/router/router.go.tmpl` | take `routes []route.Route`; `register(group, routegroup)`; drop `secured`/`validatePayload`/`validatePath`, controller and payload/path validator fields |
| Infrastructure | `templates/go/options/server/{fiber,gin}/internal/infra/server/router/{item,internal,health}_routes.go.tmpl` | delete (6 files) |
| Infrastructure | `templates/go/options/server/{fiber,gin}/internal/infra/dependency/server/router.go.tmpl` | `GetApp()` passes `slices.Concat(route.Health(...), route.Item(...))` |
| Skills | `templates/go/claude/skills/blocks/api/controllers.md` | routes declared in `entrypoint/route/`; replace `infra/router/` references |
| Skills | `templates/go/claude/skills/options/server/{fiber,gin}/rest-router.md` | Rule 1 tree, Rule 4 (route declarations instead of route files), Rule 5 (validations list), Rule 9, Examples 1–4, Anti-pattern 2, checklist |
| Skills | `templates/go/claude/skills/core/architecture.md` | tree (`entrypoint/route/`, router folder without `*_routes.go`), placement table row, request-flow line |
| Skills | `templates/go/claude/skills/core/dependency-injection.md` | `GetApp()` composes route lists |
| Skills | `templates/go/claude/skills/core/enums.md` | none — rule already covers the new enum (verified) |

`core/adapters.md`, `blocks/api/dtos.md`, `core/replacing-a-client.md.tmpl`, `blocks/otel/telemetry.md` were read:
none references the removed route files (grep `_routes` / `register.*Routes` returned only the files above), so they
stay unchanged.

**initializr itself**:

| Block | File | Change |
|---|---|---|
| Integration·In | `internal/integration/entrypoint/enums/input_kind.go`, `enums/inputkind/value.go` | new enum |
| Integration·In | `internal/integration/entrypoint/route/command.go` | new — `Command`, `Input`, `CommandHandler` |
| Integration·In | `internal/integration/entrypoint/route/arguments.go` | new — strict decode, option merge, conflict → `INIT-05400` |
| Integration·In | `internal/integration/entrypoint/route/catalog.go`, `route/generate.go` | new — declarations per [cli-contract.md](contracts/cli-contract.md) |
| Integration·In | `internal/integration/entrypoint/dto/generate_request.go`, `dto/publication_request.go` | delete `NewGenerateRequest`, `NewPublicationRequest` |
| Infrastructure | `internal/infra/server/cli/route_command.go` | new — `newRouteCommand(root, route.Command)` (flags, usage, RunE → JSON args → Handle → presenter) |
| Infrastructure | `internal/infra/server/cli/generate_command.go`, `catalog_command.go` | delete |
| Infrastructure | `internal/infra/server/cli/root_command.go` | `AddCommand(newRouteCommand(root, route.Catalog(...)), newRouteCommand(root, route.Generate(...)), newMcpCommand(root), newVersionCommand(root))` |
| Infrastructure | `internal/infra/server/cli/presenter.go` | add `routeText(response any)` choosing `catalogText` / `generateText` by type |
| Infrastructure | `internal/infra/server/mcp/route_tool.go` | new — `registerRouteTool(server, route.Command)`, schema per R11 |
| Infrastructure | `internal/infra/server/mcp/generate_tool.go`, `catalog_tool.go`, `payload.go` | delete (decoding moved to `route/arguments.go`) |
| Infrastructure | `internal/infra/server/mcp/server.go` | register `route.Catalog(...)`, `route.Generate(...)` in that order |
| Docs | `CLAUDE.md` | "CLI commands play the REST router's role" → contracts in `entrypoint/route/`, cobra/MCP only bind |
| Docs | `README.md` | MCP table: `new` inputs add `auth`, `server`, `dbSchema` |
| Skills | `.claude/skills/*` | `make sync-skills` |

### BDD feature files (written red by `/create-tests`)

| Feature file | New / update | Locks |
|---|---|---|
| `test/integration/features/generate/generate_routes.feature` | new | FR-001–FR-005, SC-001, SC-002: per server — `route/{route,item,health}.go`, `enums/route_group.go`, `enums/routegroup/value.go` exist; `no file under "out/internal/integration" should match "gin-gonic\|gofiber"`; `router/{item,internal,health}_routes.go` do not exist; `router.go` contains `route.Route`; `route/item.go` contains `step-up`, `items:read`, `items:write`, `ITM-01400` … `ITM-06400`, `routegroup.Internal`; fiber vs gin `route/` folders compare with no differences (US1) |
| `test/integration/features/generate/generate_routes.feature` | new (same file) | FR-015: generated `controllers.md` and `rest-router.md` contain `internal/integration/entrypoint/route/` and not `item_routes.go` (US4) |
| `test/integration/features/generate/generate_auth.feature` `@auth_route_groups` | update | `internal_routes.go` / `item_routes.go` assertions → `route/item.go` exists and contains `step-up` and `routegroup.Internal` |
| `test/integration/features/generate/generate_help.feature` | new | FR-010, FR-011, FR-013: `new --help` contains every flag with its unified help (Scenario Outline per input, list suffix for `--with`); `catalog --help` contains the unified description; exit 0 (US3) |
| `test/integration/features/mcp/mcp_server.feature` `@mcp_server_tools` | update | FR-011, FR-012: examples add `auth`, `server`, `dbSchema` (type string); new outline: each property description equals the contract text (incl. `dir` agent note); tool descriptions equal the contract texts |
| `test/integration/features/mcp/mcp_generate.feature` | update | FR-012: `@mcp_generate_flat_options` flat `server`/`auth` → same options as the map; `@mcp_generate_option_conflict` different values → `isError`, class `invalid_input`, code `INIT-05400`, field `server`; equal values succeed |
| `test/integration/features/mcp/mcp_errors.feature`, `features/catalog/*`, `features/generate/*`, `features/remote/*` | unchanged | FR-013: exit codes, envelopes, error codes |
| `test/integration/features/generate/golden_output.feature` + `testdata/golden/default.{files,sha256}` | regenerate | default output changes on purpose (route files moved) |
| `test/integration/features/gate/generated_repo_gate.feature` (`@gate`, `@gate_full`) | unchanged | FR-006, SC-003: generated repos' own suites green |
| `test/integration/features/gate/seam.feature` + `testdata/seam` | unchanged | INIT-017 order intact (US2 #3) |
| `test/integration/features/workspace/skill_drift.feature` | unchanged | FR-015 sync |
| `test/integration/features/generate/generate_native_http.feature`, `generate_otel.feature` | unchanged | router still has no `Telemetry`; native seam types unchanged |

No new step definitions are needed: every assertion above uses existing generic steps (`the file … should
exist/contain/not contain`, `the path … should not exist`, `no file under … should match`, `I compare the files under
…`, `the stdout should contain`, `the response JSON field … should be`).

**Structure Decision**: single Go module (initializr) with embedded templates; the route package exists once in the
api block of the templates and once in initializr's own integration layer.

## Complexity Tracking

No constitution violations.
