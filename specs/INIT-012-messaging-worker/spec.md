# Feature Specification: Messaging — ports, a RabbitMQ block, and a worker entrypoint

**Feature Branch**: `init-012`

**Created**: 2026-12-02

**Status**: Draft

**Input**: GitHub issue #8 (INIT-012 "Messaging: ports, a RabbitMQ block, and a worker entrypoint"), part of epic #4.
Library-neutral messaging ports (envelope, publisher, consumer controller shape, ack/retry/dead-letter contract), two
generic infra hooks (name resolution, attributes ↔ context), a `rabbitmq` block implementing the ports, the `sqs`
block moved onto the same publisher port, and a combinable `worker` entrypoint running consumers and scheduled jobs
next to HTTP in one binary according to `RUN_MODE`.

## Clarifications

### Session 2026-12-02 (decided by the task owner before the spec)

- Q: Can `worker` be generated on its own? → A: No. `worker` is combinable with `api` only
  (`--entrypoint api,worker`); `--entrypoint worker` alone is rejected with a hint. `RUN_MODE` picks what runs; in
  `worker` mode the HTTP server serves only `/health`, and `/health` reports the mode, consumers and jobs.
- Q: What happens when `sqs` and `rabbitmq` are both selected? → A: Both implement the same publisher port and item
  events fan out to every selected broker; a failure on any of them answers `PUB-01500`. The `sqs` block moves onto
  the port: the SQS body stays the payload JSON, the message type and attributes go into SQS message attributes, and
  the existing `sqs` scenarios keep passing unchanged.
- Q: Wire format of combined entrypoints? → A: The single `entrypoint` string, comma-separated, everywhere: the CLI
  flag `--entrypoint api,worker`, the MCP `new` tool `"entrypoint": "api,worker"`, and the JSON result
  `"entrypoint": "api,worker"`. The default stays `"api"`.
- Q: Google Pub/Sub as a second implementation? → A: Skipped (optional in the issue). Out of scope here.
- Settled with the task owner: cron expressions are parsed by `robfig/cron/v3`; connection, topology, reconnect,
  retry and dead-letter mechanics live in `pkg/rabbitmq`; the port implementations live in the integration layer
  (publisher implementations in `internal/integration/publisher`, the consumer adapter next to the consumer
  controllers in `internal/integration/entrypoint/consumer`); infra only constructs and wires (getters return the
  ports; infra server code starts consumers and jobs). There is no `internal/infra/adapter`.
- Settled with the task owner: the examples are an `item.create` consumer on `items.commands` that calls the
  create-item service, item events (`item.created`, `item.updated`, `item.deleted`) published to `items.events`, and
  a `count-items` scheduled job.

### Session 2026-12-02 (speckit-clarify — settled from code and defaults, no question needed)

- Q: How are batches sent? → A: SQS `PublishBatch` sends in chunks of 10 (the `SendMessageBatch` limit) and fails if
  any entry fails; RabbitMQ `PublishBatch` publishes every message on one channel in confirm mode and waits for all
  confirms. `Publish` on RabbitMQ also waits for its confirm, so a returned `nil` means the broker has the message.
- Q: What does a consumer do with a message type it does not handle? → A: Non-retryable → dead letter
  (`unsupported message type "<type>"`), so a misrouted message never loops.
- Q: How does reconnect behave and what does readiness say meanwhile? → A: Exponential backoff from 1s doubling to a
  30s cap, forever until stop; the consumer state is `reconnecting` and `/health` answers 503 in `worker`/`all` modes
  (an orchestrator stops routing to a worker that cannot consume). `api` mode never reports consumers.
- Q: Ordering guarantees? → A: None beyond the broker's; delivery is at-least-once and consumers are idempotent by
  documentation (the `consumers.md` skill says so).
- Q: How are the non-default run modes tested in the generated suite, given the app is started once per test
  process? → A: The generated `make bdd`/`make tests` run the suite once with the default mode and once per
  `@run_mode_<mode>` tag with `RUN_MODE=<mode>` set; the suite bootstrap selects scenarios by the `RUN_MODE` it runs
  under. Present only when `worker` is selected.

## User Scenarios & Testing *(mandatory)*

The "users" are teams generating a Go service with initializr (humans or AI agents driving the CLI or the MCP
server), and the teams that later replace how a broker client is built with their own platform library.

