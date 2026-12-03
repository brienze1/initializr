# Feature Specification: Framework-native HTTP middleware and engine hooks as a dependency getter

**Feature Branch**: `init-017`

**Created**: 2026-12-03

**Status**: Draft

**Input**: GitHub issue #34 — "INIT-017 Framework-native middleware and engine hooks as a dependency getter"
(follow-up to #4 construction seams and #6 route groups).

## Context

A generated Go REST service (server `fiber` or `gin`) accepts HTTP middleware only in the neutral middleware shape
the inner layers understand. Teams often own shared libraries that ship HTTP pieces in the server framework's *own*
shape: a request handler that checks credentials, or a setup function that receives the whole server engine (for
example to install telemetry). Today the only way to attach those is to edit the generated router itself. Every other
external client (database, cache, broker, tracer, HTTP client) is swapped by editing exactly one construction getter;
framework-native HTTP pieces must become the same kind of seam.

The *users* of this feature are developers (and AI agents) working in a generated repository, and the initializr
maintainers who must keep every generated combination green.

## Clarifications

### Session 2026-12-03

- Q: How should a BDD scenario prove a value set by a native handler reaches controllers, given no generated controller reads request-context values? → A: Context echo — a native authenticated-group handler sets a framework local, the neutral "context from locals" middleware copies it into the request context, and a later per-route native handler reads it from the same request context controllers receive and echoes it in a response header. No new controller test hook.
- Q: The seam test generates with `otel` and runs the full `make bdd`, whose tracing scenarios assert server spans; how should the seam's engine hook "swap telemetry"? → A: The engine hook replaces the default telemetry with the team's own inline setup — a small native middleware that starts server spans through the global telemetry API (same `METHOD route` span names, `/health` skipped). The full `make bdd` stays green; no scenarios are excluded.
- Resolved from code (no question needed): the existing seam scenario's neutral header check lives in `internal/infra/server/middleware/` and is attached by editing `internal/infra/dependency/server/router.go`; with the new seam it becomes an inline native check in the native-HTTP getter, so the seam's testdata no longer touches `internal/infra/server/**` or the router getter, and the "only these paths changed" assertion narrows to `internal/infra/dependency/**`.
- Resolved from code: the generated BDD suite starts the app once per process (`serverInit.Do`), so test native handlers are layered once on top of `GetNativeHttp()` before start and armed per scenario.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Attach a team's native middleware by editing one getter (Priority: P1)

A developer in a generated repository wants to attach their team's framework-native handlers — one on every route,
one on the authenticated group, one on the internal group, and one per route driven by that route's declared
requirement — and optionally run an engine setup function. They open the single native-HTTP getter, edit only its
body, and the service applies those pieces in a fixed, documented order. No file under the server/router package is
touched.

**Why this priority**: this is the whole point of the issue; without it a team must fork the router.

**Independent Test**: generate a repo for each server, replace only the native-HTTP getter's body with an inline
native auth check, an engine hook that swaps the default telemetry for the team's own inline tracing setup, and a
per-route rule; confirm the
change set is confined to the dependency folder and the repo's own validation and BDD suite pass.

**Acceptance Scenarios**:

1. **Given** a generated repo (`fiber` or `gin`), **When** a global native handler is configured, **Then** every
   response — including `/health`, the authenticated routes and the internal routes — carries the header it adds.
2. **Given** an authenticated-group native handler that rejects requests missing a header, **When** a `/v1` route is
   called without that header, **Then** the answer is 403 written by the native handler; **And** `/health` and
   `/internal/v1` routes answer exactly as without the handler.
3. **Given** a per-route native rule, **When** a route whose declared requirement does not satisfy the rule is called
   without the matching credential, **Then** the native rule rejects it with 403; routes whose requirement does not
   trigger the rule are unaffected.
4. **Given** the seam test edits only the native-HTTP getter body, **When** `git status` is inspected, **Then** only
   files under `internal/infra/dependency/**` changed (nothing under `internal/infra/server/**`), and the repo's
   validate, BDD and import-boundary checks pass.

---

### User Story 2 - Default generation behaves exactly as before (Priority: P1)

A developer who never customises the seam gets a service that behaves exactly like today's: same routes, same status
codes, same headers, same telemetry (when `otel` is selected, the telemetry engine setup now lives in the getter's
default instead of being hard-wired in the router, so a team replacing it replaces it instead of tracing twice).

**Why this priority**: constraint 3 of the issue; every existing generated combination must stay green and the golden
output may change only where the new seam lives.

**Independent Test**: run the full existing generated-repo gates (fiber/gin × jwt/none × api/api+worker, with and
without otel) and the golden comparison; differences are limited to the new getter file, the router's parameters and
wiring, the route-registration helper, and the documentation of the seam.

**Acceptance Scenarios**:

1. **Given** a default generation, **When** its BDD suite runs, **Then** every pre-existing scenario passes unchanged.
2. **Given** a generation with `otel`, **When** traced requests are made, **Then** the existing tracing scenarios pass
   (one server span per request, health not traced).
3. **Given** the golden output, **When** it is regenerated, **Then** the diff is limited to the seam (new getter,
   router and route wiring, `Written()` on the neutral middleware context and its two implementations, the
   error-handler and fiber unhandled-error guards, the locals middleware, the generated example feature and steps,
   skill text) and is reviewed in the PR.

---

### User Story 3 - Pass identity from native middleware into business code without framework imports (Priority: P2)

A team's native auth middleware stores the caller's identity in the framework's request-local storage. A controller
must be able to read it from the standard request context without importing the server framework.

**Why this priority**: native auth is useless if the identity it establishes cannot reach the code that needs it.

**Independent Test**: an authenticated-group native handler stores a value in framework locals, the neutral
"context from locals" middleware (placed after it) copies it into the request context, and a later per-route native
handler reads it from the same request context the controllers receive and echoes it in a response header (user
decision: echo through the request context instead of adding a controller test hook).

**Acceptance Scenarios**:

1. **Given** a native handler sets a local value, **When** a neutral middleware reads it through the neutral
   middleware context's locals accessor, **Then** it sees the same value (both servers).
2. **Given** the neutral "context from locals" middleware is configured for that key after the native handler,
   **When** a later handler reads the request context, **Then** the value is present under that key and is echoed
   in the response.

---

### User Story 4 - Know how to bring your own auth (Priority: P3)

A developer reading the generated skills learns the documented order of all HTTP pieces, the native-HTTP getter's
contract (file, function, returns, test hook), and the two supported ways to replace the built-in authorization:
generate with `--auth none` and place native handlers in the authenticated/internal lists or the per-route rule; or
keep the validator and return a pass-through from the authorization-validator getter. The old advice to edit the
router for platform middleware is gone.

**Why this priority**: documentation is how AI sessions in generated repos discover the seam.

**Independent Test**: generated `replacing-a-client`, `rest-router` and `dependency-injection` skills contain the new
section, the ordering and the getter; no generated file tells the reader to edit the router to add platform
middleware; vendor-neutrality checks pass.

**Acceptance Scenarios**:

1. **Given** any generated repo, **When** `replacing-a-client.md` is read, **Then** it has a "Framework-native
   middleware and engine setup" section with the file/function/returns/test-hook table.
2. **Given** any generated repo, **When** `rest-router.md` is read, **Then** it lists the six-step order.
3. **Given** any generated output, **When** scanned for company, product or platform-library names, **Then** none
   are found.

### Edge Cases

- **Native handler aborts with its own response**: the neutral error handling must not overwrite it — not when the
  handler also records an error (gin), not when it writes a body and then returns an error (fiber).
- **Native handler returns/records an error without writing a response**: it is answered by the existing neutral
  error handling (inside a group: the error-handler middleware maps it; outside groups: the existing unhandled-error
  fallback) — unchanged behaviour.
- **Empty seam** (no engine hook, empty lists, no per-route rule): the router treats an absent engine hook and an
  absent per-route rule as "nothing to apply"; no panic.
- **Routes with no declared requirement** (health, internal routes): the per-route rule is not consulted for them.
- **Worker run mode** (`api+worker`, run mode `worker`): the engine hook and global handlers still apply to `/health`
  and to the "route not served" fallback; groups are not registered, so group lists are not used. This holds by
  construction (both are registered on the engine before health and the fallback) and is not a separate scenario.
- **Value missing from locals**: "context from locals" leaves the context unchanged for that key (no nil entry).
- **BDD runs the app once per process**: the test configuration must be inert unless a scenario arms it, so the
  pre-existing scenarios are unaffected.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Every generated API (both servers) MUST contain one native-HTTP getter file in the server dependency
  folder exposing a getter and a `Set…` test hook (singleton, setter assigns only), returning a value with five
  parts: an engine hook (applied once, right after the engine is created), global handlers, authenticated-group
  handlers, internal-group handlers, and a per-route rule that receives the route's declared requirement and returns
  handlers. Each part uses the selected server framework's own handler/engine types. The struct type itself is
  declared next to its only consumer, the router (`internal/infra/server/router/native_http.go`), because the
  dependency package already imports the router and the reverse import would be a cycle; the getter file returns it.
- **FR-002**: The default getter body MUST reproduce today's behaviour: with `otel` selected the engine hook installs
  the existing telemetry middleware (same position: right after recovery); otherwise the engine hook is a no-op function; all
  lists are empty; the per-route rule returns no handlers.
- **FR-003**: The router MUST receive the native-HTTP value and apply it in this order: (1) recovery; (2) engine hook;
  (3) global native handlers; (4) built-in global middleware (unhandled errors — a gin middleware, a fiber app error handler — then CORS);
  (5) per group: the neutral middleware list, then the native group list (authenticated → `/v1`, internal →
  `/internal/v1`, the internal API-key check stays after both); (6) per route with a declared requirement: the native
  per-route handlers, then the neutral authorization validator, path and payload validation, and the handler.
  Health stays outside both groups.
- **FR-004**: A response already written by a native handler MUST NOT be overwritten by the neutral error handling,
  on both servers.
- **FR-005**: The route requirement value passed to the per-route rule MUST be a plain value (string scope and string
  tags) with no initializr-only types; this already holds and MUST stay so.
- **FR-006**: Values a native handler stores in framework locals MUST be readable through the neutral middleware
  context's locals accessor on both servers (gin reads the framework's key/value store; fiber reads its locals).
