# Implementation Plan: Messaging — ports, a RabbitMQ block, and a worker entrypoint

**Branch**: `init-012` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-012-messaging-worker/spec.md`

## Summary

initializr learns two things: **combinable entrypoints** (`--entrypoint api,worker`, one comma-separated string end to
end) with a catalog-declared `requires`, and **block families** (one shared overlay rendered once for several blocks:
`sql` for postgres/mysql, already hard-coded, and the new `messaging` for sqs/rabbitmq). The lockfile tooling treats an
additional entrypoint as an add-on atom (`api.auth-jwt.server-fiber+worker`) and verifies every combination in
parallel.

Generated repos gain, only when selected:

- the `messaging` family overlay (any broker): `Message[T]` envelope (`internal/integration/message`), the publisher
  port `adapter.MessagePublisher[T]`, the item-event publisher (moved from the `sqs` block) that fans out to every
  selected broker through the port, and the infra hooks file;
- `sqs` on the port: `publisher.NewSqsPublisher[T]` over `pkg/aws` (single + batch, attributes);
- the `rabbitmq` block: `pkg/rabbitmq` (connection + reconnect, topology, confirm publishing, consumer with prefetch,
  concurrency, retry queue + `x-retry-count`, DLQ, graceful stop), the rabbit publisher port implementation in
  `internal/integration/publisher`, the connection getter, the port getters with `Set…` hooks, the in-memory broker
  fake, generic broker steps and the `items_messaging.feature`;
- the `worker` entrypoint (requires `api`): `RUN_MODE`, the worker runtime (`internal/infra/server/worker`: consumers,
  cron scheduler, status), the `count-items` job controller, the job lock (with `redis`), the item consumer controller
  and the rabbit consumer port implementation (with `rabbitmq`), `/health` reporting mode/consumers/jobs, per-mode BDD
  runs, `consumers.md` and `jobs.md` skills.

The default output is untouched (golden unchanged).

## Technical Context

**Language/Version**: Go 1.26 (initializr and generated repos).

**Primary Dependencies**: initializr: none new. Generated: `github.com/rabbitmq/amqp091-go` v1.17.0 (rabbitmq block),
`github.com/robfig/cron/v3` v3.0.1 (worker), existing `aws-sdk-go-v2/service/sqs`, `go-redis/v9` + `miniredis`.

**Storage**: N/A for initializr. Generated: Redis keys `<service>:jobs:lock:<job>` for the job lock.

**Testing**: initializr Godog suite (`make bdd-fast`, `make bdd` → `@gate`, `make gate-full` → `@gate_full`).
Generated repos: their Godog suite (default mode + one process per `@run_mode_*` tag when `worker`), `make unit`.

**Target Platform**: generated services in Linux containers / macOS dev.

**Project Type**: CLI code generator (templates under `templates/go/`) plus its domain/renderer.

**Performance Goals**: N/A at runtime; `make templates-gomod` must stay practical: combination verification runs in
parallel (`runtime.NumCPU()` workers).

**Constraints**: epic #4 (architecture unchanged, one construction point per client returning standard types or
ports, neutral naming, in-memory BDD, no plugin systems/reflection), constitution I–VI, INIT-013 lifecycle API.

**Scale/Scope**: 2 new blocks, 1 family overlay, ~45 template files, 5 skills, ~8 initializr Go files, 6 initializr
feature files.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI** — `--entrypoint` keeps its type (string), errors keep the structured contract (field
  `entrypoint`, exit code of validation errors), MCP `new` schema unchanged in shape; no network/container needed.
- [x] **II. Green on arrival** — new gate rows: `@gate` gets `--with rabbitmq` and `--entrypoint api,worker --with
  rabbitmq,redis`; `@gate_full` gets `--entrypoint api,worker`, `--with sqs,rabbitmq`, `--server gin --entrypoint
  api,worker --with postgres,rabbitmq,redis`, `--auth none --entrypoint api,worker --with mysql,sqs,rabbitmq`. Each row
  runs build, `make validate`, `make bdd`, `make unit` and the `go mod tidy` no-op.
- [x] **III. Architecture skills** — every file below is placed per `architecture.md`; new folders
  (`internal/integration/message`, `internal/integration/entrypoint/consumer`, `internal/integration/entrypoint/job`,
  `internal/infra/dependency/messaging`, `internal/infra/server/worker`) are added to the skill's tree. No
  `internal/infra/adapter`. Work is planned block by block.
- [x] **IV. BDD-first** — initializr features listed below are written red first; generated features ship with each
  block; only outermost boundaries are faked (broker at the port, SQS client, Redis via miniredis, clock);
  `pkg/rabbitmq` has no unit test because it needs a live broker — it is excluded from generated coverage like every
  `pkg/` (coverage is `-coverpkg=./internal/...`).
- [x] **V. Only what was selected** — every new file sits in `blocks/rabbitmq`, `blocks/worker` or the `messaging`
  family overlay, or renders empty without its block (`has` guards); skills likewise; drift check kept via
  `make sync-skills`.
- [x] **VI. No secrets** — only local-development defaults (`amqp://guest:guest@localhost:5672/`) like the existing
  database defaults.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-012-messaging-worker/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── cli-entrypoints.md
