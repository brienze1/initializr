# Implementation Plan: otel block — replaceable OpenTelemetry tracing for generated services

**Branch**: `init-014` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-014-otel/spec.md`

## Summary

A new available integration block, `otel` (`--with otel`), with no options and `"pairs": true`. With otel, the generated
repo builds its tracer provider in exactly one getter, `telemetry.GetTracerProvider()`. That getter returns the
standard `trace.TracerProvider`. Inside its `sync.Once` it builds:

- an OTLP HTTP exporter;
- a resource with the service name, version and environment;
- a sampler read from properties;
- a batching SDK provider.

It then sets the global provider and the W3C trace-context + baggage propagator, and registers `"tracer provider"`
in the lifecycle registry. `application.Start` calls the getter first, so the provider flushes last.

Every instrumentation reads the global provider and propagator:

- the framework OpenTelemetry middleware in each server's router, skipping `/health`, with span names
  `<METHOD> <route>`;
- the GORM tracing plugin in each `Get<Name>Db`;
- Redis tracing in `GetRedis`;
- the instrumented transport in `GetHttpClient`;
- trace-context injection and extraction in #8's `ContextToAttributes` / `AttributesToContext` hooks;
- a `publish <destination>` decorator applied in `GetItemPublisher`;
- a `process <queue>` span in `worker.NewConsumer`.

The logger adds `trace_id`/`span_id`.

The generated BDD suite gets an in-memory span recorder injected through `SetTracerProvider`, generic span steps and
`features/telemetry/tracing.feature`. Two generic broker steps are added for message attributes.

`SetHttpClient` is added to the HTTP client getter in every output and called by the harness. As a result, the default
golden changes in exactly 3 files, together with the neutralised `pkg-http.md`. `pkg-aws.md` is neutralised as well,
and a new `telemetry.md` skill ships with otel.

Lockfiles: `"pairs"` flows from the catalog model to the entity and then to the generation request
(`Pairings`). The renderer merges `<base>+<pairing>+<X>` atoms, and `scripts/lockfiles` locks them before it
verifies every combination.

## Technical Context

**Language/Version**: Go 1.26 (initializr and generated repos; toolchain go1.27.4).

**Primary Dependencies**: the new generated-repo dependencies, otel only, versions settled by
`make templates-gomod`:

- `go.opentelemetry.io/otel` (API, propagation, semconv), `go.opentelemetry.io/otel/sdk`,
  `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp` (≈ v1.47);
- `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp` and `…/github.com/gin-gonic/gin/otelgin` (≈ v0.72);
- `github.com/gofiber/contrib/otelfiber/v2` (≈ v2.2);
- `github.com/uptrace/opentelemetry-go-extra/otelgorm` v0.4.0 (see research R5 for why not `gorm.io/plugin/opentelemetry`);
- `github.com/redis/go-redis/extra/redisotel/v9` (≈ v9.24).

initializr itself gains no dependency.

**Storage**: N/A.

**Testing**: the initializr Godog suite (`make bdd-fast`, `make bdd` → `@gate`, `make gate-full` → `@gate_full`). Each
generated repo runs `make validate`, `make bdd` and `make unit`, and `go mod tidy` must be a no-op. The generated otel
repo adds `tracing.feature` and `test/unit/pkg/logger_trace_test.go`.

**Target Platform**: generated services exporting to any OTLP/HTTP collector.

**Project Type**: CLI code generator (templates under `templates/go/`), with a small domain, persistence and renderer
change for pair atoms.

**Performance Goals**: no request-path blocking. The batch span processor exports asynchronously.
`make templates-gomod` grows from 2^9 to 2^10 combinations per base (≈4,096 tidies, parallel) plus 36 pair atoms.

**Constraints**:
- Epic #4: the architecture is unchanged, and the client is constructed in one getter that returns its standard type.
- Neutral naming.
- BDD is in-memory and never uses containers.
- No plugin system and no reflection.
- The default output changes only in FR-020's 3 files.

**Scale/Scope**:
- about 14 new template files and about 22 edited template files;
- 5 initializr Go files (model, entity ×2, renderer, script);
- 3 skills;
- 1 new initializr feature file plus gate, catalog and integrity rows;
- the golden.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI**: `--with otel` is a new value of an existing flag. Generation still needs no network
  (lockfiles are embedded). The catalog JSON is unchanged in shape: `pairs` is internal to persistence, the entity and
  the renderer, and is not exposed in the DTO.
- [x] **II. Green on arrival**: new `@gate` and `@gate_full` rows cover otel with fiber and gin, the databases (single
  and named), redis, sqs, rabbitmq, the worker, `--auth none` with and without `http-client`, and the `go mod tidy`
  no-op check. Pair atoms plus the full-combination verification keep every other combination tidy.
- [x] **III. Architecture skills**:
  - The provider getter follows `dependency-injection.md`: singleton, `Set…` hook, closer registered inside the
    `Once`, standard return type.
  - The framework middleware lives in `internal/infra/server/middleware` (framework adapters, rest-router skill).
  - The publish decorator is an integration publisher that implements the same `adapter.MessagePublisher[T]` port
    (publishers skill).
  - Consume tracing sits in the worker's infra wiring.
  - Hooks stay in `internal/infra/dependency/messaging`.
  - `pkg/logger` and `pkg/http` keep no internal imports.
  - initializr's own change follows entities.md (domain field and resolution), persistence.md + models.md (JSON model
    field), and the renderer's existing integration-out pattern.
- [x] **IV. BDD-first**: `generate_otel.feature` plus the new gate, catalog and integrity rows are written and proven
  red first. The generated suite's fakes sit at the outermost boundary (the span exporter is in memory). The unit test
  covers only the `pkg/logger` behaviour.
- [x] **V. Only what was selected**: every otel addition is behind `has "otel"` or lives in `blocks/otel`, and cross
  terms are behind `and (has "otel") (has "<x>")`. The `telemetry.md` skill ships only with otel. Without otel the
  dependency lockfiles are unaffected because pair atoms apply only when a pairing block is selected. The default
  output is unchanged except the decided `SetHttpClient` and the neutralised skill text.
- [x] **VI. No secrets**: the new variables are an endpoint URL, a sampler name and ratio, and an environment name.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-014-otel/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── generated-otel.md        ← generated-repo surface (files, signatures, env, spans, steps)
│   └── pair-atoms.md            ← catalog/lockfile/renderer contract
├── checklists/
│   ├── requirements.md
│   └── otel.md
└── tasks.md
```

