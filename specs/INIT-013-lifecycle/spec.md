# Feature Specification: Lifecycle — graceful shutdown of generated services

**Feature Branch**: `init-013`

**Created**: 2026-12-02

**Status**: Draft

**Input**: GitHub issue #9 (INIT-013 "Lifecycle"), part of epic #4. "A small generic shutdown registry in the infra
layer: every dependency getter that opens a client registers its closer in reverse order of creation; `main` handles
SIGTERM, stops intake, waits for in-flight work with a timeout, then closes clients. A team replacing a getter keeps
registering its closer the same way."

## Clarifications

### Session 2026-12-02

- Q: Where does the shutdown registry live and how is it tested, given the generated unit-testing skill limits unit
  tests to domain and `pkg/`? → A: Option A — the generic mechanism is `pkg/lifecycle` (a `Registry` with
  `Register(name, func(ctx) error)` and `Shutdown(ctx) error`) unit-tested in `test/unit/pkg/lifecycle_test.go`; the
  single instance is constructed only by the infra getter `GetRegistry()` in
  `internal/infra/dependency/lifecycle/registry.go`; a `pkg-lifecycle.md` skill documents the package; no skill
  exceptions. `Register`'s signature stays as stated because #8 and #10 register into it next.
- Settled from code, recorded for completeness: `SHUTDOWN_TIMEOUT` default `10s`; `main` owns the signal context and
  calls `application.Start(ctx)`; Fiber stops via its context-bounded shutdown (the context form of its timeout
  shutdown, so server and clients share one deadline), gin via `http.Server.Shutdown`; the queue client has no close
  operation and the SDK exposes no idle-connection release, so its getter owns a transport and releases it.

## User Scenarios & Testing *(mandatory)*

The "users" of this feature are the teams that generate a service with initializr and run it in production (an
orchestrator stops it with SIGTERM on every deploy or scale-down), and the teams that later replace how a client is
built with their own platform library.

### User Story 1 - A generated service stops gracefully (Priority: P1)

An operator deploys a generated service. When the platform sends the stop signal (SIGTERM, or SIGINT from a
terminal), the service stops accepting new requests, lets the requests already being served finish (bounded by a
configurable timeout), then closes every connection it opened and exits with a success status. Today the process is
killed mid-request and leaves database pools, cache and queue connections open.

**Why this priority**: It is the whole point of the issue; every deploy of every generated service hits this path.

**Independent Test**: Generate a default service and one with every client-opening block (`postgres`, `mysql:a,mysql:b`,
`redis`, `sqs`, `http-client`, jwt auth), on both servers. The generated repos build and pass their own gates; their
startup code waits for the stop signal, stops the HTTP server gracefully with the configured timeout, and then runs the
shutdown registry. The generated unit test proves the registry's ordering and error behaviour.

**Acceptance Scenarios**:

1. **Given** a generated service with the default selection, **When** I read its process entrypoint, **Then** it
   listens for SIGTERM and SIGINT and passes that signal context to the application startup.
2. **Given** a generated service on either server, **When** the stop signal arrives, **Then** the HTTP server stops
   accepting connections and waits for in-flight requests up to `SHUTDOWN_TIMEOUT` (default `10s`) before the
   clients are closed, and startup returns without error when the shutdown was clean.
3. **Given** the shutdown registry holds closers registered in the order A, B, C, **When** shutdown runs, **Then** it
   calls C, B, A — each with the shutdown context — and a second shutdown call does nothing.
4. **Given** one closer fails, **When** shutdown runs, **Then** every other closer still runs and the returned error
   names each failing closer.

---

### User Story 2 - Every client is closed at its single construction point (Priority: P1)

A developer reading a generated repo sees, in each getter that opens an external client, the closer registered right
where the client is built: each named SQL database instance (`Get<Name>Db`), the cache client (`GetRedis`), the queue
client (`GetSqs`) and the outbound HTTP client (`GetHttpClient`). The HTTP server registers how it stops accepting
work. Nothing else in the codebase knows about shutdown.

**Why this priority**: Without it the registry closes nothing; it is the other half of story 1.

**Independent Test**: Generate repos with each client-opening block and check each getter registers its closer, and
that a test-injected client (the `Set…` hook used by BDD) registers none.