### User Story 1 - Publish events through a library-neutral port (Priority: P1)

A team generates a service with `--with rabbitmq`. Every item change (create, update, delete) publishes an item event
to the `items.events` exchange through a publisher port that knows nothing about the broker library. The generated
BDD suite proves it with an in-memory broker and no container.

**Why this priority**: Publishing is the smallest useful slice of messaging and the base of every other story.

**Independent Test**: Generate `--with rabbitmq`; the generated repo builds and its own `make validate` and `make bdd`
pass, including a feature that creates, updates and deletes an item and asserts the three events on `items.events`
through the in-memory broker.

**Acceptance Scenarios**:

1. **Given** a repo generated `--with rabbitmq`, **When** an item is created over HTTP, **Then** `items.events`
   receives one message of type `item.created` whose payload carries the item's id and name.
2. **Given** the same repo, **When** the item is updated and deleted, **Then** `items.events` receives `item.updated`
   and `item.deleted` in that order.
3. **Given** the broker is unavailable, **When** an item is created, **Then** the request answers 500 with
   `PUB-01500` and the item stays stored (same contract as the existing `sqs` block).
4. **Given** the generated code, **When** I read the item publisher, **Then** it depends only on the publisher port
   and the message envelope, never on the broker library.

---

### User Story 2 - Consume messages with an explicit ack/retry/dead-letter contract (Priority: P1)

A team generates `--entrypoint api,worker --with rabbitmq`. A consumer controller receives `item.create` messages on
`items.commands` and calls the same create-item service the HTTP controller calls. The result of the controller
decides the fate of the message: success acknowledges it, an error retries it, a non-retryable error sends it
straight to the dead-letter destination, and a message that keeps failing goes to the dead-letter destination once
its retries are exhausted.

**Why this priority**: Consumption is the core of the worker; the contract is what every later consumer relies on.

**Independent Test**: The generated BDD suite publishes messages to `items.commands` through the in-memory broker
and observes the item store, `items.events`, the retry count and `items.commands.dlq`.

**Acceptance Scenarios**:

1. **Given** the worker is running, **When** a message of type `item.create` with payload `{"name": "Queued"}` is
   published to `items.commands`, **Then** the message is acknowledged, the item is listed by `GET /v1/items`, and
   `items.events` receives `item.created`.
2. **Given** the consumer of `items.commands` fails 2 times, **When** a valid `item.create` message is published,
   **Then** it is delivered 3 times, acknowledged on the third, and the item is created exactly once.
3. **Given** a message whose payload fails validation (no `name`), **When** it is published, **Then** it is not
   retried and `items.commands.dlq` receives it.
4. **Given** a message whose payload is not valid JSON for the expected shape, **When** it is published, **Then** it
   goes straight to `items.commands.dlq`.
5. **Given** the consumer of `items.commands` fails more times than the configured maximum retries (default 3),
   **When** a message is published, **Then** after 1 delivery + 3 retries it lands in `items.commands.dlq`.
6. **Given** a message of type `item.archive` (not handled), **When** it is published to `items.commands`, **Then** it
   goes straight to `items.commands.dlq`.

---

### User Story 3 - One binary, three run modes, honest health (Priority: P1)

The same generated binary runs HTTP, consumers and scheduled jobs according to `RUN_MODE`: `api` (HTTP only),
`worker` (consumers and jobs; HTTP serves only `/health`), `all` (everything; the default). `/health` reports the mode,
each consumer's state and each job's last outcome, and answers 503 when a consumer that should run is not running.

**Why this priority**: Without the mode switch a team cannot scale API and worker independently from one image.

**Independent Test**: The generated BDD suite runs once per mode (the default run is `all`; the `@run_mode_api` and
`@run_mode_worker` scenarios run in their own process with that mode), asserting which routes exist, what `/health`
reports and whether consumers process messages.

**Acceptance Scenarios**:

1. **Given** `RUN_MODE` unset, **When** `/health` is called, **Then** it answers 200 with `"mode": "all"`, the
   consumer `items.commands` as `running` and the job `count-items` listed.
2. **Given** `RUN_MODE=worker`, **When** `GET /v1/items` is called, **Then** it answers 404, while `/health` answers
   200 with `"mode": "worker"` and published `item.create` messages are still consumed.
3. **Given** `RUN_MODE=api`, **When** `/health` is called, **Then** it reports `"mode": "api"` with no consumers and no
   jobs, and a message published to `items.commands` is not consumed.