│   └── generated-messaging.md
├── checklists/
│   ├── requirements.md
│   └── messaging.md
└── tasks.md
```

### Source Code (repository root)

Grouped by block (CLAUDE.md table; template paths route as the generated repo's path).

```text
templates/go/catalog.json                                         [Templates] worker (requires api), rabbitmq,
                                                                              family sql|messaging on db/broker blocks

internal/domain/entity/block.go                                   [Domain]  Requires, Family
internal/domain/entity/generation_request.go                      [Domain]  Entrypoints []string, normalize/validate
internal/domain/entity/generation_plan.go                         [Domain]  result entrypoint = joined string
internal/integration/persistence/model/block.go                   [Integration·Out] requires, family
internal/integration/entrypoint/dto/block.go                      [Integration·In]  requires (omitempty)
internal/integration/renderer/{render_context,source}.go          [Integration·Out] entrypoints, families, lock add-ons
internal/infra/server/cli/generate_command.go                     [Infra]   --entrypoint help text
internal/infra/server/mcp/generate_tool.go                        [Infra]   entrypoint description
scripts/lockfiles/main.go                                         [Build]   add-on entrypoint atoms, parallel verify

templates/go/blocks/messaging/                                    family overlay (sqs | rabbitmq)
├── internal/integration/message/message.go.tmpl                  [Integration] Message[T]
├── internal/integration/adapter/message_publisher.go.tmpl        [Integration] MessagePublisher[T] port
├── internal/integration/adapter/item_publisher.go.tmpl           [Integration] moved from blocks/sqs
├── internal/integration/publisher/item_event.go.tmpl             [Integration·Out] moved; fan-out over ports
├── internal/integration/publisher/dto/item_event.go.tmpl         moved (unchanged)
├── internal/integration/publisher/dto/item_payload.go.tmpl       moved (unchanged)
├── internal/application/usecase/publish_item_event.go.tmpl       [Application] moved (unchanged)
├── internal/domain/enums/item_event_type.go.tmpl (+ value.go)    [Domain] moved (unchanged)
├── internal/infra/dependency/integration/item_publisher.go.tmpl  [Infra] moved; passes every selected port
└── internal/infra/dependency/messaging/hooks.go.tmpl             [Infra] NameResolver, ContextToAttributes,
                                                                          AttributesToContext (worker+rabbitmq)
templates/go/claude/skills/blocks/messaging/publishers.md         moved from blocks/sqs, port-based

templates/go/blocks/sqs/
├── internal/integration/publisher/sqs.go.tmpl                    NEW NewSqsPublisher[T] → MessagePublisher[T]
├── internal/infra/dependency/messaging/sqs_item_events.go.tmpl   NEW GetSqsItemEventsPublisher() (port)
├── pkg/aws/sqs.go.tmpl                                           SendMessage with attributes + SendMessageBatch
├── test/integration/mock/sqs.go.tmpl                             + SendMessageBatch, attributes recorded
└── (features/steps unchanged; enums/usecase/dto/publisher/adapter moved to the family)

templates/go/blocks/rabbitmq/
├── pkg/rabbitmq/{connection,topology,publisher,consumer}.go.tmpl [Packages] amqp091 mechanics
├── internal/integration/publisher/rabbitmq.go.tmpl               NewRabbitmqPublisher[T] → MessagePublisher[T]
├── internal/integration/entrypoint/consumer/rabbitmq.go.tmpl     NewRabbitmqConsumer[T] → MessageConsumer[T]
│                                                                 (renders only with worker)
├── internal/infra/dependency/database/rabbitmq.go.tmpl           GetRabbitmq() rabbitmq.Connection (registers closer)
├── internal/infra/dependency/messaging/rabbitmq_item_events.go.tmpl  Get/SetRabbitmqItemEventsPublisher (port)
├── internal/infra/dependency/messaging/item_commands.go.tmpl     Get/SetItemCommandsConsumer (port; worker only)
├── test/integration/mock/broker.go.tmpl                          in-memory broker implementing both ports
├── test/integration/steps/given_broker_steps_test.go.tmpl        publish / fail N times / broker unavailable
├── test/integration/steps/then_broker_steps_test.go.tmpl         received / count / dead-lettered / deliveries
└── test/integration/features/items/items_messaging.feature.tmpl  item events on items.events (+ fan-out with sqs)
templates/go/claude/skills/blocks/rabbitmq/{pkg-rabbitmq,mock-broker}.md

