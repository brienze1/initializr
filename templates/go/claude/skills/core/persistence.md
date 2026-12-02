---
name: Persistence (Clean Architecture)
description: This skill should be used when the user asks to "create a persistence", "add a persistence layer", "implement a repository", "create database access", "add data retrieval", "implement caching", or mentions anything about persistence in the internal/integration/persistence/ package.
version: 1.0.0
---

# Persistence — Golang Clean Architecture

Persistence files are the integration layer's data access implementations. They implement use case interfaces (via integration adapters), interact with databases through models, and return domain entities. They are the bridge between the application layer's contracts and the actual data stores.

This skill is store-neutral. In the examples, `dbclient.Client` stands for whatever database client the instance's
dependency getter returns (`Get<Name>Db()`; `myproject/pkg/dbclient` is a placeholder import), and its query-builder
calls (`Where`, `First`, `Find`, `Preload`, …) stand for the equivalent calls of the client in use; `cacheclient.Client`
stands for the cache helper from `pkg/` (a `Get(ctx, key, &dest) error` / `Put(ctx, key, value) error` wrapper). The
client-specific how-to — model tags, the exact query-builder calls, how its errors map — lives in the selected database block's `models.md`.

---

## Core Rules

### Rule 1: Location

Persistence files MUST live in `internal/integration/persistence/` and declare `package persistence`.

```
internal/
└── integration/
    └── persistence/
        ├── model/               ← Database models (see Models skill)
        │   ├── user.go
        │   └── order.go
        ├── user.go              ← persistence implementation
        ├── order.go
        └── credential.go
```

---

### Rule 2: Implements Integration Adapters (Which Aggregate Use Cases)

Persistence files implement adapter interfaces from `internal/integration/adapter/`. These adapters aggregate use case interfaces, so the persistence effectively implements the use case contracts.

```
usecase.FindUser (application layer)
        ↓ embedded in
adapter.UserPersistence (integration layer)
        ↓ implemented by
persistence.userPersistence (integration layer)
```

> **Note:** Comments in code examples throughout this skill are for teaching purposes only. In actual code, follow the comments skill — no inline comments inside function bodies (see `comments.md`).

```go
// Adapter: internal/integration/adapter/user_persistence.go
type UserPersistence interface {
    usecase.FindUser
    usecase.SaveUser
}

// Implementation: internal/integration/persistence/user.go
type userPersistence struct {
    db    dbclient.Client
    cache cacheclient.Client
}

func NewUserPersistence(db dbclient.Client, cache cacheclient.Client) adapter.UserPersistence {
    return &userPersistence{db: db, cache: cache}
}
```

---

### Rule 3: Naming Conventions

| Element | Pattern | Example |
|---|---|---|
| Struct | Unexported, `{name}Persistence` | `userPersistence`, `orderPersistence` |
| Constructor | `New{Name}Persistence(...)` | `NewUserPersistence(...)` |
| Constructor return type | Integration adapter | `adapter.UserPersistence` |
| Package | `persistence` | `package persistence` |

The struct is **always unexported** — it lives inside the package only, exposed via the constructor that returns the adapter interface.

```go
// GOOD — unexported struct, exported constructor returning adapter
type credentialPersistence struct {
    db dbclient.Client
}

func NewCredentialPersistence(db dbclient.Client) adapter.CredentialPersistence {
    return &credentialPersistence{db: db}
}
```

---

### Rule 4: The Data Retrieval Pattern

Persistence follows a consistent pattern:
1. Receive domain-typed parameters (from use case contract)
2. Query the database using models, through the database client received in the constructor
3. Convert model to entity via `model.ToEntity()`
4. Return domain entity

```go
func (p *userPersistence) FindById(ctx context.Context, userId int64) (*entity.User, error) {
    logger.Debug(ctx, "Started", map[string]any{"userId": userId})

    var userModel model.User
    err := p.db.WithContext(ctx).
        Model(&userModel).
        Where("id = ?", userId).
        First(&userModel)
    if err != nil {
        return nil, errs.DbError(err)
    }

    user := userModel.ToEntity()

    logger.Debug(ctx, "Finished", map[string]any{"userId": userId})
    return &user, nil
}
```