### Source Code (repository root)

Grouped by the block that owns each path. A template path is routed by its path inside the generated repo
(CLAUDE.md block table).

```text
internal/                                                         (initializr itself)
├── domain/entity/block.go                                        [Domain]     Pairs bool
├── domain/entity/generation_request.go                           [Domain]     Pairings []string resolved in ResolveOptions
├── integration/persistence/model/block.go                        [Int·Out]    `json:"pairs"` → entity
└── integration/renderer/render_context.go                        [Int·Out]    pairings + lockAtoms() pair atoms
scripts/lockfiles/main.go                                         [Build]      pairs in catalog; pair atoms locked
CLAUDE.md                                                         [Docs]       lockfile bullet: pair atoms

templates/go/
├── catalog.json                                                  otel block (after worker), "pairs": true
├── base/
│   ├── go.mod.tmpl                                               otel requires (has "otel")
│   ├── Makefile.tmpl                                             VERSION/LDFLAGS, run with ldflags, build target (otel)
│   ├── .env.example.tmpl, README.md.tmpl                         OTEL_* + DEPLOYMENT_ENVIRONMENT (otel)
│   ├── internal/infra/properties/properties.go.tmpl     [Infra]  Telemetry, version var, parseFloat (otel)
│   ├── pkg/logger/logger.go.tmpl                        [Pkg]    trace_id/span_id fields (otel)
│   └── test/integration/steps/step_definitions_test.go.tmpl [Tests] SetHttpClient injection (all); spans recorder,
│                                                                   reset, registerThenSpanSteps (otel)
├── blocks/
│   ├── otel/
│   │   ├── internal/infra/dependency/telemetry/tracer_provider.go.tmpl   [Infra]   NEW Get/SetTracerProvider
│   │   ├── internal/integration/publisher/traced.go.tmpl                 [Int·Out] NEW (has "sqs" "rabbitmq")
│   │   ├── test/integration/mock/span_recorder.go.tmpl                   [Tests]   NEW
│   │   ├── test/integration/steps/then_span_steps_test.go.tmpl           [Tests]   NEW
│   │   ├── test/integration/features/telemetry/tracing.feature.tmpl      [Tests]   NEW
│   │   └── test/unit/pkg/logger_trace_test.go.tmpl                       [Tests]   NEW
│   ├── api/internal/infra/dependency/http/client.go.tmpl        [Infra]   SetHttpClient (all); otelhttp transport (otel)
│   ├── api/pkg/http/client.go.tmpl                              [Pkg]     transport param (otel)
│   ├── sql/internal/infra/dependency/database/__db___db.go.tmpl [Infra]   db.Use(otelgorm.NewPlugin(WithoutMetrics, WithoutQueryVariables))
│   ├── redis/internal/infra/dependency/database/redis.go.tmpl   [Infra]   redisotel.InstrumentTracing
│   ├── messaging/internal/infra/dependency/messaging/hooks.go.tmpl        [Infra] inject / extract (otel)
│   ├── messaging/internal/infra/dependency/integration/item_publisher.go.tmpl [Infra] NewTracedPublisher wrap (otel)
│   ├── worker/internal/infra/server/worker/worker.go.tmpl       [Infra]   process span in NewConsumer (otel+rabbitmq)
│   ├── rabbitmq/test/integration/steps/given_broker_steps_test.go.tmpl   [Tests] + publish-with-attribute step
│   └── rabbitmq/test/integration/steps/then_broker_steps_test.go.tmpl    [Tests] + received-with-attribute step
├── options/server/fiber/internal/infra/
│   ├── application.go.tmpl                                      [Infra]   telemetry.GetTracerProvider() first (otel)
│   ├── server/router/router.go.tmpl                             [Infra]   app.Use(middleware.FiberTelemetry()) (otel)
│   └── server/middleware/fiber_telemetry.go.tmpl                [Infra]   NEW (otel): otelfiber, /health skipped, names
├── options/server/gin/internal/infra/   (same three, gin_telemetry.go with otelgin)
├── modules/                                                     regenerated by make templates-gomod (+ pair atoms)
└── claude/skills/
    ├── blocks/api/pkg-http.md                                   neutral OpenTelemetry propagation text
    ├── blocks/sqs/pkg-aws.md                                    neutral OpenTelemetry text, no vendor env var
    └── blocks/otel/telemetry.md                                 NEW
.claude/skills/{pkg-http,pkg-aws,telemetry}.md                   make sync-skills

test/integration/                                                 (initializr's own suite)
├── features/generate/generate_otel.feature                      NEW
├── features/gate/generated_repo_gate.feature                    + otel rows (@gate, @gate_full)
├── features/catalog/catalog.feature                             + otel row; index 8
├── features/generate/template_integrity.feature                 + otel skill row, 9 available, overlay dir
└── testdata/golden/default.{sha256,files}                       regenerated on purpose (FR-020)
```

