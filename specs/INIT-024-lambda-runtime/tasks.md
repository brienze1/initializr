---
description: "Task list for INIT-024 Lambda runtime"
---

# Tasks: Lambda runtime

**Input**: Design documents from `specs/INIT-024-lambda-runtime/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: MANDATORY (constitution IV, BDD-first). Every user story starts with Godog feature files in
`test/integration/features/` (initializr) and, for generated behaviour, feature templates under
`templates/go/blocks/lambda/test/integration/features/`. Both must be proven red before implementation.

**Organization**: grouped by user story; inside a phase, block order Domain → Application → Integration·In →
Integration·Out → Infrastructure → Templates → Tests → Build (CLAUDE.md).

## Format: `[ID] [P?] [Story] Description`

## Phase 1: Setup

- [x] T001 Confirm the branch `init-024` is rebased on a freshly fetched `origin/main`, then run `make build` and
  `make bdd-fast` once to record the green baseline.

---

## Phase 2: Foundational (runtime block reaches the renderer)

**Purpose**: the catalog, domain and renderer know the `runtime` kind. Every story needs this.

- [x] T002 [P] Write red scenarios in `test/integration/features/catalog/catalog.feature`. The Go catalog JSON lists
  `lambda` with kind `runtime`, status `available` and requires `api`. No `entrypoint` block has the id `lambda`.
  The human table shows `lambda  runtime  available  api`.
- [x] T003 Add `Runtime enums.BlockKind = "runtime"` and its `GetBlockKind` case in
  `internal/domain/enums/blockkind/value.go`.
- [x] T004 Add `IsRuntime()` and the field `FamilyRequires []string` in `internal/domain/entity/block.go`.
- [x] T005 Add the `Runtime string` field and `FieldRuntime = "runtime"` to `internal/domain/entity/generation_request.go`.
  - `Normalize` trims and lowercases it; empty becomes `server`.
  - `validateRuntime` follows the order in data-model.md and uses the messages in contracts/cli-runtime.md.
  - The runtime block joins `selectedBlocks`, `selects` and `validateRequires`.
  - `families()` adds a block's `Family` only when every id in `FamilyRequires` is selected. Blocks with an empty
    `FamilyRequires` behave as today.
- [x] T006 Add a `Runtime` field to `internal/domain/entity/generation_result.go` and copy it in
  `internal/domain/entity/generation_plan.go`, next to `Entrypoint`.
- [x] T007 Decode `familyRequires` into `entity.Block.FamilyRequires` in `internal/integration/persistence/model/block.go`.
- [x] T008 Update the renderer for the runtime block.
  - `internal/integration/renderer/render_context.go` gets a `Runtime` field (copied from the request); `has` also
    matches it when it is not `server`; `lockSuffixes` appends it when it is not `server`.
  - `internal/integration/renderer/source.go` adds `blockSources(root, runtime)` right after the entrypoints when the
    runtime is not `server`.
- [x] T009 In `templates/go/catalog.json`, replace the planned `lambda` entrypoint row with the runtime row in
  data-model.md. The skill is `lambda.md`; `options` is empty.
- [x] T010 Make `scripts/lockfiles/main.go` treat available `runtime` blocks whose `requires` contains the base as
  add-on atoms, with suffix `<id>` and args `--runtime <id>`.
  - Pair atoms with `pairs: true` integrations (otel) the same way worker is paired.
  - Leave `templates/go/modules/` untouched in this task; T030 regenerates it.
- [x] T011 Run `make sort-imports` and `make bdd-fast`. The pre-existing scenarios stay green and T002 goes green.

**Checkpoint**: the catalog lists the runtime, and generation without `--runtime` is unchanged (golden stays green).

---

## Phase 3: User Story 4 — choose the runtime from CLI, MCP and catalog (P1)

**Goal**: `--runtime` / MCP `runtime` select the lambda block, and errors are structured.

**Independent Test**: `make bdd TAG=@runtime` (initializr suite).

- [x] T012 [P] [US4] Write red scenarios tagged `@runtime` in `test/integration/features/generate/generate_runtime.feature`:
  - `--runtime lambda --dry-run --output json` reports `"runtime": "lambda"` and plans
    `internal/infra/server/lambda/handler.go`.
  - The default run reports `"runtime": "server"`.
  - `--runtime banana` and `--runtime api` fail on field `runtime` with the contract message.
  - ` LAMBDA ` is normalized.
  - `--runtime server` plans no `internal/infra/server/lambda/` file.
  - `--runtime lambda` without worker plans no `internal/integration/entrypoint/consumer/` file and no
    `internal/integration/message/message.go`.
  - `--runtime lambda --entrypoint api,worker` plans `internal/integration/entrypoint/consumer/sqs.go`,
    `internal/integration/entrypoint/consumer/item.go` and `internal/integration/message/message.go`, and does not
    plan `internal/integration/publisher/item_event.go`.
- [x] T013 [P] [US4] Add a red scenario to `test/integration/features/mcp/mcp_generate.feature`: the `new` tool with
  `"runtime": "lambda"` and `"dryRun": true` reports `"runtime": "lambda"`. Add one more: `"runtime": "banana"`
  returns the `runtime` field error.
- [x] T014 [P] [US4] Add a red example to `test/integration/features/generate/golden_output.feature`:
  `--runtime server` matches the golden default byte for byte.
- [x] T015 [US4] Run `make bdd TAG="@runtime"` and the new MCP and golden rows, and record that they fail for the
  missing input.
- [x] T016 [US4] Add the `runtime` input in `internal/integration/entrypoint/route/generate.go`, after `entrypoint`:
  `{Name: "runtime", Flag: "runtime", Kind: inputkind.Text, Help: "hosting runtime: server or lambda (default server)"}`.
- [x] T017 [US4] Add `Runtime string \`json:"runtime"\`` to `internal/integration/entrypoint/dto/generate_request.go`,
  mapped in `ToEntity`, and to `internal/integration/entrypoint/dto/generate_response.go`, mapped from the result.
