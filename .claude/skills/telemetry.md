---
name: Telemetry (OpenTelemetry tracing)
description: This skill should be used when the user asks to "add tracing", "trace a client", "add a span", "propagate the trace context", "replace the tracer setup", "use our own telemetry library", or mentions anything about internal/infra/dependency/telemetry/, OpenTelemetry, spans, traceparent or the span recorder.
version: 1.0.0
---

# Telemetry — OpenTelemetry Tracing

The service traces with OpenTelemetry. **One getter builds the tracer provider; everything else uses the global
provider and propagator.** To replace the whole setup (another exporter, a platform library, a no-op provider), edit
only that getter.

---

## Core Rules

### Rule 1: One Construction Point

`internal/infra/dependency/telemetry/tracer_provider.go` is the only production file that imports the OpenTelemetry
SDK or an exporter.

```go
func GetTracerProvider() trace.TracerProvider  // builds exporter, resource, sampler, provider inside its sync.Once
func SetTracerProvider(provider trace.TracerProvider)  // test hook: assigns, publishes the global, builds nothing
```

Inside its `sync.Once`, the getter does the following:
- builds the OTLP HTTP exporter (`<OTEL_EXPORTER_OTLP_ENDPOINT>/v1/traces`);
- builds a resource with `service.name`, `service.version` and `deployment.environment.name`;
- builds the sampler from properties and a batching provider;
- calls `otel.SetTracerProvider(provider)` and `otel.SetTextMapPropagator(propagator)` (W3C trace context + baggage);
- registers `provider.Shutdown` with `lifecycle.GetRegistry().Register("tracer provider", ...)`.

It returns the standard `trace.TracerProvider`, never a wrapper. `application.Start` calls it **first**, so the
provider is the first registry entry and is flushed **last**, after the server and every client have stopped.

### Rule 2: Everything Else Uses the Global Provider

Never pass a provider or tracer around, and never call the getter from instrumentation. Each instrumentation point
reads `otel.GetTracerProvider()` / `otel.GetTextMapPropagator()` (the contrib libraries do this by default). That is
what makes a replaced setup apply everywhere automatically.

| What | Where | How |
|---|---|---|
| Inbound HTTP | `internal/infra/server/middleware/<server>_telemetry.go`, installed in `router.Route()` | contrib middleware; `/health` skipped; span name `<METHOD> <route>` (e.g. `GET /v1/items/:id`) |
| SQL databases (with a database block) | each `Get<Name>Db` | the database client's tracing plugin, without metrics and without query variables (see the getter) |
| Cache (with the cache block) | the cache client's getter | the cache library's tracing hook on the client (see the cache block's `pkg-*` skill) |
| Outbound HTTP | `GetHttpClient` | `otelhttp.NewTransport(http.DefaultTransport)` passed to `pkg/http` |
| Broker publish | `GetItemPublisher` | each port wrapped in `publisher.NewTracedPublisher(port, destination)`; span `publish <destination>` (producer) |
| Broker consume | `worker.NewConsumer` | handler wrapped; span `process <queue>` (consumer) |
| Context in messages | `internal/infra/dependency/messaging/hooks.go` | `ContextToAttributes` injects and `AttributesToContext` extracts through the global propagator |
| Logs | `pkg/logger` | `trace_id` / `span_id` added when the context holds a valid span |

New clients follow the same rule: instrument inside the client's own getter with the library's OpenTelemetry
integration, using its global-provider default.

### Rule 3: Spans Outside Replaced Adapters

BDD replaces DB, cache and broker adapters through their `Set…` hooks. Spans that BDD must see are therefore created
**outside** those adapters: in the item-publisher getter (the decorator) and in the worker wiring. Never put a span
only inside a broker port implementation.

### Rule 4: Configuration Through Properties

| Env | Default | Property |
|---|---|---|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `http://localhost:4318` | `Telemetry.ExporterEndpoint` |
| `OTEL_TRACES_SAMPLER` | `parentbased_traceidratio` | `Telemetry.Sampler` (`always_on`, `always_off`, `traceidratio`, `parentbased_always_on`, `parentbased_always_off`, `parentbased_traceidratio`) |
| `OTEL_TRACES_SAMPLER_ARG` | `1.0` | `Telemetry.SamplerRatio` |
| `DEPLOYMENT_ENVIRONMENT` | `local` | `Telemetry.Environment` |
| build `-ldflags -X <module>/internal/infra/properties.version=…` | `dev` | `Telemetry.ServiceVersion` (`make build` / `make run` set it from `VERSION`) |

### Rule 5: In-Memory in BDD

`test/integration/mock/span_recorder.go` is an SDK provider with an always-on sampler and an in-memory exporter. The
harness injects it once with `telemetry.SetTracerProvider(test.spans.Provider)` and resets it before every scenario.
No exporter, collector or network is ever used in tests.

Generic steps:

```gherkin
Then a span named "POST /v1/items" should have been recorded
Then no span named "GET /health" should have been recorded
Then the span named "publish items.events" should be in the same trace as the span named "POST /v1/items"
Then the span named "process items.commands" should be in the trace "4bf92f3577b34da6a3ce929d0e0e4736"
```

---

## Replacing the Setup

1. Rewrite the body of `GetTracerProvider()`: build your provider (or `noop.NewTracerProvider()`), call
   `otel.SetTracerProvider` and `otel.SetTextMapPropagator`, and register its shutdown in the lifecycle registry.
2. Keep the signature and `SetTracerProvider`.
3. Nothing else changes: middleware, clients, hooks, publishers, consumers and BDD steps keep working.

---

## Anti-Patterns

```go
// BAD — a second construction point
provider := sdktrace.NewTracerProvider(...) // WRONG — only the telemetry getter builds a provider

// BAD — passing the provider explicitly
otelfiber.Middleware(otelfiber.WithTracerProvider(telemetry.GetTracerProvider())) // WRONG — use the global default

// BAD — setter that builds or registers
func SetTracerProvider(provider trace.TracerProvider) {
    lifecycle.GetRegistry().Register("tracer provider", ...) // WRONG — setters never register
}
```

---

## Checklist

- [ ] SDK/exporter imports only in `internal/infra/dependency/telemetry/tracer_provider.go`
- [ ] Every instrumentation uses the global provider and propagator
- [ ] New client instrumented inside its own getter
- [ ] Spans BDD asserts on live outside `Set…`-replaced adapters
- [ ] Query variables and secrets never recorded on spans
- [ ] Follows the comments skill — no inline comments, no unnecessary Go doc comments (see comments.md)