4. **Given** `RUN_MODE=banana`, **When** the service starts, **Then** startup fails with an error naming the allowed
   values `api`, `worker`, `all`.

---

### User Story 4 - Scheduled jobs with an optional single-run lock (Priority: P2)

A team generates `--entrypoint api,worker`. A `count-items` job runs on a cron schedule from properties and calls the
list-items service. When `redis` is also selected, each run first takes a lock (`SET NX` with a TTL) so only one
replica runs it; when the lock store is unreachable the job's `fail-open` (run anyway, the default) or `fail-closed`
(skip) setting decides.

**Why this priority**: Jobs are part of the worker, but most teams need consumers first.

**Independent Test**: The generated BDD suite triggers the job by name and reads its outcome on `/health`; with
`redis` it holds the lock from another "replica" and breaks the lock store.

**Acceptance Scenarios**:

1. **Given** the worker runs, **When** the job `count-items` runs, **Then** `/health` reports it as `succeeded`.
2. **Given** `redis` is selected and the lock for `count-items` is already held, **When** the job runs, **Then** it is
   reported as `skipped`.
3. **Given** `redis` is selected and the cache is unavailable, **When** the job runs with the default `fail-open`,
   **Then** it runs and is reported `succeeded`; with `JOB_COUNT_ITEMS_ON_LOCK_ERROR=fail-closed` it is reported
   `skipped`.
4. **Given** no `redis`, **When** the job runs, **Then** it runs without any lock.
5. **Given** an invalid cron expression in `JOB_COUNT_ITEMS_SCHEDULE`, **When** the service starts in `worker` or
   `all` mode, **Then** startup fails with an error naming the job and the expression.

---

### User Story 5 - Select the worker and the broker from the CLI and the MCP tool (Priority: P1)

A human or an agent runs `initializr new go --entrypoint api,worker --with rabbitmq` (or the MCP `new` tool with
`"entrypoint": "api,worker"`). The catalog lists `worker` (entrypoint) and `rabbitmq` (integration) as available, and
states that `worker` needs `api`. Invalid combinations fail with the existing structured error contract.

**Why this priority**: It is the only way to reach every other story.

**Independent Test**: initializr's own BDD suite runs the CLI and MCP with these selections, checks the files, the
JSON result, the catalog and the errors.

**Acceptance Scenarios**:

1. **Given** `--entrypoint api,worker`, **When** generation runs, **Then** the JSON result has
   `"entrypoint": "api,worker"` and the repo contains the worker runtime, the job and its skills.
2. **Given** `--entrypoint worker,api` or `--entrypoint " API , worker "`, **When** generation runs, **Then** it is
   normalized to `api,worker`.
3. **Given** `--entrypoint worker`, **When** generation runs, **Then** it fails as a validation error on field
   `entrypoint` with a message telling to use `--entrypoint api,worker`.
4. **Given** `--entrypoint api,redis` or `--entrypoint api,lambda`, **When** generation runs, **Then** it fails on field
   `entrypoint` (not an entrypoint / planned) exactly like a single invalid entrypoint does today.
5. **Given** `initializr catalog`, **When** I read the blocks, **Then** `worker` is an available entrypoint requiring
   `api`, and `rabbitmq` an available integration.
6. **Given** the MCP `new` tool with `"entrypoint": "api,worker"` and `"with": ["rabbitmq"]`, **When** it is called,
   **Then** the result equals the CLI's.

---

### User Story 6 - Replace the broker client without touching anything else (Priority: P2)

A team with its own broker library edits only the bodies of the dependency getters that return the publisher and
consumer ports (and the connection getter) and returns their own implementation. Domain, application, controllers,
DTOs, publishers' business code and BDD steps do not change, and the BDD suite stays green because it injects the
in-memory broker through the same getters' test hooks.

**Why this priority**: It is the epic's goal, but it needs stories 1–3 first.

**Independent Test**: In a generated repo, the getters return the ports; the BDD suite injects the fake through their
`Set…` hooks; no file outside `internal/infra/dependency/**` constructs a broker client.

**Acceptance Scenarios**:

1. **Given** a repo `--entrypoint api,worker --with rabbitmq`, **When** I grep for the broker library import, **Then**
   it appears only under `pkg/rabbitmq` (integration and infra code use `pkg/rabbitmq` types only).