- [x] T018 [US4] Run `make sort-imports` and `make bdd-fast`. T012–T014 must be green, except the planned-file
  assertions that depend on templates; those go green in US1 and US2.

---

## Phase 4: User Story 1 — serve the REST api through a Function URL (P1)

**Goal**: `RUN_MODE=lambda` serves Function URL v2 events through the selected server, and `api` stays plain HTTP.

**Independent Test**: generate `--runtime lambda` (fiber, gin). The generated `make bdd` passes, including its
`@run_mode_lambda` pass.

- [x] T019 [P] [US1] Write the generated feature `templates/go/blocks/lambda/test/integration/features/lambda/function_url.feature.tmpl`,
  tagged `@run_mode_lambda`. It covers spec US1 scenarios 1–4: health, an authenticated create then get (create
  only with a valid token when `option "auth"` is `jwt`), a 401 body when jwt is selected, and base64 body + query +
  cookies + headers echoed through the native-http example route or the item listing.
  Inside `[[if has "otel"]]`, add a scenario asserting that a Function URL `GET /health` records one server span. It
  reuses the existing span-recorder steps of `templates/go/blocks/otel/test/integration/steps/` and proves the
  per-invocation flush (FR-012).
- [x] T020 [P] [US1] Write the generated feature `templates/go/blocks/lambda/test/integration/features/lambda/run_mode.feature.tmpl`.
  - Default pass: the app serves HTTP on its port.
  - `@run_mode_lambda`: an unsupported payload returns `unsupported event`.
  - `RUN_MODE=banana` fails with the allowed values (`api or lambda` without worker; `api, worker, all or lambda` with
    worker). Reuse the existing "starting the application with ... should fail with ..." step.
- [x] T021 [P] [US1] Write the generic steps in `templates/go/blocks/lambda/test/integration/steps/lambda_steps_test.go.tmpl`
  (under 200 lines; split into `when_lambda_steps_test.go.tmpl` and `then_lambda_steps_test.go.tmpl` if larger):
  - `the function receives a "<METHOD>" request to "<path>"` with an optional body docstring, plus headers, cookies
    and base64 variants.
  - `the function response status should be <n>` and `the function response body should match` (reusing the JSON
    matcher from `then_response_steps_test.go.tmpl`).
  - `the function invocation should fail with "<text>"`.
  - Invoke through `serverDependency.GetLambdaHandler().Invoke(ctx, payload)`.
- [x] T022 [US1] Update the guarded suite bootstrap in `templates/go/base/test/integration/steps/step_definitions_test.go.tmpl`:
  - `runModeTags` is generated when `has "worker" "lambda"`, and its default pass also excludes `@run_mode_lambda`
    under lambda.
  - When `RUN_MODE=lambda`, the bootstrap skips `application.Start` and the HTTP readiness wait.
  - Nothing renders differently without lambda.
- [x] T023 [US1] Generate `--runtime lambda` into a scratch dir, run `make bdd` and confirm the new scenarios are red.
- [x] T024 [US1] In `templates/go/base/internal/infra/properties/properties.go.tmpl`, generate `RunMode` when
  `has "worker" "lambda"`. The default is `all` with worker and `api` without. Under `has "lambda"`, default
  `AWS_ENDPOINT_URL` to `""` (FR-018).
