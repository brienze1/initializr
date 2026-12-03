#language: en
#utf-8

@all @otel
Feature: The otel block traces every client through one replaceable tracer provider

  @otel_provider
  Scenario: --with otel builds the tracer provider in one getter and wires it first
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with otel --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.integrations.0" should be "otel"
    And the file "out/internal/infra/dependency/telemetry/tracer_provider.go" should contain "func GetTracerProvider() trace.TracerProvider"
    And the file "out/internal/infra/dependency/telemetry/tracer_provider.go" should contain "func SetTracerProvider(provider trace.TracerProvider)"
    And the file "out/internal/infra/dependency/telemetry/tracer_provider.go" should contain "otlptracehttp"
    And the file "out/internal/infra/dependency/telemetry/tracer_provider.go" should contain "lifecycle.GetRegistry().Register("
    And the file "out/internal/infra/dependency/telemetry/tracer_provider.go" should contain "tracer provider"
    And the file "out/internal/infra/dependency/telemetry/tracer_provider.go" should contain "otel.SetTracerProvider("
    And the file "out/internal/infra/dependency/telemetry/tracer_provider.go" should contain "otel.SetTextMapPropagator("
    And the file "out/internal/infra/dependency/telemetry/tracer_provider.go" should contain "propagation.TraceContext{}"
    And the file "out/internal/infra/dependency/telemetry/tracer_provider.go" should contain "propagation.Baggage{}"
    And the file "out/internal/infra/dependency/telemetry/tracer_provider.go" should contain "DeploymentEnvironmentName"
    And the file "out/internal/infra/application.go" should contain "telemetry.GetTracerProvider()"
    And the file "out/internal/infra/properties/properties.go" should contain "OTEL_EXPORTER_OTLP_ENDPOINT"
    And the file "out/internal/infra/properties/properties.go" should contain "OTEL_TRACES_SAMPLER"
    And the file "out/internal/infra/properties/properties.go" should contain "OTEL_TRACES_SAMPLER_ARG"
    And the file "out/internal/infra/properties/properties.go" should contain "DEPLOYMENT_ENVIRONMENT"
    And the file "out/internal/infra/properties/properties.go" should contain "var version ="
    And the file "out/.env.example" should contain "OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318"
    And the file "out/.env.example" should contain "OTEL_TRACES_SAMPLER=parentbased_traceidratio"
    And the file "out/.env.example" should contain "OTEL_TRACES_SAMPLER_ARG=1.0"
    And the file "out/.env.example" should contain "DEPLOYMENT_ENVIRONMENT=local"
    And the file "out/README.md" should contain "OTEL_EXPORTER_OTLP_ENDPOINT"
    And the file "out/Makefile" should contain "properties.version=$(VERSION)"
    And the file "out/Makefile" should contain "build:"
    And the file "out/go.mod" should contain "go.opentelemetry.io/otel/sdk"
    And the file "out/go.mod" should contain "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
    And the file "out/.claude/skills/telemetry.md" should exist

  @otel_single_construction
  Scenario: Only the tracer provider getter imports the SDK and the exporter
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --with otel,postgres,redis,sqs,rabbitmq,http-client --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/telemetry/tracer_provider.go" should contain "go.opentelemetry.io/otel/sdk/trace"
    And no file under "out/internal/domain" should match "go.opentelemetry.io"
    And no file under "out/internal/application" should match "go.opentelemetry.io"
    And no file under "out/internal/integration" should match "otel/sdk|otlptrace"
    And no file under "out/internal/infra/server" should match "otel/sdk|otlptrace"
    And no file under "out/internal/infra/dependency/database" should match "otel/sdk|otlptrace"
    And no file under "out/internal/infra/dependency/messaging" should match "otel/sdk|otlptrace"
    And no file under "out/pkg" should match "otel/sdk|otlptrace|go.opentelemetry.io/contrib"
    And no file under "out/test/integration/steps" should match "otlptrace"

  @otel_server
  Scenario Outline: The <server> native HTTP getter installs the OpenTelemetry middleware without tracing /health
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --with otel --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/server/middleware/<server>_telemetry.go" should contain "<contrib>"
    And the file "out/internal/infra/server/middleware/<server>_telemetry.go" should contain "/health"
    And the file "out/internal/infra/dependency/server/http_native.go" should contain "middleware.<handler>()"
    And the file "out/internal/infra/server/router/router.go" should not contain "Telemetry"
    And the file "out/go.mod" should contain "<contrib>"
    And the file "out/test/integration/features/telemetry/tracing.feature" should contain "POST /v1/items"
    And the file "out/test/integration/features/telemetry/tracing.feature" should contain "GET /v1/items/:id"
    And the file "out/test/integration/features/telemetry/tracing.feature" should contain "GET /health"

    Examples:
      | server | contrib                                                                  | handler       |
      | fiber  | github.com/gofiber/contrib/otelfiber/v2                                  | FiberTelemetry |
      | gin    | go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin | GinTelemetry  |

  @otel_clients
  Scenario: Every database instance, the cache and the outbound HTTP client are instrumented
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with otel,postgres:orders,mysql:catalog,redis,http-client --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/database/orders_db.go" should contain "otelgorm.NewPlugin(otelgorm.WithoutMetrics(), otelgorm.WithoutQueryVariables())"
    And the file "out/internal/infra/dependency/database/catalog_db.go" should contain "otelgorm.NewPlugin(otelgorm.WithoutMetrics(), otelgorm.WithoutQueryVariables())"
    And the file "out/internal/infra/dependency/database/redis.go" should contain "redisotel.InstrumentTracing("
    And the file "out/internal/infra/dependency/http/client.go" should contain "otelhttp.NewTransport(http.DefaultTransport)"
    And the file "out/pkg/http/client.go" should contain "transport http.RoundTripper"
    And the file "out/go.mod" should contain "github.com/uptrace/opentelemetry-go-extra/otelgorm"
    And the file "out/go.mod" should contain "github.com/redis/go-redis/extra/redisotel/v9"
    And the file "out/go.mod" should contain "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

  @otel_clients_scope_guard
  Scenario: Without otel the same clients carry no instrumentation
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres:orders,mysql:catalog,redis,http-client --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/database/orders_db.go" should not contain "tracing"
    And the file "out/internal/infra/dependency/database/redis.go" should not contain "redisotel"
    And the file "out/internal/infra/dependency/http/client.go" should not contain "otelhttp"
    And the file "out/pkg/http/client.go" should not contain "RoundTripper"
    And the file "out/go.mod" should not contain "go.opentelemetry.io"
    And the file "out/go.mod" should not contain "github.com/uptrace/opentelemetry-go-extra/otelgorm"

  @otel_messaging
  Scenario: Broker messages carry the trace context and publishes and consumes are spans
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --with otel,sqs,rabbitmq --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/messaging/hooks.go" should contain "otel.GetTextMapPropagator().Inject("
    And the file "out/internal/infra/dependency/messaging/hooks.go" should contain "otel.GetTextMapPropagator().Extract("
    And the file "out/internal/integration/publisher/traced.go" should contain "func NewTracedPublisher[T any](publisher adapter.MessagePublisher[T], destination string) adapter.MessagePublisher[T]"
    And the file "out/internal/integration/publisher/traced.go" should contain "trace.SpanKindProducer"
    And the file "out/internal/infra/dependency/integration/item_publisher.go" should contain "publisher.NewTracedPublisher(messaging.GetSqsItemEventsPublisher()"
    And the file "out/internal/infra/dependency/integration/item_publisher.go" should contain "publisher.NewTracedPublisher(messaging.GetRabbitmqItemEventsPublisher()"
    And the file "out/internal/infra/server/worker/worker.go" should contain "trace.SpanKindConsumer"
    And the file "out/test/integration/features/telemetry/tracing.feature" should contain "publish items.events"
    And the file "out/test/integration/features/telemetry/tracing.feature" should contain "process items.commands"
    And the file "out/test/integration/features/telemetry/tracing.feature" should contain "traceparent"

  @otel_messaging_publish_only
  Scenario: Without the worker the hooks only inject and no consume span exists
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with otel,rabbitmq --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/messaging/hooks.go" should contain "otel.GetTextMapPropagator().Inject("
    And the file "out/internal/infra/dependency/messaging/hooks.go" should not contain "AttributesToContext"
    And the file "out/test/integration/features/telemetry/tracing.feature" should contain "publish items.events"
    And the file "out/test/integration/features/telemetry/tracing.feature" should not contain "process items.commands"

  @otel_no_broker
  Scenario: Without a broker no publish decorator is generated
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with otel --dir out -o json"
    Then the exit code should be 0
    And the path "out/internal/integration/publisher" should not exist
    And the path "out/internal/infra/dependency/messaging" should not exist
    And the file "out/test/integration/features/telemetry/tracing.feature" should not contain "publish items.events"

  @otel_logger
  Scenario: The logger adds the trace and span ids and ships a unit test for them
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with otel --dir out -o json"
    Then the exit code should be 0
    And the file "out/pkg/logger/logger.go" should contain "trace_id,omitempty"
    And the file "out/pkg/logger/logger.go" should contain "span_id,omitempty"
    And the file "out/pkg/logger/logger.go" should contain "trace.SpanContextFromContext("
    And the file "out/test/unit/pkg/logger_trace_test.go" should exist

  @otel_bdd
  Scenario: The generated suite records spans in memory through the provider hook
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with otel --dir out -o json"
    Then the exit code should be 0
    And the file "out/test/integration/mock/span_recorder.go" should contain "func NewSpanRecorder() *SpanRecorder"
    And the file "out/test/integration/mock/span_recorder.go" should contain "tracetest"
    And the file "out/test/integration/steps/then_span_steps_test.go" should contain "a span named"
    And the file "out/test/integration/steps/then_span_steps_test.go" should contain "should be in the same trace as the span named"
    And the file "out/test/integration/steps/step_definitions_test.go" should contain "telemetry.SetTracerProvider("
    And the file "out/test/integration/steps/step_definitions_test.go" should contain "registerThenSpanSteps(ctx, test)"
    And no file under "out" should match "(?i)docker run|testcontainers"

  @otel_scope_guard
  Scenario: Without otel nothing of the otel block is generated
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --with postgres,redis,sqs,rabbitmq --dir out -o json"
    Then the exit code should be 0
    And the path "out/internal/infra/dependency/telemetry" should not exist
    And the path "out/internal/integration/publisher/traced.go" should not exist
    And the path "out/internal/infra/server/middleware/fiber_telemetry.go" should not exist
    And the path "out/test/integration/mock/span_recorder.go" should not exist
    And the path "out/test/integration/steps/then_span_steps_test.go" should not exist
    And the path "out/test/integration/features/telemetry" should not exist
    And the path "out/test/unit/pkg/logger_trace_test.go" should not exist
    And the path "out/.claude/skills/telemetry.md" should not exist
    And the file "out/internal/infra/dependency/messaging/hooks.go" should not contain "otel"
    And the file "out/pkg/logger/logger.go" should not contain "trace_id"
    And the file "out/internal/infra/properties/properties.go" should not contain "OTEL_"
    And the file "out/Makefile" should not contain "VERSION"
    And the file "out/go.mod" should not contain "go.opentelemetry.io"

  @otel_http_client_hook
  Scenario Outline: The HTTP client getter has its test hook wherever it renders (<args>)
    When I run initializr with args "new go --name orders --module github.com/acme/orders <args> --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/http/client.go" should contain "func SetHttpClient(client httpClient.Client)"
    And the file "out/test/integration/steps/step_definitions_test.go" should contain ".SetHttpClient(httpClient.HttpClient("

    Examples:
      | args                           |
      | --entrypoint api               |
      | --auth none --with http-client |
      | --with otel                    |

  @otel_http_client_hook_absent
  Scenario: Without an HTTP client there is no getter and no hook
    When I run initializr with args "new go --name orders --module github.com/acme/orders --auth none --dir out -o json"
    Then the exit code should be 0
    And the path "out/internal/infra/dependency/http/client.go" should not exist
    And the file "out/test/integration/steps/step_definitions_test.go" should not contain "SetHttpClient"

  @otel_skills_neutral
  Scenario: The shipped skills describe tracing without vendor names
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with sqs --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/pkg-http.md" should contain "tracing transport"
    And the file "out/.claude/skills/pkg-http.md" should not contain "OpenTelemetry"
    And the file "out/.claude/skills/pkg-aws.md" should not contain "OpenTelemetry"
    And no file under "out/.claude/skills" should match "(?i)datadog|dd-trace|DD_TRACE"

  @otel_skill_content
  Scenario: The telemetry skill explains the seam and stays neutral
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with otel --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/telemetry.md" should contain "GetTracerProvider"
    And the file "out/.claude/skills/telemetry.md" should contain "SetTracerProvider"
    And the file "out/.claude/skills/telemetry.md" should contain "global"
    And no file under "out/.claude/skills" should match "(?i)datadog|dd-trace|DD_TRACE|new ?relic|honeycomb|dynatrace"
