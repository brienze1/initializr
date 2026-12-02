# Contract: lifecycle in a generated repository

Consumers of this contract are teams editing generated repos and the follow-up tasks #8 (consumers/jobs) and #10
(tracer provider).

## Package `pkg/lifecycle`

```go
type Closer func(ctx context.Context) error

type Registry interface {
    Register(name string, closer Closer)
    Shutdown(ctx context.Context) error
}

func NewRegistry() Registry
```

- Shutdown order: reverse of registration. Each closer receives the shutdown context.
- Failures: every closer runs; the result is `errors.Join` of `fmt.Errorf("%s: %w", name, err)` (`errors.Is` works).
- Idempotence: a second `Shutdown` returns nil and calls nothing.

## Infra

- `internal/infra/dependency/lifecycle.GetRegistry() registry.Registry` — the only construction point; no setter.
- A getter that opens something registers inside its `sync.Once`, after building it:
  `lifecycle.GetRegistry().Register("<neutral name>", <closer>)`. A `Set…` setter never registers.
- Intake (HTTP server today; consumers and jobs later) registers after the clients it uses, so it stops first.
- `application.Start(ctx context.Context) error` serves until `ctx` is done, then shuts down within
  `properties.Properties().Application.ShutdownTimeout`.
- `cmd/server/main.go` cancels that context on SIGTERM/SIGINT.

## Configuration

| Variable | Default | Meaning |
|---|---|---|
| `SHUTDOWN_TIMEOUT` | `10s` | upper bound for stopping intake, draining in-flight work and closing clients |