- [x] T025 [P] [US1] Create `templates/go/blocks/lambda/internal/infra/server/lambda/function_url.go.tmpl` and
  `response_writer.go.tmpl` following the translation table in contracts/generated-lambda.md, using
  `events.LambdaFunctionURLRequest` / `events.LambdaFunctionURLResponse`.
- [x] T026 [US1] Create `templates/go/blocks/lambda/internal/infra/server/lambda/handler.go.tmpl`.
  - `Handler` holds an `http.Handler`, plus SQS consumers by queue name and a job runner when worker is selected.
  - `Invoke(ctx, json.RawMessage) (any, error)` dispatches per research R4.
  - With otel, it flushes the tracer provider after each invocation through an injected `func(context.Context) error`.
- [x] T027 [US1] Create `templates/go/blocks/lambda/internal/infra/server/lambda/mode.go.tmpl`:
  - `ModeApi` and `ModeLambda`.
  - `Validate()`, generated only without worker: `api` or `lambda`.
  - `Run(ctx, handler, shutdown)`, which calls `lambda.StartWithOptions(handler.Invoke, lambda.WithContext(ctx), lambda.WithEnableSIGTERM(...))`.
- [x] T028 [P] [US1] Create `templates/go/options/server/fiber/internal/infra/dependency/server/http_handler.go.tmpl`
  (`[[if has "lambda"]]`, `adaptor.FiberApp(GetApp())`) and
  `templates/go/options/server/gin/internal/infra/dependency/server/http_handler.go.tmpl` (`[[if has "lambda"]]`,
  returns `GetApp()`). Both are named `GetHttpHandler()`.
- [x] T029 [US1] Create `templates/go/blocks/lambda/internal/infra/dependency/server/lambda.go.tmpl` with the
  `GetLambdaHandler()` / `SetLambdaHandler()` singleton. The setter assigns its parameter. It wires
  `GetHttpHandler()`; with worker it also wires the SQS consumer map (T037) and `GetWorker()`; with otel it wires the
  tracer flush.
- [x] T030 [US1] Add a guarded `has "lambda"` branch to `templates/go/options/server/fiber/internal/infra/application.go.tmpl`
  and `templates/go/options/server/gin/internal/infra/application.go.tmpl`:
  - Validate the run mode (`worker.Validate()` with worker, `lambda.Validate()` without).
  - If the mode is `lambda`, return `lambda.Run(ctx, server.GetLambdaHandler(), shutdown)` before the HTTP listener
    and the worker start.
  - Non-lambda output stays identical.
- [x] T031 [US1] Run `make templates-gomod` to create the `+lambda` atoms in `templates/go/modules/` (aws-lambda-go)
  and update `modules/corrections.json`.
- [x] T032 [US1] Make `@run_mode_lambda` part of `make bdd` and `make tests` in `templates/go/base/Makefile.tmpl`
  (`[[if has "lambda"]]RUN_MODE=lambda go test ...[[end]]`).
  - The `RUN_MODE=api` pass runs under lambda without worker too.
  - The worker passes stay as they are.
- [x] T033 [US1] Regenerate `--runtime lambda` and `--runtime lambda --server gin` and run `make validate` and
  `make bdd` in each. The US1 scenarios must be green.

---

## Phase 5: User Story 2 — consume SQS events with partial batch failures (P1)

**Goal**: with worker, SQS records reach the `items.commands` consumer and failures are reported per record.

**Independent Test**: generate `--runtime lambda --entrypoint api,worker`. The generated `@run_mode_lambda` SQS
scenarios pass.

- [x] T034 [P] [US2] Write `templates/go/blocks/lambda/test/integration/features/lambda/sqs_events.feature.tmpl`
  (`[[if has "worker"]]`, tagged `@run_mode_lambda`) with spec US2 scenarios 1–4.
  - Scenario 4 (server error → batch failure) sits inside `[[if has "sqs" "rabbitmq"]]` and reuses the existing
    `the queue is unavailable` (sqs) or `the broker is unavailable` (rabbitmq) step. A create then fails with
    `PUB-01500` (500), the same contract as `items_events.feature`. Without a publisher, no generated step can inject
    a 5xx; scenarios 2–3 still cover failure reporting, and the gate_full row
    `--runtime lambda --server gin --entrypoint api,worker --with otel,postgres,sqs` covers scenario 4.
