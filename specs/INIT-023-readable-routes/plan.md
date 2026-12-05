# Implementation Plan: Readable framework-free routes — group, verb, middlewares

**Branch**: `init-023` | **Date**: 2026-12-05 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-023-readable-routes/spec.md` (issue #46)

## Summary

Generated APIs declare their routes framework-free in `internal/integration/entrypoint/route/`, the way the old Fiber
router read. A top-level integration router (`route/router.go`) registers health on the app, builds `/v1` (trace,
error handler, native authenticated, authentication) and `/internal/v1` (trace, error handler, native internal, API
key), and hands each controller declaration only the router it lives on. Routes are written as
`items.Post("").WithMiddlewares(scope, validations...).Handle(i.create)`. A verb returns a builder that registers the
route only when it gets its handler, so a handler is mandatory. Token validation moves into a `/v1` group middleware
that puts the claims into the request context. Routes only add `i.scope.Validate(scope, tags...)`, which reads them.
The fiber and gin bindings implement the neutral router. They expand `router.Native(...)` group lists and insert
`NativeHttp.Route(requirement)` before each `adapter.ScopeMiddleware`. Served behaviour is unchanged. The first
iteration (a `Groups` struct, authorization per route, variadic verbs) was replaced after code review; see spec
Clarifications. Design: [research.md](research.md). Contract: [contracts/http-routes.md](contracts/http-routes.md).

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
| Integration·In `internal/integration/adapter/` | `blocks/api/.../adapter/router.go.tmpl` | `Router`, `Route` (builder), `Handler` |
| Integration·In `internal/integration/adapter/` | `blocks/api/.../adapter/scope_validator.go.tmpl` (replaces `authorization_validator.go.tmpl`) | `ScopeValidator`, `ScopeMiddleware` |
| Integration·In `internal/integration/entrypoint/route/` | `route.go.tmpl` | only `Routes { Register(router adapter.Router) }` |
| Integration·In `internal/integration/entrypoint/route/` | `router.go.tmpl` (**new**) | top-level router: groups + their middlewares |
| Integration·In `internal/integration/entrypoint/route/` | `health.go.tmpl`, `item.go.tmpl`, `item_internal.go.tmpl` (**new**) | builder style, named handler methods |
| Integration·In `internal/integration/entrypoint/middleware/` | `options/auth/jwt/.../authentication.go.tmpl` (from `authorization.go.tmpl`), `scope.go.tmpl` (**new**); `options/auth/none/.../open_authentication.go.tmpl` | token check → context claims; scope check from claims |
| Infrastructure `internal/infra/server/router/` | `options/server/{fiber,gin}/.../router.go.tmpl` | engine + `routes.Register(r.bind(app))` |
| Infrastructure `internal/infra/server/router/` | `{fiber,gin}_routes.go.tmpl` | `adapter.Router` + `adapter.Route`; expands `Native`, inserts native route handlers |
| Infrastructure `internal/infra/server/router/` | `native.go.tmpl` (**new**), `public_only_routes.go.tmpl` (replaces `discarded_routes.go.tmpl`, `worker` only) | native group lists as one middleware; worker app |
| Infrastructure `internal/infra/dependency/entrypoint/` | `options/auth/{jwt,none}/.../authentication.go.tmpl`, `scope_validator.go.tmpl` (replace `authorization_validator.go.tmpl`) | `GetAuthentication()`, `GetScopeValidator()` |
| Infrastructure `internal/infra/dependency/server/` | `options/server/{fiber,gin}/.../router.go.tmpl` | builds `route.Router(...)` from the getters and native lists |
| Skills | `rest-router.md` (×2), `controllers.md`, `dependency-injection.md`, `replacing-a-client.md.tmpl` | new shape; `make sync-skills` |
| Tests (initializr) | `generate_routes.feature`, `generate_auth.feature` | new shape assertions |
| Tests (initializr) | `test/integration/testdata/golden/default.{files,sha256}` | regenerated |

`NativeHttp`, `http_native.go`, `dto.RouteRequirement`, the native HTTP example steps and every generated `.feature`
stay unchanged.

## BDD coverage (initializr)

- `generate_routes.feature`: the integration router builds `/v1` with authentication and `/internal/v1` with the API
  key; route files receive `v1` / `internal`; the builder (`WithMiddlewares` / `Handle`) and named handlers; the
  `Groups`, `route.Route`, `routegroup` and `AuthorizationValidator` types are gone; the fiber and gin trees are
  identical; the bindings expand `Native` and look up `adapter.ScopeMiddleware`; the worker router; the skills.
- `generate_auth.feature` `@auth_route_groups`: `item_internal.go` and the internal group in `route/router.go`.
- Behaviour: the generated suites (items, auth, internal, native, worker) through `@gate` / `@gate_full`, unchanged.

## Complexity Tracking

None. One new port, one binding type per server, and two files deleted.