---

### Rule 5: Logger — Debug Level (Started/Finished)

Every persistence method MUST log `Started` and `Finished` at **Debug** level (not Info like controllers/services), including the raw input/output parameters.

```go
func (p *userPersistence) FindById(ctx context.Context, userId int64) (*entity.User, error) {
    logger.Debug(ctx, "Started", map[string]any{"userId": userId})

    // ... database query ...

    logger.Debug(ctx, "Finished", map[string]any{"userId": userId})
    return &user, nil
}
```

Debug level because persistence calls happen frequently and would be too noisy at Info level. They are invaluable for troubleshooting but should not fill production logs.

---

### Rule 6: Error Handling — Use errs.DbError

Database errors MUST be wrapped using `errs.DbError(err)` (shipped in `pkg/errs` with the database block) which auto-detects the error type:
- The database client's "record not found" error → `NotFoundError`
- Unique constraint violation → `BadRequestError`
- Everything else → `InternalServerError`

```go
err := p.db.WithContext(ctx).First(&userModel)
if err != nil {
    return nil, errs.DbError(err)  // Auto-detects and creates appropriate error with code
}
```

Error codes are generated at the origin (see Error Handler skill). For database errors, `errs.DbError` handles this automatically. A store with no `DbError` mapping (the in-memory store, object storage, …) returns the `errs` constructor that matches the failure, with its own code (`errs.NotFoundError("item not found", "ITM-06404")`). How the selected client's errors are detected is documented in the database block's `models.md`.

---

### Rule 7: Can Implement Multiple Use Cases

A single persistence file can implement multiple use case methods. This is acceptable because the underlying data source is the same.

```go
// adapter.UserPersistence embeds both usecase.FindUser and usecase.SaveUser
type userPersistence struct {
    db dbclient.Client
}

func (p *userPersistence) FindById(ctx context.Context, userId int64) (*entity.User, error) { ... }
func (p *userPersistence) FindByEmail(ctx context.Context, email string) (*entity.User, error) { ... }
func (p *userPersistence) Save(ctx context.Context, user entity.User) error { ... }
```

---

### Rule 8: Caching Belongs in Persistence (Not Domain)

When caching is needed, it MUST live in the persistence layer. The domain should not know something is cached.

```go
type userPersistence struct {
    db    dbclient.Client
    cache cacheclient.Client
}

func (p *userPersistence) FindById(ctx context.Context, userId int64) (*entity.User, error) {
    logger.Debug(ctx, "Started", map[string]any{"userId": userId})

    // Try cache first
    cacheKey := fmt.Sprintf("user:%d", userId)
    var userModel model.User
    if err := p.cache.Get(ctx, cacheKey, &userModel); err == nil {
        user := userModel.ToEntity()
        logger.Debug(ctx, "Finished (cache hit)", map[string]any{"userId": userId})
        return &user, nil
    }

    // Fallback to database
    err := p.db.WithContext(ctx).Where("id = ?", userId).First(&userModel)
    if err != nil {
        return nil, errs.DbError(err)
    }

    // Store in cache (the cache client applies the configured TTL)
    if err := p.cache.Put(ctx, cacheKey, userModel); err != nil {
        logger.Error(ctx, err, "failed to cache user", map[string]any{"userId": userId})
    }

    user := userModel.ToEntity()

    logger.Debug(ctx, "Finished (cache miss)", map[string]any{"userId": userId})
    return &user, nil
}
```

---

### Rule 9: No Calling Other Persistence Files (Use Preloads Instead)

Persistence files MUST NOT call other persistence files — that breaks single responsibility. Instead, use the database client's relationship loading (preloads / eager loading — `Preload` in the examples) to load related data through properly defined model relationships (one-to-many, many-to-many, etc.).