templates/go/blocks/worker/
├── internal/integration/adapter/message_consumer.go.tmpl         MessageConsumer[T] port (with rabbitmq)
├── internal/integration/adapter/item_consumer.go.tmpl            ItemConsumer (with rabbitmq)
├── internal/integration/entrypoint/consumer/item.go.tmpl         Create(ctx, Message[dto.CreateItem]) (with rabbitmq)
├── internal/integration/adapter/count_items_job.go.tmpl          CountItemsJob
├── internal/integration/entrypoint/job/count_items.go.tmpl       Run(ctx) → ListItemsService
├── internal/integration/adapter/job_lock.go.tmpl                 JobLock (with redis)
├── internal/integration/persistence/job_lock.go.tmpl             SET NX via pkg/redis (with redis)
├── internal/integration/adapter/worker_status.go.tmpl            WorkerStatus (for /health)
├── internal/infra/dependency/entrypoint/{item_consumer,count_items_job}.go.tmpl
├── internal/infra/dependency/integration/job_lock.go.tmpl        (with redis)
├── internal/infra/server/worker/{worker,scheduler,status}.go.tmpl  runtime; registers into lifecycle
├── internal/infra/dependency/server/worker.go.tmpl               GetWorker()
├── pkg/errs/non_retryable_error.go.tmpl                          NonRetryableError / IsNonRetryable (with rabbitmq)
├── test/integration/steps/{given,then}_worker_steps_test.go.tmpl run job / job status / run mode
├── test/integration/features/worker/{worker_modes,jobs}.feature.tmpl
└── test/integration/features/items/items_consumer.feature.tmpl   (with rabbitmq)
templates/go/claude/skills/blocks/worker/{consumers,jobs}.md

templates/go/base/ (guarded by has "worker" / has "rabbitmq" / family)
├── internal/infra/properties/properties.go.tmpl                  RunMode, Rabbitmq, Messaging, Jobs
├── test/integration/steps/step_definitions_test.go.tmpl          broker fake, run-mode tag filter, job env
├── pkg/redis (blocks/redis)/redis.go.tmpl                        + PutIfAbsent (with worker)
├── Makefile.tmpl, .env.example.tmpl, README.md.tmpl, docker-compose.yml.tmpl
templates/go/blocks/api/ (guarded)
├── internal/integration/entrypoint/{controller/health,dto/health}.go.tmpl  mode/consumers/jobs
├── internal/infra/dependency/entrypoint/health_controller.go.tmpl
templates/go/options/server/{fiber,gin}/ (guarded)
├── internal/infra/application.go.tmpl                            RUN_MODE; start worker; register into lifecycle
├── internal/infra/dependency/server/router.go.tmpl               health-only router in worker mode
└── internal/infra/server/router/router.go.tmpl                   Route(servesApi)
templates/go/claude/skills/core/{architecture,dependency-injection,properties,bdd-testing}.md, root/CLAUDE.md.tmpl
.claude/skills/                                                   make sync-skills

test/integration/features/generate/generate_entrypoints.feature   NEW (normalize, requires, errors, result)
test/integration/features/generate/generate_messaging.feature     NEW (files per selection, family overlay, ports,
                                                                  hooks, getters, neutral names, no worker leaks)
