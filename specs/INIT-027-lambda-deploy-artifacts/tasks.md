---

description: "Task list for INIT-027 deploy artifacts for lambda"
---

# Tasks: Deploy artifacts for lambda — scratch image and CloudFormation with retained data

**Input**: Design documents from `specs/INIT-027-lambda-deploy-artifacts/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md. **INIT-024 merged on
`main`** before Phase 2 starts (hard dependency; the feature files of Phase 1 may be written and committed red before
that).

**Tests**: MANDATORY (constitution IV, BDD-first). Each story's Godog scenarios are written first and proven red.

**Organization**: by user story; within a story, block order Tests → Templates (Integration·In → Infrastructure →
deploy artifacts) → catalog → Build. Load the block skills per `CLAUDE.md` before touching each block.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependencies)
- **[Story]**: US1–US4 from spec.md

---

## Phase 1: Setup (red scenarios — Tests block)

- [x] T001 Write `test/integration/features/generate/generate_deploy.feature` (tags `@all @deploy`) with the scenarios
  of US1–US4 that assert on generated files only, reusing the existing generic steps (`I run initializr with args`,
  `the file … should exist`, `the path … should not exist`, `the file … should contain`, `the file … should not
  contain`, `the stdout JSON array … should contain`, `the exit code should be`). Cover: no `--deploy` → no
  `Dockerfile`/`cloudformation/`/skill; `--deploy none` identical; option without `--runtime lambda` → error text
  `option "deploy" is not offered by the selected blocks` and `repo` absent; `--deploy cdk` → `unknown deploy "cdk":
  use one of none, lambda-cloudformation`; `--dry-run -o json` includes the 9 deploy files of contracts/cli-option.md and
  writes nothing; MCP `new` with `options.deploy` (scenario in the same file using `I call the MCP tool "new" with
  arguments:`); catalog lists the option (`initializr catalog -o json` → `deploy`); lockfile neutrality (FR-004a): save
  `repo-none/go.mod`/`go.sum` from `--deploy none`, generate `--deploy lambda-cloudformation` into `repo`, compare
  with `the file … should have the saved content` (both files equal).
- [x] T002 In the same file, add content scenarios per contracts/container-image.md (Dockerfile assertions incl.
  `should not contain "alpine"` and, with `the file … should contain the text`, the exact final stage of the contract —
  `FROM scratch`, the two `COPY` lines, `USER`, `ENTRYPOINT` — proving SC-003, `.dockerignore` lines, Makefile `image:` target and `lint-template` in `validate`,
  `.gitignore` contains `.tools/`), per contracts/cloudformation-template.md (always-present resources, `AuthType:
  NONE`, both permissions, `RetentionInDays: 7`, `RUN_MODE: lambda`, no `AWS_REGION:`, no `AWS_ENDPOINT_URL` and no `DYNAMODB_ENDPOINT_URL` in the
  template (FR-016b), `NoEcho: true` on `OriginSecret`/`InternalApiKey`/`<P>Password`/`RabbitmqUrl`), the sqs section
  (`--with sqs`), the worker section (`--entrypoint api,worker`: `ReportBatchItemFailures`, `VisibilityTimeout: 180`,
  `ItemsCommandsQueueName`), and scope guards (lambda alone → template does not contain `AWS::SQS::Queue`,
  `AWS::DynamoDB::Table`, `AWS::S3::Bucket`; `--with postgres` → contains `OrdersDbPassword`-style parameter and not
  `AWS::RDS`), and parameter files (`dev.json`/`prod.json` contain `"ParameterKey": "ImageUri"` and
  `"ParameterValue": ""` for `OriginSecret`). Include `Action: "*"` / `- "*"` action absence checks.
- [x] T003 [P] Write `test/integration/features/gate/lambda_deploy_gate.feature` (tags `@all @lambda_deploy_gate`):
  Scenario Outline generating `<with>` with `--runtime lambda --deploy lambda-cloudformation --dir repo --git -o json`,
  then `make setup`, `make validate`, `git status --porcelain` (stdout empty), `make bdd`, `docker build --platform
  linux/arm64 -t orders:gate .` — each with exit code 0. `@gate` Examples: `--entrypoint api,worker --with sqs`.
  `@gate_full` Examples: `--entrypoint api`; `--server gin --auth none --with postgres,redis,otel,http-client`.
- [x] T004 [P] Add the row `--runtime lambda --deploy lambda-cloudformation --entrypoint api,worker --with sqs` /
  `server=fiber,auth=jwt,runtime=lambda,worker,sqs,deploy=lambda-cloudformation` to
  `test/integration/features/generate/generate_vendor_neutrality.feature` (key spelling for the runtime follows what
  INIT-024 put in the fixture), and add `deploy=lambda-cloudformation` to the `allowedBy` of the `AWS`/`Aws`/`aws`/
  `SQS`/`Lambda`/`CloudFormation` terms in `test/integration/testdata/vendor_terms.json` (add the `CloudFormation`
  term with only that key if absent).
- [x] T005 Run `make bdd TAG=@deploy` and `make bdd TAG=@lambda_deploy_gate` and confirm every new scenario fails for
  the expected reason (option unknown / file missing), then commit the red features.

---

## Phase 2: Foundational (blocking — catalog option)

- [x] T006 Add option `deploy` (data-model.md table) with `"dependencyNeutral": true` to the `lambda` runtime row of
  `templates/go/catalog.json`.
- [x] T007 Add the `deploy` input next to `server` in `internal/integration/entrypoint/route/generate.go` exactly as in
  contracts/cli-option.md (Integration·In block: `controllers.md`, `dtos.md`, `adapters.md`, baseline skills).
- [x] T007a Dependency-neutral options (research R1a), block by block: Domain — `DependencyNeutral bool` on
  `internal/domain/entity/block_option.go` and `NeutralOptions []string` filled where `GenerationRequest` resolves
  options (`internal/domain/entity/generation_request.go`); Integration·Out — `DependencyNeutral` with
  `json:"dependencyNeutral"` in `internal/integration/persistence/model/block_option.go` and its `ToEntity`;
  renderer — `lockBase()` in `internal/integration/renderer/render_context.go` skips `NeutralOptions`; Build —
  `scripts/lockfiles/main.go` `optionAssignments` skips options with `dependencyNeutral`.
- [x] T008 Run `make bdd TAG=@deploy` — the validation/catalog/MCP scenarios of T001 turn green; file scenarios stay red.

---

## Phase 3: User Story 1 — deployable lambda repository (P1) 🎯 MVP

**Goal**: `--runtime lambda --deploy lambda-cloudformation` yields Dockerfile, template, parameter files, skill;
`make validate` lints; image builds.

**Independent Test**: T001/T002 file scenarios + the `@gate` row of T003.

- [x] T009 [P] [US1] Create `templates/go/options/deploy/lambda-cloudformation/Dockerfile.tmpl` per
  contracts/container-image.md (golang tag rendered from the same toolchain value as `templates/go/base/go.mod.tmpl`;
  `ARG VERSION=dev` and the `-X …/internal/infra/properties.version=${VERSION}` ldflag only under `has "otel"`).
- [x] T010 [P] [US1] Create `templates/go/options/deploy/lambda-cloudformation/.dockerignore` per
  contracts/container-image.md.
- [x] T011 [US1] Rename `templates/go/base/.gitignore` to `.gitignore.tmpl` keeping its content byte-identical and
  append `.tools/` under `[[- if eq (option "deploy") "lambda-cloudformation"]]`.
- [x] T012 [US1] In `templates/go/base/Makefile.tmpl`, under the deploy condition: add `image` and `lint-template` to
  `.PHONY`; append to `setup` the venv + pinned `cfn-lint==1.61.0` install (research R5); add `$(MAKE) lint-template`
  as the last step of `validate`; add the `lint-template` target and the `image` target (contracts/container-image.md).
- [x] T013 [US1] Create `templates/go/options/deploy/lambda-cloudformation/cloudformation/template/cloudformation.yml.tmpl`
  with the "Always", auth=jwt, SQL-instance, redis/rabbitmq/http-client/otel sections of
  contracts/cloudformation-template.md, `FunctionPolicy` holding only the log statement here (US2 adds the rest).
- [x] T014 [P] [US1] Create `cloudformation/parameters/dev.json.tmpl` and `prod.json.tmpl` in the same overlay listing
  every parameter the rendered template declares, with the values of contracts/cloudformation-template.md
  ("Parameter files"); the parameter list is generated from the same `has`/`.Databases` conditions as the template.
- [x] T015 [P] [US1] Write `templates/go/claude/skills/options/deploy/lambda-cloudformation/deploy-lambda-cloudformation.md`
  (FR-020: parts of the template, build/push/deploy commands, why data is retained, step-by-step resource import of a
  retained table/bucket with `aws cloudformation create-change-set --change-set-type IMPORT --resources-to-import`).
- [x] T016 [P] [US1] Add the deploy section to `templates/go/base/README.md.tmpl` and the skill row to
  `templates/go/claude/root/CLAUDE.md.tmpl`, both under the deploy condition (FR-024).
- [x] T017 [US1] Run `make bdd TAG=@deploy`; then generate the `@gate` row by hand and run `make setup && make validate
  && docker build --platform linux/arm64 .` in it until cfn-lint reports nothing; then `make bdd TAG=@lambda_deploy_gate`.

---

## Phase 4: User Story 2 — per-block resources, least-privilege IAM (P1)

**Goal**: sqs, worker (and dynamodb/s3 per R9) sections with their IAM statements.

**Independent Test**: T002 sqs/worker/scope-guard scenarios; cfn-lint on each gated selection.

- [x] T018 [US2] Add the `sqs` section (queues, env, `sqs:SendMessage` statement, outputs, `ItemsEventsQueueName`
  parameter) to `cloudformation.yml.tmpl` and the parameter files.
- [x] T019 [US2] Add the `worker` section (commands queue + DLQ, event source mapping, consumer statement, `BatchSize`
  and `ItemsCommandsQueueName` parameters, `ITEMS_COMMANDS_QUEUE` env, outputs) and the `Timeout` `MinValue 1 /
  MaxValue 30` constraint to `cloudformation.yml.tmpl` and the parameter files.
- [x] T020 [US2] (INIT-025 not on `main` at implementation: nothing added; INIT-025 adds the section) dynamodb section (R9 merge-order rule): if INIT-025 is on `main`, add the per-instance `<T>Table`
  section of contracts/cloudformation-template.md (table, env `<NAME>_DYNAMODB_TABLE` and `<NAME>_DYNAMODB_REGION`,
  IAM GetItem/PutItem/UpdateItem/DeleteItem/Query/DescribeTable on table + `index/*`, outputs, `<T>DynamodbTable`
  parameter), its `generate_deploy.feature` scenarios and the `@gate_full` row `--with dynamodb,s3` (or `--with
  dynamodb` if s3 is not on `main`); if INIT-025 is not on `main`, add nothing now — INIT-025 adds this exact section
  when it merges after INIT-027 (recorded in spec Dependencies; comment posted on issue #49 by T030).
- [x] T021 [US2] (INIT-026 not on `main` at implementation: nothing added; INIT-026 adds the section) s3 section, same rule with INIT-026 (#50): the `AttachmentsBucket` section of
  contracts/cloudformation-template.md (bucket with lifecycle, TLS-only policy, env `ATTACHMENTS_BUCKET`,
  `S3_ENDPOINT_URL`, `S3_USE_PATH_STYLE`, prefix-scoped IAM, `AttachmentsBucketName` parameter, outputs), its
  `generate_deploy.feature` scenarios and its `@gate_full` row.
- [x] T022 [US2] Run `make bdd TAG=@deploy` and the `@gate_full` rows of `lambda_deploy_gate.feature`.

---

## Phase 5: User Story 3 — retained data, re-import (P2)

**Independent Test**: retention scenarios in `generate_deploy.feature` (only present once a table/bucket section exists)
plus the skill content scenario.

- [x] T023 [US3] (skill part; the template retention assertions arrive with the dynamodb/s3 sections) Add to `generate_deploy.feature` the scenario: the generated skill
  `.claude/skills/deploy-lambda-cloudformation.md` contains `DeletionPolicy: Retain`, `--change-set-type IMPORT` and
  `--resources-to-import`; and, together with T020/T021 when those sections ship, the template contains
  `DeletionPolicy: Retain`, `UpdateReplacePolicy: Retain` and `DeletionProtectionEnabled: true`, and queues/log group
  carry no `DeletionPolicy`.
- [x] T024 [US3] Make it green (skill text from T015; retention attributes in T020/T021 sections).

---

## Phase 6: User Story 4 — origin-secret check (P3)

**Independent Test**: generated repo's `test/integration/features/origin/origin_secret.feature` passes on fiber and
gin (via the gate rows), plus file scenarios in `generate_deploy.feature`.

- [x] T025 [US4] Write `templates/go/options/deploy/lambda-cloudformation/test/integration/features/origin/origin_secret.feature`
  with the four rows of contracts/origin-secret.md against `GET /health` and an authenticated item route, using the
  generated steps `the "ORIGIN_SECRET" env var is set to …` and `the header contains the key "X-Origin-Secret" with …`;
  prove it red in a hand-generated repo.
- [x] T026 [US4] Integration·In: create
  `templates/go/options/deploy/lambda-cloudformation/internal/integration/entrypoint/middleware/origin_secret.go.tmpl`
  (`NewOriginSecretMiddleware(settings func() (header, secret string)) adapter.Middleware`, `crypto/subtle`,
  `errs.ForbiddenError("invalid origin", "AUT-06403")`, no-op when secret empty, never logs or echoes the secret or
  the received header value — FR-021a).
- [x] T027 [US4] Infrastructure: add `OriginSecret{Header, Value}` to
  `templates/go/base/internal/infra/properties/properties.go.tmpl` and `ORIGIN_SECRET_HEADER=X-Origin-Secret`,
  `ORIGIN_SECRET=` to `templates/go/base/.env.example.tmpl` (deploy condition); create
  `templates/go/options/deploy/lambda-cloudformation/internal/infra/dependency/entrypoint/origin_secret.go.tmpl`
  (`GetOriginSecret`/`SetOriginSecret`, setter assigns the parameter); in both
  `templates/go/options/server/{fiber,gin}/internal/infra/server/router/router.go.tmpl` add the `originSecret
  adapter.Middleware` constructor parameter/field and `app.Use(middleware.{Fiber,Gin}Middleware(r.originSecret))`
  right before CORS, and pass `entrypoint.GetOriginSecret()` from both `internal/infra/dependency/server/router.go.tmpl`
  — all under the deploy condition, integrated with whatever INIT-024 changed in those files.
- [x] T028 [US4] Add `"ORIGIN_SECRET": ""` and `"ORIGIN_SECRET_HEADER": "X-Origin-Secret"` to `resetEnv` in
  `templates/go/base/test/integration/steps/step_definitions_test.go.tmpl` under the deploy condition; update the
  generated skills that list global middlewares (`templates/go/claude/skills/options/server/{fiber,gin}/rest-router.md`)
  with one line on the conditional origin-secret middleware, then `make sync-skills`.

---

## Phase 7: Polish & cross-cutting

- [x] T029 Run `make templates-gomod` (expected: no `deploy-` atom and no change caused by this feature, since
  `deploy` is dependency-neutral), `make sort-imports`, `make sync-skills`.
- [x] T030 Post on issues #49 and #50 (if INIT-025/INIT-026 are not yet on `main` at merge time) a comment naming the
  dynamodb/s3 section of `contracts/cloudformation-template.md` they must add, per the R9 rule.
- [x] T031 Run `make bdd TAG=@golden` (default output unchanged), `make validate`, `make bdd`, then `make gate-full`;
  all green before the PR.
- [x] T032 Self-review against the CLAUDE.md checklist and `/refactor-diff` until clean.

---

## Dependencies & execution order

- Phase 1 (red) can be written now; Phase 2+ needs INIT-024 on `main` (rebase `init-027` onto it first).
- Phase 2 blocks all stories. US1 (Phase 3) before US2 (same template file). US3 depends on US1's skill and on US2's
  T020/T021. US4 is independent of US2/US3 (Go templates, not the stack) and can run after Phase 2 in parallel with US1.
- Polish last.

## Parallel examples

- Phase 1: T003 and T004 in parallel with T001/T002.
- US1: T009, T010, T014, T015, T016 in parallel; T011–T013 sequential (shared Makefile/template).
- US4 (T025–T028) alongside US1/US2 by a second worker.

## Implementation strategy

MVP = Phase 1–3 (lambda alone + validation + image). Then US2 (sqs/worker), US4, US3 with the dynamodb/s3 sections
whenever those blocks are on `main`. Every increment keeps `make bdd` and the gate green.