- **FR-007**: The generated code MUST provide a generic neutral middleware that copies named locals into the request
  context, and a neutral accessor to read them back by name, so controllers read the value without importing the
  framework. It is documented in the `rest-router` skill.
- **FR-008**: Framework types MUST appear only in `internal/infra/server/**` and `internal/infra/dependency/server/**`;
  domain, application and integration never see them; `make check-imports` keeps enforcing the inner layers.
- **FR-009**: No plugin system, registry or reflection: a plain singleton getter plus setter, like every other client.
- **FR-010**: The generated BDD suite (both servers, every auth/entrypoint combination) MUST include an in-process
  feature (httptest/in-memory only) that, through the `Set…` hook layered on top of the default value, proves the
  four behaviours of User Stories 1 and 3; its test handlers are inert unless the scenario arms them.
- **FR-011**: initializr's seam test (both servers) MUST replace only the native-HTTP getter body with an inline native
  auth check, an engine hook that replaces the default telemetry with the team's own inline tracing middleware (server
  spans through the global telemetry API, same `METHOD route` names, `/health` skipped — so the default telemetry is
  replaced, not run twice), and a per-route rule, all inert for requests that do not carry their trigger header; and
  prove the change set is only under `internal/infra/dependency/**` (nothing under `internal/infra/server/**` or
  `cmd/**`) while the full `make bdd` and `make check-imports` pass in the generated repo.