```go
// BAD — persistence calling another persistence
type orderPersistence struct {
    db              dbclient.Client
    userPersistence adapter.UserPersistence  // WRONG — breaks SRP
}

func (p *orderPersistence) FindById(ctx context.Context, orderId int64) (*entity.Order, error) {
    // ...
    user, err := p.userPersistence.FindById(ctx, order.UserId)  // WRONG
}

// GOOD — use Preload to load relationships
func (p *orderPersistence) FindById(ctx context.Context, orderId int64) (*entity.Order, error) {
    var orderModel model.Order
    err := p.db.WithContext(ctx).
        Model(&orderModel).
        Preload("User").
        Preload("Items.Product").
        Where("id = ?", orderId).
        First(&orderModel)
    // ...
}
```

If the related data comes from a **different database** (not the same database client/connection), then injecting another persistence adapter is acceptable as an exception.

---

### Rule 10: Query Builder Only — Never Raw, Never Scan (CRITICAL)

All queries MUST go through the database client's query-builder (fluent) API. Hand-written raw SQL strings and
scanning rows into structs by hand (`Raw(...)`, `Scan(...)`, building SQL by string concatenation) are FORBIDDEN.

- Conditions, selection, ordering, pagination, grouping, counting, relationship loading and writes all use the
  builder's methods.
- Reusable conditions are builder scopes (functions that take and return the builder), not shared SQL fragments.
- Subqueries are built with the builder and passed as arguments — never embedded as SQL strings.
- The complete list of allowed builder methods for the selected database client, with examples, is in the database
  block's `models.md`.

```go
// BAD — raw SQL (FORBIDDEN)
err := p.db.Raw("SELECT * FROM users WHERE id = ?", userId).Scan(&userModel)

// BAD — Scan (FORBIDDEN)
err := p.db.Table("users").Where("id = ?", userId).Scan(&userModel)

// GOOD — query-builder API
err := p.db.WithContext(ctx).
    Model(&userModel).
    Where("id = ?", userId).
    First(&userModel)

// GOOD — complex query with multiple conditions
err := p.db.WithContext(ctx).
    Model(&orderModel).
    Preload("Items").
    Where("user_id = ? AND status = ?", userId, "active").
    Order("created_at DESC").
    Limit(10).
    Find(&orders)

// GOOD — subquery built with the builder (not raw SQL)
err := p.db.WithContext(ctx).
    Model(&orderModel).
    Where("user_id IN (?)",
        p.db.Model(&model.Assignment{}).
            Select("user_id").
            Where("project_id = ?", projectId),
    ).
    Find(&orders)
```

---

### Rule 11: Portable SQL — the BDD Database Is an In-Memory Substitute

BDD replaces the production SQL database with an in-memory SQL substitute (no containers, ever). That substitution is
only representative if persistence code stays inside what every dialect accepts:

- Use the query builder (`Where`, `Order`, `Limit`, `Preload`, `Create`, `Save`, `Delete`) — Rule 10 already
  forbids raw SQL; this is the reason.
- No vendor-only functions, hints or syntax (`ON DUPLICATE KEY`, `RETURNING`, `ILIKE`, `JSON_EXTRACT`, `FOR UPDATE
  SKIP LOCKED`, index hints, `NOW()` in queries). Compute values in Go (`timeutils.Now()`) and pass them in.
- Types the models use must map in every dialect — production and the in-memory substitute (`string`, numbers, `bool`,
  `time.Time`); store ids as strings.
- If a feature truly needs a vendor-only construct, isolate it in one persistence method, document why, and accept that
  BDD does not cover that line — never add a container to the test suite to cover it.

### Rule 12: Database Instances and Schema Ownership

- Each database instance has exactly one construction point, `internal/infra/dependency/database/<name>_db.go`:
  `Get<Name>Db()` returning the database client (the client library's standard handle type — see the database block's
  `models.md`) plus `Set<Name>Db` for tests. A team replaces only that getter's body to use its own database library;
  persistence code keeps receiving the same client type, through its constructor.
- Configuration comes from properties `<Name>Db` / env prefix `<NAME>_DB_` (host, port, user, password, name, params,
  pool settings). Never read connection env vars elsewhere.
