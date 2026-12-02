# Implementation Plan: Lifecycle — graceful shutdown of generated services

**Branch**: `init-013` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-013-lifecycle/spec.md`

## Summary

Every generated Go API gets a framework-free shutdown registry, `pkg/lifecycle` (`Registry` with
`Register(name, Closer)` and `Shutdown(ctx) error`). Exactly one instance exists, built by the infra getter
`lifecycle.GetRegistry()` (`internal/infra/dependency/lifecycle/registry.go`). Each client-opening getter registers
its closer inside its `sync.Once`, right where it builds the client:

- each SQL instance closes its `*sql.DB`;
- Redis calls `Close`;
- SQS gets its own `net/http` transport and releases that transport's idle connections;
- the outbound HTTP client gains a `CloseIdleConnections` method and releases its idle connections.

Setters never register. `application.Start(ctx)` builds the app through the cascade, which registers the clients
first. It then registers the HTTP server last (Fiber `ShutdownWithContext`, gin `http.Server.Shutdown`), serves
until `ctx` is cancelled or serving fails, and then runs `Shutdown` under a `SHUTDOWN_TIMEOUT` deadline (default
`10s`). Shutdown runs in reverse order: server first, clients after. `cmd/server/main.go` owns
`signal.NotifyContext(SIGTERM, SIGINT)`.

The `dependency-injection.md` skill gains the shutdown rule. A new core skill, `pkg-lifecycle.md`, documents the
package. The golden checksums are regenerated on purpose. Only standard-library imports are added, so the
lockfiles don't change.

## Technical Context

**Language/Version**: Go 1.26 (initializr and generated repos).

**Primary Dependencies**: none new. Generated code uses the standard library only (`os/signal`, `syscall`,
`errors`, `net/http`, `sync`, `context`, `fmt`), plus Fiber v2.52 `App.ShutdownWithContext` and
`net/http.Server.Shutdown`, both already in the lockfiles.

**Storage**: N/A (templates only; no initializr runtime change).

**Testing**: the initializr Godog suite (`make bdd-fast`, `make bdd` → `@gate`, `make gate-full` → `@gate_full`). Each
generated repo runs `make validate`, `make bdd` and `make unit`. Its new `test/unit/pkg/lifecycle_test.go` runs in
both `make validate` and `make unit`.

**Target Platform**: generated services on Linux containers / macOS dev (POSIX signals).

**Project Type**: CLI code generator (templates under `templates/go/`).

**Performance Goals**: shutdown bounded by `SHUTDOWN_TIMEOUT` (default 10s).

**Constraints**:
- Epic #4: the architecture is unchanged, and each client has one construction point that returns its standard type.
- Naming is neutral.
- BDD is in-memory with no containers.
- No plugin systems and no reflection.

**Scale/Scope**: 4 client getters, 2 server variants, 1 package, 2 skills, 1 initializr feature file.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI**: no CLI surface change. Generation still needs no network or container.
- [x] **II. Green on arrival**: every touched combination is in `@gate` / `@gate_full`. That covers both servers,
  `postgres`, `mysql`, named `mysql` instances, `redis`, `sqs`, `http-client` and `--auth none`. Each repo runs build,
  `make validate`, `make bdd`, `make unit` and the `go mod tidy` no-op.
- [x] **III. Architecture skills**: `pkg/lifecycle` follows `pkg-generic.md`: no internal or cross-pkg imports, an
  exported interface and an unexported struct. The getter follows `dependency-injection.md` Rules 2–5 (singleton, no
  setter because it is not an external dependency). Startup stays in `application.go`, and signals stay in `cmd/`.
- [x] **IV. BDD-first**: `generate_lifecycle.feature` is written and proven red first. The unit test covers only a
  `pkg/` helper (unit-testing Rule 1). Nothing inner is mocked.
- [x] **V. Only what was selected**: closers live in each block's own getter, and `pkg/lifecycle` is used by every
  repo (the server always registers). Unselected blocks contribute nothing. `pkg-lifecycle.md` is core because the
  package is always present. The drift check stays intact through `make sync-skills`.
- [x] **VI. No secrets**: only `SHUTDOWN_TIMEOUT` (a duration) is added.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-013-lifecycle/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── generated-lifecycle.md
├── checklists/
│   ├── requirements.md
│   └── lifecycle.md
└── tasks.md
```

### Source Code (repository root)

