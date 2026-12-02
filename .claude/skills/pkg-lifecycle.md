---
name: Package - lifecycle (Shutdown Registry)
description: This skill should be used when the user asks to "close a connection on shutdown", "add graceful shutdown", "register a closer", "drain a consumer", "stop a job on SIGTERM", "flush telemetry on exit", or mentions anything about the pkg/lifecycle/ package or the shutdown registry.
version: 1.0.0
---

# Package: lifecycle — Shutdown Registry

The `lifecycle` package is a small, framework-free registry of named closers. Factories register how to close what
they open; on shutdown the registry runs every closer in reverse order of registration with one deadline, keeps
going when one fails, and reports every failure.

**Location:** `pkg/lifecycle/`

**Single instance:** `lifecycle.GetRegistry()` in `internal/infra/dependency/lifecycle/registry.go`. That getter is
the only place a registry is constructed — **register your closer there**, from the factory that opens the resource
(see `dependency-injection.md`, Rule 9).

---

## Architecture

```
pkg/lifecycle/
└── lifecycle.go    ← Closer, Registry, NewRegistry()
```

---

## API

> **Note:** Comments in code examples throughout this skill are for teaching purposes only. In actual code, follow the comments skill — no inline comments inside function bodies (see `comments.md`).

```go
type Closer func(ctx context.Context) error

type Registry interface {
    Register(name string, closer Closer)
    Shutdown(ctx context.Context) error
}

func NewRegistry() Registry
```

| Operation | Behaviour |
|---|---|
| `Register(name, closer)` | Appends a named closer. Safe for concurrent use. |
| `Shutdown(ctx)` | Takes the registered closers and empties the registry, then calls them **last-registered-first**, each with `ctx`. Every closer runs even when one fails. Returns `errors.Join` of `"<name>: <err>"` (nil when all succeed; `errors.Is` sees the original errors). A second call does nothing and returns nil. |

---

## Usage

### Registering from a factory

```go
// File: internal/infra/dependency/database/orders_db.go
func GetOrdersDb() *gorm.DB {
    if ordersDbInstance == nil {
        ordersDbOnce.Do(func() {
            db, err := gorm.Open(mysql.Open(mySqlDsn(config)), &gorm.Config{})
            // ... error handling and pool settings on sqlDb ...
            lifecycle.GetRegistry().Register("orders database", func(context.Context) error {
                return sqlDb.Close()
            })
            ordersDbInstance = db
        })
    }
    return ordersDbInstance
}
```

### Registering intake that must drain

Intake (an HTTP server, a message consumer, a background job) registers **after** the clients it uses, so it stops
first. Its closer must stop taking new work and wait for in-flight work until `ctx` is done:

```go
lifecycle.GetRegistry().Register("http server", app.ShutdownWithContext)
lifecycle.GetRegistry().Register("orders consumer", func(ctx context.Context) error {
    return consumer.Stop(ctx)
})
```

### Registering a provider that flushes

```go
lifecycle.GetRegistry().Register("tracer provider", provider.Shutdown)
```

### Running the shutdown

`application.Start(ctx)` serves until `ctx` (cancelled on SIGTERM/SIGINT by `cmd/`) is done, then:

```go
ctx, cancel := context.WithTimeout(context.Background(), properties.Properties().Application.ShutdownTimeout)
defer cancel()
err := lifecycle.GetRegistry().Shutdown(ctx)
```

`SHUTDOWN_TIMEOUT` (default `10s`) bounds the closers that wait on the context. Closers that only release local
resources (`Close()` on a pool or client) return promptly.

---

## Testing

The package is unit-tested in `test/unit/pkg/lifecycle_test.go` (reverse order, context propagation, failures
joined and named, second shutdown is a no-op). BDD scenarios never stop the shared in-process server, and fakes
injected through setters are never registered, so the BDD suite stays in-memory.

---

## Key Rules

- **No internal imports** — standalone package
- **No cross-pkg imports** — fully self-contained
- **One instance** — built only by `lifecycle.GetRegistry()`; never call `NewRegistry()` elsewhere in `internal/`
- **Register where you open** — inside the factory's `sync.Once`, never from a setter, never from `application.go`
  for a client
- **Neutral names** — name closers after what they close (`"orders database"`, `"redis"`, `"http client"`)
- **Copy-ready** — can be dropped into any Go project
