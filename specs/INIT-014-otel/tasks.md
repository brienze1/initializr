---
description: "Task list for INIT-014 otel block"
---

# Tasks: otel block — replaceable OpenTelemetry tracing for generated services

**Input**: Design documents from `specs/INIT-014-otel/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/generated-otel.md, contracts/pair-atoms.md,
quickstart.md

**Tests**: MANDATORY (constitution IV, BDD-first). The initializr features below are written and proven red before
any template or Go change. Each generated repo's `tracing.feature` and logger unit test are part of the payload.

**Organization**: grouped by user story. Inside each story, work follows CLAUDE.md block order. Template paths are
routed as the generated repo's paths: Domain → Application → Integration·In → Integration·Out → Infrastructure →
Packages → Tests → Build. Each block's skills are loaded before its files are touched.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an incomplete task)
- **[Story]**: the user story the task belongs to (US1–US5)

---

## Phase 1: Setup

- [x] T001 Rebase branch `init-014` onto a freshly fetched `origin/main` once PR #31 (#8) has merged (`gh pr view 31 --repo brienze1/initializr --json state` → `MERGED`; `git fetch origin && git rebase origin/main`)
- [x] T002 Load the Tests block skills (`.claude/skills/bdd-testing.md`, `bdd-feature-files.md`, `bdd-step-definitions.md`, `testing-setup.md`, `mock-generic.md`) before writing feature files

---

## Phase 2: Foundational (red BDD first, and pair-atom plumbing)

**⚠️ CRITICAL**: no template changes until T003–T006 are proven red.

- [x] T003 Write `test/integration/features/generate/generate_otel.feature` (`@all @otel`). It uses only existing generic steps (`I run initializr with args`, `the exit code should be`, `the file … should (not) contain`, `the file/path … should (not) exist`, `no file under … should match`, `the stdout JSON field …`). Each scenario checks the contract in `contracts/generated-otel.md`:
  - `@otel_provider` (`--with otel`): the getter's `GetTracerProvider() trace.TracerProvider`, `SetTracerProvider`, `otlptracehttp`, `"tracer provider"` registration, `otel.SetTracerProvider`, `otel.SetTextMapPropagator`, `propagation.TraceContext{}`, `propagation.Baggage{}`; `application.go` contains `telemetry.GetTracerProvider()`; properties contain `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_TRACES_SAMPLER`, `OTEL_TRACES_SAMPLER_ARG`, `DEPLOYMENT_ENVIRONMENT` and `var version = "dev"`; `.env.example` has the four lines; `Makefile` contains `properties.version=$(VERSION)`; `go.mod` contains `go.opentelemetry.io/otel/sdk`; `.claude/skills/telemetry.md` exists; `result.integrations.0` is `otel`.
  - `@otel_single_construction`: no file under `out/internal/integration`, `out/internal/application`, `out/internal/domain`, `out/pkg` or `out/test/integration/steps` matches `otel/sdk|otlptrace`.
  - `@otel_server` (Outline over fiber/gin): `internal/infra/server/middleware/<server>_telemetry.go` contains `<contrib import>` and `/health`; the router contains `<Server>Telemetry()`.
  - `@otel_clients`, cross terms:
    - `--with otel,postgres:orders,mysql:catalog,redis,http-client`: each db getter contains `otelgorm.NewPlugin(otelgorm.WithoutMetrics(), otelgorm.WithoutQueryVariables())`; redis contains `redisotel.InstrumentTracing`; the http client contains `otelhttp.NewTransport`; `go.mod` contains `github.com/uptrace/opentelemetry-go-extra/otelgorm`, `redisotel` and `otelhttp`.
    - The same selection without otel: none of these.
  - `@otel_messaging` (`--entrypoint api,worker --with otel,sqs,rabbitmq`): `hooks.go` contains `GetTextMapPropagator().Inject` and `GetTextMapPropagator().Extract`; `traced.go` contains `func NewTracedPublisher[T any]`; `item_publisher.go` contains `publisher.NewTracedPublisher(` twice; `worker.go` contains `"process "`; `tracing.feature` contains `process items.commands`.
  - `@otel_logger`: `pkg/logger/logger.go` contains `json:"trace_id,omitempty"` and `json:"span_id,omitempty"`; `test/unit/pkg/logger_trace_test.go` exists.
  - `@otel_bdd`: `test/integration/mock/span_recorder.go` contains `tracetest`; `then_span_steps_test.go` contains `a span named`; `tracing.feature` contains `GET /v1/items/:id` and `no span named "GET /health"`; `step_definitions_test.go` contains `telemetry.SetTracerProvider`.
  - `@otel_scope_guard` (`--with postgres,redis,sqs,rabbitmq --entrypoint api,worker`, no otel): the telemetry dir, `traced.go`, the span recorder, `tracing.feature` and `telemetry.md` do not exist; `hooks.go`, logger and properties do not contain `otel`; `go.mod` does not contain `go.opentelemetry.io`.
  - `@otel_http_client_hook` (Outline): `SetHttpClient` and the harness `http.SetHttpClient(` are present for the default selection and for `--auth none --with http-client`; the getter is absent for `--auth none`.
  - `@otel_skills_neutral`: in the default output, `.claude/skills/pkg-http.md` does not match `(?i)datadog|dd-trace|DD_TRACE`. With `--with sqs`, the same holds for `pkg-aws.md`. `pkg-http.md` contains `OpenTelemetry`.
- [x] T004 Extend `test/integration/features/gate/generated_repo_gate.feature`:
  - `@gate` gets `--with otel,postgres,redis,sqs,http-client`.
  - `@gate_full` gets:
    - `--with otel`
    - `--server gin --with otel,mysql,redis,rabbitmq --entrypoint api,worker`
    - `--auth none --with otel,http-client`
    - `--auth none --server gin --entrypoint api,worker --with otel,sqs,rabbitmq,postgres:orders,mysql:catalog`
    - `--server gin --auth none --with otel`
- [x] T005 Extend the catalog and integrity features:
  - `test/integration/features/catalog/catalog.feature` gets an `otel | integration | available` row and asserts `blocks.8.id` is `otel`.
  - `test/integration/features/generate/template_integrity.feature` gets an `otel | telemetry.md` skill row, 9 available blocks and the `templates/go/blocks/otel` directory.
- [x] T006 Run `make bdd TAG="@otel,@catalog,@template_integrity"` and record that the new scenarios fail functionally (unknown block, missing files), with no undefined steps. Pre-existing scenarios stay green. Commit and push (`/create-tests`).
- [x] T007 [P] Domain block (load `entities.md`, `enums.md`, `comments.md`, `naming-conventions.md`): add `Pairs bool` to `internal/domain/entity/block.go`; add `Pairings []string` to `internal/domain/entity/generation_request.go`, resolved in `ResolveOptions` via a `pairings(language)` helper modelled on `families(language)` (selected integration blocks with `Pairs`, sorted, unique).
- [x] T008 Integration·Out block (load `persistence.md`, `models.md`, `dtos.md`, `adapters.md`): add `Pairs bool \`json:"pairs"\`` to `internal/integration/persistence/model/block.go`, mapped in `ToEntity`. In `internal/integration/renderer/render_context.go`, add a `pairings` field from `request.Pairings`, and make `lockAtoms()` append `base+"+"+strings.Join(sorted([p, s]), "+")` for every pairing `p` and every lock suffix `s != p`.
- [x] T009 Build block (load `makefile.md`): in `scripts/lockfiles/main.go`, read `pairs` from the catalog. In `catalogAtoms`, append for every base a pair atom `withIntegrations(base, []integrationAtom{p, x})` for each pairing add-on `p` and each other add-on `x`, keeping `combinations()` limited to single-integration candidates.
- [x] T010 Run `make sort-imports` and `make bdd-fast`. The existing scenarios stay green, because no block declares `pairs` yet.

---

## Phase 3: User Story 1 — connected traces (P1) 🎯 MVP

**Goal**: with `--with otel`, server, DB, cache, outbound HTTP and broker work is traced, and the generated BDD
suite proves the server, publish and consume spans.

**Independent Test**: `@otel_provider`, `@otel_server`, `@otel_clients`, `@otel_messaging` and `@otel_bdd`, plus
the gate rows' own `make bdd`.

- [x] T011 [US1] Add the `otel` block (after `worker`, `"pairs": true`, `skills: ["telemetry.md"]`, neutral description) to `templates/go/catalog.json`, and add the otel requires under `[[- if has "otel"]]` to `templates/go/base/go.mod.tmpl`.
- [x] T012 [US1] Infrastructure block (load `dependency-injection.md`, `properties.md`, `rest-router.md`):
  - Create `templates/go/blocks/otel/internal/infra/dependency/telemetry/tracer_provider.go.tmpl` per research R1–R2.
  - Edit `templates/go/base/internal/infra/properties/properties.go.tmpl` to add `Telemetry`, `var version = "dev"` and `parseFloat` (otel only).
- [x] T013 [US1] Infrastructure, both servers:
  - Create `templates/go/options/server/fiber/internal/infra/server/middleware/fiber_telemetry.go.tmpl` and `templates/go/options/server/gin/internal/infra/server/middleware/gin_telemetry.go.tmpl` (`[[- if has "otel" -]]`, per R4).
  - Call them from both `…/server/router/router.go.tmpl`, right after recovery.
  - In both `…/internal/infra/application.go.tmpl`, call `telemetry.GetTracerProvider()` first.
- [x] T014 [US1] Infrastructure, client getters:
  - `templates/go/blocks/sql/internal/infra/dependency/database/__db___db.go.tmpl`: GORM tracing plugin (R5).
  - `templates/go/blocks/redis/internal/infra/dependency/database/redis.go.tmpl`: `redisotel.InstrumentTracing` (R6).
  - `templates/go/blocks/api/internal/infra/dependency/http/client.go.tmpl`: `otelhttp.NewTransport(http.DefaultTransport)` (R7).
- [x] T015 [US1] Infrastructure, messaging:
  - `templates/go/blocks/messaging/internal/infra/dependency/messaging/hooks.go.tmpl`: inject/extract (R8).
  - `templates/go/blocks/messaging/internal/infra/dependency/integration/item_publisher.go.tmpl`: wrap each publisher in `publisher.NewTracedPublisher(..., messaging.NameResolver(<destination property>))`.
  - `templates/go/blocks/worker/internal/infra/server/worker/worker.go.tmpl`: `process <name>` consumer span in `NewConsumer` (`has "otel"`).
- [x] T016 [US1] Integration·Out block (load `publishers.md`, `dtos.md`, `adapters.md`): create `templates/go/blocks/otel/internal/integration/publisher/traced.go.tmpl` (`[[- if has "sqs" "rabbitmq" -]]`, R8).
- [x] T017 [US1] Packages block (load `pkg-generic.md`, `pkg-http.md`): `templates/go/blocks/api/pkg/http/client.go.tmpl` gains the `transport http.RoundTripper` parameter with otel only.
- [x] T018 [US1] Tests block (load the Tests skills, `mock-broker.md`):
  - Create `templates/go/blocks/otel/test/integration/mock/span_recorder.go.tmpl` (R10).
  - Create `templates/go/blocks/otel/test/integration/steps/then_span_steps_test.go.tmpl` (4 steps, R10).
  - Add the two attribute steps to `templates/go/blocks/rabbitmq/test/integration/steps/given_broker_steps_test.go.tmpl` and `then_broker_steps_test.go.tmpl`.
  - Wire the recorder, its reset and `registerThenSpanSteps` in `templates/go/base/test/integration/steps/step_definitions_test.go.tmpl`.
- [x] T019 [US1] Tests block: create `templates/go/blocks/otel/test/integration/features/telemetry/tracing.feature.tmpl` (`@all @tracing`; scenarios per R11, rendered per selection, Background like `items_messaging.feature.tmpl`).
- [x] T020 [US1] Build block (load `makefile.md`):
  - `templates/go/base/Makefile.tmpl`: `VERSION`/`LDFLAGS`, `run` with ldflags and a `build` target, otel only (R3).
  - `templates/go/base/.env.example.tmpl` and `templates/go/base/README.md.tmpl`: the four variables, otel only.
- [x] T021 [US1] Run `make templates-gomod` (single, pair and combination atoms), then `make sort-imports`. Check that `corrections.json` has no `github.com/uptrace/opentelemetry-go-extra/otelgorm`, `redisotel` or `otelhttp` lines (SC-005), and that `templates/go/modules/` has 36 pair-atom directories.
- [x] T022 [US1] Generate `--entrypoint api,worker --with otel,rabbitmq,postgres` on fiber and on gin into temp dirs. In each, run `make setup && make validate && make bdd` and get green. Then run `make bdd TAG="@otel_provider || @otel_server || @otel_clients || @otel_messaging || @otel_bdd"` in initializr and get green.

---

## Phase 4: User Story 2 — swap the setup in one function (P1)

**Goal**: SDK and exporter imports exist only in the getter, and the provider flushes last.

**Independent Test**: `@otel_single_construction`, and the `application.go` order checked in `@otel_provider`.

- [x] T023 [US2] Run `make bdd TAG=@otel_single_construction` → green: by design (R1, R10) the SDK/exporter imports exist only in the getter and in `test/integration/mock/span_recorder.go`, which the scenario does not scan
- [x] T024 [US2] Smoke test from quickstart step 5: in the generated repo, replace the getter body with `noop.NewTracerProvider()` (temp copy), run `git diff --stat`, and confirm only `internal/infra/dependency/telemetry/tracer_provider.go` changed and `go build ./...` passes. Discard the copy.

---

## Phase 5: User Story 3 — logs correlate with traces (P2)

- [x] T025 [US3] Packages block (load `pkg-generic.md`, `pkg-logger.md`): `templates/go/base/pkg/logger/logger.go.tmpl` gains `TraceId`/`SpanId` (`trace_id`/`span_id`, omitempty), filled from `trace.SpanContextFromContext` when valid (otel only, R9).
- [x] T026 [US3] Tests block (load `unit-testing.md`): create `templates/go/blocks/otel/test/unit/pkg/logger_trace_test.go.tmpl`. It swaps `os.Stdout` for a pipe, sets `LOG_LEVEL=INFO`, writes with a context holding a valid `trace.SpanContext` (fixed ids) and without one, and asserts the fields.
- [x] T027 [US3] Run `make bdd TAG=@otel_logger` and get green.

---

## Phase 6: User Story 4 — neutral, complete skills (P2)

- [x] T028 [P] [US4] Rewrite the "Tracing Integration" section of `templates/go/claude/skills/blocks/api/pkg-http.md`: trace headers are injected by the OpenTelemetry-instrumented transport that the client getter wires when tracing is enabled, using the global propagator; no vendor names.
- [x] T029 [P] [US4] Rewrite the tracing lines in `templates/go/claude/skills/blocks/sqs/pkg-aws.md` (config comment, Key Rules) to the neutral OpenTelemetry wording; drop the vendor env var.
- [x] T030 [US4] Create `templates/go/claude/skills/blocks/otel/telemetry.md`. It documents: the single getter and how to replace it; the global provider and propagator rule; each instrumentation point and its file; span names; properties and env; the logger ids; the span recorder and steps; the "setters never build" rule. Follow the frontmatter style of sibling block skills.
- [x] T031 [US4] Run `make sync-skills`, then `make bdd TAG="@skill_drift,@otel_skills_neutral,@template_integrity"` and get green.

---

## Phase 7: User Story 5 — SetHttpClient (P3)

- [x] T032 [US5] Infrastructure block: add `func SetHttpClient(client httpClient.Client)` (consume the `Once`, assign) to `templates/go/blocks/api/internal/infra/dependency/http/client.go.tmpl` for every rendering.
- [x] T033 [US5] Tests block: in `templates/go/base/test/integration/steps/step_definitions_test.go.tmpl`, under `[[- if or (eq (option "auth") "jwt") (has "http-client")]]`, call `http.SetHttpClient(httpClient.HttpClient(10*time.Second[[if has "otel"]], nethttp.DefaultTransport[[end]], logger.LoggerWrapper()))` in `newTestUtils`, with imports aliased to avoid a clash with `net/http`.
- [x] T034 [US5] Run `make bdd TAG=@otel_http_client_hook` and get green.

---

## Phase 8: Polish & cross-cutting

- [x] T035 Regenerate the golden (`test/integration/testdata/golden/default.{sha256,files}`) from the default invocation. Confirm the diff touches exactly the checksums of `.claude/skills/pkg-http.md`, `internal/infra/dependency/http/client.go` and `test/integration/steps/step_definitions_test.go`, and that `default.files` is unchanged. Run `make bdd TAG=@golden` and get green.
- [x] T036 Update CLAUDE.md "Working on templates": the lockfile bullet explains pair atoms (`"pairs": true`, `<base>+<pairing>+<X>` atoms locked by `make templates-gomod`, merged by the renderer, combinations still verified). Mention `otel` in the README blocks list if one exists.
- [x] T037 Run `/refactor-diff` until clean, then `make validate`, `make bdd` and `make gate-full`, all green.
- [x] T038 Open the PR. Its body lists the 3 intentionally changed golden files, explains how pair atoms cover the cross terms, and ends with the Claude Code footer. Wait for the `validate` and `gate-full` checks, then `gh pr merge --merge`. Comment on #10 with the PR link and the merge commit.

---

## Dependencies & Execution Order

- T002 → Foundational red (T003–T006, run now on the `origin/init-012` base, because #8's hooks are needed to render messaging) → T001 rebase onto `origin/main` once PR #31 has merged → pair-atom plumbing (T007–T010) → US1 (T011–T022) → US2
  (T023–T024) → US3 (T025–T027) and US4 (T028–T031) in parallel → US5 (T032–T034) → Polish (T035–T038).
- T021 (`make templates-gomod`) runs after every template that changes imports (T011–T020, T025, T032–T033). Re-run
  it if those change later.
- T035 (golden) runs after US4 and US5, because both change default output.

## Parallel Opportunities

- T007 ∥ T008 (different blocks once the field names are fixed). T028 ∥ T029.
- Within US1, T016 and T017 touch distinct files from T012–T015.

## Implementation Strategy

MVP is US1 + US2 (traces, single construction point). US3–US5 are small increments. The PR ships everything
together, because the task owner requires one merge per issue.
