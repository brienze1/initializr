# Implementation Plan: Lambda runtime

**Branch**: `init-024` | **Date**: 2026-12-06 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-024-lambda-runtime/spec.md`

## Summary

Add a hosting **runtime** dimension next to entrypoints. initializr gets `--runtime server|lambda` (MCP `runtime`), a
catalog block kind `runtime` with the row `lambda` (`requires: ["api"]`), and the renderer treats a selected runtime
block like an add-on: its overlay `templates/go/blocks/lambda/`, its skill folder, `has "lambda"` in templates and a
lock suffix `lambda`. The generated repo gains `RUN_MODE=lambda`: `internal/infra/application.go` hands control to
the Lambda runtime loop with one dispatching handler (`internal/infra/server/lambda/`) that adapts Function URL v2
events to the selected server's `http.Handler`, feeds SQS records to the `items.commands` consumer (with worker) and
runs `{"job": name}` through the worker's job runner (with worker). Every template change is guarded by
`has "lambda"`, so non-lambda selections render as before; the generated BDD suite gets a `@run_mode_lambda` pass that
invokes the handler in-process.

## Technical Context

**Language/Version**: Go 1.25 (initializr and generated repos)

**Primary Dependencies**: initializr — cobra, MCP Go SDK, go-git (unchanged). Generated lambda repos — add
`github.com/aws/aws-lambda-go` (`lambda`, `events`); fiber's own `middleware/adaptor` (already in the fiber module) to
expose the fiber app as `http.Handler`; gin's engine is already an `http.Handler`.

**Storage**: N/A

**Testing**: Godog BDD (`test/integration/`) against the real binary; generated repos' own Godog suites in the
generate → build → test gate (`@gate`, `@gate_full`).

**Target Platform**: initializr on macOS/Linux; generated lambda binary `linux/arm64`, `provided.al2023`.

**Project Type**: CLI code generator (+ MCP server) emitting Go services.

**Performance Goals**: N/A (one adapter per invocation; no extra network hops).

**Constraints**: default output byte-identical (golden); no emulator/containers in generated BDD; neutral naming;
`CGO_ENABLED=0`, `-tags lambda.norpc`.

**Scale/Scope**: 1 catalog kind, 1 runtime block, ~12 new template files, guarded edits in ~20 templates, 4 lock
atom families (`+lambda` per base, plus pairs with `otel`), ~6 new gate combinations.

## Constitution Check

- [x] **I. Agent-first CLI** — `--runtime` is a plain flag/MCP key with structured `runtime` field errors; dry run and
  JSON result report `runtime`; generation stays offline (lockfiles embedded).
- [x] **II. Green on arrival** — new lambda combinations are added to `@gate` (2) and `@gate_full` (4), see
  "Gate combinations".
- [x] **III. Architecture skills** — new Go files placed per `architecture.md` (table below): Lambda event
  translation is infra (it plays the router's role), the SQS batch consumer adapter sits beside the other consumer
  adapters in `internal/integration/entrypoint/consumer/`; work planned Domain → Integration·In → Infrastructure →
  Templates → Tests → Build.
- [x] **IV. BDD-first** — feature files listed per requirement; only boundaries faked (synthesized Lambda events are
  the boundary input); domain validation is covered through the CLI scenarios, as the existing selection rules are.
- [x] **V. Only what was selected** — everything lambda-specific lives in `blocks/lambda/` or behind `has "lambda"`;
  the `messaging` family is joined only by lambda + worker, and publishing files in that overlay become guarded by
  `has "sqs" "rabbitmq"`; skill drift check covers `claude/skills/blocks/lambda/`.
- [x] **VI. No secrets** — no credential added; Function URL auth stays the api's own auth.

## Design

### initializr (this repo)

| Block | File | Change |
|---|---|---|
| Domain | `internal/domain/enums/blockkind/value.go` | add `Runtime = "runtime"` + parse |
| Domain | `internal/domain/entity/block.go` | `IsRuntime()`; new field `FamilyRequires []string` |
| Domain | `internal/domain/entity/generation_request.go` | field `Runtime` (normalized, default `server`, `FieldRuntime = "runtime"`); `validateRuntime` (unknown / not a runtime block / planned → field `runtime` "unknown runtime \"x\": use one of server, lambda"); runtime block joins `selectedBlocks` (options + requires), `selects`, `validateRequires` (message "runtime \"lambda\" needs \"api\": use --entrypoint api"); `families()` honours `FamilyRequires` |
| Domain | `internal/domain/entity/generation_result.go`, `generation_plan.go` | `Runtime` field copied from the request like `Entrypoint` |
| Integration·In | `internal/integration/entrypoint/dto/generate_request.go`, `generate_response.go` | `Runtime string json:"runtime"`; response always reports it |
| Integration·In | `internal/integration/entrypoint/route/generate.go` | input `{Name: "runtime", Flag: "runtime", Kind: Text, Help: "hosting runtime: server or lambda (default server)"}` |
| Integration·In | `internal/integration/entrypoint/dto/block.go`, `internal/infra/server/cli/presenter.go` | no change: both print `block.Kind` generically (verified), so `runtime` shows up as is |
| Integration·Out | `internal/integration/renderer/render_context.go` | `Runtime` field; `has` also matches the runtime block id; lock suffix `lambda` added to `lockSuffixes` when runtime is a block |
| Integration·Out | `internal/integration/renderer/source.go` | `blockSources(root, runtime)` after entrypoints when runtime ≠ `server` |
| Integration·Out | `internal/integration/persistence/model/block.go` | decode `familyRequires` into `entity.Block.FamilyRequires` |
| Build/scripts | `scripts/lockfiles/main.go` | runtime blocks requiring a base become add-on atoms with args `--runtime <id>` (suffix `lambda`); pairs with `otel` as today |
| Templates | `templates/go/catalog.json` | replace planned `lambda` entrypoint with `{"id":"lambda","kind":"runtime","status":"available","requires":["api"],"family":"messaging","familyRequires":["worker"],"options":[],"skills":["lambda.md"],"description":"Runs the service on AWS Lambda: Function URL requests, and with worker SQS events and scheduled jobs, from one binary selected by RUN_MODE=lambda"}` |
| Templates | `templates/go/modules/*+lambda*` | generated by `make templates-gomod` |

### Generated repo (templates)

| Layer | Template | Purpose |
|---|---|---|
| Infra | `blocks/lambda/internal/infra/server/lambda/handler.go.tmpl` | `Handler` type: `Invoke(ctx, json.RawMessage) (any, error)` dispatching by shape: `requestContext.http` → Function URL; `Records[0].eventSource == "aws:sqs"` → SQS (worker); `job` key → job (worker); else `unsupported event`. Otel flush after each invocation (`has "otel"`). |
| Infra | `blocks/lambda/internal/infra/server/lambda/function_url.go.tmpl` | v2 event ⇄ `*http.Request` / response (cookies, base64, multi-value headers, sourceIp) |
| Infra | `blocks/lambda/internal/infra/server/lambda/response_writer.go.tmpl` | minimal `http.ResponseWriter` buffering status/headers/body |
| Infra | `blocks/lambda/internal/infra/server/lambda/mode.go.tmpl` | `ModeLambda`, `Validate()` when worker is absent (api, lambda), `Run(ctx)` = `lambda.StartWithOptions(handler.Invoke, lambda.WithContext(ctx), lambda.WithEnableSIGTERM(shutdown hook))` |
| Infra | `blocks/lambda/internal/infra/dependency/server/lambda.go.tmpl` | `GetLambdaHandler()` / `SetLambdaHandler()` singleton wiring the http handler, SQS consumers by queue name (`messaging.NameResolver(properties…ItemsCommandsQueue)`) and `GetWorker()` |
| Infra | `options/server/fiber/internal/infra/dependency/server/http_handler.go.tmpl` (`has "lambda"`) | `GetHttpHandler() http.Handler` = `adaptor.FiberApp(GetApp())` |
| Infra | `options/server/gin/internal/infra/dependency/server/http_handler.go.tmpl` (`has "lambda"`) | `GetHttpHandler()` = `GetApp()` |
| Infra | `options/server/{fiber,gin}/internal/infra/application.go.tmpl` | guarded: validate run mode (worker or lambda), `if mode == lambda.ModeLambda { return lambda.Run(ctx) }` before starting the HTTP listener |
| Infra | `blocks/worker/internal/infra/server/worker/worker.go.tmpl` | guarded: `ModeLambda` accepted by `Validate` (message "use api, worker, all or lambda"); `Runs` false for lambda; `traced` available when `has "lambda"` |
| Infra | `blocks/sqs/internal/infra/dependency/database/sqs.go.tmpl` | guarded (`has "lambda"`): set `BaseEndpoint` only when `EndpointUrl != ""` (FR-018) |
| Infra | `base/internal/infra/properties/properties.go.tmpl` | `AWS_ENDPOINT_URL` default `""` under `has "lambda"` (FR-018) |
| Infra | `base/internal/infra/properties/properties.go.tmpl` | `RunMode` when `has "worker" "lambda"` (default `api` without worker, `all` with); `Messaging.ItemsCommandsQueue` under lambda + worker without rabbitmq |
| Integration·In | `blocks/lambda/internal/integration/entrypoint/consumer/sqs.go.tmpl` (`has "worker"`) | `SqsBatchConsumer[T]`: `Consume(ctx, records) []string` failed ids; decodes body JSON into `T`, type from `type` attribute, attributes → context hook; any error/undecodable → failure id |
| Integration·In | `blocks/worker/internal/integration/entrypoint/consumer/item.go.tmpl`, `adapter/item_consumer.go.tmpl`, `dependency/entrypoint/item_consumer.go.tmpl` | guard widened to `or (has "rabbitmq") (has "lambda")` |
| Integration | `blocks/messaging/**` | publisher-only files wrapped in `[[if has "sqs" "rabbitmq"]]`; `message.go` and `hooks.go` (`AttributesToContext` guard widened to lambda) stay unconditional |
| Base | `cmd/server/main.go.tmpl` | unchanged (Start dispatches) |
| Base | `Makefile.tmpl` | `build-lambda` target; `RUN_MODE=lambda` pass in `tests`/`bdd`; worker passes unchanged |
| Base | `.env.example.tmpl`, `README.md.tmpl`, `docker-compose.yml.tmpl` | `RUN_MODE` line under lambda; README run-mode table + build section |
| Claude | `claude/skills/blocks/lambda/lambda.md` | runtime skill |
| Claude | `claude/root/CLAUDE.md.tmpl` | guarded runtime line; plain `.md` skills (`core/architecture.md`, `worker/consumers.md`, `jobs.md`) stay untouched because they reach non-lambda repos (principle V); `lambda.md` documents its own folder placement |
| Tests | `blocks/lambda/test/integration/steps/lambda_steps_test.go.tmpl` | generic steps: invoke handler with Function URL request (method, path, body, headers), with SQS records table, with job input; assert response status/body, batch failures, invocation error |
| Tests | `base/test/integration/steps/step_definitions_test.go.tmpl` | guarded: `runModeTags` excludes `@run_mode_lambda` in default pass; lambda pass skips `application.Start` and builds the handler |
| Tests | `blocks/lambda/test/integration/features/lambda/function_url.feature.tmpl`, `sqs_events.feature.tmpl` (`has "worker"`), `scheduled_jobs.feature.tmpl` (`has "worker"`), `run_mode.feature.tmpl` | `@run_mode_lambda` scenarios from spec US1–US3 |

### initializr BDD features (lock each requirement)

- `test/integration/features/generate/generate_runtime.feature` — FR-002/003/005/013/016: `--runtime` values,
  `runtime` field errors, requires api, planned/non-runtime ids, dry-run JSON `runtime`, files present/absent per
  selection, Makefile target, README/env, skill presence, guarded consumer under lambda+worker.
- `test/integration/features/catalog/catalog.feature` (extend) — FR-001: `lambda` kind `runtime` available; no
  `lambda` entrypoint.
- `test/integration/features/mcp/mcp_generate.feature` (extend) — FR-002: MCP `runtime`.
- `test/integration/features/generate/golden_output.feature` (extend) — FR-004: `--runtime server` equals golden.
- `test/integration/features/gate/generated_repo_gate.feature` (extend) — FR-006–012/014/017, SC-001.
- `test/integration/features/generate/generate_vendor_neutrality.feature` (existing, covers lambda combos via new
  example rows) — FR-015.
- `test/integration/features/workspace/skill_drift.feature` (existing) — skill sync.

### Gate combinations

Own Scenario Outline in `generated_repo_gate.feature` (same steps plus `make build-lambda` and `bin/bootstrap` exists).
`@gate`: `--runtime lambda`, `--runtime lambda --entrypoint api,worker --with redis`.
`@gate_full`: `--runtime lambda --server gin`, `--runtime lambda --server gin --entrypoint api,worker --with otel,postgres,sqs`,
`--runtime lambda --auth none --entrypoint api,worker --with rabbitmq,mysql`, `--runtime lambda --with otel,http-client`.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-024-lambda-runtime/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── cli-runtime.md
│   └── generated-lambda.md
├── checklists/
└── tasks.md
```

### Source Code (repository root)

```text
internal/domain/{entity,enums/blockkind}/          ← runtime kind, request.Runtime, validation, families
internal/integration/entrypoint/{dto,route}/        ← runtime input + result field
internal/integration/renderer/                      ← runtime overlay, has, lock suffix
internal/integration/persistence/ (catalog)         ← familyRequires decoding
scripts/lockfiles/main.go                           ← runtime add-on atoms
templates/go/catalog.json
templates/go/blocks/lambda/                         ← new overlay (infra/server/lambda, dependency, consumer, tests)
templates/go/blocks/{worker,messaging}/             ← guarded edits
templates/go/options/server/{fiber,gin}/            ← http handler getter, application.go guard
templates/go/base/                                  ← properties, Makefile, README, .env, suite bootstrap
templates/go/claude/skills/blocks/lambda/lambda.md
test/integration/features/{generate,catalog,mcp,gate}/
```

**Structure Decision**: existing single-project layout; the runtime follows the block/overlay mechanism already used
by entrypoints and integrations, so no new renderer concept beyond "one optional runtime block".

## Complexity Tracking

No constitution violations.
