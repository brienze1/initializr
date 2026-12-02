---
description: "Task list for INIT-013 Lifecycle"
---

# Tasks: Lifecycle — graceful shutdown of generated services

**Input**: Design documents from `specs/INIT-013-lifecycle/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/generated-lifecycle.md, quickstart.md

**Tests**: MANDATORY (constitution IV, BDD-first). `test/integration/features/generate/generate_lifecycle.feature` is
written and proven red before any template changes. The generated repo's `pkg/` unit test is part of the payload.

**Organization**: grouped by user story. Inside each story, work follows CLAUDE.md block order (template paths are
routed as the generated repo's paths): Infrastructure (`internal/infra/**`, `cmd/**`; skills `dependency-injection.md`,
`properties.md`, `rest-router.md`) → Packages (`pkg/**`; `pkg-generic.md` + `pkg-<name>.md`) → Tests (`test/**`; bdd-*
skills, `testing-setup.md`, `unit-testing.md`).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an incomplete task)
- **[Story]**: the user story the task belongs to (US1, US2, US3)

---

## Phase 1: Setup

- [x] T001 Confirm branch `init-013` is rebased on a freshly fetched `origin/main` (`git fetch origin && git rebase origin/main`)
- [x] T002 Load the Tests block skills (`.claude/skills/bdd-testing.md`, `bdd-feature-files.md`, `bdd-step-definitions.md`, `testing-setup.md`, `mock-generic.md`) before writing feature files

---

## Phase 2: Foundational (red BDD first)

**⚠️ CRITICAL**: no template is changed until these scenarios are proven red.

- [x] T003 Write `test/integration/features/generate/generate_lifecycle.feature` (tags `@all @lifecycle`) using only existing generic steps (`I run initializr with args`, `the file … should exist`, `the file … should contain`, `the file … should not contain`, `the path … should not exist`), with these scenarios:
  - `@lifecycle_default` covers the default generation:
    - `pkg/lifecycle/lifecycle.go` contains `func NewRegistry() Registry`.
    - `internal/infra/dependency/lifecycle/registry.go` contains `func GetRegistry()` and `NewRegistry()`, and does not contain `func SetRegistry`.
    - `cmd/server/main.go` contains `signal.NotifyContext` and `syscall.SIGTERM`.
    - `internal/infra/application.go` contains `func Start(ctx context.Context) error`, `ShutdownWithContext` and `GetRegistry().Shutdown`.
    - `internal/infra/properties/properties.go` contains `SHUTDOWN_TIMEOUT`.
    - `.env.example` contains `SHUTDOWN_TIMEOUT=10s`, and `README.md` contains `SHUTDOWN_TIMEOUT`.
    - `internal/infra/dependency/http/client.go` contains `Register("http client"`.
    - `pkg/http/client.go` contains `CloseIdleConnections()`.
    - `test/unit/pkg/lifecycle_test.go` exists.
    - `test/integration/steps/step_definitions_test.go` contains `application.Start(context.Background())`.
    - Scope guard: `internal/infra/dependency/database/memory_store.go` does not contain `GetRegistry`.
  - `@lifecycle_gin` covers `--server gin`: `application.go` contains `Register("http server", httpServer.Shutdown)` and `http.ErrServerClosed`, and does not contain `ShutdownWithContext`.
  - `@lifecycle_named_dbs` covers `--with mysql:orders,mysql:catalog`: `orders_db.go` contains `Register("orders database"`, and `catalog_db.go` contains `Register("catalog database"`.
  - `@lifecycle_postgres` covers `--with postgres`: `main_db.go` contains `Register("main database"`.
  - `@lifecycle_clients` covers `--with redis,sqs,http-client`:
    - `redis.go` contains `Register("redis"`.
    - `sqs.go` contains `Register("sqs"`, `config.WithHTTPClient` and `CloseIdleConnections()`.
    - `client.go` contains `Register("http client"`.
  - `@lifecycle_auth_none` covers `--auth none` (scope guard): the path `internal/infra/dependency/http/client.go` does not exist, and `application.go` still registers the server.
  - `@lifecycle_skills` covers the default generation's skills:
    - `.claude/skills/dependency-injection.md` contains `GetRegistry` and `Register`.
    - `.claude/skills/pkg-lifecycle.md` exists and contains `Shutdown(ctx context.Context) error`.
    - `.claude/skills/pkg-http.md` contains `CloseIdleConnections`.
    - `CLAUDE.md` contains `pkg-lifecycle.md`.
- [x] T004 Run `make bdd TAG=@lifecycle` and record that every `@lifecycle` scenario fails (red) for the missing file or content, not for an undefined step
- [x] T005 Commit and push the red feature to `init-013` (`test(INIT-013): red BDD scenarios for the lifecycle registry`)

**Checkpoint**: red proven; template work may begin.

---

## Phase 3: User Story 1 — A generated service stops gracefully (P1) 🎯 MVP

**Goal**: the registry exists, main/startup drive it from signals with a timeout, on both servers.

**Independent Test**: `make bdd TAG="@lifecycle_default,@lifecycle_gin,@lifecycle_auth_none"` is green. The generated
repo's `make unit` runs the registry test.

### Infrastructure block (generated `internal/infra/**`, `cmd/**`)

- [x] T006 [US1] Re-read the Infrastructure skills `templates/go/claude/skills/core/dependency-injection.md` and `properties.md`, plus the server option's `rest-router.md`, `comments.md` and `naming-conventions.md`
- [x] T007 [US1] Create `templates/go/base/internal/infra/dependency/lifecycle/registry.go.tmpl`:
  - package `lifecycle`, importing `registry "[[.Module]]/pkg/lifecycle"`;
  - `registryOnce sync.Once`, `registryInstance registry.Registry`;
  - `GetRegistry()` builds `registry.NewRegistry()` once;
  - no setter.
- [x] T008 [US1] Edit `templates/go/base/internal/infra/properties/properties.go.tmpl`:
  - add `ShutdownTimeout time.Duration` to `application`, set from `parseDuration(os.Getenv("SHUTDOWN_TIMEOUT"), 10*time.Second)`;
  - make the `time` import and `parseDuration` unconditional.
- [x] T009 [US1] Edit `templates/go/blocks/api/cmd/server/main.go.tmpl`:
  - `ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)`;
  - `err := application.Start(ctx)`, then `stop()`, then `log.Fatal(err)` if `err != nil`.
- [x] T010 [US1] Rewrite `templates/go/options/server/fiber/internal/infra/application.go.tmpl`:
  - `Start(ctx context.Context) error` gets `app := server.GetApp()`;
  - registers `lifecycle.GetRegistry().Register("http server", app.ShutdownWithContext)`;
  - logs "Starting application", then `Listen` in a goroutine sending to a buffered channel;
  - `select` on the channel or `ctx.Done()`;
  - returns `errors.Join(serveErr, shutdown())`.
  - `shutdown()` does `context.WithTimeout(context.Background(), properties.Properties().Application.ShutdownTimeout)`, logs "Shutting down application" with the timeout, calls `GetRegistry().Shutdown`, logs "Application stopped", and returns the error.
- [x] T011 [US1] Rewrite `templates/go/options/server/gin/internal/infra/application.go.tmpl` the same way:
  - build `httpServer` as today and register `lifecycle.GetRegistry().Register("http server", httpServer.Shutdown)`;
  - serve with `ListenAndServe` in a goroutine;
  - map `http.ErrServerClosed` to nil.
- [x] T012 [US1] Run `make sort-imports` (the generated build is checked in T018, once `pkg/lifecycle` from T014 exists)

### Packages block (generated `pkg/**`)

- [x] T013 [US1] Re-read `templates/go/claude/skills/core/pkg-generic.md`, `comments.md` and `naming-conventions.md`
- [x] T014 [US1] Create `templates/go/base/pkg/lifecycle/lifecycle.go.tmpl` per contracts/generated-lifecycle.md:
  - `Closer`, the `Registry` interface, an unexported `registry` struct with a mutex and named entries, and `NewRegistry()`;
  - `Shutdown` snapshots and empties the list, runs closers last to first, wraps errors as `"%s: %w"`, and returns `errors.Join`.

### Tests block (generated `test/**`)

- [x] T015 [US1] Re-read `templates/go/claude/skills/core/unit-testing.md`, `testing-setup.md` and `bdd-testing.md`
- [x] T016 [P] [US1] Create `templates/go/base/test/unit/pkg/lifecycle_test.go.tmpl` (package `pkg_test`, table-free where cases differ in shape). It covers:
  - reverse order and the same context value reaching every closer;
  - a failing closer not stopping the others, with the joined error naming it and `errors.Is` matching;
  - a second `Shutdown` that calls nothing and returns nil.
- [x] T017 [P] [US1] Edit `templates/go/base/test/integration/steps/step_definitions_test.go.tmpl`: `startApp` calls `application.Start(context.Background())`
- [x] T018 [US1] Generate a default repo and a `--server gin` repo, then run `make setup && make validate && make bdd && make unit` in each (green)

**Checkpoint**: `@lifecycle_default` minus client/skill assertions, `@lifecycle_gin` and `@lifecycle_auth_none` are green.

---

## Phase 4: User Story 2 — Every client is closed at its single construction point (P1)

**Goal**: each client-opening getter registers its closer; setters do not.

**Independent Test**: `make bdd TAG="@lifecycle_named_dbs,@lifecycle_postgres,@lifecycle_clients,@lifecycle_default"`
is green. The gate repos stay green in memory.

### Infrastructure block

- [x] T019 [US2] Re-read `templates/go/claude/skills/core/dependency-injection.md` (block switch from Tests)
- [x] T020 [P] [US2] Edit `templates/go/blocks/sql/internal/infra/dependency/database/__db___db.go.tmpl`: after the pool settings, add `lifecycle.GetRegistry().Register("[[.Db.Name]] database", func(context.Context) error { return sqlDb.Close() })`. The setter is unchanged.
- [x] T021 [P] [US2] Edit `templates/go/blocks/redis/internal/infra/dependency/database/redis.go.tmpl`: build `client := redis.NewClient(...)`, assign it, then `Register("redis", func(context.Context) error { return client.Close() })`
- [x] T022 [P] [US2] Edit `templates/go/blocks/sqs/internal/infra/dependency/database/sqs.go.tmpl`:
  - `transport := http.DefaultTransport.(*http.Transport).Clone()`;
  - add `config.WithHTTPClient(&http.Client{Transport: transport})`;
  - after building the client, `Register("sqs", func(context.Context) error { transport.CloseIdleConnections(); return nil })`.
- [x] T023 [P] [US2] Edit `templates/go/blocks/api/internal/infra/dependency/http/client.go.tmpl`: build `client := httpClient.HttpClient(...)`, assign it, then `Register("http client", func(context.Context) error { client.CloseIdleConnections(); return nil })`

### Packages block

- [x] T024 [US2] Re-read `pkg-generic.md` and `templates/go/claude/skills/blocks/api/pkg-http.md`
- [x] T025 [US2] Edit `templates/go/blocks/api/pkg/http/client.go.tmpl`: add `CloseIdleConnections()` to `Client`, with `customHttp.CloseIdleConnections()` delegating to `c.client.CloseIdleConnections()`
- [x] T026 [US2] Run `make sort-imports`. Generate `--with mysql:orders,mysql:catalog`, `--with postgres,redis,sqs,http-client` and `--server gin --with mysql,redis,sqs` repos, then run `make setup && make validate && make bdd && make unit` and the `go mod tidy` no-op in each (green; no lockfile change, so no `make templates-gomod`)

**Checkpoint**: all client scenarios are green.

---

## Phase 5: User Story 3 — A team replacing a getter keeps the shutdown contract (P2)

**Goal**: the skills document the contract neutrally.

**Independent Test**: `make bdd TAG="@lifecycle_skills,@skill_drift"` is green.

- [x] T027 [US3] Edit `templates/go/claude/skills/core/dependency-injection.md`:
  - Rule 8: `Start(ctx)`, and the main example with `signal.NotifyContext`.
  - Add Rule 9 "Shutdown — register what you open":
    - the registry getter is the only construction point;
    - register inside the getter's `Once`, after building;
    - setters never register;
    - the order is reverse, and intake registers after its clients, so it stops first;
    - replacing a getter body keeps the `Register` line;
    - consumers, jobs and telemetry providers register the same way.
  - Add Anti-Pattern 9: closing clients elsewhere, or registering from a setter.
  - Add checklist items.
  - Update Examples 1–3 and 7–8 to match the generated code.
- [x] T028 [P] [US3] Create `templates/go/claude/skills/core/pkg-lifecycle.md`:
  - front matter, purpose, location, the API from the contract;
  - "the single instance is `lifecycle.GetRegistry()`; register your closer there";
  - the behaviour rules and the unit test location; neutral examples only.
- [x] T029 [P] [US3] Edit `templates/go/claude/skills/core/architecture.md`: add `lifecycle/ → Skill: pkg-lifecycle` to the pkg tree and `lifecycle/registry.go` to the dependency tree
- [x] T030 [P] [US3] Edit `templates/go/claude/skills/blocks/api/pkg-http.md`: add `CloseIdleConnections()` to the documented `Client` interface and implementation
- [x] T031 [P] [US3] Edit `templates/go/claude/root/CLAUDE.md.tmpl`: add `lifecycle` to the `pkg/` layout line and `.claude/skills/pkg-lifecycle.md` to the Packages row
- [x] T032 [P] [US3] Edit `templates/go/base/.env.example.tmpl` (add `SHUTDOWN_TIMEOUT=10s` after `LOG_LEVEL`) and `templates/go/base/README.md.tmpl` (add the row `SHUTDOWN_TIMEOUT` | `10s` | … after `LOG_LEVEL`)
- [x] T033 [US3] Run `make sync-skills` and `make bdd TAG="@lifecycle,@skill_drift"` (green)

---

## Phase 6: Polish & Cross-Cutting

- [x] T034 Regenerate `test/integration/testdata/golden/default.files` and `default.sha256` from `initializr new go --name orders --module github.com/acme/orders` (quickstart step 3), then run `make bdd TAG=@golden` (green). Confirm `migrations.sha256` is untouched.
- [x] T035 Neutral-naming sweep: grep the changed templates and skills for company/product/vendor names beyond the imported open-source modules. Expect zero hits.
- [x] T036 Run `make bdd-fast`, `make validate` and `make gate-full` (all green)
- [x] T036a Smoke (SC-002, quickstart step 4): generate the default repo and `go build -o /tmp/svc ./cmd/server`. Start it with `LOG_LEVEL=INFO`, `curl /health`, then send SIGTERM. Expect the "Shutting down application" and "Application stopped" logs and exit status 0. In-flight draining is the documented graceful-shutdown contract of Fiber `ShutdownWithContext` / `net/http` `Server.Shutdown`, which the registry calls first.
- [x] T037 Run `/refactor-diff` until clean, then rerun T036's targets
- [x] T038 Rebase on `origin/main` right before the PR:
  - on a golden conflict, regenerate the golden (T034);
  - on a `templates/go/modules/**` conflict, take origin/main's side and run `make templates-gomod`.
- [ ] T039 Open the PR. Its body states that the golden was regenerated on purpose and lists the changed default files. Wait for `validate` + `gate-full`, run `gh pr merge --merge` once green, then comment on #9 with the PR link and the merge commit.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 (red) → US1 → US2 (needs the `GetRegistry` getter from T007 and the package from T014) → US3
  (documents what US1/US2 built) → Polish.
- Inside US1: Infra (T007–T012), then Packages (T014), then Tests (T016–T018). The first generated build is T018,
  after both exist.
- T034 (golden) runs after every default-output change (US1, US2, US3).

## Parallel Opportunities

- T016 ∥ T017 (different test files).
- T020 ∥ T021 ∥ T022 ∥ T023 (one getter each).
- T028 ∥ T029 ∥ T030 ∥ T031 ∥ T032 (different docs).

## Implementation Strategy

MVP is US1 (the registry plus server shutdown with the timeout). US2 then makes it close real clients. US3 makes the
contract durable for teams and for #8/#10. Each phase ends green and shippable.
