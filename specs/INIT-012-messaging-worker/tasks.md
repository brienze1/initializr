---
description: "Task list for INIT-012 messaging, rabbitmq block and worker entrypoint"
---

# Tasks: Messaging — ports, a RabbitMQ block, and a worker entrypoint

**Input**: `specs/INIT-012-messaging-worker/` (spec, plan, research, data-model, contracts, quickstart)

**Tests**: MANDATORY (constitution IV). initializr feature files are written first and proven red; each generated block
ships its own features, fakes and steps, proven by the gate.

**Paths**: initializr code at the repo root; template payload under `templates/go/` (a template path is routed as the
generated repo's path for skill loading). `T` = `templates/go`.

## Phase 1: Setup

- [x] T001 Rebase `init-012` onto `origin/main` if INIT-013 (#9) has merged, otherwise onto `origin/init-013`; confirm `T/base/pkg/lifecycle/lifecycle.go.tmpl` and `T/base/internal/infra/dependency/lifecycle/registry.go.tmpl` exist and `application.Start(ctx)` is the startup signature
- [x] T002 Write the red initializr features (Tests block): `test/integration/features/generate/generate_entrypoints.feature`, `test/integration/features/generate/generate_messaging.feature`, new rows in `test/integration/features/generate/generate_selection.feature`, `test/integration/features/catalog/catalog.feature` (13 blocks, 8 available), `test/integration/features/mcp/mcp_generate.feature` (api,worker via MCP), `test/integration/features/gate/generated_repo_gate.feature` (rows from plan II); run `make bdd-fast` and record that the new scenarios fail

## Phase 2: Foundational — generator (blocks every story)

- [x] T003 [Domain] Add `Requires []string` and `Family string` to `internal/domain/entity/block.go`
- [x] T004 [Domain] Add `Entrypoints []string` to `internal/domain/entity/generation_request.go`: parse/trim/lowercase/dedupe in `Normalize` (default `[api]`), order by catalog and rewrite `Entrypoint` as the comma-joined list, validate each id (unknown/not entrypoint/planned) and `requires` (`entrypoint "worker" needs "api": use --entrypoint api,worker`), include every entrypoint in `selectedBlocks`
- [x] T005 [Domain] Keep `ResultFor` in `internal/domain/entity/generation_plan.go` emitting the normalized string (no code change if `Entrypoint` already holds it — verify by the `generate_entrypoints` result scenario)
- [x] T006 [Integration·Out] Map `requires` and `family` in `internal/integration/persistence/model/block.go`
- [x] T007 [Integration·In] Expose `requires` (omitempty) in `internal/integration/entrypoint/dto/block.go`
- [x] T008 [Integration·Out] Renderer: `Entrypoints` in `internal/integration/renderer/render_context.go` (`has`, lock base from the first entrypoint, additional entrypoints as sorted lock suffixes) and family overlays in `internal/integration/renderer/source.go` (each entrypoint's block and skills; each distinct family once; `sql` becomes a family with identical output)
- [x] T009 [Infra] Update `--entrypoint` help in `internal/infra/server/cli/generate_command.go` and the `entrypoint` description in `internal/infra/server/mcp/generate_tool.go` to `entrypoint blocks, comma-separated (default api), e.g. api,worker`
- [x] T010 [Templates] `T/catalog.json`: `family: "sql"` on postgres/mysql, `family: "messaging"` on sqs; append `rabbitmq` (integration, family messaging, skills publishers.md, pkg-rabbitmq.md, mock-broker.md) and `worker` (entrypoint, requires api, skills consumers.md, jobs.md) after `http-client`
- [x] T011 [Build] `scripts/lockfiles/main.go`: entrypoints with `requires` become add-on atoms of every base of the required entrypoint (rewrite the `--entrypoint` arg), combinations include them, and combination verification runs in a bounded pool of `runtime.NumCPU()` goroutines
- [x] T012 Run `make sort-imports` and `make bdd-fast`; the golden scenario stays green and the catalog/entrypoint scenarios that only need the generator turn green

## Phase 3: User Story 1 — publish events through the port (P1)

**Goal**: `--with rabbitmq` publishes item events through `MessagePublisher[T]`; `sqs` uses the same port.
**Independent test**: gate row `--with rabbitmq` and `--with sqs,rabbitmq`; `generate_messaging.feature` file checks.

- [x] T013 [P] [US1] Move the shared item-event code from `T/blocks/sqs/` into the family overlay `T/blocks/messaging/` (domain enums `item_event_type.go.tmpl` + `itemeventtype/value.go.tmpl`, `application/usecase/publish_item_event.go.tmpl`, `integration/adapter/item_publisher.go.tmpl`, `integration/publisher/dto/{item_event,item_payload}.go.tmpl`) unchanged
- [x] T014 [US1] Create `T/blocks/messaging/internal/integration/message/message.go.tmpl` (`Message[T]`) and `T/blocks/messaging/internal/integration/adapter/message_publisher.go.tmpl` (`MessagePublisher[T]`)
- [x] T015 [US1] Rewrite `T/blocks/messaging/internal/integration/publisher/item_event.go.tmpl`: `NewItemPublisher(publishers ...adapter.MessagePublisher[dto.ItemEvent])` publishing `message.Message{Type: eventType.String(), Payload: dto.NewItemEvent(...)}` to each, `PUB-01500` on any error
- [x] T016 [US1] Create `T/blocks/messaging/internal/infra/dependency/messaging/hooks.go.tmpl` (`NameResolver`, `ContextToAttributes`; `AttributesToContext` guarded by `has "worker"`) and move `T/blocks/messaging/internal/infra/dependency/integration/item_publisher.go.tmpl` to pass `messaging.GetSqsItemEventsPublisher()` and/or `messaging.GetRabbitmqItemEventsPublisher()` per selection
- [x] T017 [P] [US1] `T/blocks/sqs/pkg/aws/sqs.go.tmpl`: `SendMessage(ctx, queueUrl, body any, attributes map[string]string)` and `SendMessageBatch(ctx, queueUrl, entries)` (chunks of 10); `T/blocks/sqs/test/integration/mock/sqs.go.tmpl` gains `SendMessageBatch` and records attributes
- [x] T018 [US1] Create `T/blocks/sqs/internal/integration/publisher/sqs.go.tmpl` (`NewSqsPublisher[T]`, `type` + attributes as message attributes) and `T/blocks/sqs/internal/infra/dependency/messaging/sqs_item_events.go.tmpl` (`GetSqsItemEventsPublisher`, queue URL through `NameResolver`); delete the old `T/blocks/sqs/internal/integration/publisher/item_event.go.tmpl` path
- [x] T019 [P] [US1] Create `T/blocks/rabbitmq/pkg/rabbitmq/connection.go.tmpl` (dial, reconnect with 1s→30s backoff, `Channel`, `Close`, `NotifyReconnect`), `topology.go.tmpl` (exchange/queue/retry/dlq declaration), `publisher.go.tmpl` (confirm-mode publish one/many with headers)
- [x] T020 [US1] Create `T/blocks/rabbitmq/internal/integration/publisher/rabbitmq.go.tmpl` (`NewRabbitmqPublisher[T]`), `T/blocks/rabbitmq/internal/infra/dependency/database/rabbitmq.go.tmpl` (`GetRabbitmq`, registers `"rabbitmq"` in `lifecycle.GetRegistry()`), `T/blocks/rabbitmq/internal/infra/dependency/messaging/rabbitmq_item_events.go.tmpl` (`Get/SetRabbitmqItemEventsPublisher`)
- [x] T021 [P] [US1] Create the in-memory broker `T/blocks/rabbitmq/test/integration/mock/broker.go.tmpl` (publisher side; destinations; unavailable mode) and steps `T/blocks/rabbitmq/test/integration/steps/{given_broker_steps_test,then_broker_steps_test}.go.tmpl` (publish, the following messages are published (via `PublishBatch`), received count, received type matching, broker unavailable)
- [x] T022 [US1] Create `T/blocks/rabbitmq/test/integration/features/items/items_messaging.feature.tmpl` (create/update/delete events, broker unavailable → 500 `PUB-01500` + item kept, batch publish step; with `sqs` too: both destinations receive)
- [x] T023 [US1] Wire properties (`Rabbitmq.Url`, `Messaging.ItemsEventsExchange`) in `T/base/internal/infra/properties/properties.go.tmpl`, `.env.example.tmpl`, `README.md.tmpl`, `docker-compose.yml.tmpl`, `Makefile.tmpl` (compose targets include rabbitmq), and the BDD bootstrap `T/base/test/integration/steps/step_definitions_test.go.tmpl` (broker fake, `SetRabbitmqItemEventsPublisher`, reset, step registration)
- [x] T024 [US1] Generate `--with rabbitmq`, `--with sqs`, `--with sqs,rabbitmq` into scratch dirs and run `go build ./... && make bdd` in each until green (after `make templates-gomod`, T050)

## Phase 4: User Story 2 — consume with the ack/retry/dead-letter contract (P1)

**Goal**: `--entrypoint api,worker --with rabbitmq` consumes `item.create` from `items.commands`.
**Independent test**: generated `items_consumer.feature`; gate row `--entrypoint api,worker --with rabbitmq,redis`.

- [x] T025 [P] [US2] Create `T/blocks/worker/pkg/errs/non_retryable_error.go.tmpl` (rendered only with rabbitmq) and `T/blocks/worker/test/unit/pkg/non_retryable_error_test.go.tmpl` (pkg unit test, unit-testing Rule 1)
- [x] T026 [US2] Create `T/blocks/worker/internal/integration/adapter/{message_consumer,item_consumer}.go.tmpl` and the controller `T/blocks/worker/internal/integration/entrypoint/consumer/item.go.tmpl` (type check `item.create`, validation `CON-02400`, unsupported `CON-01400`, 4xx → non-retryable, panic recovery)
- [x] T027 [P] [US2] Create `T/blocks/rabbitmq/pkg/rabbitmq/consumer.go.tmpl` (prefetch, concurrency, outcome Ack/Retry/DeadLetter, `x-retry-count`, retry via `<q>.retry`, re-declare and resume after reconnect, `Stop` waits for in-flight, status)
- [x] T028 [US2] Create `T/blocks/rabbitmq/internal/integration/entrypoint/consumer/rabbitmq.go.tmpl` (`NewRabbitmqConsumer[T]`, renders only with worker: decode, `AttributesToContext`, outcome mapping) and `T/blocks/rabbitmq/internal/infra/dependency/messaging/item_commands.go.tmpl` (`Get/SetItemCommandsConsumer`, worker only) plus `T/blocks/worker/internal/infra/dependency/entrypoint/item_consumer.go.tmpl` (rabbitmq only)
- [x] T029 [US2] Extend the broker fake with `NewBrokerConsumer[T]` (contract of `contracts/generated-messaging.md`, settle wait, deliveries per message, `<name>.dlq`) and steps (the consumer of Y fails N times; delivered N times; dead-lettered N messages; dead letter of type X; the consumer of Y loses its connection → status `reconnecting`)
- [x] T030 [US2] Create `T/blocks/worker/test/integration/features/items/items_consumer.feature.tmpl` (rendered with rabbitmq: ack + item listed + `item.created` on `items.events`; fails 2 times → 3 deliveries, one item; invalid payload → dlq; not JSON → dlq; fails 5 times → dlq after 4 deliveries; `item.archive` → dlq; attributes round trip)
- [x] T031 [US2] Properties `ITEMS_COMMANDS_*` in `T/base/internal/infra/properties/properties.go.tmpl` (+ env example, README) and bootstrap wiring (`SetItemCommandsConsumer`) in `T/base/test/integration/steps/step_definitions_test.go.tmpl`

## Phase 5: User Story 3 — run modes and health (P1)

**Goal**: `RUN_MODE` api|worker|all and `/health` reporting mode, consumers and jobs.
**Independent test**: generated `worker_modes.feature` run per mode.

- [x] T032 [US3] Create the worker runtime `T/blocks/worker/internal/infra/server/worker/{worker,status}.go.tmpl` (start consumers, register `"consumers"` into the lifecycle registry, `WorkerStatus`) and `T/blocks/worker/internal/infra/dependency/server/worker.go.tmpl` (`GetWorker`)
- [x] T033 [US3] `RunMode` property (`RUN_MODE`, default `all`, validated at start) in `T/base/internal/infra/properties/properties.go.tmpl`; mode-aware startup in `T/options/server/fiber/internal/infra/application.go.tmpl` and `T/options/server/gin/internal/infra/application.go.tmpl`; health-only routing in `T/options/server/{fiber,gin}/internal/infra/server/router/router.go.tmpl` and `T/options/server/{fiber,gin}/internal/infra/dependency/server/router.go.tmpl` (all guarded by `has "worker"`)
- [x] T034 [US3] `/health` with mode/consumers/jobs: `T/blocks/worker/internal/integration/adapter/worker_status.go.tmpl`, guarded changes in `T/blocks/api/internal/integration/entrypoint/controller/health.go.tmpl`, `T/blocks/api/internal/integration/entrypoint/dto/health.go.tmpl`, `T/blocks/api/internal/integration/adapter/health_controller.go.tmpl`, `T/blocks/api/internal/infra/dependency/entrypoint/health_controller.go.tmpl`, and both servers' `health_routes.go.tmpl` (status code from the DTO)
- [x] T035 [US3] Per-mode BDD: tag filter by `RUN_MODE` in `T/base/test/integration/steps/step_definitions_test.go.tmpl`; extra `RUN_MODE=api` / `RUN_MODE=worker` runs in `bdd` and `tests` of `T/base/Makefile.tmpl` (worker only)
- [x] T036 [US3] Create `T/blocks/worker/test/integration/features/worker/worker_modes.feature.tmpl` (`all` health; `all` with rabbitmq: the consumer loses its connection → `/health` 503 with `items.commands` `reconnecting`, restored by the scenario reset; `@run_mode_worker`: `/v1/items` 404, health worker, consumption with rabbitmq; `@run_mode_api`: health api, no consumers/jobs, no consumption with rabbitmq)
- [x] T037 [US3] Invalid `RUN_MODE` startup error: an untagged scenario in `worker_modes.feature.tmpl` with a generic step `starting the application with "RUN_MODE" set to "banana" should fail with "<text>"` (in `given_worker_steps_test.go.tmpl`) that sets the variable, calls `application.Start(ctx)` (which validates the mode before building anything and returns at once), restores the variable, and asserts `invalid RUN_MODE "banana": use api, worker or all`

## Phase 6: User Story 5 — selection from CLI and MCP (P1)

**Goal**: everything reachable from CLI and MCP with the contract in `contracts/cli-entrypoints.md`.
**Independent test**: initializr features from T002.

- [x] T038 [US5] Make every scenario of `generate_entrypoints.feature`, `catalog.feature`, `mcp_generate.feature` and the new `generate_selection.feature` rows green (generator from Phase 2 + payload from Phases 3–5); fix only the generator or payload, never the assertions

## Phase 7: User Story 4 — scheduled jobs with an optional lock (P2)

**Goal**: `count-items` cron job, lock with redis, fail-open/closed.
**Independent test**: generated `jobs.feature` (lock scenarios only with redis).

- [x] T039 [P] [US4] Create `T/blocks/worker/internal/integration/adapter/count_items_job.go.tmpl`, `T/blocks/worker/internal/integration/entrypoint/job/count_items.go.tmpl`, `T/blocks/worker/internal/infra/dependency/entrypoint/count_items_job.go.tmpl`
- [x] T040 [P] [US4] `PutIfAbsent` in `T/blocks/redis/pkg/redis/redis.go.tmpl` (guarded by `has "worker"`); `T/blocks/worker/internal/integration/adapter/job_lock.go.tmpl`, `T/blocks/worker/internal/integration/persistence/job_lock.go.tmpl`, `T/blocks/worker/internal/infra/dependency/integration/job_lock.go.tmpl` (all rendered only with redis)
- [x] T041 [US4] Create `T/blocks/worker/internal/infra/server/worker/scheduler.go.tmpl` (robfig/cron `ParseStandard`, `SkipIfStillRunning`, lock + policy, outcomes, `RunJob`, register `"jobs"` into the lifecycle registry; invalid schedule error names job and expression; schedules are parsed by `application.Start` before anything is built, right after the `RUN_MODE` check) and job properties `JOB_COUNT_ITEMS_*` in `T/base/internal/infra/properties/properties.go.tmpl` (+ env example, README)
- [x] T042 [US4] Steps `T/blocks/worker/test/integration/steps/{given_worker_steps_test,then_worker_steps_test}.go.tmpl` (the scheduled job X runs; the job lock X is held (redis); job X should be S via `/health`) and bootstrap env `JOB_COUNT_ITEMS_SCHEDULE=@every 8760h`
- [x] T043 [US4] Create `T/blocks/worker/test/integration/features/worker/jobs.feature.tmpl` (succeeded; invalid `JOB_COUNT_ITEMS_SCHEDULE` → the T037 start-failure step asserts `invalid schedule "not a cron" for job "count-items"`; with redis: held → skipped, cache unavailable fail-open → succeeded, fail-closed → skipped)

## Phase 8: User Story 6 — replaceable broker seams (P2)

- [x] T044 [US6] Add generate_messaging scenarios (from T002) asserting: `amqp091-go` imported only under `pkg/rabbitmq/**` (the integration port implementations and the getters use `pkg/rabbitmq` types); port getters return `adapter.MessagePublisher`/`adapter.MessageConsumer`; `Set…` hooks exist for rabbit publisher and consumer — make them green

## Phase 9: User Story 7 — hooks (P3)

- [x] T045 [US7] Ensure every name constructor call in `T/blocks/*/internal/infra/dependency/messaging/*.go.tmpl` passes through `NameResolver`, every publisher constructor receives `ContextToAttributes` and the consumer constructor `AttributesToContext`; the BDD fakes receive the same hooks; `generate_messaging.feature` asserts the hooks file content and usage

## Phase 10: Polish & cross-cutting

- [x] T046 [P] Skills: move `T/claude/skills/blocks/sqs/publishers.md` to `T/claude/skills/blocks/messaging/publishers.md` and rewrite it port-based; create `T/claude/skills/blocks/rabbitmq/{pkg-rabbitmq,mock-broker}.md`, `T/claude/skills/blocks/worker/{consumers,jobs}.md`; update `T/claude/skills/core/{architecture,dependency-injection,properties,bdd-testing}.md` (new folders, port getters as seams, hooks, run modes) in neutral terms — **as built**: core skills left untouched so the default output stays byte-identical; the run-mode, seam and shutdown-order guidance lives in the block skills (`publishers.md`, `consumers.md`, `jobs.md`), and `pkg/rabbitmq/consumer.go` renders only with the worker (dead code otherwise)
- [x] T047 [P] Generated `CLAUDE.md`: `T/claude/root/CLAUDE.md.tmpl` blocks table and layout lines for messaging/worker, guarded
- [x] T048 `make sync-skills`; `@skill_drift` green
- [x] T049 Neutral-name sweep over `T/blocks/{messaging,rabbitmq,worker}` and the new skills (no company/product names beyond imported modules)
- [x] T050 `make templates-gomod`; commit `T/modules/**` and `corrections.json`
- [x] T051 Golden: `make bdd TAG=@golden` passes without regenerating `test/integration/testdata/golden/*`
- [x] T052 `make validate`, `make bdd` (incl. `@gate`), `make gate-full` all green
- [x] T053 `/refactor-diff` until clean; rebase onto `origin/main` (modules conflict → take main + `make templates-gomod`; golden conflict → regenerate), push, PR, merge on green `validate` + `gate-full`, comment on #8

## Dependencies

- T001 → everything. T002 before any implementation (red first).
- Phase 2 (T003–T012) blocks every story.
- US1 (T013–T024) before US2 (consumer reuses envelope, broker fake, properties) and before US3's rabbitmq scenarios.
- US2 and US4 both need T032 (worker runtime) for starting; implement T032 first within US3 or before US2's gate run.
- US5 (T038) closes after US1–US3 payload exists. US6/US7 are assertions over US1–US2 code.
- T050 (lockfiles) before any generated-repo gate run (T024 and later).

## Parallel examples

- After T012: T013, T017, T019, T021 in parallel (different files).
- US2: T025 and T027 in parallel.
- US4: T039 and T040 in parallel.
- Polish: T046 and T047 in parallel.

## Implementation strategy

MVP = Phase 2 + US1 (`--with rabbitmq` publishing, sqs on the port). Then US2 + US3 (worker with consumers and
modes), US5 closure, US4 (jobs), US6/US7 assertions, polish. Each phase ends with `make sort-imports` (initializr Go)
and the affected generated repos built and tested.
