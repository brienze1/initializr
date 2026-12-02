# Research: otel block

All decisions below are settled; none are left open.

## R1. Where the tracer provider is built

- **Decision**: `internal/infra/dependency/telemetry/tracer_provider.go` provides `GetTracerProvider()
  trace.TracerProvider` (API interface) and `SetTracerProvider(trace.TracerProvider)`. A package-level `propagator`
  value (`propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{})`) is shared by
  both functions. Inside the `Once`, the getter does the following:
  - builds the exporter (`otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(endpoint+"/v1/traces"))`);
  - builds the resource (`resource.Merge(resource.Default(), resource.NewWithAttributes(semconv.SchemaURL,
    semconv.ServiceName, semconv.ServiceVersion, semconv.DeploymentEnvironmentName))`);
  - builds the sampler and the provider (`sdktrace.NewTracerProvider(WithBatcher, WithResource, WithSampler)`);
  - calls `otel.SetTracerProvider` and `otel.SetTextMapPropagator`;
  - calls `lifecycle.GetRegistry().Register("tracer provider", provider.Shutdown)`.
- **Rationale**: this is epic #4's "one place per client" with a standard return type. A team swaps the body (for
  example with `noop.NewTracerProvider()`) and nothing else changes. The setter publishes the global value because the
  global *is* the singleton's distribution mechanism, and it builds nothing (DI review rule: setters assign; they never
  call creation functions).
- **Alternatives**: a `cmd` init function was rejected: it has no test hook, and BDD needs to inject the recorder. A
  wrapper type was rejected by epic #4.

## R2. Sampler from properties

- **Decision**: `OTEL_TRACES_SAMPLER` (default `parentbased_traceidratio`) and `OTEL_TRACES_SAMPLER_ARG` (default `1.0`)
  map to the six standard samplers in a small `sampler()` function in the getter file. Unknown values fall back to the
  default.
- **Rationale**: these are the standard OTel variable names (the task owner accepted them). Parsing goes through
  properties, per `properties.md`. A ratio of 1.0 keeps local runs fully traced, and production lowers it by env.

## R3. Version from ldflags

- **Decision**: `properties.go` gets `var version = "dev"` (otel only). `Telemetry.ServiceVersion` reads it. With otel,
  the generated Makefile defines `VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)` and
  `LDFLAGS := -X $(shell go list -m)/internal/infra/properties.version=$(VERSION)`. `run` uses `-ldflags "$(LDFLAGS)"`,
  and a `build` target writes `bin/server`.
- **Rationale**: the issue says "from build ldflags". The properties package already owns configuration. initializr's
  own Makefile uses the same pattern.

## R4. Server middleware and span names

- **Decision**: a framework adapter, `internal/infra/server/middleware/{fiber,gin}_telemetry.go`, is called from
  `router.Route()` right after recovery (and before CORS):
  - **fiber**: `otelfiber.Middleware(otelfiber.WithNext(isHealth), otelfiber.WithSpanNameFormatter(spanName))`, where
    the name is `c.Method()+" "+trimmed(c.Route().Path)`.
  - **gin**: `otelgin.Middleware(serviceName, otelgin.WithFilter(notHealth), otelgin.WithSpanNameFormatter(…))`, where
    the name is `method + " " + trimmed(c.FullPath())`. When the route is unmatched (empty `FullPath`), the name is
    the method only. The formatter's signature is confirmed against the locked otelgin version.

  Both middlewares read the global provider and propagator by default (no provider option passed). The service name
  comes from `properties.Properties().Application.ServiceName`.
- **Rationale**: identical names across servers let one generated feature assert both. Trimming the trailing `/`
  reconciles fiber's `/v1/items/` with gin's `/v1/items`. `/health` is excluded to avoid probe noise (accepted
  default).
- **Alternatives**: a framework-neutral `adapter.Middleware` was rejected: it cannot reach the route template before
  routing on both frameworks, and the contrib packages already handle extraction and status.

