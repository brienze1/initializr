# Research: INIT-012 messaging and worker

Every item below is decided; nothing is left for implementation to choose.

## R1 — Entrypoint wire format

- **Decision**: keep `entrypoint` a single string; comma-separated list; normalized to catalog order and re-joined.
- **Rationale**: task-owner decision (Q3=A); keeps the MCP schema (`entrypoint: string`, checked by
  `mcp_server.feature`) and every existing JSON consumer valid; default stays `"api"`.
- **Alternatives**: an `entrypoints` array (breaking schema change, rejected).

## R2 — Worker standalone

- **Decision**: `worker` requires `api` (catalog `requires`), validation error otherwise.
- **Rationale**: task-owner decision (Q1=A). `cmd/server/main.go`, the HTTP server (needed for `/health` probes), the
  README and the Makefile all live with `api`; a standalone worker would need a second main and lock base.
- **Alternatives**: standalone worker with a stdlib health server (rejected for now).

## R3 — Shared code between sqs and rabbitmq

- **Decision**: a `family` attribute on catalog blocks; the renderer overlays `blocks/<family>` once. `sql` becomes a
  family (`postgres`, `mysql`), `messaging` is new (`sqs`, `rabbitmq`).
- **Rationale**: the item-event publisher, envelope, port and hooks must exist once when both brokers are selected;
  the renderer rejects two templates writing one file. The `sql` special case already proves the need.
- **Alternatives**: copy files per block (collides); keep sql hard-coded and add a messaging hard-code (two hacks).

## R4 — Where the rabbit code lives

- **Decision**: `pkg/rabbitmq` (connection/reconnect, topology, confirm publishing, consumer loop, retry/DLQ, stop);
  `internal/integration/publisher/rabbitmq.go` (publisher port impl); `internal/integration/entrypoint/consumer/
  rabbitmq.go` (consumer port impl); getters in `internal/infra/dependency/{database,messaging}`.
- **Rationale**: task-owner correction — no `internal/infra/adapter`; publishers.md puts the broker client in `pkg` and
  the publisher in `integration/publisher`. `pkg` cannot import the integration envelope, so the generic
  `Message[T]` ↔ bytes/headers mapping must be in integration.
- **Alternatives**: everything in pkg (cannot reference `Message[T]`), infra adapter (rejected by owner).

## R5 — amqp091-go topology for retries

- **Decision**: per consumer queue `Q` bound to exchange `E` (topic, durable) with key `#`:
  - `Q` declared with `x-dead-letter-exchange: ""`, `x-dead-letter-routing-key: Q.dlq` (rejects go to the DLQ);
  - `Q.retry` declared with `x-message-ttl: RETRY_DELAY ms`, `x-dead-letter-exchange: ""`,
    `x-dead-letter-routing-key: Q` (expired retries go back to `Q`);
  - `Q.dlq` durable, no TTL.
  - Retry = publish a copy to `Q.retry` (default exchange) with `x-retry-count+1`, then ack the original;
    exhausted or non-retryable = `Nack(requeue=false)` → DLQ.
- **Rationale**: the classic TTL-retry pattern needs no plugin (delayed-message plugin is not standard) and keeps the
  retry count in a header the consumer controls.
- **Alternatives**: `Nack(requeue=true)` (hot loop, no delay, no count); delayed-message exchange plugin
  (non-standard broker install).

## R6 — Reconnect

- **Decision**: `pkg/rabbitmq.Connection` owns a dial function and the current `*amqp.Connection`; it listens on
  `NotifyClose` and redials with exponential backoff 1s→30s until `Close`. Publishers open a channel per publish batch
  from the current connection (confirm mode); consumers re-declare topology and resume consuming after each reconnect
  and report `reconnecting` meanwhile.
- **Rationale**: amqp091-go does not reconnect by itself (documented in its README); one owner keeps one construction
  point.

## R7 — Cron

- **Decision**: `robfig/cron/v3` with the standard 5-field parser plus descriptors (`cron.ParseStandard`),
  `cron.WithChain(cron.SkipIfStillRunning(logger))`; `Stop()` returns a context that is done when running jobs end —
  the lifecycle closer waits on it or the shutdown deadline.
- **Rationale**: task-owner choice; the de-facto library; its `Stop` context gives draining for free.

## R8 — Job lock

- **Decision**: `pkg/redis` gains `PutIfAbsent(ctx, key, value, ttl) (bool, error)` (`SET NX` with TTL);
  `persistence.NewJobLock(redisHelper)` implements `adapter.JobLock.Acquire(ctx, job, ttl) (bool, error)` with key
  `jobs:lock:<job>` (stored as `<service>:jobs:lock:<job>` by the helper's prefix). The lock is not released at the end
  (TTL expiry keeps other replicas from re-running the same tick); the TTL default `4m` is below the default `5m`
  schedule.
- **Rationale**: single-run-per-tick semantics without clock coordination; fail-open/closed decided on `Acquire`
  error.

## R9 — Testing non-default run modes

- **Decision**: one test process per mode (`RUN_MODE` env), tag filter by mode in the bootstrap.
- **Rationale**: the app starts once per process (`serverInit`), router and worker are singletons; restarting in-process
  would need reset hooks in production code.

## R10 — Coverage of generated repos

- **Decision**: rabbit-specific mechanics in `pkg/rabbitmq` (outside `-coverpkg=./internal/...`); the two thin
  generic port implementations in integration are the only uncovered internal code (≈80 lines). The gate's
  `make validate` (65% threshold) proves it.

## R11 — Dead code in generated repos

- **Decision**: no unused functions are generated: no `Set…` for the SQS port getter (BDD keeps faking the SQS
  client), `AttributesToContext`/`NonRetryableError` only with a consumer, `PublishBatch` is exercised by the broker
  step "the following messages are published to Y" through the port interface, which keeps implementations reachable
  for `deadcode -test`.

## R12 — Pub/Sub

- **Decision**: out of scope (task-owner Q4=A). The ports are library-neutral so it can be added later as a third
  family member.