2. **Given** the same repo, **When** I read the publisher and consumer getters, **Then** each returns the port
   interface and has a `Set…` test hook.

---

### User Story 7 - Carry request-scoped values and environment names through messages (Priority: P3)

A team needs per-environment names (e.g. a suffix for preview deployments) and needs request-scoped values (tenant
id, routing exceptions; later trace context) to travel with messages. Generated repos ship three infra hooks, no-ops
by default: a name resolver applied to every exchange/queue/queue-URL name at construction, a context-to-attributes
function applied on publish, and an attributes-to-context function applied on consume.

**Why this priority**: Not needed for a working service; needed for adoption by platform teams and by the `otel` task.

**Independent Test**: The hooks exist in one infra file, every construction of a named destination passes through the
name resolver, every publish passes through context-to-attributes and every consume through attributes-to-context;
the generated BDD proves attributes on a published message reach the consumer's context round trip using the
in-memory broker (the default hooks are identity/no-op, so the suite asserts the default behaviour).

**Acceptance Scenarios**:

1. **Given** a generated repo with a broker, **When** I read `internal/infra/dependency/messaging/hooks.go`, **Then** it
   holds `NameResolver`, `ContextToAttributes` and (with a consumer) `AttributesToContext`, each a no-op by default.
2. **Given** a message published with attributes, **When** the consumer receives it, **Then** the attributes are on the
   delivered message unchanged.

---

### Edge Cases

- `--entrypoint api,api` → deduplicated to `api` (same as duplicates in `--with` today).
- `--entrypoint ""` → defaults to `api` as today; `--entrypoint ","` → treated as empty → `api`.
- `--entrypoint api,worker` with neither `rabbitmq` nor `redis` → worker with the job only, no consumers, no lock.
- `--with rabbitmq` without `worker` → publisher only; no consumer code, no worker runtime, no `RUN_MODE`.
- `--with sqs,rabbitmq` → item events go to both, SQS first then RabbitMQ; any failure answers `PUB-01500`; an event
  already accepted by the other broker is not retracted (at-least-once, no distributed transaction).
- Publishing while the broker connection is down → the publish fails immediately (`PUB-01500`); nothing is buffered.
- Worker-only options do not exist; `--server`/`--auth` still belong to `api`.
- A consumer controller panics → treated like a returned error (retry), recovered, logged.
- A message whose type the consumer does not handle → non-retryable → `items.commands.dlq`.
- Shutdown while a message or job is in flight → intake stops first, the in-flight work finishes (bounded by
  `SHUTDOWN_TIMEOUT`), then clients close (INIT-013 lifecycle order).
- Broker connection drops → the consumer reconnects with backoff and `/health` reports the consumer `reconnecting`
  (503) until it is back (the in-memory broker can simulate a lost connection, so the generated suite proves the 503).
- The default `initializr new go` output is byte-identical to before (golden test).

## Requirements *(mandatory)*

### Functional Requirements

**initializr (generator)**

- **FR-001**: The catalog MUST list `worker` as an available entrypoint that requires `api`, and `rabbitmq` as an
  available integration. Block entries MAY carry a `requires` list (shown in `catalog` output and the MCP catalog).
- **FR-002**: The `entrypoint` input (CLI flag, MCP `new` argument, request DTO) MUST accept a comma-separated list.
  It MUST be trimmed, lowercased, deduplicated and ordered by catalog order; empty → `api`. The JSON result's
  `entrypoint` MUST be the normalized comma-joined string.
- **FR-003**: Validation MUST reject, on field `entrypoint`: unknown blocks, non-entrypoints, planned entrypoints
  (existing messages, one per offending id), and an entrypoint whose required block is not selected
  (`entrypoint "worker" needs "api": use --entrypoint api,worker`).
- **FR-004**: The renderer MUST overlay every selected entrypoint's block and skills, and `has "worker"` MUST be true
  when `worker` is selected.
- **FR-005**: Lockfiles MUST stay per atom: the first entrypoint plus its options is the base; each additional
  entrypoint is an add-on atom like an integration (`api.auth-jwt.server-fiber+worker`), and `make templates-gomod`
  MUST lock and verify every combination including `rabbitmq` and `worker`.
- **FR-006**: Blocks sharing code (the SQL databases; the message brokers) MUST share one overlay rendered once when
  any member is selected, so `--with sqs,rabbitmq` never renders the same file twice.
