# Data model: INIT-012

## initializr

### Block (catalog entity)

| Field | Type | Notes |
|---|---|---|
| Requires | []string | block ids that must also be selected (as entrypoint or integration); `worker` → `["api"]` |
| Family | string | shared overlay id: `sql` (postgres, mysql), `messaging` (sqs, rabbitmq); empty for others |

`requires` is exposed in `catalog` JSON (omitted when empty); `family` is internal (not in the DTO).

### GenerationRequest

| Field | Change |
|---|---|
| Entrypoint | stays (input + normalized output: catalog-ordered, comma-joined) |
| Entrypoints | NEW []string — parsed list; default `[api]` |

Validation (field `entrypoint`), per id in order: unknown → `unknown block "x"`; not an entrypoint →
`block "x" is not an entrypoint`; planned → `block "x" is planned and not available yet`; then requires →
`entrypoint "worker" needs "api": use --entrypoint api,worker`.

### Lock atoms

- Base: `<first entrypoint>.<option>-<value>…` (unchanged).
- Suffixes: instance atoms, plain integrations, additional entrypoints — sorted, joined with `+`.
  e.g. `api.auth-jwt.server-fiber+rabbitmq+redis+worker`.

## Generated repository

### Message[T] (`internal/integration/message`)

| Field | Type |
|---|---|
| Type | string |
| Payload | T |
| Attributes | map[string]string |

### Consumer states

`running` → (connection lost) → `reconnecting` → `running`; `Stop` → `stopped`. Fake broker consumers are `running`
from `Start` to `Stop`.

### Job outcomes

`idle` (never ran) → `succeeded` | `failed` (returned error/panic) | `skipped` (lock held, or lock error with
`fail-closed`). Each run overwrites the outcome.

### Run mode

`api` | `worker` | `all` (default). Invalid → startup error `invalid RUN_MODE "x": use api, worker or all`.

### Properties (new, only when selected)

| Env | Default | Block |
|---|---|---|
| RUN_MODE | all | worker |
| JOB_COUNT_ITEMS_SCHEDULE | `*/5 * * * *` | worker |
| JOB_COUNT_ITEMS_LOCK_TTL | 4m | worker + redis |
| JOB_COUNT_ITEMS_ON_LOCK_ERROR | fail-open | worker + redis |
| RABBITMQ_URL | amqp://guest:guest@localhost:5672/ | rabbitmq |
| ITEMS_EVENTS_EXCHANGE | items.events | rabbitmq |
| ITEMS_COMMANDS_QUEUE | items.commands | rabbitmq + worker |
| ITEMS_COMMANDS_PREFETCH | 10 | rabbitmq + worker |
| ITEMS_COMMANDS_CONCURRENCY | 1 | rabbitmq + worker |
| ITEMS_COMMANDS_MAX_RETRIES | 3 | rabbitmq + worker |
| ITEMS_COMMANDS_RETRY_DELAY | 5s | rabbitmq + worker |

### Health DTO (worker selected)

```json
{"status": "ok", "mode": "all", "consumers": {"items.commands": "running"}, "jobs": {"count-items": "idle"}}
```

`databases` stays when a database is selected. `consumers` is `{}` without rabbitmq or in `api` mode; `jobs` is `{}`
in `api` mode.