- [x] T035 [P] [US2] Add generic steps to the lambda steps file.
  - `the function receives an SQS event from queue "<name>" with records:` takes a table with columns `id`, `type`
    and `body`. The queue name is resolved through properties when it is `items.commands`.
  - `the batch item failures should be "<ids>"`, where an empty string means none.
- [x] T036 [US2] Generate `--runtime lambda --entrypoint api,worker` and confirm the SQS scenarios are red.
- [x] T037 [US2] Create `templates/go/blocks/lambda/internal/integration/entrypoint/consumer/sqs.go.tmpl`
  (`[[if has "worker"]]`). `NewSqsConsumer[T](handler, attributesToContext)` exposes
  `Consume(ctx, []events.SQSMessage) []string`, which returns the failed message ids, following contracts/generated-lambda.md.
- [x] T038 [US2] Widen the guards to `[[if or (has "rabbitmq") (has "lambda")]]`, so these files render under
  lambda + worker:
  - `templates/go/blocks/worker/internal/integration/entrypoint/consumer/item.go.tmpl`
  - `templates/go/blocks/worker/internal/integration/adapter/item_consumer.go.tmpl`
  - `templates/go/blocks/worker/internal/infra/dependency/entrypoint/item_consumer.go.tmpl`
  - the `AttributesToContext` guard in `templates/go/blocks/messaging/internal/infra/dependency/messaging/hooks.go.tmpl`
  - the `ItemsCommandsQueue` property in `templates/go/base/internal/infra/properties/properties.go.tmpl`
  - `templates/go/base/.env.example.tmpl`
- [x] T039 [US2] Wrap every publisher-only file in `templates/go/blocks/messaging/` in `[[if has "sqs" "rabbitmq"]]`.
  That is every file except `internal/integration/message/message.go.tmpl` and
  `internal/infra/dependency/messaging/hooks.go.tmpl`, which also gets `ContextToAttributes` guarded the same way.
- [x] T040 [US2] Make worker.go handle the lambda mode, in `templates/go/blocks/worker/internal/infra/server/worker/worker.go.tmpl`,
  with guarded additions only:
  - a `ModeLambda` constant;
  - `Validate` accepts it, with the message `use api, worker, all or lambda`;
  - `Runs` returns false for it;
  - `traced` is generated when `and (has "otel") (or (has "rabbitmq") (has "lambda"))`, and exported as `Traced` only
    under lambda (do not rename it under rabbitmq-only).
  - Also update `templates/go/options/server/{fiber,gin}/internal/infra/dependency/server/router.go.tmpl`: under lambda
    the full router stays mounted in `lambda` mode.
- [x] T041 [US2] Wire the SQS consumer map in `lambda.go.tmpl` (T029): the key is
  `messaging.NameResolver(properties.Properties().Messaging.ItemsCommandsQueue)` and the value is
  `consumer.NewSqsConsumer[dto.CreateItem]` over `entrypoint.GetItemConsumer().Create`, wrapped by `worker.Traced`
  with otel.
- [x] T042 [US2] Run `make templates-gomod` (the consumer adds imports to lambda atoms). Regenerate `--runtime lambda --entrypoint api,worker`
  and `... --with rabbitmq,otel` and run `make validate` and `make bdd`. Everything must be green.

---

## Phase 6: User Story 3 — scheduled jobs (P2)

**Goal**: `{"job": name}` runs through the worker's job runner.

**Independent Test**: the generated `@run_mode_lambda` scheduled scenarios pass.

- [x] T043 [P] [US3] Write `templates/go/blocks/lambda/test/integration/features/lambda/scheduled_jobs.feature.tmpl`
  (`[[if has "worker"]]`) with spec US3 scenarios 1–3. Scenario 3 sits inside `[[if has "redis"]]` and reuses the
  existing job-lock steps of `templates/go/blocks/worker/test/integration/steps/given_worker_steps_test.go.tmpl`.
- [x] T044 [P] [US3] Add generic steps: `the function receives the scheduled job "<name>"`, and
  `the job "<name>" last outcome should be "<outcome>"`. The second reads it through `/health` with a Function URL
  event.
- [x] T045 [US3] Confirm the scheduled scenarios are red, then implement the job branch of `handler.go.tmpl`: it calls
  the injected `func(ctx, name) error` (`GetWorker().RunJob`). Under lambda mode `/health` reports `"mode": "lambda"`
  through the existing status recorder (`NewStatus(RunMode)`), with no consumers.
- [x] T046 [US3] Regenerate `--runtime lambda --entrypoint api,worker --with redis` and run `make validate` and
  `make bdd`. Everything must be green.

---

