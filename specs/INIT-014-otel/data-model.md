# Data Model: otel block

## initializr (generator)

### Block (catalog entry) — `internal/domain/entity/block.go`, `internal/integration/persistence/model/block.go`

| Field | Type | Source | Rule |
|---|---|---|---|
| `Pairs` | bool | `catalog.json` `"pairs"` (default false) | true only for `otel`; not exposed in the catalog DTO |

### GenerationRequest — `internal/domain/entity/generation_request.go`

| Field | Type | Rule |
|---|---|---|
| `Pairings` | `[]string` | ids of selected integration blocks whose catalog entry has `Pairs`; resolved in `ResolveOptions` next to `Families`; sorted, unique |

### Lock atom keys (renderer + script)

- Base: `<entrypoint>.<opt>-<val>…` (unchanged), e.g. `api.auth-jwt.server-fiber`.
- Single: `<base>+<suffix>` (unchanged).
- **Pair**: `<base>+<a>+<b>` where `{a, b} = sort({pairing, suffix})`, e.g. `api.auth-jwt.server-fiber+otel+redis`,
  `api.auth-none.server-gin+http-client+otel`, `api.auth-jwt.server-gin+otel+postgres.db-schema-owned`,
  `api.auth-jwt.server-fiber+otel+worker`.
- A generated repo merges: base + every single atom + (when a pairing is selected) every pair atom of the pairing with
  each other selected suffix + the correction for its full key.

## Generated repo (with otel)

### Telemetry properties — `internal/infra/properties/properties.go`

| Field | Env | Default | Type |
|---|---|---|---|
| `ExporterEndpoint` | `OTEL_EXPORTER_OTLP_ENDPOINT` | `http://localhost:4318` | string (base URL; `/v1/traces` appended) |
| `Sampler` | `OTEL_TRACES_SAMPLER` | `parentbased_traceidratio` | string, one of 6 names; unknown → default |
| `SamplerRatio` | `OTEL_TRACES_SAMPLER_ARG` | `1.0` | float64; unparsable → default |
| `Environment` | `DEPLOYMENT_ENVIRONMENT` | `local` | string |
| `ServiceVersion` | — (ldflags `properties.version`) | `dev` | string |

Service name reuses `Application.ServiceName` (`SERVICE_NAME`).

### Spans

| Name | Kind | Created by | Parent |
|---|---|---|---|
| `<METHOD> <route>` (e.g. `GET /v1/items/:id`) | server | framework middleware | extracted HTTP `traceparent` or root |
| GORM operation spans | client | GORM tracing plugin | current request/consume span |
| Redis command spans | client | redisotel | current span |
| `HTTP <METHOD>` | client | otelhttp transport | current span |
| `publish <destination>` | producer | `NewTracedPublisher` | current span |
| `process <queue>` | consumer | `worker.NewConsumer` wrapper | extracted message `traceparent` or root |

### Message attributes (propagation)

`traceparent`, `tracestate` (when present), `baggage` (when present) — written by `ContextToAttributes`, merged under
explicit `Message.Attributes` (explicit wins, existing `MergedAttributes` rule), read by `AttributesToContext`.

### Log line

`trace_id` (32 lowercase hex) and `span_id` (16 lowercase hex), both omitted unless the context's span context is valid.

### Span recorder (test only)

`SpanRecorder{Provider, exporter}` — `Spans()`, `Reset()`; singleton per test process.