test/integration/features/generate/generate_selection.feature     + rabbitmq/worker rows
test/integration/features/catalog/catalog.feature                 13 blocks, worker requires api, rabbitmq
test/integration/features/mcp/mcp_generate.feature                + api,worker via MCP
test/integration/features/gate/generated_repo_gate.feature        + rows (see II)
templates/go/modules/**                                           make templates-gomod
```

**Structure Decision**: Generator changes stay in the existing layers (domain request + catalog entity, renderer,
model/DTO, CLI/MCP help). Everything else is template payload split into the `messaging` family overlay and the
`rabbitmq` and `worker` blocks so selection decides presence. Block order: Domain → Integration·In → Integration·Out
(renderer) → Infra → Build (lockfiles) → Templates (inner generated layers first) → Tests/skills → lockfiles → gate.

## Design

### Generator

- **Catalog**: `worker` `{kind: entrypoint, status: available, requires: ["api"], options: [], skills:
  ["consumers.md", "jobs.md"]}`, `rabbitmq` `{kind: integration, family: "messaging", skills: ["publishers.md",
  "pkg-rabbitmq.md", "mock-broker.md"]}`; `sqs` gains `family: "messaging"`; `postgres`/`mysql` gain `family: "sql"`.
  New blocks are appended after `http-client` (before the planned ones) so existing indexes used by tests hold for
  indexes 0–5.
- **Request**: `Entrypoint string` stays in the DTO; the entity gets `Entrypoints []string` filled by `Normalize` from
  the comma-separated value (trim, lowercase, drop empties, dedupe, default `[api]`), sorted by catalog order in
  `Validate`/`ResolveOptions` (the language is known there) and `Entrypoint` is rewritten to `strings.Join(..., ",")`.
  Validation runs `validateBlock(..., entrypoint=true)` per id, then `requires` (`entrypoint "worker" needs "api": use
  --entrypoint api,worker`). `selectedBlocks` includes every entrypoint. `has` checks `Entrypoints`.
- **Renderer**: sources overlay `blocks/<e>` and `claude/skills/blocks/<e>` for each entrypoint, then per family
  (distinct, in catalog order of first member) `blocks/<family>` and `claude/skills/blocks/<family>`; the `sql` overlay
  becomes the `sql` family (same files, same order → default output unchanged). Lock base = first entrypoint + its
  non-instance options; lock suffixes = instance atoms + other integrations + additional entrypoints, sorted.
- **Lockfiles script**: catalog entrypoints with `requires` become add-on atoms for every base atom of the required
  entrypoint (`args` rewrite `--entrypoint api` → `--entrypoint api,worker`); combinations enumerate subsets of all
  add-on atoms (integrations + add-on entrypoints) and are verified by a bounded worker pool.

### Generated: ports and contract

See [contracts/generated-messaging.md](contracts/generated-messaging.md). Key points:

- `message.Message[T]` and `adapter.MessagePublisher[T]` (`Publish`, `PublishBatch`).
- `adapter.MessageConsumer[T]`: `Start(ctx, handler) error` (non-blocking), `Stop(ctx) error` (stop intake, wait for
  in-flight), `Status() string`.
- Result contract enforced by the port implementation: decode error, `errs.IsNonRetryable(err)` → dead letter;
  other error or panic → retry until `MaxRetries`, then dead letter; `nil` → ack. The item consumer controller wraps
  4xx `errs.BaseError`s (validation, not found) and unsupported types with `errs.NonRetryableError`.
- Hooks (`internal/infra/dependency/messaging/hooks.go`) are passed into each port constructor by the getters.

### Generated: worker runtime

- `properties.Application.RunMode` from `RUN_MODE` (default `all`), validated at `Start`.
- `application.Start(ctx)`: build router (`servesApi = mode != worker`), register server in lifecycle (INIT-013), and
  if `mode != api` call `server.GetWorker().Start(ctx)`, which starts each consumer port with its controller, builds the
  cron scheduler (`cron.WithChain(cron.SkipIfStillRunning)`), registers `consumers` and `jobs` closers into
  `lifecycle.GetRegistry()` after the clients (built earlier by the getters), so shutdown order is server → jobs →
  consumers → clients.
- `worker.RunJob(ctx, name) error` runs a job immediately through the same lock/policy path (used by BDD).
- `/health`: `WorkerStatus` adapter implemented by the worker runtime; `dto.Health` gains `mode`, `consumers`, `jobs`
  only when `worker` is selected.

### Generated: BDD

- In-memory broker (`mock.Broker`): named destinations; `mock.NewBrokerPublisher[T](b, name, ctxToAttrs)` and
  `mock.NewBrokerConsumer[T](b, name, maxRetries, attrsToCtx)` implement the ports with the same contract;
  deliveries are synchronous per publish on a goroutine with a settle wait so steps can assert right after publishing.
  Records per destination: received messages, deliveries per message, dead letters (`<name>.dlq`).
- Steps (generic): `a message of type "X" with payload … is published to "Y"`; `"Y" should have received N messages`;
  `"Y" should have received a message of type "X" matching …` (JSON subset); `the consumer of "Y" fails N times`;
  `the message on "Y" should have been delivered N times`; `"Y" should have dead-lettered N messages`; `the broker is
  unavailable`; `the scheduled job "X" runs`; `the health job "X" should be "S"` (via `/health` steps reuse);
  `the job lock "X" is held`.
- Run modes: bootstrap appends `&& ~@run_mode_api && ~@run_mode_worker` when `RUN_MODE` is unset and replaces the tag
  filter with `@run_mode_<mode>` when set; `make bdd` and `make tests` run the extra processes.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| Block family overlays (generalizing the hard-coded `sql`) | `--with sqs,rabbitmq` must render the shared item-event publisher once | Duplicating files per block collides ("two templates produce the same file"); hard-coding a second special case repeats the `sql` hack |
| Parallel combination verification in `scripts/lockfiles` | add-on atoms take combinations from 508 to 2044 `go mod tidy` runs | Sequential run becomes impractically slow for every template change |
