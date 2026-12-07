# Feature Specification: Lambda runtime — Function URL, SQS and scheduled events on the existing api and worker

**Feature Branch**: `init-024`

**Created**: 2026-12-06

**Status**: Draft

**Input**: GitHub issue #48 (INIT-024 "Lambda entrypoint: Function URL and SQS events on the existing api and
worker"), with the issue comment that adds scheduled events and the task owner's decisions relayed before the spec.
A generated Go service can be hosted on AWS Lambda without changing its architecture: the same controllers, route
groups, consumers, jobs and BDD harness, only the way requests arrive changes. Downstream, INIT-027 (#51) adds deploy
artifacts as an option of the runtime introduced here.

## Clarifications

### Session 2026-12-06 (decided by the task owner before the spec)

- Q: Is Lambda an entrypoint (`--entrypoint lambda`)? → A: No. "A lambda could be a consumer as well — it could read
  SQS." Lambda is a **hosting runtime**, orthogonal to the entrypoints. The CLI gains `--runtime server|lambda`
  (default `server`; MCP `new` tool key `runtime`). The catalog gets a new block kind `runtime` with one row,
  `lambda`, which replaces the planned `lambda` entrypoint row. `server` is the absence of a runtime block, not a
  catalog row. Runtime block options use the existing option machinery (INIT-027 adds `deploy` to it).
- Q: How does the binary know it runs on Lambda? → A: `RUN_MODE` gains the value `lambda`; the same `./cmd/server`
  binary serves every mode. `api` (and `all` with worker) keeps serving plain HTTP on `PORT`, the local mode used by
  docker-compose and local stacks.
- Q: What happens to an SQS record whose processing fails without a chance of success (bad payload, 4xx business
  error)? → A: Every failed record is reported in the batch item failures; the queue's redrive policy moves it to the
  dead-letter queue after its maximum receive count, so nothing is lost. Non-retryable failures are logged as such.
- Q: What does a scheduled invocation look like? → A: EventBridge Scheduler invokes the function directly with the
  input `{"job":"<name>"}` (e.g. `{"job":"count-items"}`). It runs through the worker's job runner (lock and status
  apply); an unknown job fails the invocation.

### Session 2026-12-06 (settled from the code, no question needed)

- `--runtime lambda` needs the `api` entrypoint: the only available entrypoints are `api` and `worker`, and `worker`
  already requires `api` (catalog `requires`). The `lambda` runtime row declares `requires: ["api"]`, so a consumer-only
  Lambda (worker without api) is out of scope until `worker` itself stops requiring `api`.
- The consumer fed by SQS under `lambda` + `worker` is the existing `item.create` consumer of `items.commands`
  (today generated only with `rabbitmq`). Under the lambda runtime with worker it is generated for every integration
  selection, and `ITEMS_COMMANDS_QUEUE` (default `items.commands`) is always a property there. The commands queue is
  never the `sqs` block's events queue (`ITEMS_QUEUE_URL`).
- An SQS record is routed by the queue name at the end of its `eventSourceARN`, compared with the resolved
  `ITEMS_COMMANDS_QUEUE` name verbatim (the name resolver is the identity; a deployed stack sets the property to its
  real SQS queue name, e.g. `orders-dev-items-commands`, because SQS names allow no dots). The record body is the payload JSON and the message type is the String message
  attribute `type` — the envelope the `sqs` publisher already writes.

### Session 2026-12-06 (speckit-clarify — settled from code and defaults, no question needed)