- Schema ownership is per instance. **external** (default): another system owns the schema — no migrations folder,
  no `RunMigrations`, no migrate make target; never add migrations for it. **owned**: versioned SQL migrations live in
  `migrations/` (primary) or `migrations/<name>/` and run on startup and via `make migrate-up[-<name>]`.
- In both modes BDD creates tables from the persistence models (the client's auto-migration, `AutoMigrate`, in
  `test/integration/mock/db.go`, test harness only). Production code never auto-migrates.

## Code Examples

### Example 1 — Simple database query

```go
package persistence

import (
    "context"

    "myproject/internal/domain/entity"
    "myproject/internal/integration/adapter"
    "myproject/internal/integration/persistence/model"
    "myproject/pkg/errs"
    "myproject/pkg/dbclient"
    "myproject/pkg/logger"
)

type credentialPersistence struct {
    db dbclient.Client
}

func NewCredentialPersistence(db dbclient.Client) adapter.CredentialPersistence {
    return &credentialPersistence{db: db}
}

func (c *credentialPersistence) GetByUserId(ctx context.Context, userId int64) (*entity.Credential, error) {
    logger.Debug(ctx, "Started", map[string]any{"userId": userId})

    var credentialModel model.Credential
    err := c.db.WithContext(ctx).
        Model(&credentialModel).
        Where("fk_id_user = ?", userId).
        First(&credentialModel)
    if err != nil {
        return nil, errs.DbError(err)
    }

    credential := credentialModel.ToEntity()

    logger.Debug(ctx, "Finished", map[string]any{"userId": userId})
    return &credential, nil
}
```

---

### Example 2 — Complex query with deep preloads

```go
package persistence

import (
    "context"

    "myproject/internal/domain/entity"
    "myproject/internal/integration/adapter"
    "myproject/internal/integration/persistence/model"
    "myproject/pkg/errs"
    "myproject/pkg/dbclient"
    "myproject/pkg/logger"
)

type assignmentPersistence struct {
    db dbclient.Client
}

func NewAssignmentPersistence(db dbclient.Client) adapter.AssignmentPersistence {
    return &assignmentPersistence{db: db}
}

func (p *assignmentPersistence) GetByProjectAndUser(ctx context.Context, projectId, userId int64) (*entity.Assignment, error) {
    logger.Debug(ctx, "Started", map[string]any{"projectId": projectId, "userId": userId})

    var assignmentModel model.Assignment
    err := p.db.WithContext(ctx).
        Model(&assignmentModel).
        Preload("Project.Schedules.Tasks").
        Preload("Credential").
        Where("project_id = ? AND user_id = ?", projectId, userId).
        First(&assignmentModel)
    if err != nil {
        return nil, errs.DbError(err)
    }

    var tasksModel []model.Task
    err = p.db.WithContext(ctx).
        Model(&tasksModel).
        Preload("Item.Schedule").
        Preload("Item.Format.FormatSource").
        Preload("Content").
        Where("item_id IN ? AND user_id = ?", assignmentModel.GetTaskIds(), userId).
        Find(&tasksModel)
    if err != nil {
        return nil, errs.DbError(err)
    }

    tasks := make([]entity.Task, 0)
    for _, taskModel := range tasksModel {
        tasks = append(tasks, taskModel.ToEntity())
    }

    assignment := assignmentModel.ToEntity()
    assignment.Tasks = tasks

    logger.Debug(ctx, "Finished", map[string]any{"projectId": projectId, "userId": userId})
    return &assignment, nil
}
```

Key points:
- Uses deep `Preload` chains to load related data in one query.
- Multiple queries within the same persistence for different parts of the aggregate.
- Converts each model to entity individually, then assembles the aggregate.
- No calls to other persistence files — all data comes from the same DB via Preload.

---

### Example 3 — Cloud storage persistence (non-database)

