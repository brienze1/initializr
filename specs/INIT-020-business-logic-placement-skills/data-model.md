# Data Model: Skills that keep business logic out of persistence

This feature adds no runtime data. Its "entities" are the rules and the files that carry them. They are listed here so
that tasks and tests can refer to them by name.

## Rule set

| Rule | Lives in | States |
|---|---|---|
| **AP3 five shapes** | `core/persistence.md` Anti-Pattern 3 | BAD 1 decision on the loaded entity · BAD 2 column-map transition · BAD 3 business criterion in `WHERE` · BAD 4 decision inside a transaction · BAD 5 transition/change set handed to persistence |
| **Entity changes itself** | `core/persistence.md` AP3 GOOD, `core/entities.md` Rule 5 | Entity methods mutate their own fields and set `UpdatedAt` from `timeutils.Now()` → the service saves → persistence `Update`/`UpdateAll`/`Create` write whole rows by id, NULLs included |
| **Lock, then save** | `core/persistence.md` AP3 | Atomic: `InTransaction` → `FindByIdForUpdate` → entity change → `Update`. Bulk: `FindAll…ForUpdate` → domain function → `UpdateAll` |
| **No operation vocabulary** | `core/persistence.md` AP3 | No `*Transition`/`*Changes` structs, operation enums, `New<Entity>Changes` builders or `Transition` methods; names describe the data operation |
| **Plain filters** | `core/persistence.md` AP3, `core/entities.md` Rule 5 | Finds take ids, statuses and time bounds chosen above persistence |
| **Rule 13 inline** | `core/persistence.md` | SQL conditions, columns, expressions, lock strengths, aliases, cache/store key prefixes, stored marker values and log field maps are written where they run |
| **Portable lock** | `core/persistence.md` Rule 11, `blocks/sql/models.md` | Builder locking clause allowed; vendor lock hints (`SKIP LOCKED`, `NOWAIT`) forbidden |
| **Models convert only** | `blocks/sql/models.md` | `NewX(entity)` / `ToEntity()`; `autoCreateTime:false`, `autoUpdateTime:false` |
| **Anemic, any layer** | `core/entities.md` Rule 5 | Anemic when any layer decides states or criteria; grep the entity's enums in persistence/application before claiming no rule |
| **Log maps inline** | `core/pkg-logger.md` Key Rules | Field map literal in the call; existing values may be passed |
| **Principle 12** | `core/architecture.md` | Inline names that only label a fragment, log map or single-use intermediate; protocol/config constants allowed |
| **Principle 13** | `core/architecture.md` | Legacy code defines *what* (rows, contracts, messages), never *how* |
| **Cross-layer pass** | `refactor-diff` (template + repo) | Six checks, always reported |

## Shipped files and their state change

| File | Before | After |
|---|---|---|
| sql `item.go` `Update` | `Updates(map[string]any{name, description, updated_at})` | `Select("*").Omit("created_at").Updates(model.NewItem(item))` by id |
| sql `model/item.go` | GORM auto-stamps `CreatedAt`/`UpdatedAt` by convention | `autoCreateTime:false` / `autoUpdateTime:false`; the entity's clock wins |
| sql + memory `item.go` | `const itemCachePrefix = "item:"` | `"item:"+id` at each of the 3 uses |
| `job_lock.go` | `jobLockPrefix`, `jobLockValue` constants | `"jobs:lock:"+job`, `"locked"` inline |
| `pkg/http/client.go` | `request := map[string]any{…}` logged 3× | the map literal written inline in each of the 3 log calls |
