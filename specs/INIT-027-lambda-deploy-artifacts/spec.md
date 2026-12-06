# Feature Specification: Deploy artifacts for lambda — scratch container image and CloudFormation with retained data

**Feature Branch**: `init-027`

**Created**: 2026-12-06

**Status**: Draft

**Input**: GitHub issue #51 — "INIT-027 Deploy artifacts for lambda: Dockerfile and CloudFormation with retained data
resources", plus the owner's request on `/spec-task`: the runtime image is built `FROM scratch`, not alpine ("if there
is no implication scratch is always better").

## Context

INIT-024 (#48) adds a `lambda` **runtime** to the Go generator (`--runtime lambda`, orthogonal to the entrypoints):
the generated api (and worker) run as one AWS Lambda behind a Function URL, with SQS-event and scheduled-event modes
(`RUN_MODE=lambda`) while `RUN_MODE=api` keeps serving plain HTTP locally. A generated lambda repo
then still needs a way to be packaged and deployed, and every team writes the same container build and the same
CloudFormation by hand, usually forgetting to protect data resources from deletion.

This feature lets `initializr new go --runtime lambda --deploy lambda-cloudformation` emit those deploy artifacts
on day one: a minimal container image build and a CloudFormation template (with parameter files) that create the
function, its Function URL, its role, its logs and the AWS resources of every selected block. Tables and buckets
survive a stack deletion. Nothing in the output is tied to a company or account.

The users are developers and AI agents who generate a lambda service and want to ship it, and the initializr
maintainers, who keep every generated combination green.

### Dependencies

- **INIT-024 (#48, lambda runtime) — hard dependency.** `--deploy` is an option of the `lambda` runtime block and the
  image builds the lambda-capable binary. This spec and its red BDD scenarios proceed in parallel; the implementation starts once
  INIT-024 is merged to `main`.
- **INIT-025 (#49, dynamodb) and INIT-026 (#50, s3) — soft dependencies.** The CloudFormation resources and IAM
  statements of each block are separate per-block fragments. Whichever of INIT-027 and INIT-025 (resp. INIT-026)
  merges **second** adds the dynamodb (resp. s3) fragment and its scenarios, following FR-012/FR-013 of this spec.
  If INIT-025/INIT-026 are already on `main` when INIT-027 is implemented, INIT-027 ships those fragments itself.

## Clarifications

### Session 2026-12-06

- Q: Which final image base? → A (owner): `FROM scratch`. Accepted implications: the image carries no shell and no
  Lambda Runtime Interface Emulator; CA certificates are copied from the builder; time-zone data is embedded in the
  binary; local runs use `RUN_MODE=api` (plain HTTP) instead of the emulator.
- Q: Should the generated-repo gate actually build the image? → A (owner): yes — one gate combination runs
  `docker build`; CI runs on `ubuntu-latest`, which has Docker.
- Q: What do non-AWS blocks (postgres, mysql, redis, rabbitmq, http-client, otel) get in the template? → A (owner):
  no resources; their connection settings become template parameters passed to the function as environment
  variables, secrets as `NoEcho` parameters.
- Q: Dependencies on unmerged INIT-024/025/026? → A (owner): run in parallel; INIT-024 is the only hard blocker
  (a session was started for it); dynamodb/s3 fragments are added by whichever task merges second.
- Q (relayed from the INIT-024 session): is lambda an entrypoint? → A (owner): no — "a lambda could be a consumer as
  well… entrypoint does not have anything to do with lambda itself". Lambda is a runtime selected with its own flag,
  `--runtime server|lambda` (default `server`, MCP key `runtime`), modelled by INIT-024 as a catalog block of kind
  `runtime` with id `lambda` (replacing the planned `lambda` entrypoint row); `deploy` is an option of that block. It
  combines with `--entrypoint api` and `api,worker`. The binary stays `./cmd/server`; on Lambda it runs with
  `RUN_MODE=lambda` (owner, INIT-024 Q2).
- Q (INIT-024): SQS failures and schedule input → A (owner): every failed record is reported in `batchItemFailures`
  and the queue's redrive policy dead-letters it (hence the DLQs here); a schedule invokes the function with
  `{"job":"<job-name>"}` (its EventBridge schedule is out of scope here).
- Q (asked of the INIT-024 session): which queue does the worker consume on Lambda? → A (INIT-024 spec): under
  `--runtime lambda --entrypoint api,worker` the items.commands consumer exists for any integration selection;
  `ITEMS_COMMANDS_QUEUE` (default `items.commands`) is the queue name and must equal the record's `eventSourceARN`
  queue name; it is never the `sqs` block's `ITEMS_QUEUE_URL` events queue.
- Resolved from code (clarify pass): the origin-secret check follows the generated `apiKeyMiddleware`
  (`templates/go/blocks/api/internal/integration/entrypoint/middleware/api_key.go.tmpl`: framework-free
  `adapter.Middleware`, `crypto/subtle` comparison, `errs.*Error(description, code)`), is installed globally with
  `app.Use(...)` exactly like CORS in both servers' `internal/infra/server/router/router.go`, **before** CORS so a direct
  call gets nothing but the rejection, and rejects with `errs.ForbiddenError("invalid origin", "AUT-06403")` — the next
  free code after the existing `AUT-01401…AUT-05401`.
- Resolved (clarify pass, low impact, no question spent): parameter files are one per environment, `dev` and `prod`;
  teams add more by copying one.
- Q (raised by the INIT-024 session): the lock base atom includes every non-instance option, so `deploy` would double
  every lambda atom. → Resolved (technical, no product impact): options carry `dependencyNeutral`; `deploy` is
  neutral and stays out of lock keys (FR-004a).
- Resolved from code: block options are declared per block in `templates/go/catalog.json`, exposed as CLI flags and
  MCP `options` keys by `internal/integration/entrypoint/route/generate.go`, and rejected with "option \"<name>\" is
  not offered by the selected blocks" when no selected block offers them
  (`internal/domain/entity/generation_request.go`). `deploy` follows that mechanism; nothing new is invented.
- Resolved from code: the function's environment variables are exactly the keys of the generated `.env.example`
  (`templates/go/base/.env.example.tmpl`), so the template parameters are derived from the same per-block settings.

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Generate a deployable lambda repository (Priority: P1)

A developer runs `initializr new go --name orders --module github.com/acme/orders --runtime lambda --deploy
lambda-cloudformation`. The repository contains a `Dockerfile`, `cloudformation/template/cloudformation.yml` and
`cloudformation/parameters/` files, passes its own `make validate` (which now also lints the template), and its image
builds locally with `docker build`.

**Why this priority**: it is the whole point — a lambda service that can be shipped the moment it is generated.

**Independent Test**: generate with the flags above; check the three artifacts exist; run `make setup`, `make validate`
and `docker build` in the generated repo; all succeed.

**Acceptance Scenarios**:

1. **Given** `--runtime lambda` and no deploy option, **When** the repo is generated, **Then** it contains no `Dockerfile`, no
   `cloudformation/` folder and no deploy skill, and is identical to a lambda repo generated before this feature.
2. **Given** `--deploy lambda-cloudformation`, **When** the repo is generated, **Then** it contains `Dockerfile`,
   `.dockerignore`, `cloudformation/template/cloudformation.yml`, `cloudformation/parameters/dev.json`,
   `cloudformation/parameters/prod.json` and the deploy skill.
3. **Given** the generated repo, **When** `docker build .` runs, **Then** the build succeeds and the final image
   stage is `FROM scratch` containing only the `bootstrap` binary and the CA certificate bundle, running as a
   numeric non-root user.
4. **Given** the generated repo, **When** `make validate` runs, **Then** it includes a template lint step that passes.
5. **Given** `--deploy lambda-cloudformation` **without** `--runtime lambda` (default runtime `server`), **When**
   generation runs, **Then** it fails with the existing option error (`option "deploy" is not offered by the selected
   blocks`) and writes nothing.
6. **Given** `--deploy cdk` (unknown value), **When** generation runs, **Then** it fails with
   `unknown deploy "cdk": use one of none, lambda-cloudformation` and writes nothing.
7. **Given** the MCP `new` tool, **When** called with `options: {"deploy": "lambda-cloudformation"}` and runtime
   `lambda`, **Then** the output is the same as the CLI's.

---

### User Story 2 — The template creates exactly what the selected blocks need, least-privilege (Priority: P1)

The template's resources and IAM permissions follow the selection: the function and its plumbing always; a queue
with a dead-letter queue for `sqs`; an SQS event source mapping when the worker runs on lambda; a table for
`dynamodb`; a bucket for `s3`; only parameters for blocks AWS does not host here.

**Why this priority**: a template with unused resources or broad permissions is unsafe to deploy as-is.

**Independent Test**: generate several selections and inspect the template: resource types, IAM actions and
parameters match the table in FR-009 to FR-016, and `cfn-lint` passes for each.

**Acceptance Scenarios**:

1. **Given** `--runtime lambda` with the default entrypoint (`api`) and no integration, **When** generated, **Then** the template holds the function (image package, arm64), a
   Function URL with `AuthType: NONE`, the execution role, a log group with 7-day retention, and no table, bucket or
   queue.
2. **Given** `--with sqs`, **Then** the template adds a queue and a dead-letter queue (redrive policy), and the role
   may send messages to that queue only.
3. **Given** `--runtime lambda --entrypoint api,worker` (with or without `sqs`), **Then** the template holds a
   commands queue named by the `ItemsCommandsQueueName` parameter (the worker's `ITEMS_COMMANDS_QUEUE`; parameter
   files set `<project>-<env>-items-commands`) with its own dead-letter queue, and an event source mapping from it to the function with
   partial batch responses enabled; the role may receive/delete/inspect messages on that queue only. It is never the
   `sqs` block's events queue.
4. **Given** `--with dynamodb`, **Then** the template holds an on-demand table with TTL and a global secondary index,
   and the role may use item-level actions on that table and its indexes only.
5. **Given** `--with s3`, **Then** the template holds a private, encrypted bucket with all public access blocked,
   and the role may get/put/delete objects in that bucket only.
6. **Given** `--with postgres` (or mysql, redis, rabbitmq, http-client, otel), **Then** the template adds no
   resource for it, and its settings appear as template parameters wired to the function's environment, password-like
   values as `NoEcho` parameters without defaults.
7. **Given** any selection, **Then** no IAM statement uses `"*"` as an action or (except where AWS requires it for
   log streams of the function's own log group) as a resource.

---

### User Story 3 — Data survives a stack deletion and can be re-attached (Priority: P2)

A team deletes and recreates the stack (renamed stack, broken rollback). Tables and buckets are not deleted with it,
and the repo's deploy skill explains how to import the retained resources into the new stack.

**Why this priority**: losing production data to a stack deletion is the most expensive mistake this template can
cause.

**Independent Test**: inspect the template: every table and bucket has `DeletionPolicy: Retain` and
`UpdateReplacePolicy: Retain`; every table has deletion protection on; the deploy skill documents the import steps.

**Acceptance Scenarios**:

1. **Given** `--with dynamodb,s3`, **Then** the table and the bucket both carry `DeletionPolicy: Retain` and
   `UpdateReplacePolicy: Retain`, and the table has `DeletionProtectionEnabled: true`.
2. **Given** the generated deploy skill, **Then** it explains, step by step, how to bring a retained table or bucket
   back under a recreated stack with a CloudFormation resource import (change set of type `IMPORT`), and why the
   physical names are parameters.
3. **Given** queues, log groups and the function, **Then** they are not retained (they hold no durable data).

---

### User Story 4 — Function URL behind a CDN: only the CDN may call it (Priority: P3)

A team puts a CDN in front of the Function URL and configures it to add a secret header. The generated service
rejects every request that lacks the right header value, so the public Function URL cannot be called directly.

**Why this priority**: valuable for production but optional; without a configured secret the service behaves
exactly as without this feature.

**Independent Test**: in the generated repo's BDD suite, with an origin secret configured, a request without the
header (or with a wrong value) is rejected with 403 and the error contract; with the right value it reaches the
route; with no secret configured every request passes through.

**Acceptance Scenarios**:

1. **Given** `ORIGIN_SECRET` is empty, **When** any request arrives, **Then** the check does nothing.
2. **Given** `ORIGIN_SECRET` is set, **When** a request arrives without the header named by `ORIGIN_SECRET_HEADER`
   (default `X-Origin-Secret`) or with a different value, **Then** the response is `403` with the generated error
   contract (code `AUT-06403`), before any route middleware or handler runs.
3. **Given** `ORIGIN_SECRET` is set and the header carries the same value, **Then** the request proceeds normally.
4. **Given** the template, **Then** `OriginSecret` is a `NoEcho` parameter with an empty default and the function
   receives it as `ORIGIN_SECRET`.

### Edge Cases

- `--deploy none` given explicitly → identical to omitting it.
- `--deploy lambda-cloudformation` with `--dry-run` → lists the deploy files, writes nothing.
- `--runtime lambda --entrypoint api,worker` without `sqs` → the commands queue, its DLQ and the event source mapping
  are still generated (the items.commands consumer exists for any selection under lambda + worker); no events queue.
  Scheduled jobs still run through the lambda runtime's scheduled-event mode, whose schedule is out of this
  template's scope (see Out of scope).
- Named SQL instances (`postgres:orders,postgres:catalog`) → one parameter set per instance, named after the instance's
  environment prefix.
- Image architecture: the builder cross-compiles for `linux/arm64` (`GOARCH=arm64`, `CGO_ENABLED=0`), so the build
  works on amd64 CI runners and arm64 laptops alike without emulation.
- A selected block whose settings contain a password (database passwords, `INTERNAL_API_KEY`, `RABBITMQ_URL`) → the
  parameter is `NoEcho` with no default; `OriginSecret` is `NoEcho` with default `""` (the check is optional). In
  `cloudformation/parameters/*.json` every `NoEcho` value is an empty string — principle VI, no secrets in output.

## Requirements *(mandatory)*

### Functional Requirements

**Option and selection**

- **FR-001**: The `lambda` runtime block (INIT-024) MUST offer an option `deploy` with values `none` (default) and
  `lambda-cloudformation`, exposed as the CLI flag `--deploy`, the MCP `options.deploy` key, and listed by
  `initializr catalog` like every other block option.
- **FR-002**: `deploy` MUST be rejected with the existing "not offered by the selected blocks" error when the runtime is
  not `lambda`, and unknown values MUST be rejected with the existing unknown-value error; nothing is written.
- **FR-003**: With `deploy` = `none`, the output MUST be byte-identical to the same selection before this feature; the
  default `new go` output (golden test) MUST stay unchanged.
- **FR-004**: Every deploy artifact MUST live in the option overlay `templates/go/options/deploy/lambda-cloudformation/`
  (and its skill under `templates/go/claude/skills/options/deploy/lambda-cloudformation/`), so nothing deploy-related
  is generated without the option (principle V).

- **FR-004a**: `deploy` changes no Go dependency, so it MUST NOT multiply lockfile atoms. Catalog options gain a
  boolean `dependencyNeutral` (default `false`); `deploy` sets it. A dependency-neutral option is left out of the lock
  base key by the renderer and gets no atoms of its own in `scripts/lockfiles`, so a repository generated with
  `--deploy lambda-cloudformation` has the same `go.mod`/`go.sum` as the same selection with `--deploy none`, and
  `templates/go/modules/` holds no `deploy-` atom.

**Container image**

- **FR-005**: The generated `Dockerfile` MUST be multi-stage: a builder stage on the official Go image (version
  matching the generated `go.mod`) that downloads modules, then builds `bootstrap` from `./cmd/server` (the single binary INIT-024 runs
  on Lambda) with `CGO_ENABLED=0 GOOS=linux GOARCH=arm64`, tags `lambda.norpc timetzdata`, and `-trimpath -ldflags "-s -w"`;
  and a final stage `FROM scratch` that copies only `bootstrap` and `/etc/ssl/certs/ca-certificates.crt`, sets
  `USER 65534:65534` and `ENTRYPOINT ["/bootstrap"]`.
- **FR-006**: The final image MUST NOT contain a shell, a package manager or the Go toolchain, and the Dockerfile
  MUST NOT reference alpine.
- **FR-007**: A `.dockerignore` MUST exclude everything not needed to build: `.git`, `.claude`, `.tools`, `specs`,
  `test`, `cloudformation`, `coverage.out`, `coverage.html`, `.env`, `server`.
- **FR-008**: The generated `Makefile` MUST gain an `image` target that runs `docker build --platform linux/arm64 -t
  <project-name>:local .`; the target is outside `validate` (validate needs no container runtime).

**CloudFormation template — always present**

- **FR-009**: `cloudformation/template/cloudformation.yml` MUST declare: the function (`PackageType: Image`,
  `Architectures: [arm64]`, `ImageUri`, `MemorySize`, `Timeout` from parameters, environment from parameters and
  resource references, with `RUN_MODE=lambda` fixed); a `AWS::Lambda::Url` with `AuthType: NONE` and its two `AWS::Lambda::Permission`s
  (`lambda:InvokeFunctionUrl` with `FunctionUrlAuthType: NONE`, and `lambda:InvokeFunction` with
  `InvokedViaFunctionUrl: true`, both required by AWS for public Function URLs); the execution role; and a `AWS::Logs::LogGroup` named
  `/aws/lambda/<function name>` with `RetentionInDays: 7`, which the function's `LoggingConfig` uses.
- **FR-010**: Parameters MUST cover every account- or environment-specific value: `ImageUri`, `FunctionName`,
  `MemorySize` (default 512), `Timeout` (default 30), `LogLevel` (default `INFO`), `OriginSecretHeader` (default
  `X-Origin-Secret`), `OriginSecret` (`NoEcho`, default empty), plus per-block parameters (FR-012 to FR-016). No
  account id, region, domain, company or product name is hard-coded; ARNs use `AWS::Partition`, `AWS::Region`,
  `AWS::AccountId` pseudo-parameters.
- **FR-011**: The template MUST expose `Outputs` for the Function URL and every created resource's name/ARN.

**CloudFormation template — per selected block**

- **FR-012**: `dynamodb`: an `AWS::DynamoDB::Table` with `BillingMode: PAY_PER_REQUEST`, the key schema and GSI the
  dynamodb block's persistence uses (INIT-025 contract: `PK`/`SK` strings, GSI `GSI1` on `GSI1PK`/`GSI1SK` with
  projection ALL), `TimeToLiveSpecification` on attribute `ttl`, `SSESpecification` enabled, `DeletionProtectionEnabled: true`, `PointInTimeRecoverySpecification` enabled, `DeletionPolicy: Retain`,
  `UpdateReplacePolicy: Retain`, table name from the parameter `<T>DynamodbTable` → env `<NAME>_DYNAMODB_TABLE`, and `<NAME>_DYNAMODB_REGION` set to
  the stack's region (no endpoint override). IAM: `dynamodb:GetItem, PutItem, UpdateItem, DeleteItem, Query,
  DescribeTable` on the table and `<table>/index/*` only — exactly what INIT-025's adapter calls (GetItem, UpdateItem,
  Query on GSI1, TransactWriteItems of Put/Update/Delete, DescribeTable for the health check). Each named instance
  (`dynamodb:<name>`; plain `dynamodb` = instance `main`) gets its own table.
- **FR-013**: `s3` (INIT-026 contract: one attachments bucket per service): an `AWS::S3::Bucket` with
  `PublicAccessBlockConfiguration` all four flags true, `BucketEncryption` SSE-S3 (`AES256`), `OwnershipControls`
  `BucketOwnerEnforced`, a lifecycle rule expiring `uploads/` after 1 day and aborting incomplete multipart uploads
  after 1 day, `DeletionPolicy: Retain`, `UpdateReplacePolicy: Retain`, name from parameter `AttachmentsBucketName` →
  env `ATTACHMENTS_BUCKET`; plus a bucket policy denying non-TLS access. The function gets
  `S3_ENDPOINT_URL=https://s3.<region>.<url suffix>` and `S3_USE_PATH_STYLE=false`. IAM: `s3:GetObject, PutObject,
  DeleteObject` on `<bucket>/uploads/*` and `<bucket>/items/*`, and `s3:ListBucket` on the bucket only (presigned
  PUT/GET, Head with 404, same-bucket Copy, Delete).
- **FR-014**: `sqs` (publisher): an events queue and its dead-letter queue (`RedrivePolicy` with `maxReceiveCount` 5,
  DLQ retention 14 days, SQS-managed encryption). IAM: `sqs:SendMessage` on the events queue only. The function receives
  the queue URL in the environment variable the sqs block already reads (`ITEMS_QUEUE_URL`).
- **FR-015**: `worker` entrypoint together with runtime `lambda` (any integration selection): a commands queue whose
  `QueueName` is the `ItemsCommandsQueueName` parameter (no default; `AllowedPattern` `^[A-Za-z0-9_-]{1,80}$`, because SQS
  queue names cannot contain the `.` of the local default `items.commands`; the parameter files set
  `<project>-<env>-items-commands`) and its own dead-letter queue (same
  redrive, retention and encryption as FR-014); the function receives the queue name as `ITEMS_COMMANDS_QUEUE` (the
  record's `eventSourceARN` queue name must equal it — INIT-024 contract). An `AWS::Lambda::EventSourceMapping` from
  that queue to the function with `FunctionResponseTypes: [ReportBatchItemFailures]` and a `BatchSize` parameter
  (default 10). The queue's `VisibilityTimeout` MUST be at least 6 × the function `Timeout`. IAM:
  `sqs:ReceiveMessage, DeleteMessage, GetQueueAttributes, ChangeMessageVisibility` on the commands queue only. The
  commands queue is never the `sqs` block's events queue.
- **FR-016**: `postgres`, `mysql`, `redis`, `rabbitmq`, `http-client`, `otel`, the `auth` option settings and the
  internal API key: no resources; each environment variable the generated `.env.example` declares for them becomes a
  template parameter wired into the function's environment. Password-like values (`*_PASSWORD`, `INTERNAL_API_KEY`,
  URLs that embed credentials such as `RABBITMQ_URL`) MUST be `NoEcho` with no default.
- **FR-016b**: The function environment MUST NOT set `AWS_REGION` (reserved by Lambda), `AWS_ENDPOINT_URL` or
  `<NAME>_DYNAMODB_ENDPOINT_URL`: under `--runtime lambda` those properties default to empty and the clients use the
  real regional endpoints (INIT-024 FR-018, INIT-025 R9 — confirmed by both sessions). The one endpoint the stack sets
  is `S3_ENDPOINT_URL` to the regional S3 endpoint (FR-013), because INIT-026 keeps a localhost default for it.
- **FR-017**: The execution role MUST hold only the statements FR-012 to FR-015 add for the selection, plus log
  writing (`logs:CreateLogStream`, `logs:PutLogEvents`) on the function's own log group. No `*` action, no managed
  policy broader than that.

**Parameter files**

- **FR-018**: `cloudformation/parameters/dev.json` and `cloudformation/parameters/prod.json` MUST list every template
  parameter in the `[{"ParameterKey": ..., "ParameterValue": ...}]` format accepted by
  `aws cloudformation create-stack/update-stack --parameters file://...`, with neutral placeholder values derived
  from the project name and environment (e.g. `orders-dev`), and empty strings for every `NoEcho` parameter.

**Retention**

- **FR-019**: Every table and bucket MUST carry `DeletionPolicy: Retain` and `UpdateReplacePolicy: Retain`; every table
  MUST have `DeletionProtectionEnabled: true`. Function, URL, role, log group and queues MUST NOT be retained.
- **FR-020**: The generated deploy skill (`deploy-lambda-cloudformation.md`) MUST explain: what each template part is
  for; how to build, push and deploy (`make image`, push to a registry, `create-stack`/`update-stack` with a parameter
  file); why data resources are retained; and the step-by-step re-import of a retained table or bucket into a
  recreated stack (resource import change set with `--resources-to-import`, keeping the same physical name parameter).

**Origin-secret check**

- **FR-021**: With the option, the generated service MUST include an origin-secret check that runs before every route
  (all route groups and the health check): when `ORIGIN_SECRET` is non-empty and the request's `ORIGIN_SECRET_HEADER`
  header (default `X-Origin-Secret`) does not equal it (constant-time comparison), the request is rejected with `403`
  and the generated error contract; when `ORIGIN_SECRET` is empty the check does nothing. It works on both servers
  (`fiber`, `gin`) and is written as a framework-free middleware following the generated route/middleware skills.
- **FR-021a**: Neither the configured secret nor the received header value is ever logged or included in an error
  response; a rejection logs only the rule (`invalid origin`) at the existing middleware log level.
- **FR-022**: The two settings MUST be added to the generated properties and `.env.example` (only with the option).

**Validation and gate**

- **FR-023**: The generated repo's `make setup` MUST install a pinned `cfn-lint` into a repo-local tool environment
  (no global install, works on macOS and Linux with only `python3`), and `make validate` MUST run a `lint-template`
  step that fails on any cfn-lint error or warning.
- **FR-024**: The generated `README.md` and `CLAUDE.md` MUST describe the deploy artifacts, `make image` and the
  deploy skill (only with the option).
- **FR-025**: initializr's generated-repo gate MUST run, for every `runtime=lambda` + `deploy=lambda-cloudformation`
  row, `make setup`, `make validate` (incl. cfn-lint), `make bdd` and `docker build`. Rows: `@gate` —
  `--entrypoint api,worker --with sqs`; `@gate_full` — `--entrypoint api`, and `--server gin --auth none --with
  postgres,redis,otel,http-client`; plus the `dynamodb,s3` row added by whichever task brings the last of those
  blocks' stack sections (Dependencies).
- **FR-026**: Generated code, skills, docs and template MUST stay vendor-neutral (the existing vendor-neutrality
  scenarios apply to the new files) and MUST NOT contain any credential (principle VI).

### Key Entities

- **Deploy option**: a block option of the `lambda` runtime; values `none`, `lambda-cloudformation`; selects an option overlay.
- **Container image build**: builder stage + scratch final stage producing `bootstrap` for arm64.
- **Stack template**: function, URL, role, log group, per-block resources, parameters, outputs.
- **Parameter file**: one per environment (`dev`, `prod`), values for every template parameter, secrets blank.
- **Retained data resource**: a table or bucket that outlives its stack and can be imported into a new one.
- **Origin-secret check**: a pre-route middleware comparing a configured header against a configured secret.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A repository generated with `--runtime lambda --with dynamodb,s3 --deploy lambda-cloudformation`
  passes `make setup`, `make validate` and `docker build` with zero manual edits — proven by the `dynamodb,s3`
  `@gate_full` row as soon as the last of INIT-025/INIT-026/INIT-027 merges (that task adds the row); until then, the
  same holds for every gated row of FR-025.
- **SC-002**: 100% of generated templates across the gated combinations pass the template linter with zero errors and
  zero warnings.
- **SC-003**: The final image contains exactly 2 files (the binary and the CA bundle) plus the directories holding
  them — the final stage of the generated Dockerfile is `FROM scratch` with exactly two `COPY` instructions and no
  `RUN` (asserted on the generated file's text).
- **SC-004**: 100% of data resources (tables, buckets) in any generated template are protected from deletion with the
  stack; 0 non-data resources are.
- **SC-005**: 0 IAM wildcard actions in any generated template; every permission is scoped to a resource the same
  template creates (or the function's own log group).
- **SC-006**: The default output and every selection without `--deploy` remain byte-identical to before (golden test
  and the existing gate stay green).

## Assumptions

- INIT-024's `./cmd/server` binary serves Function URL, SQS and scheduled events under `RUN_MODE=lambda` (dispatching
  on the event shape) and plain HTTP under `RUN_MODE=api`, and builds with `-tags lambda.norpc`; this feature only
  packages it (contract confirmed by the INIT-024 session on 2026-12-06).
- The dynamodb table's key schema, GSI and TTL attribute, and the s3 adapter's operations, are those INIT-025/INIT-026
  define; the fragments mirror them.
- The CI pipeline, image registry, CDN, custom domain, alarms and the EventBridge schedule for scheduled jobs are out
  of scope; teams add their own.
- `make validate` stays free of Docker; only `make image` and the initializr gate need Docker.

## Out of Scope

- CI/CD pipeline files, registry (ECR) creation and its scanning/immutability settings, CDN distribution, DNS,
  alarms/dashboards, VPC configuration, RDS / ElastiCache / broker provisioning, the EventBridge Scheduler schedule
  for scheduled jobs, reserved/provisioned concurrency and Function URL CORS (CORS stays in the application's own
  middleware).
- Deploy targets other than lambda + CloudFormation (CDK, Terraform, SAM, ECS).
