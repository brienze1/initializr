# Feature Specification: otel block — replaceable OpenTelemetry tracing for generated services

**Feature Branch**: `init-014`

**Created**: 2026-12-02

**Status**: Draft

**Input**: GitHub issue #10 (INIT-014 "`otel` block (`--with otel`)"), part of epic #4, plus its two comments. "A
dependency getter (or `cmd` init function) that builds the tracer provider: OTLP HTTP exporter, resource with
`service.name`, `service.version` (from build ldflags) and `deployment.environment`, W3C trace-context + baggage
propagators, sampler from properties. It sets the global provider and registers its shutdown in the lifecycle. A team
replaces only this function to use its own setup. Every instrumented piece uses the **global** provider: server
middleware (`otelfiber` or `otelgin`), GORM plugin, Redis (`redisotel`), outbound HTTP client (`otelhttp`), broker
publish/consume spans with context propagated through message attributes (item 4 hooks). Logger: include `trace_id` /
`span_id` from context when present. BDD: an in-memory span recorder and a step 'a span named X should have been
recorded' for one example." Comments: replace the vendor tracing text in the shipped `pkg-http.md` and `pkg-aws.md`
skills with the neutral OpenTelemetry setup (golden changes on purpose); add the missing `SetHttpClient` test hook to the
HTTP client getter; register the provider's shutdown through `lifecycle.GetRegistry().Register(name, func(ctx) error)`
inside the getter's `sync.Once`.

## Clarifications

### Session 2026-12-02

Decided by the task owner before specification (asked in plain text with A/B options):

- Q: The HTTP client getter is in the default output, and the generated `make validate` runs `deadcode -test`, so an
  uncalled `SetHttpClient` fails the gate. Where does the hook go? → A: in every output where the getter renders
  (default included), and the generated BDD harness calls it to inject the client it uses. The default golden changes
  on purpose for those files as well as `pkg-http.md`, and the PR lists every changed file.
- Q: Cross-term dependencies (the GORM tracing plugin exists only with otel and a database; the Redis instrumentation
  only with otel and redis; outbound HTTP instrumentation with otel and `http-client` under `--auth none`) are not in any
  single-integration lock atom. How are they locked? → A: **pair atoms**. An integration block that declares
  `"pairs": true` in `catalog.json` (only `otel`) makes `make templates-gomod` also lock `<base>+otel+<X>` for every other
  add-on `X` of that base, and makes the renderer merge those pair atoms for every selected `X`. The full-combination
  verification and `corrections.json` stay. The lockfile bullet of CLAUDE.md's "Working on templates" documents it.