- Q: What is the default `RUN_MODE` under the lambda runtime? → A: `api` without worker (plain HTTP on `PORT`; the
  property is new there), and `all` with worker (unchanged from today's `getEnv("RUN_MODE", "all")`). A deployed
  function sets `RUN_MODE=lambda` explicitly.
- Q: What does `/health` report in `lambda` mode with worker? → A: `"mode": "lambda"`, no consumers (no broker
  consumer runs in that mode, so none can be unhealthy) and each job's last outcome on that instance; it answers 200.
- Q: How does the generated suite exercise `lambda` mode in-process, given `lambda` mode hands control to the Lambda
  runtime loop? → A: Scenarios tagged `@run_mode_lambda` run in their own pass with `RUN_MODE=lambda` (the existing
  per-mode pattern); in that pass the suite bootstrap does not call the runtime loop, it builds the same handler the
  loop would receive and invokes it directly with synthesized events. The default pass is untouched.
- Q: How are request metadata and response bodies translated? → A: The request's remote address is the Function URL
  `requestContext.http.sourceIp`; request headers are copied, `cookies` become one `Cookie` header; response headers
  with several values are joined with `, ` except `Set-Cookie`, which becomes the response `cookies`. A response body
  is sent as text when its content type is `text/*`, JSON, XML, JavaScript or a `+json`/`+xml` type, or when it is
  empty-typed valid UTF-8; otherwise it is base64-encoded with `isBase64Encoded: true`.
- Q: What is the result of a scheduled invocation? → A: An empty success, or the job's error (which fails the
  invocation so Scheduler's retry policy and DLQ apply). A job skipped because the lock is held is a success.

## User Scenarios & Testing *(mandatory)*

The "users" are teams generating a Go service with initializr (humans or AI agents driving the CLI or MCP server)
and wanting to host it as a function behind a Function URL, fed by a queue and a schedule.

### User Story 1 - Serve the REST api through a Function URL (Priority: P1)

A team generates `new go --runtime lambda`. In `RUN_MODE=lambda` the binary answers Function URL (payload v2) events
by passing them through the same router, route groups, middlewares and controllers as the HTTP server — fiber or gin,
whichever was selected. In the default `RUN_MODE=api` the same binary serves plain HTTP on `PORT`.

**Why this priority**: The api on a Function URL is the smallest useful Lambda deployment and the base of the other
stories.

**Independent Test**: Generate `--runtime lambda` (fiber and gin); the generated repo passes `make validate` and its
BDD suite, which drives the Lambda handler in-process with synthesized Function URL events.

**Acceptance Scenarios**:

1. **Given** a repo generated `--runtime lambda`, **When** a Function URL event `GET /health` is handled, **Then** the
   response event has status 200 and the same JSON body the HTTP server returns.
2. **Given** the same repo and a valid token, **When** a Function URL event `POST /v1/items` with a JSON body is
   handled, **Then** the response event has status 201, the item is stored and a later `GET /v1/items/{id}` event
   returns it.
3. **Given** no token, **When** a Function URL event for an authenticated route is handled, **Then** the response
   event carries the same 401 error body the HTTP server returns.
4. **Given** a Function URL event with a base64-encoded body, query string, cookies and multi-value headers, **When**
   it is handled, **Then** the controller sees the decoded body, the query parameters, the cookies and the headers.
5. **Given** `RUN_MODE` unset, **When** the service starts, **Then** it serves plain HTTP on `PORT` exactly as a
   server-runtime repo does.

---

### User Story 2 - Consume SQS events with partial batch failures (Priority: P1)

A team generates `new go --runtime lambda --entrypoint api,worker`. In `RUN_MODE=lambda` an SQS event's records are
handed to the `items.commands` consumer; records that fail are reported back as batch item failures so only they are
redelivered.

**Why this priority**: A queue-fed function is the second core use of Lambda, and partial batch failures prevent a
single bad record from replaying the whole batch.

**Independent Test**: The generated BDD suite hands synthesized SQS events to the handler and observes the item
store, the published item events and the returned batch item failures.

**Acceptance Scenarios**:

1. **Given** a repo generated `--runtime lambda --entrypoint api,worker`, **When** an SQS event with one record of type
   `item.create` and payload `{"name":"Queued"}` from the `items.commands` queue is handled, **Then** no batch item
   failure is returned and the item is listed by `GET /v1/items`.
2. **Given** an SQS event with three records where the second has no `name`, **When** it is handled, **Then** the
   batch item failures contain exactly the second record's message id and the other two items are created.
3. **Given** a record of type `item.archive`, a record whose body is not JSON, or a record from a queue other than
   `items.commands`, **When** each is handled, **Then** that record's message id is reported as a batch item failure.
4. **Given** a publisher is selected (`sqs` or `rabbitmq`) and it is unavailable, so the create-item service answers
   500 (`PUB-01500`), **When** an `item.create` record is handled, **Then** that record is reported as a batch item
   failure (retried by the queue).

---

### User Story 3 - Run scheduled jobs from EventBridge Scheduler (Priority: P2)

With the worker selected, a scheduled invocation `{"job":"count-items"}` runs the `count-items` job through the same
job runner the worker uses, so one deployable serves its Function URL, its queue and a daily job.

**Why this priority**: It removes the need for a second function for periodic work, but the api and queue come first.

**Independent Test**: The generated BDD suite invokes the handler with `{"job":"count-items"}` and observes the job's
effect and its recorded status.

**Acceptance Scenarios**:

1. **Given** a repo generated `--runtime lambda --entrypoint api,worker`, **When** the handler receives
   `{"job":"count-items"}`, **Then** the invocation succeeds and the job's last outcome is `succeeded`.
2. **Given** the same repo, **When** the handler receives `{"job":"unknown"}`, **Then** the invocation fails with
   `unknown job "unknown"`.
3. **Given** the same repo with `redis` and another holder of the job lock, **When** the handler receives
   `{"job":"count-items"}`, **Then** the job is skipped exactly as under the worker's own scheduler.
4. **Given** `RUN_MODE=lambda` and no scheduled invocation yet, **When** a Function URL `GET /health` is handled,
   **Then** it reports `"mode": "lambda"` and no consumers (no broker consumer or cron runs in Lambda; jobs run only
   when invoked).

---

### User Story 4 - Choose the runtime from the CLI, MCP and catalog (Priority: P1)

A user (or agent) lists the catalog and sees the `lambda` runtime as available, then generates with
`--runtime lambda` (or MCP `"runtime": "lambda"`). Invalid selections fail with structured errors; the default stays
byte-identical.

**Why this priority**: Without selection none of the other stories is reachable.

**Independent Test**: initializr's own BDD suite runs `catalog`, `new --runtime ...` and the MCP `new` tool against the
real binary.

**Acceptance Scenarios**:

1. **Given** initializr, **When** `initializr catalog --output json` runs, **Then** the Go language lists a block
   `lambda` of kind `runtime` with status `available`, and no `lambda` entrypoint row exists.
2. **Given** `new go --runtime lambda --dry-run --output json`, **When** it runs, **Then** the result reports
   `"runtime": "lambda"` and the planned files include the Lambda handler; with no `--runtime` the result reports
   `"runtime": "server"`.
3. **Given** `new go --runtime banana`, **When** it runs, **Then** it fails with a validation error on field
   `runtime` naming the allowed values `server` and `lambda`.
4. **Given** the MCP `new` tool called with `"runtime": "lambda"`, **When** it runs, **Then** it generates the same
   files as the CLI with `--runtime lambda`.
5. **Given** `new go --name orders --module github.com/acme/orders` with and without `--runtime server`, **When** both
   run, **Then** the output is byte-identical to the golden default.

---

### User Story 5 - Build a Lambda-ready binary and learn how it works (Priority: P2)

The generated repo builds a `bootstrap` for `arm64` / `provided.al2023` with one Makefile target, and its skills and
README explain the run modes and how a Function URL request reaches a controller.

**Why this priority**: Packaging and documentation make the feature usable by INIT-027 and by AI sessions.

**Independent Test**: The generated-repo gate runs the build target and checks the README and skill set.

**Acceptance Scenarios**:

1. **Given** a repo generated `--runtime lambda`, **When** `make build-lambda` runs, **Then** it produces `bin/bootstrap`
   built with `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 -tags lambda.norpc` from `./cmd/server`.
2. **Given** the same repo, **When** I read `.claude/skills/`, **Then** a `lambda.md` skill explains the run modes,
   the event dispatch, the request path from Function URL to controller, the SQS and scheduled contracts and how to
   build; a server-runtime repo has no such skill.
3. **Given** the same repo, **When** I read README and `.env.example`, **Then** `RUN_MODE` lists `lambda` and the build
   target is documented.

### Edge Cases

- `RUN_MODE=lambda` in a server-runtime repo with worker: startup fails with `invalid RUN_MODE "lambda": use api,
  worker or all` (unchanged message).
- `RUN_MODE=banana` under the lambda runtime: startup fails naming the allowed values (`api, lambda` without worker;
  `api, worker, all, lambda` with worker).
- An event that is neither a Function URL request, an SQS event nor a `{"job":...}` input: the invocation fails with
  `unsupported event`.
- An SQS or scheduled event in a repo without worker: the invocation fails with `unsupported event`.
- A handler panic inside the HTTP path is recovered by the existing error-handler middleware (500 body); inside a
  consumer it is a batch item failure; inside a job it is a failed invocation.
- A response with a non-text content type is returned base64-encoded; `Set-Cookie` headers become the response's
  cookies.
- Under `otel`, spans are flushed at the end of every invocation so a frozen sandbox loses nothing.
- On shutdown (SIGTERM from the Lambda runtime) the lifecycle registry runs its shutdown hooks as in server mode.
- `--runtime lambda` with `rabbitmq` and `worker`: the RabbitMQ consumer still runs in `worker`/`all` modes; in
  `lambda` mode only SQS events feed the consumer.
- `--runtime lambda` with the `sqs` block: item events are still published to `ITEMS_QUEUE_URL`, a different queue
  from `items.commands`; with `AWS_ENDPOINT_URL` unset the publisher uses the real regional endpoint (FR-018).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The Go catalog MUST contain a block `lambda` of a new kind `runtime`, status `available`, `requires: ["api"]`,
  with its skill `lambda.md`; the planned `lambda` entrypoint row MUST be removed.
- **FR-002**: `new` MUST accept `--runtime` (CLI) / `runtime` (MCP) with values `server` (default) and `lambda`; any
  other value, or a value naming a non-runtime block, MUST fail validation on field `runtime` listing the allowed
  values. The generate result MUST report `runtime`.
- **FR-003**: Options of a runtime block MUST be validated and offered exactly like other block options (an option of
  `lambda` without `--runtime lambda` fails with the existing "not offered by the selected blocks" error).
- **FR-004**: With `--runtime server` or no `--runtime`, the default output MUST stay byte-identical to the golden
  files, and every template change made for the lambda runtime MUST be guarded so that it renders exactly as before
  for selections without `--runtime lambda` (the existing gate combinations stay green unchanged).
- **FR-005**: Under the lambda runtime the generated binary MUST accept `RUN_MODE=lambda` and reject unknown modes with
  an error naming the allowed values; the default is `api` without worker and `all` with worker, and `api`/`all`
  serve plain HTTP on `PORT` as today.
- **FR-006**: In `lambda` mode the binary MUST start the Lambda runtime loop with one handler that dispatches by event
  shape: Function URL payload v2 → the HTTP router; SQS event → consumers (worker only); `{"job":"<name>"}` → job
  runner (worker only); anything else → `unsupported event` error.
- **FR-007**: The Function URL adapter MUST live in `internal/infra`, pass through the selected server's router
  (fiber or gin) unchanged, and translate method, raw path, raw query string, headers, cookies and (base64) body to
  the request, and status, headers, cookies and body (base64 for non-text content) back to the response event.
- **FR-008**: With worker, an SQS event MUST feed each record to the `items.commands` consumer when its source queue
  name equals the resolved `ITEMS_COMMANDS_QUEUE`; the body is the payload JSON, the type is the `type` message
  attribute, the other message attributes reach the context through the existing attribute hook; records are
  processed one at a time in event order (safe for FIFO queues); every failed, undecodable, unsupported or unroutable
  record MUST be returned in the batch item failures, and an empty batch returns none.
- **FR-009**: Under lambda + worker the `item.create` consumer and the `ITEMS_COMMANDS_QUEUE` property MUST be
  generated for every integration selection.
- **FR-010**: With worker, `{"job":"<name>"}` MUST run that job through the worker's job runner (lock and status
  apply); an unknown job fails the invocation.