**Structure Decision**: the existing generator layout, with a new `blocks/otel` overlay. Cross-term code sits in the
owning block's file behind `and (has "otel") (has "<x>")`, the same way `hooks.go` already scopes worker × rabbitmq.

## Phase 0 / Phase 1 artifacts

- [research.md](research.md): R1–R12 decisions.
- [data-model.md](data-model.md): entities and values (catalog flag, request pairings, properties, spans).
- [contracts/generated-otel.md](contracts/generated-otel.md) and [contracts/pair-atoms.md](contracts/pair-atoms.md).
- [quickstart.md](quickstart.md): validation run.

## BDD feature files that lock each requirement

| Feature file | Requirements |
|---|---|
| `test/integration/features/generate/generate_otel.feature` (new, initializr) | FR-001–FR-013, FR-018, FR-019, FR-021 (go.mod of cross terms), FR-022 |
| `test/integration/features/gate/generated_repo_gate.feature` (+ otel rows) | FR-006–FR-017, SC-002 (each generated repo's own `tracing.feature`, logger unit test, `go mod tidy` no-op) |
| `test/integration/features/golden_output.feature` (golden regenerated) | FR-020, SC-004 |
| `test/integration/features/catalog/catalog.feature` (+ otel) | FR-001 |
| `test/integration/features/generate/template_integrity.feature` (+ otel) | FR-001, FR-019 |
| `test/integration/features/workspace/skill_drift.feature` (unchanged; sync) | FR-019 |
| generated `test/integration/features/telemetry/tracing.feature` | FR-006, FR-010–FR-012, FR-014–FR-016 |
| generated `test/unit/pkg/logger_trace_test.go` | FR-013 |

## Re-check after design

All gates still hold. Pairs stay internal: the CLI catalog DTO is unchanged. No complexity deviations.

## Complexity Tracking

None.
