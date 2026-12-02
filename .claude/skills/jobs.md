---
name: Scheduled Jobs (Clean Architecture)
description: This skill should be used when the user asks to "add a scheduled job", "add a cron job", "run something periodically", "change a job schedule", "lock a job across replicas", or mentions anything about internal/integration/entrypoint/job/, the scheduler or RUN_MODE.
version: 1.0.0
---

# Scheduled Jobs — Golang Clean Architecture

A job is an **entrypoint** triggered by time instead of a request or a message. Its controller calls application
services; the worker runtime schedules it, optionally takes a lock so a tick runs on one replica only, and records the
outcome on `/health`.

---

## Core Rules

### Rule 1: Location

```
internal/
├── integration/
│   ├── adapter/count_items_job.go          ← job adapter: Run(ctx) error
│   ├── adapter/job_lock.go                 ← JobLock (with the cache block)
│   ├── entrypoint/job/count_items.go       ← job controller
│   └── persistence/job_lock.go             ← lock on the cache (with the cache block)
└── infra/
    ├── dependency/entrypoint/count_items_job.go
    ├── dependency/server/worker.go         ← job list: name, schedule, controller, lock policy
    └── server/worker/scheduler.go          ← cron, lock, outcomes, RunJob
```

### Rule 2: Job Controllers

```go
type CountItemsJob interface {
    Run(ctx context.Context) error
}
```

- `New{Subject}(services...)` returning the adapter; `Started`/`Finished` at Info level.
- Return an error to record `failed`; the scheduler recovers panics as `failed` too.
- Jobs must be idempotent and safe to skip: a tick can be skipped by the lock or by a still-running previous run.

### Rule 3: Schedules

- Each job has `JOB_<NAME>_SCHEDULE`: 5-field cron (`*/5 * * * *`) or a descriptor (`@every 1h`, `@hourly`).
- Schedules are validated at start, before anything is built: `invalid schedule "x" for job "name"` stops the process.
- A run still in progress makes the next tick skip (`SkipIfStillRunning`).

### Rule 4: The Lock (with the cache block)

- Key `jobs:lock:<job>` (prefixed with the service name by the cache helper), `SET NX` with `JOB_<NAME>_LOCK_TTL`.
- The lock is **never released early**: the TTL keeps other replicas from running the same tick. Keep the TTL below
  the schedule interval.
- `JOB_<NAME>_ON_LOCK_ERROR`: `fail-open` (default — run when the cache cannot be reached) or `fail-closed` (skip).

### Rule 5: Outcomes and Health

Each job reports `idle` (never ran), `succeeded`, `failed` or `skipped` under `jobs` on `/health`. Job outcomes never
change the health status code.

### Rule 6: Run Modes

`RUN_MODE` = `api` (HTTP only), `worker` (consumers + jobs; HTTP serves only `/health`) or `all` (default). An invalid
value stops the start with `invalid RUN_MODE "x": use api, worker or all`. The scheduler registers a `"jobs"` closer;
on shutdown it stops scheduling and waits for running jobs until the shutdown timeout.

### Rule 7: Testing Run Modes — One Process per Mode

The app starts once per test process, so each run mode is tested in its own process:

- scenarios that need a non-default mode are tagged `@run_mode_api` or `@run_mode_worker`;
- without `RUN_MODE` the bootstrap excludes those tags; with `RUN_MODE=<mode>` it runs only `@run_mode_<mode>`;
- `make bdd` and `make tests` run the default process, then `RUN_MODE=api` and `RUN_MODE=worker`.

Never restart the app inside a process to switch modes. Startup validation errors (an invalid mode or schedule) are
asserted with `starting the application with "VAR" set to "value" should fail with "text"`, which calls the start
function directly; it returns before anything is built.

### Rule 8: Shutdown Order

Intake registers its closers after the clients it uses (`dependency-injection.md` Rule 9): the scheduler registers
`"jobs"` and the consumers `"consumers"` after the broker and cache connections, so on shutdown jobs and consumers
drain first and the clients close last.

## Adding a Job — Checklist

1. Job adapter in `internal/integration/adapter/` and controller in `internal/integration/entrypoint/job/`.
2. Getter in `internal/infra/dependency/entrypoint/`.
3. Properties `JOB_<NAME>_SCHEDULE` (+ `_LOCK_TTL`, `_ON_LOCK_ERROR` with a lock) and `.env.example`/README rows.
4. Add the job to the list in `server.GetWorker()` and its schedule to the validation in `scheduler.go`.
5. BDD: run it with `the scheduled job "name" runs` and assert `/health`; the bootstrap sets every schedule to
   `@every 8760h` so ticks never fire during tests. Cover held lock, fail-open and fail-closed when locked.