- **FR-007**: Default output MUST stay byte-identical (golden test unchanged), and nothing messaging- or
  worker-related may appear unless selected.

**Generated repositories — ports and contract**

- **FR-010**: With any broker block, generated repos MUST contain the envelope `Message[T]{Type string; Payload T;
  Attributes map[string]string}` in the integration layer and the publisher port
  `Publish(ctx, Message[T]) error` / `PublishBatch(ctx, []Message[T]) error` in `internal/integration/adapter`.
- **FR-011**: With `worker` + `rabbitmq`, generated repos MUST contain the consumer port and consumer controllers in
  `internal/integration/entrypoint/consumer` shaped `func(ctx context.Context, msg Message[T]) error`, calling
  application services like HTTP controllers.
- **FR-012**: The result contract MUST be: `nil` → acknowledge; an error → retry; an error built with
  `errs.NonRetryableError` (in `pkg/errs`) → dead-letter destination immediately; a payload that cannot be decoded or
  fails validation, or whose type the consumer does not handle → non-retryable; retries exhausted → dead-letter destination; a panic → retry.
- **FR-013**: Infra MUST hold `NameResolver(name string) string`, `ContextToAttributes(ctx) map[string]string` and
  (with a consumer) `AttributesToContext(ctx, attrs) context.Context` in one file, identity/no-op by default, applied
  respectively to every destination name at construction, every publish, every consume.

**Generated repositories — rabbitmq block**

- **FR-020**: `pkg/rabbitmq` MUST implement, with `amqp091-go`: connection with reconnect (backoff) on channel or
  connection close; exchange, queue and binding declaration; publishing with headers; consuming with prefetch and
  concurrency; a retry queue `<queue>.retry` with a TTL (message TTL dead-letters back to the main exchange) and an
  `x-retry-count` header; a dead-letter queue `<queue>.dlq`; graceful stop that waits for in-flight handlers.
- **FR-021**: The rabbit-backed publisher port implementation MUST live in `internal/integration/publisher`, and the
  rabbit-backed consumer port implementation in `internal/integration/entrypoint/consumer`; both JSON-encode the
  payload, carry `Type` and `Attributes` as AMQP type/headers, and apply the hooks.
- **FR-022**: The connection is constructed in exactly one getter, which registers its closer in the lifecycle
  registry; publisher and consumer getters return the ports and have `Set…` test hooks.
- **FR-023**: Properties: `RABBITMQ_URL` (local default `amqp://guest:guest@localhost:5672/`), `ITEMS_EVENTS_EXCHANGE`
  (`items.events`); with `worker`: `ITEMS_COMMANDS_QUEUE` (`items.commands`), `ITEMS_COMMANDS_PREFETCH` (`10`),
  `ITEMS_COMMANDS_CONCURRENCY` (`1`), `ITEMS_COMMANDS_MAX_RETRIES` (`3`), `ITEMS_COMMANDS_RETRY_DELAY` (`5s`).
  `.env.example`, README and docker-compose (local run only) list them.
- **FR-024**: BDD MUST use an in-memory broker implementing both ports with the same contract (retries, dead letter,
  attributes), injected through the getters' `Set…` hooks (the fake redelivers retries without waiting `RETRY_DELAY`, so the suite stays fast), with generic steps for publishing, receiving, failing
  consumers and dead-letter assertions, and an example feature. No container, emulator or network broker.

**Generated repositories — sqs on the port**

- **FR-030**: The `sqs` block MUST implement the publisher port (single and batch send); the body stays the payload
  JSON; `Type` and `Attributes` become SQS message attributes; the queue URL passes through `NameResolver`. Its
  existing feature and steps stay unchanged and green.
- **FR-031**: Item events MUST be published through the port to every selected broker (`sqs`, `rabbitmq`, or both).

**Generated repositories — worker entrypoint**

- **FR-040**: `RUN_MODE` ∈ {`api`, `worker`, `all`}, default `all`; any other value fails startup naming the allowed
  values. Present only with `worker`.
- **FR-041**: `api` mode serves every HTTP route and starts no consumer or job; `worker` mode starts consumers and jobs
  and serves only `/health`; `all` does both.