```go
package persistence

import (
    "bytes"
    "context"
    "fmt"
    "strconv"

    storage "myproject/pkg/contracts/storage"

    "myproject/internal/domain/enums"
    "myproject/internal/integration/adapter"
    "myproject/pkg/logger"
)

type mediaPersistence struct {
    cloudStorage storage.CloudStorage
}

func NewMediaPersistence(cloudStorage storage.CloudStorage) adapter.MediaPersistence {
    return &mediaPersistence{cloudStorage: cloudStorage}
}

func (p *mediaPersistence) Save(ctx context.Context, data []byte, fileName string, mediaType enums.MediaType, projectId, userId int64) (*string, error) {
    logger.Debug(ctx, "Started", map[string]any{
        "projectId": projectId,
        "userId":    userId,
        "fileName":  fileName,
    })

    filePath := strconv.FormatInt(projectId, 10) + "/" + strconv.FormatInt(userId, 10)
    objectKey := filePath + "/" + fileName

    err := p.cloudStorage.Put(ctx, "media-bucket", objectKey, mediaType.String(), bytes.NewReader(data))
    if err != nil {
        return nil, err
    }

    result := fmt.Sprintf("/media-bucket/%s", objectKey)

    logger.Debug(ctx, "Finished", map[string]any{
        "projectId": projectId,
        "userId":    userId,
        "filePath":  result,
    })
    return &result, nil
}
```

Key points:
- Persistence is not just databases — it includes any external data storage (object storage, file stores, etc.).
- Same pattern: debug logs, error passthrough, returns domain types.

---

### Example 4 — Persistence with caching

```go
package persistence

import (
    "context"
    "fmt"

    "myproject/internal/domain/entity"
    "myproject/internal/integration/adapter"
    "myproject/internal/integration/persistence/model"
    "myproject/pkg/errs"
    "myproject/pkg/cacheclient"
    "myproject/pkg/dbclient"
    "myproject/pkg/logger"
)

type configPersistence struct {
    db    dbclient.Client
    cache cacheclient.Client
}

func NewConfigPersistence(db dbclient.Client, cache cacheclient.Client) adapter.ConfigPersistence {
    return &configPersistence{db: db, cache: cache}
}

func (p *configPersistence) GetByKey(ctx context.Context, key string) (*entity.Config, error) {
    logger.Debug(ctx, "Started", map[string]any{"key": key})

    // Try cache
    cacheKey := fmt.Sprintf("config:%s", key)
    var configModel model.Config
    if err := p.cache.Get(ctx, cacheKey, &configModel); err == nil {
        config := configModel.ToEntity()
        logger.Debug(ctx, "Finished (cache hit)", map[string]any{"key": key})
        return &config, nil
    }

    // Fallback to DB
    err := p.db.WithContext(ctx).Where("key = ?", key).First(&configModel)
    if err != nil {
        return nil, errs.DbError(err)
    }

    // Cache for next time (the cache client applies the configured TTL)
    if err := p.cache.Put(ctx, cacheKey, configModel); err != nil {
        logger.Error(ctx, err, "failed to cache config", map[string]any{"key": key})
    }

    config := configModel.ToEntity()
    logger.Debug(ctx, "Finished (cache miss)", map[string]any{"key": key})
    return &config, nil
}
```

---

## Anti-Patterns

### Anti-Pattern 1 — Exported struct (FORBIDDEN)

```go
// BAD — struct is exported
type UserPersistence struct {  // WRONG — must be unexported
    db dbclient.Client
}

// GOOD — unexported struct, exported only via constructor
type userPersistence struct {
    db dbclient.Client
}
```

---

### Anti-Pattern 2 — Returning models instead of entities (FORBIDDEN)

```go
// BAD — returning model to the application layer
func (p *userPersistence) FindById(ctx context.Context, userId int64) (*model.User, error) {  // WRONG
    // ...
}

// GOOD — always return domain entities
func (p *userPersistence) FindById(ctx context.Context, userId int64) (*entity.User, error) {
    // ... query model, then convert
    user := userModel.ToEntity()
    return &user, nil
}
```

---