## R5. GORM plugin

- **Decision**: `db.Use(otelgorm.NewPlugin(otelgorm.WithoutMetrics(), otelgorm.WithoutQueryVariables()))` from
  `github.com/uptrace/opentelemetry-go-extra/otelgorm` v0.4.0, in each `Get<Name>Db`, right after `gorm.Open`. A failure
  panics with a message naming the instance.
- **Rationale**: it uses the global provider by default. Its dependencies are only gorm (same version as the
  templates), otel (same version) and otelsql. Metrics are out of scope, and query variables are excluded so row
  values never reach a trace.
- **Changed during implementation**: the first choice was `gorm.io/plugin/opentelemetry/tracing` v0.1.16 (the latest
  version). Its `tracing` package imports `gorm.io/driver/clickhouse` to detect `db.system`. That puts the ClickHouse
  driver into every DB service, and `govulncheck` in the generated `make validate` then fails on two reachable
  vulnerabilities: GO-2025-3603 in `github.com/ClickHouse/ch-go` v0.61.5 and GO-2026-6865 in
  `github.com/klauspost/compress`. Pinning only those two doesn't compile, because `clickhouse-go/v2` v2.30.0 breaks.
  Pinning `clickhouse-go/v2` v2.52.0 does compile, but it raises x/net, x/crypto, x/text and zap in the lockfiles'
  shared version set for every atom, the default included. The task owner chose the switch.

## R6. Redis

- **Decision**: `redisotel.InstrumentTracing(client)` in `GetRedis` after `redis.NewClient`. On error the getter
  panics like the others.

## R7. Outbound HTTP

- **Decision**: with otel, `pkg/http.HttpClient(timeout, transport http.RoundTripper, logger)`, and the getter passes
  `otelhttp.NewTransport(http.DefaultTransport)`. Without otel, the signature is unchanged. `SetHttpClient(client
  httpClient.Client)` is added in every output where the getter renders, and the harness injects
  `httpClient.HttpClient(10*time.Second[, http.DefaultTransport], logger.LoggerWrapper())`.
- **Rationale**: the otelhttp transport creates the client spans and injects headers through the global
  propagator. Keeping `pkg/http` free of otel imports keeps it a generic package. The harness call makes the hook live
  for `deadcode -test`. A plain transport in BDD is fine because outbound spans are not asserted there (R11).

## R8. Broker propagation and spans

- **Decision**: with otel, `ContextToAttributes` returns `propagation.MapCarrier` filled by
  `otel.GetTextMapPropagator().Inject(ctx, carrier)`. `AttributesToContext` (worker + rabbitmq) returns
  `otel.GetTextMapPropagator().Extract(ctx, propagation.MapCarrier(attributes))`.

  The publish decorator is `internal/integration/publisher/traced.go`:
  `NewTracedPublisher[T any](publisher adapter.MessagePublisher[T], destination string) adapter.MessagePublisher[T]`.
  It starts a `trace.SpanKindProducer` span named `publish <destination>` with the attributes
  `messaging.destination.name` and `messaging.batch.message_count` (batch only). It records the error and sets the
  status, then calls the inner publisher with the span context.

  `GetItemPublisher` wraps each publisher with its resolved destination name (`NameResolver(...)`).
  `worker.NewConsumer` wraps the handler with a `trace.SpanKindConsumer` span `process <name>`, using
  `otel.Tracer(<module>)`.
- **Rationale**: BDD swaps the rabbitmq publisher, the consumer adapters and the sqs client through `Set…`, so the
  spans must sit outside them to be observable. Both decorator points (the item-publisher getter and the worker
  wiring) are built from the real getters in BDD. The decorator implements the same port, so the publishers skill
  holds.

## R9. Logger ids