- **FR-011**: In `lambda` mode the worker's cron scheduler and broker consumers MUST NOT start: `Start` hands control
  to the Lambda runtime loop before the worker is started (observable through `/health`, US3 scenario 4).
- **FR-012**: Under `otel`, the tracer provider MUST be flushed after every invocation.
- **FR-013**: The generated Makefile MUST offer `build-lambda` producing `bin/bootstrap` with
  `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags lambda.norpc ./cmd/server`.
- **FR-014**: The generated BDD suite MUST drive the Lambda handler in-process with synthesized Function URL, SQS and
  scheduled events — no emulator, no container.
- **FR-015**: Generated code, skills and docs MUST use neutral naming (no company or product names beyond AWS service
  names).
- **FR-016**: Skills MUST be updated: a `lambda.md` runtime skill (carrying its own folder placement and the
  consumer/job pointers), the catalog skill row that routes it, and guarded README/`CLAUDE.md` notes on run modes;
  plain skills shared with non-lambda repos stay unchanged, so a server-runtime repo contains none of it.
- **FR-017**: Dependency lockfiles MUST cover every lambda combination, and initializr's generated-repo gates MUST
  include lambda combinations (fiber and gin, with and without worker) proving `make validate` and the BDD suite pass.

- **FR-018**: Under the lambda runtime the AWS endpoint property (`AWS_ENDPOINT_URL`) MUST default to empty and every
  generated AWS client getter MUST set a custom endpoint only when the value is non-empty, so a deployed function
  reaches the real regional endpoints while local runs (`.env.example` keeps `http://localhost:9324`) and BDD (injected
  fakes) behave as today; `AWS_REGION` keeps reading the variable the Lambda runtime provides.

