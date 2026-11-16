# Data Model: INIT-001

Two models: (A) initializr's own domain, (B) the example resource inside generated repos.

## A. initializr domain (`internal/domain/`)

### Entities (`internal/domain/entity/`, one struct per file)

| Entity | Fields | Rules |
|---|---|---|
| `Language` | `ID string` (`go`), `Name`, `Blocks []Block` | `FindBlock(id) (Block, bool)` |
| `Block` | `ID string`, `Kind enums.BlockKind`, `Status enums.BlockStatus`, `Description`, `Options []BlockOption`, `Skills []string` | `IsAvailable()`; `IsEntrypoint()` |
| `BlockOption` | `Name`, `Description`, `Default string` | — (no block in this version declares options; field kept so the catalog contract is stable) |
| `Catalog` | `Languages []Language` | `FindLanguage(id)`; built-in content: `go` with `api` (entrypoint, available), `postgres`, `redis`, `sqs`, `http-client` (integration, available), `kafka-consumer`, `sqs-consumer`, `grpc`, `cli`, `lambda` (entrypoint, planned) |
| `ProjectName` | `Value string` | valid iff matches `^[a-z][a-z0-9-]{1,48}[a-z0-9]$`; `IssuePrefix()` per research R11 |
| `ModulePath` | `Value string` | valid iff `module.CheckPath` passes (check done through an application adapter, keeping `x/mod` out of the domain); `RepoSlug() (string, bool)` per R11 |
| `GenerationRequest` | `Language`, `Name ProjectName`, `Module ModulePath`, `TargetDir string`, `Entrypoint string`, `Integrations []string`, `DryRun`, `Force bool` | `Normalize()` lower-cases + de-duplicates integrations, defaults entrypoint to `api`; `Validate(catalog)` returns all field errors at once (unknown/planned block, kind mismatch, missing fields) |
| `GeneratedFile` | `Path string` (relative, slash-separated), `Content []byte`, `Mode fs.FileMode` | — |
| `GenerationPlan` | `Request`, `Files []GeneratedFile` | `Paths()`; built fully in memory before any write |
| `GenerationResult` | `TargetDir`, `Language`, `Entrypoint`, `Integrations`, `Created []string`, `Overwritten []string`, `DryRun bool` | — |

### Enums (`internal/domain/enums/`, 2-file pattern per `enums.md`)

- `BlockKind`: `entrypoint`, `integration`
- `BlockStatus`: `available`, `planned`
- `ErrorClass`: `invalid_input` (exit 2), `target_conflict` (3), `filesystem` (4), `internal` (1)

### State

A generation goes `requested → validated → planned → (dry-run: reported) | written → reported`, or
`→ failed (rolled back)` from `written`. No persisted state.

## B. Generated repo example resource

### `Item` (generated `internal/domain/entity/item.go`)

| Field | Type | Rules |
|---|---|---|
| `ID` | uuid | generated on create |
| `Name` | string | required, 1–100 chars |
| `Description` | string | optional, ≤500 chars |
| `CreatedAt`, `UpdatedAt` | time | set by the service via `pkg/timeutils` (mockable clock) |

### Persistence (`postgres` block)

Table `items` (`id uuid pk`, `name varchar(100) not null`, `description varchar(500)`, `created_at timestamptz not
null`, `updated_at timestamptz not null`). Migration `migrations/000001_create_items.up.sql` / `.down.sql`.
Without `postgres`: an in-memory store (`pkg/memorystore`, injected through `database.GetMemoryStore()` so the BDD suite can reset it) behind the same application adapter.

### Cache (`redis` block)

Key `item:<id>`, JSON of the item DTO, TTL 5 minutes; filled on read miss, deleted on update/delete. Cache errors
are logged and ignored (the store is the source of truth).

### Events (`sqs` block)

Message body `{"type":"item.created|item.updated|item.deleted","item":{…item payload…},"occurred_at":"2006-01-02T15:04:05.000Z"}` to
`ITEMS_QUEUE_URL`. Publish failure after the store succeeded → 500 with an error code; the change stays stored.

### Outbound call (`http-client` block)

`POST {OUTBOUND_API_URL}/v1/validate-item` with `{"name","description"}` before persisting; 2xx → continue,
anything else or timeout (`OUTBOUND_API_TIMEOUT`, default 2s) → 502 with an error code, nothing stored, no event.