Grouped by the block that owns each path (CLAUDE.md block table; a template path is routed as the generated
repo's path).

```text
templates/go/
├── base/
│   ├── pkg/lifecycle/lifecycle.go.tmpl                          [Packages]  NEW
│   ├── internal/infra/dependency/lifecycle/registry.go.tmpl     [Infra]     NEW  GetRegistry()
│   ├── internal/infra/properties/properties.go.tmpl             [Infra]     ShutdownTimeout / SHUTDOWN_TIMEOUT
│   ├── .env.example.tmpl, README.md.tmpl                        [Templates] SHUTDOWN_TIMEOUT row
│   ├── test/unit/pkg/lifecycle_test.go.tmpl                     [Tests]     NEW
│   └── test/integration/steps/step_definitions_test.go.tmpl     [Tests]     Start(context.Background())
├── blocks/
│   ├── api/cmd/server/main.go.tmpl                              [Infra]     signal.NotifyContext → Start(ctx)
│   ├── api/internal/infra/dependency/http/client.go.tmpl        [Infra]     register "http client"
│   ├── api/pkg/http/client.go.tmpl                              [Packages]  CloseIdleConnections()
│   ├── sql/internal/infra/dependency/database/__db___db.go.tmpl [Infra]     register "<name> database"
│   ├── redis/internal/infra/dependency/database/redis.go.tmpl   [Infra]     register "redis"
│   └── sqs/internal/infra/dependency/database/sqs.go.tmpl       [Infra]     own transport, register "sqs"
├── options/server/fiber/internal/infra/application.go.tmpl      [Infra]     Start(ctx), ShutdownWithContext
├── options/server/gin/internal/infra/application.go.tmpl        [Infra]     Start(ctx), http.Server.Shutdown
└── claude/
    ├── skills/core/dependency-injection.md                      [Skills]    Rule 9 + Rule 8 update + checklist
    ├── skills/core/pkg-lifecycle.md                             [Skills]    NEW
    ├── skills/core/architecture.md                              [Skills]    pkg tree + dependency tree
    ├── skills/blocks/api/pkg-http.md                            [Skills]    CloseIdleConnections in the interface
    └── root/CLAUDE.md.tmpl                                      [Templates] pkg row + layout line
.claude/skills/                                                  synced by make sync-skills
test/integration/features/generate/generate_lifecycle.feature    [Tests]     NEW (initializr BDD)
test/integration/testdata/golden/default.{files,sha256}          [Tests]     regenerated on purpose
```

**Structure Decision**: The work is template payload plus one initializr feature file. There is no change to
initializr's own `internal/` code, because the renderer already embeds every file under `templates/go/base` and
picks block overlays by selection. The block order for the work is Infra (generated `internal/infra`, `cmd`) →
Packages (`pkg/lifecycle`, `pkg/http`) → Tests (generated unit test and harness; initializr feature) → Skills/docs →
golden. Red scenarios are written first.

## Design

### `pkg/lifecycle` (generated)

```go
type Closer func(ctx context.Context) error

type Registry interface {
    Register(name string, closer Closer)
    Shutdown(ctx context.Context) error
}

func NewRegistry() Registry
```

- `Register` appends under a mutex.
- `Shutdown` takes the list under the mutex and empties it, so a second call is a no-op. It then calls each closer
  from last to first with `ctx`, wraps each error as `fmt.Errorf("%s: %w", name, err)`, and returns
  `errors.Join(...)` (nil when there are none).

### Single instance (generated)

`internal/infra/dependency/lifecycle/registry.go`, package `lifecycle`, imports the pkg under the alias `registry`:

```go
var registryOnce sync.Once
var registryInstance registry.Registry

func GetRegistry() registry.Registry { … registry.NewRegistry() … }
```

It has no setter, because it is not an external boundary. It is the only call site of `NewRegistry` outside the unit
test.

### Getters (generated)

Each getter registers inside its `Once`, after the client is built:

| Getter | Closer name | Closer |
|---|---|---|
| `Get<Name>Db` | `"<name> database"` | `sqlDb.Close()` (the `*sql.DB` the pool settings are applied to) |
| `GetRedis` | `"redis"` | `client.Close()` |
| `GetSqs` | `"sqs"` | `transport.CloseIdleConnections()`. The transport is `http.DefaultTransport.(*http.Transport).Clone()`, passed via `config.WithHTTPClient(&http.Client{Transport: transport})` |
| `GetHttpClient` | `"http client"` | `client.CloseIdleConnections()` |

The setters are unchanged and never register.

### Startup (generated)

`cmd/server/main.go`:

```go
ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
err := application.Start(ctx)
stop()
if err != nil { log.Fatal(err) }
```

`application.Start(ctx)` does the same thing on both servers:

1. It builds the app (`server.GetApp()` runs the cascade, so the clients register).
2. It registers the server: Fiber `app.ShutdownWithContext`; gin `httpServer.Shutdown` on the `*http.Server` it
   already builds.
3. It serves in a goroutine and selects on the serve error or `<-ctx.Done()`.
4. It runs `shutdown()`: `context.WithTimeout(context.Background(), ShutdownTimeout)`, logs "Shutting down
   application", calls `GetRegistry().Shutdown`, then logs "Application stopped".
5. It returns `errors.Join(serveErr, shutdownErr)`. gin's `http.ErrServerClosed` counts as nil, and Fiber's `Listen`
   returns nil after a shutdown.

### Properties (generated)

`application.ShutdownTimeout time.Duration` = `parseDuration(os.Getenv("SHUTDOWN_TIMEOUT"), 10*time.Second)`. The
`time` import and `parseDuration` become unconditional. `.env.example` adds `SHUTDOWN_TIMEOUT=10s` after `LOG_LEVEL`,
and the README configuration table adds a row after `LOG_LEVEL`.

### Verification

| Requirement | Locked by |
|---|---|
| FR-001, FR-013 | generated `test/unit/pkg/lifecycle_test.go`, run by `make validate` / `make unit` in every gate repo. `generate_lifecycle.feature` asserts it is generated |
| FR-002 | `generate_lifecycle.feature`: registry getter exists, contains `NewRegistry`; DI skill names `GetRegistry` |
| FR-003–FR-006 | `generate_lifecycle.feature`: per-block content scenarios (named mysql instances, postgres, redis, sqs, http-client) |
| FR-007 | gate repos' in-memory BDD: fakes injected through setters, never closed. Scope-guard: in-memory store getter has no registration |
| FR-008–FR-010 | `generate_lifecycle.feature`: fiber and gin `application.go`, `main.go` contents. Gates compile and run them (BDD starts the app via `Start(context.Background())`) |
| FR-011 | `generate_lifecycle.feature`: properties, `.env.example`, README |
| FR-012 | `generate_lifecycle.feature`: generated DI and pkg-lifecycle skills; `@skill_drift` |
| FR-014 | `golden_output.feature` (regenerated golden) |
| FR-015 | every `@gate` / `@gate_full` repo's `make bdd` |
| FR-016 | `@gate` `go mod tidy` no-op; `make templates-gomod` not run (no import of a new module) |

## Complexity Tracking

No violations.
