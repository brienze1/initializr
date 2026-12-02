# Data Model: Lifecycle (INIT-013)

No persisted data. The in-memory model of the generated `pkg/lifecycle` package:

| Entity | Fields | Rules |
|---|---|---|
| `Closer` | `func(ctx context.Context) error` | releases one opened resource or stops one source of intake; must respect `ctx` where it waits |
| entry (unexported) | `name string`, `closer Closer` | `name` labels errors; neutral, e.g. `"orders database"`, `"redis"`, `"sqs"`, `"http client"`, `"http server"` |
| `Registry` | ordered entries, mutex | `Register` appends (concurrency-safe); `Shutdown` snapshots and empties, runs last→first, continues on error, returns `errors.Join` of `"<name>: <err>"` |

State transitions: `collecting` (Register appends) → `Shutdown` → `empty` (a further Shutdown returns nil; a later
Register starts a new list).

Property: `Application.ShutdownTimeout time.Duration` ← `SHUTDOWN_TIMEOUT` (default `10s`).