### Key Entities

- **Runtime**: where the generated service is hosted — `server` (default, long-running process) or `lambda`
  (catalog block of kind `runtime`, with options).
- **Run mode**: the runtime value of `RUN_MODE` choosing what one binary does — `api`, `worker`, `all`, `lambda`.
- **Lambda event**: a Function URL request (payload v2), an SQS batch, or a scheduled job input `{"job": name}`.
- **Batch item failure**: the message id of an SQS record that must be redelivered.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of the lambda combinations in the generated-repo gates (fiber and gin, api and api+worker, with
  integrations) pass `make validate` and their own BDD suite on arrival, with zero manual edits.
- **SC-002**: The default output is byte-identical to before the change, and 100% of the existing gate combinations pass without edits to their expectations.
- **SC-003**: Every api scenario a server-runtime repo proves over HTTP has a Lambda counterpart (health, an
  authenticated create, an auth failure) proving the same status and body through a Function URL event.
- **SC-004**: In a mixed SQS batch, exactly the failing records are reported (0 false positives, 0 false negatives in
  the generated scenarios).
- **SC-005**: A user selects the runtime in one flag and builds the deployable binary in one command.

## Assumptions

- The Lambda Go runtime library (`github.com/aws/aws-lambda-go`) is the one external dependency added; no proxy
  library is used, the request translation is generated code.
- `/health` stays a regular route under Lambda (see Clarifications for what it reports in `lambda` mode).
- The invocation context (deadline included) is passed unchanged to controllers, consumers and jobs; Lambda's own
  limits (payload size, timeout) are the platform's and need no generated handling.
- Deploy artifacts (Dockerfile, CloudFormation), a consumer-only Lambda and other event sources (API Gateway REST,
  ALB, Kafka) are out of scope; INIT-027 owns deploy artifacts.