- **Decision**: with otel, `logPattern` gains `TraceId string \`json:"trace_id,omitempty"\`` and `SpanId string
  \`json:"span_id,omitempty"\``, filled from `trace.SpanContextFromContext(ctx)` when it is `IsValid()`. The import is
  `go.opentelemetry.io/otel/trace` (API only). The `nil` ctx case is guarded.
- **Rationale**: the names follow the issue and the OTel log conventions. The fields are omitted when absent, so
  non-traced lines are unchanged.

## R10. BDD span recorder

- **Decision**: `test/integration/mock/span_recorder.go`:
  - `SpanRecorder{Provider *sdktrace.TracerProvider; exporter *tracetest.InMemoryExporter}`;
  - `NewSpanRecorder()` (singleton like the other mocks) builds a provider with `WithSyncer(exporter)` and
    `WithSampler(AlwaysSample())`;
  - `Spans() tracetest.SpanStubs`, `Reset()`.

  The harness calls `telemetry.SetTracerProvider(test.spans.Provider)` in `newTestUtils` and `test.spans.Reset()` in
  `before()`.

  Steps in `then_span_steps_test.go` poll for up to 2s at 20ms intervals:
  - `a span named "X" should have been recorded`;
  - `no span named "X" should have been recorded` (waits the full 200ms settle window, then asserts);
  - `the span named "X" should be in the same trace as the span named "Y"`;
  - `the span named "X" should be in the trace "T"` (T is expanded through `t.expand`).
- **Rationale**: in memory, no exporter, no network (epic #4 constraint 3). Polling absorbs spans that end just after
  the response is flushed.

## R11. What the generated BDD asserts

- **Decision**: `features/telemetry/tracing.feature` covers:
  - (all) `POST /v1/items` and `GET /v1/items/:id` spans recorded; no `GET /health` span;
  - (rabbitmq) the `publish items.events` span is in the same trace as `POST /v1/items`, and the message has a
    `traceparent` attribute;
  - (worker + rabbitmq) a message with `traceparent` = `00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01` on
    `items.commands` produces `process items.commands` in trace `4bf92f3577b34da6a3ce929d0e0e4736`, and the `publish items.events` span it causes is in that trace too.

  The sqs publish span (`publish <queue url>`) and the `traceparent` SQS attribute use the same decorator and hook as
  rabbitmq. They are proven by the generation scenario, and the gate compiles and runs them; no queue-URL span name is
  asserted in BDD. DB, Redis and outbound spans are not asserted: the harness replaces those clients through `Set…`, and adding the
  plugins to fakes would only test the test. Their wiring is proven by generation scenarios and the gate. The jwt
  `Background` and the http-client stubs are rendered like the sibling features.

## R12. Pair atoms

- **Decision**:
  - The catalog block gains `"pairs": true` (otel only).
  - The model gets `Pairs bool \`json:"pairs"\``, which becomes `entity.Block.Pairs`.
  - `GenerationRequest.Pairings` holds the ids of selected pairing blocks, resolved in `ResolveOptions` like
    `Families`.
  - `renderContext.lockAtoms()`: for each pairing `p` in the selection and each other lock suffix `s`, it appends
    `base+join(sort(p, s), "+")`.
  - `scripts/lockfiles`: `catalogAtoms` records which integration atoms pair. For each base and each pairing atom
    `p` and other add-on `x` (integrations and add-on entrypoints), it appends `withIntegrations(base, [p, x])`. These
    are locked and joined into the version universe like any atom. `combinations()` ignores them (it only takes
    single-integration atoms as candidates) and still verifies every subset.
- **Rationale**: cross-term modules (the GORM plugin, redisotel, and otelhttp under `--auth none`) are then recorded
  once per base in their own atom instead of in hundreds of correction entries. SC-005 checks that
  `corrections.json` contains none of them.
- **Measured**: 4 bases × 9 add-ons = 36 pair atoms. Total atoms: 4 × (1 + 10) + 36 = 80.