- **FR-042**: `/health` MUST report `mode`, `consumers` (name → `running` | `reconnecting` | `stopped`) and `jobs`
  (name → `idle` | `succeeded` | `failed` | `skipped`), plus databases when present; it answers 503 when a consumer that
  the mode should run is not `running` (or a database is down, as today). Job outcomes never change the status code.
- **FR-043**: Jobs: each job has a cron schedule property (`JOB_COUNT_ITEMS_SCHEDULE`, default `*/5 * * * *`); with
  `redis`, a lock TTL (`JOB_COUNT_ITEMS_LOCK_TTL`, default `4m`) and `JOB_COUNT_ITEMS_ON_LOCK_ERROR` ∈
  {`fail-open` (default), `fail-closed`}. The lock is `SET NX` with the TTL on key `jobs:lock:<job>`; held → `skipped`;
  lock store error → run (`fail-open`) or `skipped` (`fail-closed`). A job never runs concurrently with itself in one
  process. The lock is never released early: it expires with its TTL, so another replica cannot re-run the same
  tick.
- **FR-044**: The worker MUST register its consumers and its scheduler into the INIT-013 lifecycle registry after the
  clients they use, so shutdown stops intake, drains in-flight messages and jobs, then closes clients.
- **FR-045**: Skills: the worker block ships `consumers.md` and `jobs.md`; the messaging family overlay ships
  `publishers.md` (moved from the `sqs` block, rewritten around the port); the rabbitmq block ships `pkg-rabbitmq.md`
  and `mock-broker.md`; architecture, dependency-injection, properties, bdd-testing and the generated `CLAUDE.md`
  mention the new folders/hooks/modes only when selected or in neutral generic terms. Skills stay synced
  (`make sync-skills`).
- **FR-046**: Neutral naming everywhere: no company or product names beyond the open-source modules imported.

### Key Entities

- **Message[T]**: envelope of one message — `Type` (e.g. `item.created`), typed `Payload`, string `Attributes`.
- **Publisher port**: sends one or many messages of one payload type to one named destination.
- **Consumer port**: delivers messages from one named source to one controller until stopped, enforcing the result
  contract.
- **Consumer controller**: `func(ctx, Message[T]) error`; maps a message to an application service call.
- **Scheduled job**: a named `func(ctx) error` controller with a cron schedule, optional lock TTL and a lock-error
  policy.
- **Run mode**: `api` | `worker` | `all`.
- **Entrypoint selection**: ordered, deduplicated list of entrypoint blocks rendered as one comma-joined string.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of the gate rows (including at least `--with rabbitmq`, `--entrypoint api,worker --with rabbitmq`,
  `--entrypoint api,worker --with redis`, `--with sqs,rabbitmq`, and both servers) generate repos that build and pass
  their own `make validate`, `make bdd`, `make unit` and the `go mod tidy` no-op, with no container.
- **SC-002**: The default generation is byte-identical to before this feature (golden test unchanged).
- **SC-003**: Replacing the broker means editing only files under `internal/infra/dependency/**` — zero edits to domain,
  application, controllers, DTOs, publishers or steps.
- **SC-004**: Every one of the four outcomes of the result contract (ack, retry, non-retryable dead letter, exhausted
  dead letter) is demonstrated by at least one generated BDD scenario.
- **SC-005**: Every run mode is demonstrated by at least one generated BDD scenario.
- **SC-006**: Existing `sqs` scenarios pass unchanged after the move to the port.

## Assumptions

- INIT-013 (lifecycle) lands before this implementation; its API is `pkg/lifecycle` `Registry` with
  `Register(name, closer)` and `Shutdown(ctx)`, the getter `GetRegistry()`, and `application.Start(ctx)` driven by
  `signal.NotifyContext` in `main`. This feature's specs/tests are written against it; implementation rebases on it.
- Retries are bounded by count (`MAX_RETRIES`) with a fixed delay per retry (`RETRY_DELAY`); no exponential retry
  delay (the reconnect backoff is separate and internal to `pkg/rabbitmq`).
- Delivery semantics are at-least-once; consumers must be idempotent; the example is documented as such.
- Kafka, gRPC, CLI and Lambda entrypoints and Google Pub/Sub remain out of scope; `kafka-consumer` and `sqs-consumer`
  stay "planned".
- Docker Compose gains a RabbitMQ service for running the service locally only; BDD never uses it.
- Local-development defaults (`guest:guest`) are not secrets (constitution VI allows local defaults).