**Acceptance Scenarios**:

1. **Given** `--with mysql:orders,mysql:catalog`, **When** I read `orders_db.go` and `catalog_db.go`, **Then** each
   registers a closer for its own pool, named after the instance.
2. **Given** `--with redis,sqs,http-client`, **When** I read the cache, queue and HTTP client getters, **Then** each
   registers its closer.
3. **Given** any generated repo, **When** its BDD suite injects fakes through the `Set…` setters, **Then** no closer is
   registered for those fakes and the suite stays green and in-memory.

---

### User Story 3 - A team replacing a getter keeps the shutdown contract (Priority: P2)

A team swaps the body of a getter for its own platform construction. The dependency-injection skill in the generated
repo tells them, in neutral terms, to keep registering the closer of whatever they build, in the same getter, the same
way — and that consumers, background jobs and telemetry providers added later register the same way.

**Why this priority**: It is what makes the seam safe to use (epic #4 acceptance 3), but it is documentation on top of
stories 1–2.

**Independent Test**: The generated `.claude/skills/dependency-injection.md` contains the shutdown rule and example; the
repo's own skill copy matches the template source (`@skill_drift`).

**Acceptance Scenarios**:

1. **Given** a generated repo, **When** I read `.claude/skills/dependency-injection.md`, **Then** it has a rule
   explaining the registry, the reverse order, where to register, and that setters never register.
2. **Given** the skill text, **When** I search it for company, product or vendor names, **Then** there are none.

---

### Edge Cases

- **No clients opened** (the default in-memory store): only the HTTP server is registered; shutdown stops it and
  returns cleanly.
- **In-flight work exceeds the timeout**: the server stop returns the timeout error, the clients are still closed, and
  startup returns that error so the process exits non-zero.
- **The server fails to start** (e.g. port in use): startup returns the listen error immediately and still runs the
  registry so clients already opened are closed.
- **Shutdown called twice**: the second call is a no-op.
- **A closer that does not take a context** (pool and client `Close` calls): `SHUTDOWN_TIMEOUT` bounds only the
  closers that wait on the context (the server drain, and later consumers and jobs). Context-free closers release
  local resources and return promptly. The service never force-exits; the orchestrator's kill after its grace
  period is the hard stop.
- **A second stop signal during shutdown**: it is absorbed (the signal context is already cancelled). Shutdown keeps
  running under `SHUTDOWN_TIMEOUT`, and the process exits when shutdown returns.
- **A closer registered after shutdown started**: it is not run by that shutdown (the registry snapshot is taken when
  shutdown starts); with the eager dependency cascade this cannot happen in generated code.
- **Invalid `SHUTDOWN_TIMEOUT`** (unparsable): the default `10s` applies, like every other duration property.
- **BDD**: the in-process server is never stopped by a scenario; fakes injected through setters are never closed by
  the app.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Every generated Go API repo MUST contain a generic shutdown registry as a framework-free package
  (`pkg/lifecycle`, following `pkg-generic.md`) with exactly two operations:
  register a named closer (a function taking a context and returning an error) and shut down (run every registered
  closer in reverse order of registration with the given context, keep going after failures, return all failures
  joined and labelled with the closer's name, and empty itself so a second call is a no-op). It MUST be safe for
  concurrent registration.
- **FR-002**: The registry MUST be constructed in exactly one place — the singleton getter `GetRegistry()` in
  `internal/infra/dependency/lifecycle/registry.go` (the existing getter pattern, no setter: it is not an external
  dependency) — so every getter shares one instance. A generated `pkg-lifecycle.md` skill documents the package and
  points to that getter as the place to register.
- **FR-003**: Each SQL database instance getter (`Get<Name>Db`) MUST register a closer named after the instance that
  closes its connection pool, at the point where the pool is opened.
- **FR-004**: The cache getter (`GetRedis`) MUST register a closer that closes the client it built.
- **FR-005**: The queue getter (`GetSqs`) MUST build its client on an HTTP transport it owns and register a closer that
  releases that transport's idle connections (the queue client has no close operation of its own). It MUST still return
  the same standard client type as today.
- **FR-006**: The outbound HTTP client getter (`GetHttpClient`) MUST register a closer that releases its idle
  connections.
- **FR-007**: Setters (`Set…`) MUST NOT register closers — an injected client is owned by whoever injected it.
- **FR-008**: The HTTP server MUST be registered as the last entry (so it stops first) by the application startup, and
  its closer MUST stop intake gracefully and wait for in-flight requests within the shutdown context: Fiber through its
  context-bounded graceful shutdown, gin through the standard library server's graceful shutdown.
- **FR-009**: The process entrypoint (`cmd/server/main.go`) MUST create a context cancelled by SIGTERM or SIGINT and pass
  it to the application startup.
- **FR-010**: Application startup MUST serve until that context is cancelled (or the server fails), then run the
  registry with a context bounded by `SHUTDOWN_TIMEOUT`, log the start and end of the shutdown, and return the
  serve error or the shutdown error (nil after a clean stop). A server's normal "closed" result MUST NOT be reported as
  an error.
- **FR-011**: Properties MUST expose the shutdown timeout as `Application.ShutdownTimeout`, read from the
  `SHUTDOWN_TIMEOUT` environment variable with a `10s` default; `.env.example` and the README environment table MUST list
  it.
- **FR-012**: The generated dependency-injection skill MUST document the shutdown rule neutrally: getters that open
  something register its closer in the same getter; setters never do; the reverse order; the server stops first; later
  intake (consumers, jobs) and providers (telemetry) register through the same registry. The repo's own synced copy MUST
  match (`make sync-skills`).
- **FR-013**: The generated repo MUST ship a unit test for the registry in `test/unit/pkg/lifecycle_test.go` (within
  the unit-testing skill's `pkg/` scope) covering reverse order, context propagation,
  continuing after a failure with the joined, labelled error, and the second call being a no-op. It MUST run in the
  generated repo's `make validate` without containers.
- **FR-014**: The default output change MUST be intentional: the golden checksums under
  `test/integration/testdata/golden/` are regenerated, and the PR says so.
- **FR-015**: The generated BDD harness MUST keep working in-process with the new startup signature (it starts the app
  with a context that is never cancelled during the suite).
- **FR-016**: No company, product or vendor names are added; the new imports are standard library only, so the
  dependency lockfiles do not change.

### Key Entities

- **Shutdown registry**: an ordered list of named closers; registration appends, shutdown runs the list backwards once.
- **Closer**: a name plus a function `(context) → error` that releases one thing the service opened or stops one source
  of intake.
- **Shutdown timeout**: the upper bound on the whole shutdown, from properties.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of client-opening getters in the catalog (each SQL instance, cache, queue, outbound HTTP) register a
  closer, verified by generation scenarios for every block.
- **SC-002**: A generated service asked to stop logs the start and end of its shutdown and exits with status 0 within
  `SHUTDOWN_TIMEOUT` (smoke-tested on the built default service). Requests in flight at the stop signal finish
  when they complete within the timeout, because the server's graceful stop runs first and the clients close after it.
- **SC-003**: Every generated combination in `make bdd` and `make gate-full` (both servers) still builds, validates and
  passes its BDD suite with no containers.
- **SC-004**: Replacing a getter body requires touching only that getter to keep the shutdown contract — zero changes
  outside `internal/infra/dependency/**`, `internal/infra/server/**` and `cmd/**`.
- **SC-005**: The default output differs from the previous golden only in the files listed in research.md R6, and the
  golden is regenerated in the same change.

## Assumptions

- Signal-driven shutdown cannot be exercised inside the generated BDD suite: the suite shares one in-process server
  across every scenario, and stopping it (or sending a signal to the test process) would break the rest of the run.
  So the registry's behaviour is proved by the generated `pkg` unit test, the wiring by initializr's generation scenarios
  (file contents per block and server), and compilation/behaviour of every combination by the existing `@gate` /
  `@gate_full` runs of each generated repo's `make validate` and `make bdd`.
- `10s` default timeout: under the common 30s orchestrator grace period, leaving headroom for client closes.
- Dependencies are built eagerly by the cascade under `GetApp()` before the server is created, so reverse
  registration order is reverse creation order and the server stops before any client closes.
- Consumers/jobs (#8) and the tracer provider (#10) are out of scope here; they will register through the same
  registry.
- Running migrations, health checks and the BDD fakes are unchanged.
