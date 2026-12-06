# Research: Lambda runtime (INIT-024)

## R1 — Runtime as a catalog block kind

- **Decision**: a new block kind `runtime`, with one row `lambda` and `requires: ["api"]`, chosen by `--runtime`.
  `server` is the default and means "no runtime block".
- **Rationale**: The task owner wants Lambda kept apart from entrypoints. As a block, the runtime reuses everything
  blocks already have: overlay directory, skills, options (INIT-027's `deploy`), `requires`, lock atoms and `has`
  in templates.
- **Alternatives**: a plain enum outside the catalog (rejected: options, skills and lockfiles would need a second
  mechanism); an entrypoint row (rejected by the task owner).

## R2 — Run-mode selection inside the generated binary

- **Decision**: `RUN_MODE=lambda`, read by `internal/infra/application.go`. The worker's `Validate` accepts it when
  lambda is selected. Without worker, `server/lambda.Validate` checks `api|lambda`. Defaults: `api` without worker,
  `all` with worker.
- **Rationale**: This follows the existing `RUN_MODE` pattern (issue constraint), keeps one binary, and leaves local
  runs untouched.
- **Alternatives**: auto-detecting `AWS_LAMBDA_RUNTIME_API` (rejected by the task owner, since an explicit mode is
  testable in BDD).

## R3 — Function URL to server translation

- **Decision**: generated code in `internal/infra/server/lambda/` turns the v2 event into an `*http.Request` and serves
  it through the selected server's `http.Handler`: gin's engine directly, fiber through
  `github.com/gofiber/fiber/v2/middleware/adaptor.FiberApp`. A small buffering `ResponseWriter` collects the response.
- **Rationale**: There is no new third-party dependency besides `aws-lambda-go`, and one translator serves both
  servers. The fiber adaptor ships inside the fiber module that is already locked.
- **Alternatives**: `awslabs/aws-lambda-go-api-proxy` (rejected: one adapter per server, an extra dependency tree,
  and it lags fiber/gin releases); `fiber.App.Test` (rejected: it is meant for tests and has a timeout semantic).

## R4 — Event dispatch

- **Decision**: the handler is registered as `func(ctx, json.RawMessage) (any, error)`. It probes the shape: a
  `requestContext.http.method` means a Function URL event; `Records[*].eventSource == "aws:sqs"` means SQS; a
  top-level `job` string means a scheduled job; anything else is `unsupported event`.
- **Rationale**: One function can serve all three sources, which is the issue comment's goal. The probes are
  disjoint field paths.
- **Alternatives**: separate binaries per source (rejected: that contradicts "one deployable").

## R5 — SQS consumption and partial failures

- **Decision**: `internal/integration/entrypoint/consumer/sqs.go` is a batch consumer adapter for one queue. It
  decodes the body into `T`, reads the type from the String attribute `type`, maps attributes to context through the
  messaging hook, calls the consumer controller, and returns the ids of failed records. Infra groups records by the
  queue name in `eventSourceARN` (verbatim compare with `ITEMS_COMMANDS_QUEUE`); records from an unknown queue fail.
  The response is `events.SQSEventResponse{BatchItemFailures}`. With `otel`, each record runs inside the worker's
  `traced` wrapper.
- **Rationale**: This mirrors the RabbitMQ consumer adapter (integration owns the decoding, infra owns the wiring),
  and the task owner decided that every failure is reported.

## R6 — Scheduled jobs

- **Decision**: `{"job": name}` calls `server.GetWorker().RunJob(ctx, name)`. The cron scheduler is never started in
  lambda mode. `RunJob` already applies the lock (with redis) and records the status.
- **Rationale**: This reuses the job runner unchanged, as the issue comment asked.

## R7 — Messaging family under lambda + worker

- **Decision**: the catalog gains `familyRequires`. The `lambda` row declares `family: messaging` with
  `familyRequires: ["worker"]`, so lambda + worker joins the messaging family and gets `message.go` and the hooks.
  Publisher-only files in `blocks/messaging/` are wrapped in `[[if has "sqs" "rabbitmq"]]`.
- **Rationale**: The consumer needs the message envelope and the attribute hooks. Publishing code must not appear
  without a publisher (principle V). The guard leaves the output unchanged for every selection that had the family
  before.
- **Alternatives**: duplicating `message.go` into `blocks/lambda/` (rejected: two sources of truth); moving it into
  `blocks/worker/` (rejected: it would change worker-only output).

## R8 — Generated BDD in lambda mode

- **Decision**: a `@run_mode_lambda` pass (`RUN_MODE=lambda go test ./test/integration/steps/`), added to `make bdd`
  and `make tests` under lambda. In that pass the suite bootstrap skips `application.Start` (which would enter the
  runtime loop) and invokes `serverDependency.GetLambdaHandler().Invoke` with synthesized JSON events. The default
  pass excludes `@run_mode_lambda`.
- **Rationale**: This is in-process, needs no emulator, and drives the real handler wired with the real getters.

## R9 — Otel and lifecycle in lambda mode

- **Decision**: after each invocation, `telemetry.GetTracerProvider().ForceFlush(ctx)` runs (only when otel is
  selected). `lambda.WithEnableSIGTERM` runs the lifecycle registry shutdown.
- **Rationale**: A frozen sandbox drops buffered spans, and the lifecycle contract must hold in every mode.

## R10 — AWS endpoint on Lambda (raised by INIT-027)

- **Decision**: under lambda, `AWS_ENDPOINT_URL` defaults to `""`, and the sqs getter sets `BaseEndpoint` only when
  the value is non-empty.
- **Rationale**: Otherwise a deployed publisher calls `localhost:9324`. Setting the variable globally would redirect
  every AWS SDK client.

## R11 — Lockfiles

- **Decision**: `scripts/lockfiles` treats an available runtime block that requires a base as an add-on atom,
  `<base>+lambda` with args `--runtime lambda`, plus the `otel` pairs (`+lambda+otel`), as worker is treated today.
  The renderer adds the suffix `lambda`.
- **Rationale**: The atom model already composes add-ons, and `make templates-gomod` regenerates the atoms.