- Q: Which GORM tracing plugin? → A: `github.com/uptrace/opentelemetry-go-extra/otelgorm` (changed during
  implementation from `gorm.io/plugin/opentelemetry/tracing`, whose ClickHouse driver import fails the generated
  repo's govulncheck; see research R5).
- Accepted defaults: standard `OTEL_*` environment variables plus `DEPLOYMENT_ENVIRONMENT`; `/health` is not traced;
  server span names are `<METHOD> <route>` on both servers; publish spans come from a tracing decorator applied in the
  item-publisher getter and consume spans from the worker's consumer wiring (`worker.NewConsumer`); the logger adds
  `trace_id` / `span_id`; a new shipped skill `blocks/otel/telemetry.md`.
- Settled from code during clarification (no question needed): route templates differ in trailing slash between the
  servers (gin registers `POST ""` → `/v1/items`; fiber's group join of `"/"` yields `/v1/items/`), so the span-name
  formatter trims a trailing `/` except for the root; BDD replaces the DB/Redis clients and the broker adapters through
  `Set…` hooks (`step_definitions_test.go`), which is why publish/consume spans live in the item-publisher getter and the
  worker wiring rather than inside the adapters; `AttributesToContext` exists only with worker + rabbitmq
  (`hooks.go`), so extraction is scoped the same way.

## User Scenarios & Testing *(mandatory)*

The "users" are teams that generate a service with initializr and run it next to other services, and teams that later
replace how the tracer provider is built with their own platform library.

### User Story 1 - A generated service emits connected traces (Priority: P1)

A developer generates a service with `--with otel` (any server, any other blocks). When it runs, every inbound HTTP
request (except the health check) produces a server span named after the method and route, continuing the caller's
trace if the request carries W3C trace context; database queries, cache commands, outbound HTTP calls and broker
publishes made while handling it become child spans in the same trace; spans are exported over OTLP HTTP with a
resource naming the service, its version and its deployment environment, sampled per configuration.

**Why this priority**: It is the feature.

**Independent Test**: The generated repo's own BDD suite (in-memory span recorder, no containers) proves the server
span for a request, no span for `/health`, and, with a broker, the publish span in the same trace as the request; the
generated repo builds and passes `make validate` / `make bdd` on both servers with every other block.

**Acceptance Scenarios**:

1. **Given** a repo generated with `--with otel`, **When** a scenario calls `POST /v1/items`, **Then** a span named
   `POST /v1/items` is recorded; **When** it calls `GET /v1/items/{id}`, **Then** a span named `GET /v1/items/:id` is
   recorded (route template, not the concrete path) — identical names on fiber and gin.
2. **Given** the same repo, **When** a scenario calls `GET /health`, **Then** no span named `GET /health` is recorded.
3. **Given** a repo generated with `--with otel,rabbitmq`, **When** a scenario creates an item, **Then** a span named
   `publish items.events` is recorded in the same trace as `POST /v1/items`, and the published message carries a
   `traceparent` attribute.
4. **Given** a repo generated with `--entrypoint api,worker --with otel,rabbitmq`, **When** a message carrying a
   `traceparent` attribute of trace T is delivered on `items.commands`, **Then** a span named `process items.commands` is
   recorded in trace T, and the `publish items.events` span it causes is in trace T too.
5. **Given** a repo generated with `--with otel` and any of `postgres`, `mysql:<name>`, `redis`, `http-client` (or the
   default jwt auth), **When** I read the client getters, **Then** each instruments its client with the global provider
   (GORM tracing plugin on every DB instance, Redis tracing on the cache client, the instrumented transport on the
   outbound HTTP client).

---

### User Story 2 - A team swaps the tracer setup by editing one function (Priority: P1)

A team that already has a platform telemetry library replaces the body of the single tracer-provider getter (for
example with a no-op provider or their own exporter). Because every instrumentation reads the global provider and
propagator, nothing else changes: no edits in domain, application, integration, persistence, controllers, DTOs or BDD
steps.

**Why this priority**: It is epic #4's goal ("one place per external client"); acceptance 3's seam test replaces "the
tracer setup".

**Independent Test**: The provider is constructed only in `internal/infra/dependency/telemetry/tracer_provider.go`; no
other generated file imports the OpenTelemetry SDK or exporter packages (only the API, propagation and
instrumentation packages); the getter returns the standard `trace.TracerProvider` type.

**Acceptance Scenarios**:

1. **Given** a repo generated with `--with otel`, **When** I search for the SDK and exporter imports, **Then** they appear
   only in the tracer-provider getter (and the test-side span recorder).
2. **Given** the getter, **When** I read it, **Then** it builds the exporter, resource, sampler and provider inside its
   `sync.Once`, sets the global provider and the W3C trace-context + baggage propagator, registers the provider's
   shutdown with `lifecycle.GetRegistry().Register("tracer provider", …)`, and returns `trace.TracerProvider`;
   `SetTracerProvider(provider trace.TracerProvider)` is the test hook.
3. **Given** application startup, **When** it runs, **Then** the tracer provider is obtained first, so it is registered
   first in the lifecycle registry and therefore shut down (flushed) last, after the server and every client.

---

### User Story 3 - Logs and traces correlate (Priority: P2)

An operator reading a generated service's JSON logs sees `trace_id` and `span_id` on every log line written while a
span is active, so a log line leads to its trace.

**Why this priority**: High operational value, small surface.

**Independent Test**: The generated unit test for the logger (otel only) writes a log line with and without an active
span and checks the two fields appear only when a span is present.

**Acceptance Scenarios**:

1. **Given** a context carrying a valid span context, **When** the logger writes a line, **Then** the JSON has
   `trace_id` (32 hex) and `span_id` (16 hex) matching that span.
2. **Given** a context without a span, **When** the logger writes a line, **Then** neither field is present.
3. **Given** a repo generated without `otel`, **When** I read the logger, **Then** it is byte-identical to today.

---

### User Story 4 - Shipped guidance is vendor-neutral and complete (Priority: P2)

A developer (or agent) working in a generated repo reads the skills: `pkg-http.md` (every API) and `pkg-aws.md`
(sqs) describe trace propagation through the neutral OpenTelemetry setup instead of a vendor tracer; with otel, a
`telemetry.md` skill explains the single getter, the global provider/propagator rule, the instrumentation points, span
naming, the properties, and how to replace the setup.

**Why this priority**: Required by epic #4 acceptance 4 and the issue comments; documentation on top of stories 1–2.

**Independent Test**: Generated skills contain no vendor tracer names; `telemetry.md` ships only with otel; the repo's
own `.claude/skills/` copies match the template sources (`@skill_drift`).

**Acceptance Scenarios**:

1. **Given** any generated repo, **When** I search `.claude/skills/` for the previous vendor tracer names, **Then**
   there are none.
2. **Given** `--with otel`, **When** I list `.claude/skills/`, **Then** `telemetry.md` exists; without otel it does not.

---

### User Story 5 - The HTTP client getter has its test hook (Priority: P3)

The outbound HTTP client getter follows dependency-injection rule 5 like every other getter: it has a
`SetHttpClient` hook, and the generated BDD harness uses it to inject the client it tests with.

**Why this priority**: A pre-existing rule gap the issue comment folds into this item.

**Independent Test**: Every output that renders `internal/infra/dependency/http/client.go` (jwt auth or
`http-client`) contains `SetHttpClient`, and the harness calls it; `make validate` (deadcode) passes.

**Acceptance Scenarios**:

1. **Given** the default selection, **When** I read the HTTP client getter, **Then** it has
   `func SetHttpClient(client httpClient.Client)` that consumes the `sync.Once` and assigns the instance.
2. **Given** `--auth none` without `http-client`, **When** I generate, **Then** neither the getter nor the hook nor
   the harness call exists.

---

### Edge Cases

- **otel without a broker, database, cache or outbound client**: only the server middleware and the logger fields are
  added; no cross-term imports.
- **otel with `--auth none` and no `http-client`**: no outbound HTTP client exists, so no outbound instrumentation.
- **otel with `--auth none --with http-client`**: the outbound instrumentation is a cross term locked by the
  `otel`×`http-client` pair atom.
- **Several named databases** (`mysql:a,mysql:b,postgres:c`): every instance getter installs the GORM tracing plugin.
- **otel with sqs only**: the sqs publisher is wrapped by the same publish-span decorator (`publish <queue url>`), and
  the propagator injects `traceparent` into the SQS message attributes through `ContextToAttributes`.
- **Worker without a broker** (`--entrypoint api,worker --with otel`): jobs are untouched; there are no consume spans.
- **Unknown `OTEL_TRACES_SAMPLER` value or unparsable `OTEL_TRACES_SAMPLER_ARG`**: the default sampler
  (`parentbased_traceidratio` with ratio `1.0`) applies, like every other property fallback.
- **No collector reachable**: the exporter batches and drops; failures go to the OpenTelemetry error handler and
  never fail a request. BDD never builds an exporter.
- **Incoming request with an invalid or missing `traceparent`**: a new root trace starts.
- **Consumed message without `traceparent`**: the consume span starts a new root trace.
- **Retries of a consumed message**: each delivery produces its own `process <queue>` span.
- **Default output** (no `otel`): byte-identical except the intended files listed in FR-020.

## Requirements *(mandatory)*

### Functional Requirements

**Catalog and CLI**

- **FR-001**: The Go catalog MUST list an available integration block `otel` (no options, no instances,
  `"pairs": true`) described neutrally as OpenTelemetry tracing over OTLP HTTP with an in-memory span recorder in BDD,
  shipping the `telemetry.md` skill. `--with otel` combines with every other block, server, auth and entrypoint value.

**Tracer provider (single construction point)**

- **FR-002**: With otel, the generated repo MUST contain `internal/infra/dependency/telemetry/tracer_provider.go` with
  `GetTracerProvider() trace.TracerProvider` (standard OpenTelemetry API type) that, inside its `sync.Once`: builds an
  OTLP HTTP span exporter to `<OTEL_EXPORTER_OTLP_ENDPOINT>/v1/traces`; builds a resource with `service.name`
  (`SERVICE_NAME`), `service.version` (build-time version, default `dev`) and the deployment environment
  (`DEPLOYMENT_ENVIRONMENT`, semantic-convention key `deployment.environment.name`); builds the sampler from
  properties; builds the SDK provider with a batching span processor; sets it as the global provider; sets the global
  propagator to W3C trace-context + baggage; registers `"tracer provider"` with
  `lifecycle.GetRegistry().Register(name, provider.Shutdown)`. Construction errors panic with a descriptive message,
  like the other getters.
- **FR-003**: `SetTracerProvider(provider trace.TracerProvider)` MUST consume the `sync.Once`, assign the instance, set
  it as the global provider and set the same W3C propagator (a package-level value shared with the getter); it MUST NOT
  register a closer or build anything.
- **FR-004**: Application startup (both servers) MUST call `telemetry.GetTracerProvider()` before anything else is
  built, so it is the first registry entry and shuts down last.
- **FR-005**: Properties MUST gain, with otel only, `Telemetry` with `ExporterEndpoint` (`OTEL_EXPORTER_OTLP_ENDPOINT`,
  default `http://localhost:4318`), `Sampler` (`OTEL_TRACES_SAMPLER`, default `parentbased_traceidratio`), `SamplerRatio`
  (`OTEL_TRACES_SAMPLER_ARG`, float, default `1.0`), `Environment` (`DEPLOYMENT_ENVIRONMENT`, default `local`) and
  `ServiceVersion` (package variable `version`, default `dev`, set by `-ldflags -X <module>/internal/infra/properties.version=…`).
  Supported samplers: `always_on`, `always_off`, `traceidratio`, `parentbased_always_on`, `parentbased_always_off`,
  `parentbased_traceidratio`; anything else falls back to the default. `.env.example` and the README environment table
  MUST list the four variables; the generated Makefile MUST pass the version ldflag to `run` and gain a `build` target
  doing the same (otel only).

**Instrumentation (all through the global provider and propagator)**

- **FR-006**: Server: with otel the router MUST install the framework's OpenTelemetry middleware (fiber or gin
  contrib) on the app, skipping `/health`, with span names `<METHOD> <route template>` (e.g. `GET /v1/items/:id`)
  identical across servers, extracting incoming W3C context; span status follows the contrib middleware's
  server convention (5xx responses mark the span as error, 4xx do not).
- **FR-007**: Every SQL instance getter MUST install the GORM tracing plugin on its `*gorm.DB` before returning it
  (metrics disabled — tracing only; query variables excluded so row values never reach a trace).
- **FR-008**: The Redis getter MUST instrument its client for tracing before returning it.
- **FR-009**: The outbound HTTP client MUST send requests through the OpenTelemetry-instrumented transport (client
  spans + header injection), wired in the HTTP client getter; `pkg/http` gains a transport parameter only with otel.
- **FR-010**: Propagation through brokers: with otel, `ContextToAttributes` MUST inject the global propagator's fields
  (`traceparent`, `tracestate`, `baggage`) into the attribute map, and `AttributesToContext` (worker + rabbitmq) MUST
  extract them into the returned context. Without otel the hooks stay byte-identical.
- **FR-011**: Publish spans: with otel the item-publisher getter MUST wrap each broker publisher in a tracing decorator
  (`internal/integration/publisher/traced.go`, `NewTracedPublisher[T](publisher, destination)`) that starts a producer
  span `publish <destination>` per `Publish`/`PublishBatch` call (batch size as an attribute), records errors on the
  span, and calls the wrapped publisher with the span's context so the injected `traceparent` points at it.
- **FR-012**: Consume spans: with otel and worker + rabbitmq, the worker's consumer wiring (`worker.NewConsumer`) MUST
  wrap the handler so each delivery runs inside a consumer span `process <queue>` started from the context the consumer
  port produced (which carries the extracted remote parent), recording handler errors on the span.
- **FR-013**: Logger: with otel, every log line written with a context holding a valid span context MUST include
  `trace_id` and `span_id` (hex); otherwise neither field appears.

**BDD (in-memory only)**

- **FR-014**: With otel the generated test suite MUST contain an in-memory span recorder
  (`test/integration/mock/span_recorder.go`: an SDK provider with an always-on sampler and a synchronous in-memory
  exporter, with `Reset`) injected once through `telemetry.SetTracerProvider`, and reset before every scenario. No
  exporter, collector or network is involved.
- **FR-015**: Generic span steps (`test/integration/steps/then_span_steps_test.go`): `a span named "X" should have been
  recorded`, `no span named "X" should have been recorded`, `the span named "X" should be in the same trace as the span
  named "Y"`, and `the span named "X" should be in the trace "T"`; assertions wait briefly (bounded) for spans that end
  after the response is written.
- **FR-016**: Generic broker steps (rabbitmq block): `a message of type "X" is published to "Y" with the attribute "A"
  equal to "V" and the following payload` and `the broker destination "Y" should have received the N message with the
  attribute "A"`.
- **FR-017**: With otel the generated repo MUST ship `test/integration/features/telemetry/tracing.feature` covering
  stories 1.1–1.2, plus (rabbitmq) 1.3 and (worker + rabbitmq) 1.4, rendered per selection; and
  `test/unit/pkg/logger_trace_test.go` covering story 3.
- **FR-018**: The HTTP client getter MUST gain `SetHttpClient(client httpClient.Client)` wherever it renders, and the
  generated BDD harness MUST inject its client through it (a `pkg/http` client with the harness timeout; with otel, on
  the default transport).

**Skills, lockfiles, golden, neutrality**

- **FR-019**: The shipped `blocks/api/pkg-http.md` and `blocks/sqs/pkg-aws.md` MUST replace their vendor tracing text
  with the neutral OpenTelemetry setup (propagation through the global propagator; instrumentation wired in the client
  getter). A new shipped skill `blocks/otel/telemetry.md` documents FR-002–FR-016 and the replacement seam. `make
  sync-skills` keeps `.claude/skills/` in sync.
- **FR-020**: Default output (`new go --name orders --module github.com/acme/orders`) MUST stay byte-identical except:
  `.claude/skills/pkg-http.md`, `internal/infra/dependency/http/client.go`,
  `test/integration/steps/step_definitions_test.go`; the golden checksums are regenerated on purpose and the PR lists
  exactly these files.
- **FR-021**: Lockfiles: `catalog.json` gains `"pairs"`; `scripts/lockfiles` locks a pair atom `<base>+<pairing block>+<X>`
  (suffixes sorted, same key format as combinations) for every base and every other add-on `X`, and keeps verifying
  every combination (now including otel) into `corrections.json`; the renderer's lock-atom list adds the pair atom for
  each selected add-on when a pairing block is selected. CLAUDE.md's "Working on templates" lockfile bullet documents
  pair atoms.
- **FR-022**: No company, product or tracing-vendor names in generated output beyond the open-source modules imported.

### Key Entities

- **Tracer provider getter**: the single construction point; returns the standard tracer-provider type; owns global
  registration and shutdown.
- **Span**: named unit of work; server (`<METHOD> <route>`), client (DB, cache, HTTP), producer (`publish <dest>`),
  consumer (`process <queue>`).
- **Trace context**: W3C `traceparent`/`tracestate` plus `baggage`, carried in HTTP headers and message attributes.
- **Pair atom**: a lockfile atom for a base plus a pairing block plus one other add-on, holding cross-term dependencies.
- **Span recorder**: test-only in-memory provider whose finished spans the steps assert on.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of instrumentable clients in the catalog (each SQL instance, cache, outbound HTTP, each broker
  publisher, the broker consumer, the server) are traced when otel is selected, verified per block by generation
  scenarios and, for server/publish/consume, by the generated BDD suite.
- **SC-002**: Every gate combination that includes otel (fiber and gin; with databases, redis, sqs, rabbitmq, worker,
  `--auth none`) builds, passes `make validate`, `make bdd` and `go mod tidy` leaves `go.mod`/`go.sum` unchanged, with
  no containers.
- **SC-003**: Replacing the tracer setup touches exactly one file (the getter); a search proves no other generated
  production file imports the SDK or exporter.
- **SC-004**: The default output differs from the previous golden in exactly the 3 files listed in FR-020.
- **SC-005**: `make templates-gomod` finishes with every combination verified and no otel cross-term module appearing
  in `corrections.json` (they come from pair atoms).
- **SC-006**: Zero vendor tracer names in any generated skill.

## Assumptions

- Exporter: OTLP over HTTP/protobuf only (the issue names it); gRPC is out of scope.
- Traces only; metrics and logs signals are out of scope (the logger only adds ids).
- `deployment.environment.name` is the current semantic-convention name of `deployment.environment`.
- The BDD harness replaces the broker publisher/consumer adapters and the DB/Redis clients with fakes through their
  `Set…` hooks, so DB/cache client spans are not observable in BDD; their wiring is proven by generation scenarios and
  by the gate compiling and running every combination. Server, publish and consume spans are observable because their
  instrumentation sits outside the replaced adapters.
- No docker-compose service is added for a collector; teams point `OTEL_EXPORTER_OTLP_ENDPOINT` at theirs.
- #8 (messaging hooks) is merged before this is implemented; until then the branch is based on #8's branch.
