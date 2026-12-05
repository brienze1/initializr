# Implementation Plan: Readable framework-free routes — group, verb, middlewares

**Branch**: `init-023` | **Date**: 2026-12-05 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-023-readable-routes/spec.md` (issue #46)

## Summary

Generated APIs keep their route declarations framework-free in `internal/integration/entrypoint/route/`, written as
group + verb + middlewares. Each declaration implements `route.Routes` (`Register(groups Groups)`) and registers on
the neutral `adapter.Router` groups it receives. Authorization becomes a plain middleware,
`authorization.Validate(scope, tags...)`. The middleware it returns also implements `adapter.AuthorizationMiddleware`
(`Requirement() dto.RouteRequirement`), so the fiber and gin bindings can put the INIT-017 native per-route handlers
in front of it. The `route.Route` record and the `RouteGroup` enum go away. Behaviour does not change, and the
generated repos' own suites prove it on every gate combination. Design: [research.md](research.md). Contract:
[contracts/http-routes.md](contracts/http-routes.md).

## Technical Context

**Language/Version**: Go (initializr and generated repos; versions as pinned)

**Primary Dependencies**: fiber v2 and gin (generated `server` option); godog

**Storage**: N/A

**Testing**: godog BDD. initializr's `test/integration/` covers generated-file shape, and each generated repo's own
suite covers behaviour through `@gate` / `@gate_full`.

**Target Platform**: macOS/Linux developer machines and GitHub Actions; no Docker

**Project Type**: CLI code generator with templates under `templates/go/`

**Performance Goals**: N/A. Wiring happens at construction; the per-request chain is the same handlers in the same
order.

**Constraints**: generated behaviour identical; framework imports only in `internal/infra/**`; no `reflect` in the
router binding (`@native_http_seam` asserts it), so the requirement is found with an interface type assertion; no
new module imports (lockfiles unchanged, `make templates-gomod` re-run only as a check); golines 150 and betteralign
stable.

**Scale/Scope**: 7 generated routes × 2 servers × 2 auth options × worker on/off.

## Constitution Check

- [x] **I. Agent-first CLI**: no CLI surface change (`new`, flags, JSON, exit codes unchanged).
- [x] **II. Green on arrival**: every combination is covered by `@gate` / `@gate_full`. Generated feature files are
  unchanged, so they are the behaviour proof.
- [x] **III. Architecture skills**: the neutral router port lives in `integration/adapter` (integration's own ports,
  as `Middleware` and `MiddlewareContext` already do), route declarations stay in integration, and framework
  bindings stay in infra. Skills are updated in the same change.
- [x] **IV. BDD-first**: initializr feature files are listed below and written red by `/create-tests`. No unit
  tests.
- [x] **V. Only what was selected**: the discard router for worker mode renders only with `worker`. Everything else
  stays in the `api` block and `server`/`auth` options, as today.
- [x] **VI. No secrets**: no credential handling touched.

Post-design re-check: unchanged, all pass.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-023-readable-routes/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/http-routes.md
├── checklists/
└── tasks.md
```

### Source Code (templates/go/, by block)

| Block (path inside the template) | File | Change |
|---|---|---|
| Integration·In `internal/integration/adapter/` | `blocks/api/.../adapter/router.go.tmpl` | **new** `Router` interface |
| Integration·In `internal/integration/adapter/` | `blocks/api/.../adapter/authorization_validator.go.tmpl` | `Validate(scope string, tags ...string) Middleware`; **new** `AuthorizationMiddleware` |
| Integration·In `internal/integration/entrypoint/route/` | `blocks/api/.../route/route.go.tmpl` | drop `Route`; keep `Handler`; add `Groups`, `Routes` |
| Integration·In `internal/integration/entrypoint/route/` | `blocks/api/.../route/health.go.tmpl`, `item.go.tmpl` | group + verb + middlewares; `Item` takes the authorization validator |
| Integration·In `internal/integration/entrypoint/enums/` | `blocks/api/.../enums/route_group.go.tmpl`, `enums/routegroup/value.go.tmpl` | **deleted** |
| Integration·In `internal/integration/entrypoint/middleware/` | `options/auth/jwt/.../authorization.go.tmpl`, `options/auth/none/.../open_authentication.go.tmpl` | new `Validate` signature, `Requirement()` |
| Infrastructure `internal/infra/server/router/` | `options/server/{fiber,gin}/.../router/router.go.tmpl` | groups built as today; `register` hands them to every `route.Routes` |
| Infrastructure `internal/infra/server/router/` | `options/server/{fiber,gin}/.../router/{fiber,gin}_routes.go.tmpl` | **new** `adapter.Router` implementation with native-hook insertion |
| Infrastructure `internal/infra/server/router/` | `options/server/{fiber,gin}/.../router/discarded_routes.go.tmpl` | **new**, `worker` only: an `adapter.Router` that registers nothing |
| Infrastructure `internal/infra/dependency/server/` | `options/server/{fiber,gin}/.../dependency/server/router.go.tmpl` | `[]route.Routes{route.Health(..), route.Item(.., GetAuthorizationValidator(), ..)}`; the router no longer takes the validator |
| Skills | `claude/skills/options/server/{fiber,gin}/rest-router.md`, `blocks/api/controllers.md`, `core/dependency-injection.md`, `core/replacing-a-client.md.tmpl` | describe the new shape; `make sync-skills` |
| Tests (initializr) | `test/integration/features/generate/generate_routes.feature`, `generate_auth.feature` | new shape assertions |
| Tests (initializr) | `test/integration/testdata/golden/default.{files,sha256}` | regenerated on purpose |

`NativeHttp`, `http_native.go`, `dto.RouteRequirement`, the native HTTP example steps and every generated
`.feature` stay unchanged.

## BDD coverage (initializr)

- `generate_routes.feature`
  - `@generate_routes_declared`: assert `adapter.Router`, `type Groups struct`, `type Routes interface`,
    `Register(groups Groups)`, `func Item(... authorization adapter.AuthorizationValidator ...) Routes`, and that
    `type Route struct` / `enums/route_group.go` / `routegroup` are gone, for both servers.
  - `@generate_routes_contract`: values become `groups.Authenticated.Group("/items")`,
    `groups.Internal.Group("/items")`, `i.authorization.Validate(scopeItemsWrite, "step-up")`, `items.Post(""`,
    alongside the scopes, error codes and DTOs.
  - `@generate_routes_identical`, `@generate_routes_removed`, `@generate_routes_skills`: kept and extended (the
    skills mention `Register(groups Groups)` and not `Requirement:` / `routegroup`).
  - New `@generate_routes_binding`: the bindings implement `adapter.Router` and look up
    `adapter.AuthorizationMiddleware`.
- `generate_auth.feature` `@auth_route_groups`: `routegroup.Internal` becomes `groups.Internal`.
- `generate_native_http.feature`: unchanged (`Route func(requirement dto.RouteRequirement)` stays). The native
  example's behaviour runs in the gate.
- Behaviour: the generated repos' own suites through `@gate` (`make bdd`) and `@gate_full` (`make gate-full`).

## Complexity Tracking

None. One new port, one binding type per server, and two files deleted.