### Anti-Pattern 3 — Business logic in persistence (FORBIDDEN)

```go
// BAD — business logic in persistence
func (p *userPersistence) FindById(ctx context.Context, userId int64) (*entity.User, error) {
    // ...
    user := userModel.ToEntity()
    if !user.IsActive() {  // WRONG — business decision
        return nil, nil
    }
    return &user, nil
}
```

Persistence retrieves data. Business logic belongs on entities, orchestrated by services.

---

### Anti-Pattern 4 — Caching in domain or application layer (FORBIDDEN)

```go
// BAD — cache in service
func (s *processOrder) Process(ctx context.Context, ...) error {
    cached := s.cache.Get(ctx, "user:1")  // WRONG — service shouldn't know about cache
    // ...
}

// GOOD — cache is hidden inside persistence
// The service just calls: s.findUser.FindById(ctx, 1)
// Persistence handles caching transparently
```

---

### Anti-Pattern 5 — Info-level logs in persistence (WRONG LEVEL)

```go
// BAD — too noisy for production
logger.Info(ctx, "Started", ...)   // WRONG — use Debug for persistence

// GOOD
logger.Debug(ctx, "Started", ...)
```

---

### Anti-Pattern 6 — Raw SQL queries (FORBIDDEN)

```go
// BAD — raw SQL
err := p.db.Raw("SELECT * FROM users WHERE id = ? AND status = 'active'", userId).Scan(&user)

// BAD — Scan instead of First/Find
err := p.db.Table("users").Where("id = ?", userId).Scan(&user)

// GOOD — query-builder API
err := p.db.WithContext(ctx).
    Model(&user).
    Where("id = ? AND status = ?", userId, "active").
    First(&user)
```

---

### Anti-Pattern 7 — Persistence calling another persistence (FORBIDDEN)

```go
// BAD — breaks single responsibility
type orderPersistence struct {
    db              dbclient.Client
    userPersistence adapter.UserPersistence  // WRONG
}

func (p *orderPersistence) FindById(ctx context.Context, orderId int64) (*entity.Order, error) {
    // ...
    user, _ := p.userPersistence.FindById(ctx, order.UserId)  // WRONG
}

// GOOD — use Preload for related data
func (p *orderPersistence) FindById(ctx context.Context, orderId int64) (*entity.Order, error) {
    err := p.db.WithContext(ctx).
        Preload("User").
        Where("id = ?", orderId).
        First(&orderModel)
}
```

Exception: if the data lives in a **different database** (different database client/connection), injecting another persistence adapter is acceptable.

---

## Quick Reference Checklist

When creating or reviewing a persistence file, verify every item:

- [ ] Lives in `internal/integration/persistence/` and declares `package persistence`
- [ ] Struct is **unexported** (`userPersistence`, not `UserPersistence`)
- [ ] Constructor is `New{Name}Persistence(...)` returning `adapter.{Name}Persistence`
- [ ] Implements integration adapter that aggregates use case interfaces
- [ ] Uses models for database interaction, converts to entities via `ToEntity()`
- [ ] Returns domain entities, never models
- [ ] Logs `Started` and `Finished` at **Debug** level with raw inputs/outputs
- [ ] Database errors use `errs.DbError(err)` for auto-detection (other stores return `errs` constructors with codes)
- [ ] Only SQL every dialect accepts (query builder, no vendor-only functions or hints) — BDD runs on an in-memory SQL substitute
- [ ] The database client comes from its single `Get<Name>Db()` getter via the constructor; no `AutoMigrate` outside the test harness
- [ ] Caching (when present) is transparent — domain/application layers don't know
- [ ] Does NOT call other persistence files (use Preload instead, unless different DB)
- [ ] Queries use the query-builder API only — no `Raw()`, no `Scan()`, no raw SQL strings
- [ ] Subqueries use the query-builder API (not raw SQL embedded in strings)
- [ ] No business logic — only data retrieval, conversion, and caching
- [ ] Follows the comments skill — no inline comments, no unnecessary Go doc comments (see comments.md)
