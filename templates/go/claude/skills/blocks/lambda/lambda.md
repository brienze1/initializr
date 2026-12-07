---
name: Lambda Runtime (Clean Architecture)
description: This skill should be used when the user asks to "run on Lambda", "add a Function URL route", "consume an SQS event on Lambda", "trigger a job from a schedule", "build the bootstrap", "report batch item failures", or mentions anything about internal/infra/server/lambda/, RUN_MODE=lambda or make build-lambda.
version: 1.0.0
---

# Lambda Runtime — Golang Clean Architecture

The Lambda runtime is **infrastructure only**. It translates a Lambda event into the same call a server would make —
an HTTP request into the router, a message into a consumer controller, a job name into the job runner — so domain,
application and integration code never know which runtime serves them. Nothing under `internal/integration/` imports
`github.com/aws/aws-lambda-go/lambda`; only the event types reach the SQS consumer port.

---

## Core Rules

### Rule 1: Run Modes

One binary (`./cmd/server`) serves every mode, picked by `RUN_MODE` at startup:

| Mode | What runs |
|---|---|
| `api` | HTTP on `PORT` (local stacks and containers) |
| `worker` / `all` | with the worker only: consumers and jobs, with or without the HTTP routes |
| `lambda` | `lambda.StartWithOptions(handler.Invoke, ...)`; no listener, no scheduler, no broker consumer starts |

An unknown mode stops the start with `invalid RUN_MODE "<mode>"` and the list of allowed values. SIGTERM runs the same
lifecycle shutdown as the server.

### Rule 2: Event Dispatch

`internal/infra/server/lambda/handler.go` has one method, `Invoke(ctx, json.RawMessage) (any, error)`, that looks at the
event's shape and nothing else:

| Shape | Goes to |
|---|---|
| `requestContext.http.method` present | Function URL (payload v2) → HTTP handler |
| `Records[]`, every `eventSource` is `aws:sqs` (worker) | the SQS consumer registered for the record's queue |
| a `job` key (worker) | `Worker.RunJob(ctx, job)` |
| anything else | invocation error `unsupported event` |

Never branch on the function name, an environment variable or the invocation source ARN.

### Rule 3: How a Request Reaches a Controller

```
Function URL event
  → server/lambda/function_url.go      (event → *http.Request: method, rawPath?rawQueryString, headers, cookies, body)
  → dependency/server/http_handler.go  GetHttpHandler(): the server's router as an http.Handler
  → router → route groups → middlewares → controller   (exactly as under RUN_MODE=api)
  → server/lambda/response_writer.go   (status, headers, Set-Cookie → cookies, text or base64 body)
```

New routes need **no** Lambda change: add them to `internal/integration/entrypoint/route/` as usual and both runtimes
serve them. Authentication, validation and error handling stay in their middlewares and controllers.

### Rule 4: SQS Contract and Batch Failures

- The queue name is the last segment of `eventSourceARN`, compared verbatim with the property
  (`ITEMS_COMMANDS_QUEUE`, resolved through `messaging.NameResolver`).
- The body is the payload JSON; the type is the `type` String attribute; the other String attributes go to
  `AttributesToContext` (trace context included).
- Records are handled one at a time, in event order. Every record that fails — handler error (retryable or not),
  undecodable body, unsupported type, unknown queue — is returned in `batchItemFailures`. The deploying stack enables
  `ReportBatchItemFailures` and a redrive policy, so a poison message reaches the dead-letter queue after
  `maxReceiveCount` deliveries. Never swallow a failure to keep the batch green.

### Rule 5: Scheduled Contract

A schedule (EventBridge Scheduler) invokes the function with `{"job":"<name>"}`. The job runs through the worker's job
runner, so locks and the `/health` outcome apply. An unknown job fails the invocation with `unknown job "<name>"`; a
held lock is a success with outcome `skipped`.

### Rule 6: Adding a Queue or a Job

- **Queue**: add the consumer controller (`.claude/skills/consumers.md`), a property for the queue name, then one
  entry in the consumer map of `internal/infra/dependency/server/lambda.go`:
  `queue: lambda.BindSqsConsumer(messaging.GetXSqsConsumer(), entrypoint.GetXConsumer().Handle)`.
- **Job**: add it to the worker's job list (`.claude/skills/jobs.md`); a schedule sending `{"job":"<name>"}` runs it
  with no Lambda change.

### Rule 7: Build and AWS Endpoints

- `make build-lambda` builds `bin/bootstrap` with
  `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags lambda.norpc` for `provided.al2023`.
- `AWS_REGION` comes from the Lambda environment. `AWS_ENDPOINT_URL` defaults to empty; a client getter sets a custom
  endpoint only when it is non-empty, so the function reaches the real regional endpoints and local stacks set it in
  `.env`.
- Never put credentials in properties or `.env.example`: the function's execution role provides them.

### Rule 8: Testing

The `RUN_MODE=lambda` pass of `make bdd` runs only `@run_mode_lambda` scenarios. The suite does not start the
application in that pass; steps build events and call `GetLambdaHandler().Invoke` in-process:

```gherkin
@run_mode_lambda
Scenario: An item created through a Function URL request is read back
  When the function receives a "POST" request to "/v1/items" with the following payload
    """
    {"name": "Coffee"}
    """
  Then the status returned should be 201
```

SQS events use `the function receives an SQS event from queue "<queue>" with the records` (columns `id`, `type`,
`body`) and `the batch item failures should be "<ids>"`; any other event uses `the function receives the following
event` and `the function invocation should succeed` / `should fail with "<text>"`. No emulator, no container.
