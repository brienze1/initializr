# Research: Lifecycle (INIT-013)

## R1 — Where the registry lives and how it is tested

- **Decision**: The generic mechanism is `pkg/lifecycle` (`Registry`, `Closer`, `NewRegistry`), unit-tested in
  `test/unit/pkg/lifecycle_test.go`. Exactly one instance is built, by the infra getter
  `internal/infra/dependency/lifecycle/registry.go` → `GetRegistry()`.
- **Rationale**: The generated `unit-testing.md` (Rule 1) limits unit tests to domain and `pkg/` and forbids testing
  factories. `pkg-generic.md` describes exactly this kind of copy-ready, framework-free helper. The getter keeps "one
  construction point" and the existing DI pattern. The supervisor decided option A in clarify.
- **Alternatives**: `internal/infra/lifecycle` plus an infra unit test was rejected because it needs a skill exception.
  Driving signals through BDD was rejected, because the suite shares one in-process server, so stopping it or
  signalling the test process breaks the rest of the run.

## R2 — Closing each client

- **SQL**: GORM exposes the `*sql.DB` the getter already uses for pool settings, and `Close()` releases the pool.
- **Redis**: `redis.UniversalClient.Close()`.
- **SQS**: `*sqs.Client` (aws-sdk-go-v2 v1.48) has no `Close`. The SDK's default `awshttp.BuildableClient` exposes no
  `CloseIdleConnections`, and its `GetTransport()` returns a copy (checked in `aws/transport/http/client.go`). The only
  handle is a transport the getter owns: `http.DefaultTransport.(*http.Transport).Clone()`, passed through
  `config.WithHTTPClient(&http.Client{Transport: transport})`. The closer is `transport.CloseIdleConnections()`. This
  is standard library only, and `GetSqs` keeps returning the same `aws.SqsApi`.
- **Outbound HTTP**: `pkg/http.Client` gains `CloseIdleConnections()`, delegating to the wrapped `*http.Client`. The
  only implementation is `customHttp`. Its consumers, the JWK webservice and the enrichment webservice, only call `Do`.
- **Alternatives**: no-op closers for SQS were rejected because they would claim a close that does nothing.
  Wrapping clients in initializr-private types was rejected because epic #4 constraint 4 forbids it.

## R3 — Stopping intake

- **Fiber v2.52**: `App.ShutdownWithContext(ctx)` stops the listeners and waits for open connections until `ctx` ends.
  `ShutdownWithTimeout(d)` is a wrapper around it. The context form lets the server and the clients share the one
  shutdown deadline. After it, `Listen` returns nil.
- **gin**: the generated `application.go` already builds an `*http.Server`. `Shutdown(ctx)` is graceful, and
  `ListenAndServe` then returns `http.ErrServerClosed`, which is treated as success.
- The server is registered after `GetApp()` has run the cascade, so it is the last entry and stops first.

## R4 — Signals and the BDD harness

- **Decision**: `main` builds `signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)` and calls
  `application.Start(ctx)`. The generated harness calls `application.Start(context.Background())`.
- **Rationale**: the brief says "main handles SIGTERM/SIGINT", and a context-driven `Start` stays testable and
  signal-agnostic.

## R5 — Timeout default

- **Decision**: `SHUTDOWN_TIMEOUT`, default `10s`, parsed with the existing `parseDuration` (an invalid value falls
  back to the default).
- **Rationale**: it stays under the common 30s orchestrator grace period and leaves headroom for client closes.

## R6 — Lockfiles and golden

- New generated imports are standard library only (`os/signal`, `syscall`, `errors`, `fmt`, `net/http`), so no module
  changes and no `make templates-gomod`. The `@gate` tidy check proves this.
- The default output changes in `cmd/server/main.go`, `internal/infra/application.go`, `properties.go`,
  `.env.example`, `README.md`, `CLAUDE.md`, the http client getter and `pkg/http`, the skills and the test harness.
  New files are `pkg/lifecycle/lifecycle.go`, `internal/infra/dependency/lifecycle/registry.go`,
  `test/unit/pkg/lifecycle_test.go` and `.claude/skills/pkg-lifecycle.md`. The golden `default.files` and
  `default.sha256` are regenerated from `new go --name orders --module github.com/acme/orders`.
  `migrations.sha256` is unaffected.
