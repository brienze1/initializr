# Contract: generated-repo surface of the otel block

Everything below appears only with `--with otel` unless marked **(all)**.

## Files

| Path | Contents (exact symbols) |
|---|---|
| `internal/infra/dependency/telemetry/tracer_provider.go` | `func GetTracerProvider() trace.TracerProvider`, `func SetTracerProvider(provider trace.TracerProvider)`; registers `"tracer provider"`; calls `otel.SetTracerProvider` and `otel.SetTextMapPropagator`; imports `otlptracehttp`, `sdktrace`, `resource`, `semconv` (the only production file importing the SDK/exporter) |
| `internal/infra/server/middleware/fiber_telemetry.go` (fiber) | `func FiberTelemetry() fiber.Handler` using `otelfiber.Middleware` |
| `internal/infra/server/middleware/gin_telemetry.go` (gin) | `func GinTelemetry() gin.HandlerFunc` using `otelgin.Middleware` |
| `internal/infra/server/router/router.go` | `app.Use(middleware.FiberTelemetry())` / `app.Use(middleware.GinTelemetry())` |
| `internal/infra/application.go` | `telemetry.GetTracerProvider()` as the first statement after worker validation |
| `internal/infra/dependency/database/<name>_db.go` (sql) | `db.Use(otelgorm.NewPlugin(otelgorm.WithoutMetrics(), otelgorm.WithoutQueryVariables()))` |
| `internal/infra/dependency/database/redis.go` (redis) | `redisotel.InstrumentTracing(client)` |
| `internal/infra/dependency/http/client.go` **(all where rendered)** | `func SetHttpClient(client httpClient.Client)`; with otel `otelhttp.NewTransport(http.DefaultTransport)` |
| `pkg/http/client.go` | with otel: `func HttpClient(timeout time.Duration, transport http.RoundTripper, logger loggerAdapter) Client` |
| `internal/infra/dependency/messaging/hooks.go` (sqs/rabbitmq) | `ContextToAttributes` injects via `otel.GetTextMapPropagator()`; `AttributesToContext` (worker+rabbitmq) extracts |
| `internal/integration/publisher/traced.go` (sqs/rabbitmq) | `func NewTracedPublisher[T any](publisher adapter.MessagePublisher[T], destination string) adapter.MessagePublisher[T]` |
| `internal/infra/dependency/integration/item_publisher.go` (sqs/rabbitmq) | each publisher wrapped in `publisher.NewTracedPublisher(...)` |
| `internal/infra/server/worker/worker.go` (worker+rabbitmq) | `NewConsumer` wraps the handler in a `process <name>` consumer span |
| `internal/infra/properties/properties.go` | `Telemetry *telemetry` (`ExporterEndpoint`, `Sampler`, `SamplerRatio`, `Environment`, `ServiceVersion`); `var version = "dev"` |
| `pkg/logger/logger.go` | `trace_id`, `span_id` JSON fields |
| `Makefile` | `VERSION ?=`, `LDFLAGS :=`, `run` with `-ldflags "$(LDFLAGS)"`, `build` target |
| `.env.example`, `README.md` | `OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318`, `OTEL_TRACES_SAMPLER=parentbased_traceidratio`, `OTEL_TRACES_SAMPLER_ARG=1.0`, `DEPLOYMENT_ENVIRONMENT=local` |
| `go.mod` | `go.opentelemetry.io/otel`, `…/sdk`, `…/otlptracehttp`, server contrib; cross terms per selection |
| `test/integration/mock/span_recorder.go` | `type SpanRecorder`, `func NewSpanRecorder() *SpanRecorder`, `Spans()`, `Reset()` |
| `test/integration/steps/then_span_steps_test.go` | the 4 span steps |
| `test/integration/features/telemetry/tracing.feature` | `@tracing` scenarios per selection |
| `test/unit/pkg/logger_trace_test.go` | ids present with a span, absent without |
| `.claude/skills/telemetry.md` | the otel skill |
| `test/integration/steps/step_definitions_test.go` **(all with an http client)** | `httpDependency.SetHttpClient(httpClient.HttpClient(...))` |

## Step catalog additions

```
^a span named "([^"]*)" should have been recorded$
^no span named "([^"]*)" should have been recorded$
^the span named "([^"]*)" should be in the same trace as the span named "([^"]*)"$
^the span named "([^"]*)" should be in the trace "([^"]*)"$
^a message of type "([^"]*)" is published to "([^"]*)" with the attribute "([^"]*)" equal to "([^"]*)" and the following payload$   (rabbitmq)
^the broker destination "([^"]*)" should have received the (\d+) message with the attribute "([^"]*)"$                              (rabbitmq)
```

## Neutrality

No tracing-vendor names; the only vendor-looking strings allowed are open-source module paths actually imported.
