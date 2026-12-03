# Feature Specification: Entrypoint contracts declared once, framework binding stays in infrastructure

**Feature Branch**: `init-018`

**Created**: 2026-12-03

**Status**: Draft

**Input**: GitHub issue #36 — "INIT-018 Routes and API contract declared by controllers, framework binding stays in
infra" (follow-up to INIT-010 route groups and INIT-017 native HTTP seam).

## Context

Every entrypoint has a *contract* — what a caller can invoke and how — and a *binding* that wires that contract into a
framework. Today the two are mixed.

- In every generated Go REST service (server `fiber` or `gin`), each route's contract — method, group (public,
  authenticated `/v1`, internal `/internal/v1`), path, authorization requirement (scope and tags such as `step-up`),
  payload / path validation with its error code, and the handler that calls the typed controller — is written inside
  framework code, once per controller, and the gin and fiber copies are near-identical. Reading the API means reading
  framework code; switching frameworks means rewriting every route.
- In the initializr CLI, the `new` and `catalog` contracts (name, description, inputs, help) are written once as
  terminal-command flags and again as the agent (MCP) tool schema, with diverging wording, and the block options are
  shaped differently on each side (individual flags on the terminal, one `options` map for agents).

The users of this feature are developers and AI agents working in a generated repository (who add routes later), AI
agents and humans calling initializr (who read its help and tool schema), and the initializr maintainers (who keep
every generated combination green).

## Clarifications

### Session 2026-12-03

- Q: Where do the initializr CLI's neutral command contracts live? → A: In `internal/integration/entrypoint/route/`,
  the same package name generated services use, so one skill shape covers both.
- Q: The terminal exposes block options as individual flags (`--auth`, `--server`, `--db-schema`) while the agent tool
  takes one `options` map — how does the single contract handle that? → A: Flatten the agent side too: the agent tool
  gains `auth`, `server` and `dbSchema` inputs alongside the existing `options` map; one input list feeds both.
- Resolved from code (no question needed): no route handler needs anything the neutral request context lacks today —
  every existing handler only reads a validated value, reads the request context, and answers a status with JSON or a
  bare status, all of which the neutral context already offers.
- Resolved from code: registering a route at the full path `/items` (instead of a sub-group `/items` plus `"/"` or
  `""`) answers the same URLs on both servers, so no per-framework path normalisation is needed.
- Resolved from code: the internal item route and the public item routes call the same controller, so they are
  declared in the same per-controller declaration and distinguished by their group.
- Resolved without a question (clarify pass): where today's terminal and agent wordings differ, the unified text keeps
  the terminal wording, with binding-specific references removed (`--git` → `git`, `--github` → `GitHub`); the
  agent-only notes are today's agent-only additions (`dir`: prefer absolute paths; `new`/`catalog`: same as the CLI
  command). The exact strings are fixed in `contracts/cli-contract.md`.
- Resolved as a default consistent with the existing validation (rejecting ambiguous input): when an agent passes the same block option both as a flat input and
  inside `options` with different values, the call is rejected as invalid input (`INIT-05400`) whose field is the flat input's name; equal values are
  accepted.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read and add API routes without framework code (Priority: P1)

A developer (or agent) in a generated repository opens one framework-free declaration per controller and sees every
route of that controller: method, group, path, requirement, validation and handler. To add a route they add one entry
to that declaration; nothing in the framework binding changes.

**Why this priority**: this is the core of the issue — the contract becomes readable and writable without the
framework, and the gin/fiber duplication disappears.

**Independent Test**: generate a repository for each server and confirm the route declarations exist in the
integration layer, contain no framework import, and the per-controller route files in the server binding are gone;
the generated repository's own validation and BDD suite pass.

**Acceptance Scenarios**:

1. **Given** a generated repo (`fiber` or `gin`), **When** its integration layer is inspected, **Then** a route
   declaration exists for the item controller and the health controller plus the neutral route type, and none of them
   imports a server framework.
2. **Given** the same repo, **When** the server binding folder is inspected, **Then** the per-controller route files
   (`item_routes`, `internal_routes`, `health_routes`) no longer exist and the router binds the declared route lists.
3. **Given** a `fiber` repo and a `gin` repo generated with the same selection, **When** their route declarations are
   compared, **Then** the declarations are identical (only the binding differs).
4. **Given** the item declaration, **When** it is read, **Then** the delete route still carries the `step-up` tag and
   the scopes `items:read` / `items:write` and error codes `ITM-01400` … `ITM-06400` are declared there.

---

### User Story 2 - Generated services behave exactly as before (Priority: P1)

A developer who never touches routes gets a service that answers exactly like today: same paths, groups, scopes,
step-up tags, validation error codes, status codes, response bodies, native-handler order, and the worker-mode 404
for everything but `/health`.