## Phase 7: User Story 5 — build target, skills and docs (P2)

**Goal**: one-command `bootstrap` build, and the skills and README explain the runtime.

**Independent Test**: initializr `@runtime` file-content scenarios, plus the gate running `make build-lambda`.

- [x] T047 [P] [US5] Add red scenarios to `test/integration/features/generate/generate_runtime.feature`:
  - Under lambda, the generated `Makefile` has the `build-lambda` target with the exact build command.
  - `.claude/skills/lambda.md` exists under lambda and is absent otherwise.
  - The README and `.env.example` mention `RUN_MODE` with `lambda`.
  - `CLAUDE.md` names the runtime.
- [x] T048 [US5] Add the `build-lambda` target (`[[if has "lambda"]]`) to `templates/go/base/Makefile.tmpl`:
  `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bin/bootstrap ./cmd/server`. Add it to
  `.PHONY` as well.
- [x] T049 [P] [US5] Write `templates/go/claude/skills/blocks/lambda/lambda.md` with these sections:
  - run modes;
  - event dispatch;
  - the request path (Function URL event → `function_url.go` → `GetHttpHandler()` → router → route groups →
    middlewares → controller);
  - the SQS contract and batch failures;
  - the scheduled contract;
  - adding a new queue or job;
  - build and the AWS endpoint rule;
  - testing with `@run_mode_lambda`.
  Use neutral naming.
- [x] T050 [P] [US5] Update the guarded templated docs only (principle V: the plain `.md` skills
  `core/architecture.md`, `blocks/worker/consumers.md` and `jobs.md` reach repos without lambda, so they stay
  unchanged; `lambda.md` itself carries the folder placement of `internal/infra/server/lambda/` and
  `consumer/sqs.go` and the pointers for consumers/jobs):
  - `templates/go/base/README.md.tmpl`: a run-mode table with lambda, a "Run on Lambda" section and the
    `AWS_ENDPOINT_URL` note.
  - `templates/go/base/.env.example.tmpl`: `RUN_MODE=api` under lambda without worker.
  - `templates/go/claude/root/CLAUDE.md.tmpl`: a runtime line.
- [x] T051 [US5] Run `make sync-skills` and make sure `.claude/skills/` (initializr) now contains `lambda.md`. Check that `@skill_drift` is green.
- [x] T052 [US5] Guard the sqs client getter with `has "lambda"` in
  `templates/go/blocks/sqs/internal/infra/dependency/database/sqs.go.tmpl`, so `BaseEndpoint` is set only when
  `EndpointUrl != ""` (FR-018). Add a scenario to `generate_runtime.feature` asserting the guard under
  `--runtime lambda --with sqs`.

---

## Phase 8: Polish & gates

- [x] T053 Add the gate rows from plan.md "Gate combinations" to
  `test/integration/features/gate/generated_repo_gate.feature`: 2 rows in the `@gate` Examples and 4 in
  `@gate_full`. They go in their own Scenario Outline, "A Lambda repository generated with <with> is green and builds
  its bootstrap". It runs the same steps as the existing outline, then `When I run "make build-lambda" in "repo"` /
  `Then the exit code should be 0` / `And the file "repo/bin/bootstrap" should exist`, reusing the existing generic
  `I run "<cmd>" in "<dir>"` and file-existence steps.
- [x] T054 Add lambda example rows to `test/integration/features/generate/generate_vendor_neutrality.feature`, and
  allow the AWS/SQS terms by `lambda` (no `Lambda` term: plain shared skills already use the word generically) in `test/integration/testdata/vendor_terms.json`
  (line length is already enforced by `make validate` inside the gate rows).
- [x] T055 Run `make sort-imports`, `make validate`, `make bdd` and `make gate-full`. All must be green.
- [x] T056 Run `/refactor-diff` until clean, then self-review against the CLAUDE.md review checklist.

## Dependencies & Execution Order

- Phase 2 blocks everything. US4 (Phase 3) is next, because the CLI input is needed to generate lambda repos.
- US1 blocks US2 and US3, which extend `handler.go` and `lambda.go`. US2 and US3 are independent of each other.
- US5 can start after US1. Polish comes last.

## Parallel Opportunities

- T002 can be written in parallel with T003–T007.
- T012, T013 and T014 can run in parallel.
- T019, T020 and T021 can run in parallel; so can T025 and T028.
- T034 and T035; T043 and T044; T049 and T050.

## Implementation Strategy

MVP = Phases 2, 3 and 4: an api on a Function URL. Then add SQS (US2) and schedules (US3), then docs and the build
(US5), then the gates.
