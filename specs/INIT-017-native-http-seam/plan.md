# Implementation Plan: Framework-native HTTP middleware and engine hooks as a dependency getter

**Branch**: `init-017` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-017-native-http-seam/spec.md` (issue #34)

## Summary

Add one construction seam for framework-native HTTP pieces to every generated API: a `router.NativeHttp` struct
(engine hook, global, authenticated, internal, per-route rule) built by `GetNativeHttp()` /
`SetNativeHttp()` in `internal/infra/dependency/server/http_native.go`, consumed by the gin and fiber routers in a
fixed six-step order. The default reproduces today's behaviour (the `otel` telemetry middleware moves into the default
engine hook). A response a native handler already wrote is never overwritten (`MiddlewareContext.Written()`, fiber app
error handler). A neutral `NewContextFromLocalsMiddleware` / `LocalFromContext` pair moves native locals into the
request context. Skills document the seam; a generated BDD feature and initializr's seam test prove it. Design
decisions: [research.md](research.md); contract: [contracts/native-http.md](contracts/native-http.md).

## Technical Context

**Language/Version**: Go (initializr and generated repos; versions as pinned in `go.mod` and the lockfiles)

**Primary Dependencies**: gin, fiber v2, godog; `otel` atom modules (already locked) for the seam's inline tracing

**Storage**: N/A

**Testing**: godog BDD — initializr's `test/integration/` (runs the binary) and each generated repo's
`test/integration/` (in-process, fakes only)

**Target Platform**: macOS/Linux developer machines and GitHub Actions; no Docker

**Project Type**: CLI code generator (templates under `templates/go/`)

**Performance Goals**: N/A (construction-time wiring; no per-request cost beyond the handlers a team adds)

**Constraints**: default output behaviour identical; golden diff limited to the seam; framework types only in
`internal/infra/server/**` and `internal/infra/dependency/server/**`; vendor-neutral naming

**Scale/Scope**: 2 servers × 2 auth modes × 2 entrypoints (± add-ons) gated combinations

## Constitution Check

- [x] **I. Agent-first CLI** — ✅ no CLI surface change (no new flag, prompt or output field).
- [x] **II. Green on arrival** — ✅ the generated feature runs in every `@gate` / `@gate_full` combination; the
  `@seam` scenario covers both servers.
- [x] **III. Architecture skills** — ✅ each new file is placed by layer (table below) and work is ordered by block;
  framework types stay in infra; `Written()` is a framework-free addition to an integration adapter interface.
- [x] **IV. BDD-first** — ✅ feature files listed per requirement below; only outer boundaries faked; no unit tests.
- [x] **V. Only what was selected** — ✅ per-server files live in `options/server/<s>/`; the telemetry engine hook
  renders only `[[if has "otel"]]`; nothing for unselected blocks.
- [x] **VI. No secrets** — ✅ example headers and the internal test key are the existing fixtures; no credentials.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-017-native-http-seam/
├── spec.md · plan.md · research.md · data-model.md · quickstart.md · tasks.md
├── contracts/native-http.md
└── checklists/
```

### Source Code — changes by block (template path → generated path)

| Block | Template file | Change |
|---|---|---|
| Integration·In | `templates/go/blocks/api/internal/integration/adapter/middleware_context.go.tmpl` | add `Written() bool` |
| Integration·In | `templates/go/blocks/api/internal/integration/entrypoint/middleware/error_handler.go.tmpl` | map the error, then return `nil` without writing when `ctx.Written()` |
| Integration·In | `templates/go/blocks/api/internal/integration/entrypoint/middleware/context_from_locals.go.tmpl` (new) | `NewContextFromLocalsMiddleware(keys ...string)`, `LocalFromContext(ctx, key)` |
| Infrastructure | `templates/go/options/server/{gin,fiber}/internal/infra/server/context/{gin,fiber}.go.tmpl` | implement `Written()` |
| Infrastructure | `templates/go/options/server/fiber/internal/infra/server/middleware/fiber_middleware.go.tmpl` | `UnhandledErrors(c, err)` app error handler (skip when written, else `fiber.DefaultErrorHandler`) |
| Infrastructure | `templates/go/options/server/{gin,fiber}/internal/infra/server/router/native_http.go.tmpl` (new) | `NativeHttp` struct with doc comments |
| Infrastructure | `templates/go/options/server/{gin,fiber}/internal/infra/server/router/router.go.tmpl` | new `native NativeHttp` parameter; six-step order; `secured(requirement, handlers...)` replaces `authenticate`; telemetry line removed; fiber `ErrorHandler: middleware.UnhandledErrors` |
| Infrastructure | `templates/go/options/server/{gin,fiber}/internal/infra/server/router/item_routes.go.tmpl` | routes use `r.secured(requirement, …)...` |
| Infrastructure | `templates/go/options/server/{gin,fiber}/internal/infra/dependency/server/http_native.go.tmpl` (new) | `GetNativeHttp` / `SetNativeHttp`, default body (telemetry engine hook with `otel`) |
| Infrastructure | `templates/go/options/server/{gin,fiber}/internal/infra/dependency/server/router.go.tmpl` | pass `GetNativeHttp()` to the router |
| Tests (generated) | `templates/go/blocks/api/test/integration/features/native/native_http.feature.tmpl` (new) | the 4 behaviours + scope guard (below) |
| Tests (generated) | `templates/go/options/server/{gin,fiber}/test/integration/steps/native_http_example_test.go.tmpl` (new) | example handlers (armed by `atomic.Bool`), `registerGivenNativeHttpSteps` |
| Tests (generated) | `templates/go/base/test/integration/steps/step_definitions_test.go.tmpl` | `nativeArmed atomic.Bool` field, install example before start, disarm in `before()`, register steps |
| Tests (generated) | `templates/go/blocks/api/test/integration/steps/{when_http,then_response}_steps_test.go.tmpl` | keep response headers; steps `the response header "X" should be "Y"` / `should not exist` |
| Skills | `templates/go/claude/skills/core/replacing-a-client.md.tmpl` | new native section + auth options; platform-middleware advice rewritten |
| Skills | `templates/go/claude/skills/options/server/{gin,fiber}/rest-router.md` | six-step order, `Written()`, locals → context |
| Skills | `templates/go/claude/skills/core/{dependency-injection,architecture}.md` | getter / type file listed |
| Skills | `.claude/skills/**` | `make sync-skills` |
| Tests (initializr) | `test/integration/testdata/seam/{gin,fiber}/…` | drop `internal/infra/server/middleware/header_check.go` and `internal/infra/dependency/server/router.go`; add `internal/infra/dependency/server/http_native.go` |
| Tests (initializr) | `test/integration/testdata/golden/default.{files,sha256}` | regenerated on purpose |

The struct type sits in the router package to avoid an import cycle (research R1). `make templates-gomod` must
produce no diff (no new module imports — research R7).

### BDD feature files that lock each requirement

| Requirement | Feature (initializr: `test/integration/features/…`; generated: `<repo>/test/integration/features/…`) |
|---|---|
| FR-001, FR-002, FR-008 | **new** `generate/generate_native_http.feature` (`@native_http`): both servers ship `internal/infra/server/router/native_http.go` and `internal/infra/dependency/server/http_native.go` with `GetNativeHttp`/`SetNativeHttp` and native types of the selected server only; default without `otel` has no telemetry call; `--with otel` installs it from the getter |
| FR-002 (otel) | `generate/generate_otel.feature` — the router outline now expects `middleware.<handler>()` in `internal/infra/dependency/server/http_native.go` and not in `router.go` |
| FR-003, FR-004, FR-006, FR-007, FR-010 | generated `features/native/native_http.feature` (`@native_http`), run by `gate/generated_repo_gate.feature` (`@gate`, `@gate_full`) for every combination |
| FR-011 | `gate/seam.feature` (`@seam`, both servers) |
| FR-012 | `generate/generate_replacing_a_client.feature` (new `@replacing_a_client_native`, both auth modes; old advice absent) and `generate/generate_native_http.feature` (rest-router order text, both servers); `workspace/skill_drift.feature` |
| FR-013 | `generate/generate_vendor_neutrality.feature` (unchanged, must stay green) |
| FR-005, FR-009 | `generate/generate_native_http.feature` asserts `route_requirement.go` still declares only `Scope string` / `Tags []string`, and that no registry/reflect import appears in the new files |
| FR-014 | all of the above run without Docker (existing harness) |
| SC-004 | `generate/golden_output.feature` (`@golden`) |

Generated `native_http.feature` scenarios (with the jwt token Background templated as in `tracing.feature.tmpl`):

1. `@native_http_global` — enabled: `/health`, `GET /v1/items` (with `X-Native-Tenant`) and
   `GET /internal/v1/items/{{item_id}}` (with the internal key) all carry `X-Native-Global: on`; `/health` with
   `X-Native-Global-Reject: true` → 403, field `code` = `NATIVE-03403` (a global handler's written response is not
   overwritten outside the groups — fiber's app error handler path).
2. `@native_http_authenticated` — enabled: `GET /v1/items` without `X-Native-Tenant` → 403, field `code` =
   `NATIVE-01403` (proves no overwrite); `/health` → 200; internal route with key → 200.
3. `@native_http_route` — enabled, tenant set: `DELETE /v1/items/{{item_id}}` without `X-Native-Step-Up` → 403
   `NATIVE-02403`; with `X-Native-Step-Up: true` → 204; `GET /v1/items` → `X-Native-Scope: items:read`.
4. `@native_http_context` — enabled, `X-Native-Tenant: tenant-a`: `GET /v1/items` → `X-Native-Tenant-Seen: tenant-a`.
5. `@native_http_disabled` (scope guard) — not enabled: `GET /v1/items` without tenant → 200; no `X-Native-Global`.

## Block order for implementation

Tests (red) → Integration·In → Infrastructure → Tests (green) → Skills/templates docs → golden, lockfile check,
`make validate`, `make bdd`, `make gate-full`.

## Complexity Tracking

No constitution violations.