**Why this priority**: the change is a restructuring; any behaviour change is a regression across every combination.

**Independent Test**: run every generated-repo gate (`@gate` and `@gate_full` combinations, both servers) and the
native-seam gate; their own BDD suites (items, internal items, health, native HTTP, worker mode) pass unchanged.

**Acceptance Scenarios**:

1. **Given** any supported combination, **When** the generated repository's own validation and BDD suite run, **Then**
   they pass with no change to the generated feature files.
2. **Given** a generated repo with the worker entrypoint in worker run mode, **When** any route other than `/health` is
   called, **Then** it answers 404 `RTE-01404` as before.
3. **Given** the native-seam test repository, **When** its seam edits are applied, **Then** the native global, group
   and per-route handlers still run in the order fixed by INIT-017.

---

### User Story 3 - One contract for the terminal and for agents (Priority: P2)

A human runs `initializr new --help` and an agent lists initializr's MCP tools; both see the same inputs described in
the same words, because both are built from one declaration per command. Block options can be given as individual
inputs on both sides.

**Why this priority**: removes the second duplicated contract and the drifting help texts; agents gain the same flat
block-option inputs humans have.

**Independent Test**: compare `new --help` with the agent tool list: every shared input has the same help text (plus
a documented agent-only note where one exists); call the agent tool with `server`/`auth`/`dbSchema` inputs and get
the same repository as the CLI flags.

**Acceptance Scenarios**:

1. **Given** the CLI, **When** `initializr new --help` runs, **Then** it lists every existing flag (`--name`,
   `--module`, `--dir`, `--entrypoint`, `--with`, `--auth`, `--db-schema`, `--server`, `--dry-run`, `--force`,
   `--git`, `--github`, `--visibility`) with the unified help text.
2. **Given** the MCP server, **When** tools are listed, **Then** the `new` tool declares every existing input
   (`language`, `name`, `module`, `dir`, `entrypoint`, `with`, `options`, `dryRun`, `force`, `git`, `github`,
   `visibility`) plus `auth`, `server`, `dbSchema`, and each description equals the CLI help of the same input
   (plus the agent-only note where declared).
3. **Given** the MCP server, **When** `new` is called with `{"server": "gin", "auth": "none"}` as flat inputs,
   **Then** the result equals calling it with `{"options": {"server": "gin", "auth": "none"}}`.
4. **Given** the MCP server, **When** `new` is called with `"server": "gin"` and `"options": {"server": "fiber"}`,
   **Then** the call fails as invalid input (`INIT-05400`) with field `server`; with equal values it succeeds.
5. **Given** any existing CLI or MCP call, **When** it runs after the change, **Then** exit codes, error classes,
   error codes and JSON envelopes are unchanged.

---

### User Story 4 - Later code follows the same shape (Priority: P3)

An AI session in a generated repository asked to "add an endpoint" follows the skills, which now say routes are
declared in the integration route package and the router only binds them.

**Why this priority**: without the skills, the next route written in a generated repo would reintroduce framework
route files.

**Independent Test**: the generated skills (controllers, rest-router for each server, architecture, dependency
injection, and any that show route registration) describe the route package; this repo's synced skills match the
templates; this repo's `CLAUDE.md` describes the contract/binding split for the CLI.

**Acceptance Scenarios**:

1. **Given** a generated repo, **When** its controllers and rest-router skills are read, **Then** they name
   `internal/integration/entrypoint/route/` as the place routes are declared and no longer show per-controller route
   files in the router package.
2. **Given** this repository, **When** the skill-drift check runs, **Then** it passes.

### Edge Cases

- A route with no authorization requirement (health, internal item read) is bound without the native per-route
  handlers and without the authorization validator — exactly as today.
- Worker run mode: only public-group routes are bound before the 404 guard; authenticated and internal routes are not
  bound at all.
- A generated repo without databases and without worker: the health route answers 200 with the controller's body (the
  health response has no status of its own there), as today.
- MCP call with an unknown input (e.g. `db-schema` instead of `dbSchema`) is still rejected as invalid input
  (`INIT-05400`), as unknown inputs are today.
- MCP flat block-option input given as an empty string: an explicitly given flat input is passed through exactly like
  a CLI flag that was set (`--server ""`), so both sides produce the same result.
- `version` has no controller: it stays an infrastructure-only command with no contract declaration.

## Requirements *(mandatory)*

### Functional Requirements

**Generated services**

- **FR-001**: Every generated API MUST declare its routes in a framework-free route package in the integration
  entrypoint layer: one neutral route type, one group enumeration (public, authenticated, internal), and one
  declaration per controller (item, health).
- **FR-002**: A route declaration MUST carry method, group, path (`:param` syntax), an optional authorization
  requirement (scope + tags), an ordered validation list built from the injected payload/path validators, and a
  neutral handler that calls the typed controller through the neutral request context.