- **FR-012**: The `replacing-a-client` skill MUST gain a "Framework-native middleware and engine setup" section (file,
  function, returns, test hook) and the two auth-replacement options; the `rest-router` skills (both servers) MUST
  document the order and the locals-to-context path; the `dependency-injection` skill MUST list the getter; the
  "add your platform's middleware to the list passed to the router" advice MUST be removed. The native
  section MUST warn that per-route native handlers run before the authorization validator (they cannot trust identity
  unless a group handler established it) and that with `--auth none` the authenticated group stays open until an
  authentication handler is attached, and MUST state that handlers within a list run in slice order.
- **FR-013**: Generated output MUST contain no company, product or platform-library names; examples are generic
  (a header check, a request-id stamp).
- **FR-014**: No Docker, containers or emulators anywhere in the new tests, not even as an option.

### Key Entities

- **Native HTTP set**: the five-part value returned by the getter (engine hook, global, authenticated, internal,
  per-route rule), typed per server framework.
- **Route requirement**: the existing plain value each authenticated route declares (scope, tags).
- **Locals key**: a string name under which a native handler stores a value and under which it is copied into the
  request context.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Replacing native middleware, engine setup and per-route rules needs edits to exactly one file
  (the native-HTTP getter), proven for 2 of 2 servers by the seam test.
- **SC-002**: 100% of pre-existing generated-repo BDD scenarios pass unchanged in every gated combination
  (server × auth × entrypoint, ± otel).
- **SC-003**: The 5 new generated scenarios (4 behaviours + 1 scope guard) pass on both servers in every gated combination.
- **SC-004**: The golden diff touches only the seam-related files listed in User Story 2, scenario 3; zero unrelated
  files change.
- **SC-005**: Zero vendor/company/platform-library names in generated output (vendor-neutrality feature green).

## Assumptions

- The default selection (`new go --name orders --module github.com/acme/orders`) is fiber + jwt without otel, so the
  golden's default getter has a no-op engine hook (no telemetry).
- The generated BDD suite starts the application once per process; test-only native handlers are therefore installed
  once (before start) and armed per scenario, and reset in the suite's `before` hook.
- Internal routes declare no route requirement today and stay that way; the per-route rule applies to authenticated
  routes only.
- `--auth jwt` keeps the generated authorization validator as the default.