- **FR-003**: The scope names (`items:read`, `items:write`), the `step-up` tag and every validation error code
  (`ITM-01400`, `ITM-02400`, `ITM-03400`, `ITM-04400`, `ITM-05400`, `ITM-06400`) MUST be declared in the route package
  with unchanged values.
- **FR-004**: The server binding of each framework MUST receive the declared route lists, register each route in its
  group, keep the existing engine setup, group prefixes, group middleware order, worker-mode guard and the per-route
  insertion of native handlers and the authorization validator before a route's validations for routes that declare a
  requirement.
- **FR-005**: The per-controller route files in the server binding MUST be removed; no file in the generated
  integration layer may import a server framework.
- **FR-006**: Controller files, controller interfaces, paths, status codes, responses, scopes, tags, error codes and
  (with `otel`) server span names (`<METHOD> <route>`, e.g. `POST /v1/items`, `GET /v1/items/:id`) MUST stay unchanged; the generated repository's own BDD suites MUST pass unchanged on every supported combination.
- **FR-007**: The neutral request context MUST NOT gain methods for this feature (none are needed).

**initializr CLI**

- **FR-008**: The `new` and `catalog` commands MUST each be declared once in `internal/integration/entrypoint/route/`:
  name (the terminal usage is derived from the name and the positional inputs), description, an agent-only description note, read-only hint, inputs, payload error code and
  a neutral handler calling the controller.
- **FR-009**: Each input MUST declare its request field name, terminal flag name (or positional), kind (text, flag,
  list, map), help text, optional agent-only note, and whether it is a block option.
- **FR-010**: The terminal commands and the agent tools MUST both be built from these declarations; no help text or
  input list may be written in the terminal or agent binding.
- **FR-011**: Help texts MUST be unified: the agent description of an input equals its terminal help, followed by
  `. ` and the agent-only note when one is declared; list inputs on the terminal additionally state that values are
  comma-separated or repeated. Command descriptions follow the same rule.
- **FR-012**: The agent `new` tool MUST accept `auth`, `server` and `dbSchema` inputs that set the block options
  `auth`, `server` and `db-schema`, alongside the existing `options` map; a flat input and an `options` entry for the
  same option with different values MUST fail as invalid input (`INIT-05400`) whose field is the flat input's name.
- **FR-013**: Every existing terminal flag name, positional argument, agent input name and type, exit code, error
  class, error code, output envelope and text-mode output MUST stay compatible; the agent schema keeps no required inputs and rejects
  unknown inputs.
- **FR-014**: `version` and `mcp` MUST stay infrastructure-only commands without a contract declaration.

**Skills and docs**

- **FR-015**: The generated skills that describe controllers, the router of each server, the architecture tree,
  dependency wiring, and any other skill showing route registration MUST describe the route package and the binding
  split; this repository's synced skills MUST match.
- **FR-016**: This repository's `CLAUDE.md` MUST describe that CLI/MCP contracts are declared in the integration route
  package and the cobra / MCP code only binds them; the `README.md` MCP table MUST list the new `auth`, `server` and
  `dbSchema` inputs.

### Key Entities

- **Route**: one callable HTTP operation — method, group, path, optional requirement, validations, handler.
- **Group**: where a route is mounted — public (`""`), authenticated (`/v1`), internal (`/internal/v1`).
- **Command contract**: one callable CLI/agent operation — name, usage, description, agent note, read-only hint,
  inputs, payload error code, handler.
- **Input**: one argument of a command — request field, flag name or positional, kind, help, agent note, block-option
  marker.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of the routes of a generated service (6 item routes incl. internal, 1 health route) are declared
  outside framework code; 0 framework imports in the generated integration layer.
- **SC-002**: The route declarations generated for the two servers are byte-identical.
- **SC-003**: Every generated-repo gate combination (`@gate`, `@gate_full`) and the native-seam gate pass with zero
  changes to the generated repositories' own feature files.
- **SC-004**: 0 help texts or input names written twice in initializr: every shared input's agent description equals
  its terminal help (plus its declared agent note).
- **SC-005**: Every pre-existing initializr CLI and MCP scenario passes unchanged, except those that assert the
  removed route files, which move to the route package.

## Assumptions

- Agent-side input names follow the existing camelCase convention (`dryRun`), hence `dbSchema` for the `db-schema`
  option.
- The block options exposed as individual inputs are exactly today's three (`auth`, `server`, `db-schema`); new
  options still reach agents through the `options` map until declared.
- The golden default output (`test/integration/testdata/golden/`) is regenerated on purpose, since files move.
- New entrypoints (gRPC, queue consumers), OpenAPI generation from route tables, controller signature changes and
  native-seam changes are out of scope.
