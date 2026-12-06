---
description: "Tasks for INIT-025 — DynamoDB block"
---

# Tasks: DynamoDB block — single-table persistence with an in-process fake

**Input**: `specs/INIT-025-dynamodb-block/` — [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: MANDATORY (constitution IV, BDD-first). initializr scenarios are written and proven red first (Phase 2);
the generated repository's own scenarios are template files written in each story before the code they cover.

**Block discipline** (CLAUDE.md): load the block's skills before touching its files; files under `templates/go/` use
the block of their path inside the template. Run `make sort-imports` and the block's tests after each batch.

## Format: `[ID] [P?] [Story] Description`

---

## Phase 1: Setup

- [ ] T001 Branch `init-025` from freshly fetched `origin/main` (already the case for this spec); load the Tests block
  skills (`bdd-testing.md`, `bdd-feature-files.md`, `bdd-step-definitions.md`, `testing-setup.md`,
  `mock-generic.md`) before Phase 2.

---

## Phase 2: Foundational — red initializr scenarios (BDD-first)

- [ ] T002 [P] Create `test/integration/features/generate/generate_dynamodb.feature` (`@all @dynamodb`) with scenarios:
  `@dynamodb_getter` (`--with dynamodb` → `internal/infra/dependency/database/main_dynamodb.go` contains
  `func GetMainDynamoDb() aws.DynamoDbApi` and `func SetMainDynamoDb(client aws.DynamoDbApi)`; `pkg/aws/dynamodb.go`
  contains `type DynamoDbApi interface`; `go.mod` contains `github.com/aws/aws-sdk-go-v2/service/dynamodb`),
  `@dynamodb_config` (`.env.example` contains `MAIN_DYNAMODB_REGION=`, `MAIN_DYNAMODB_ENDPOINT_URL=http://localhost:8000`,
  `MAIN_DYNAMODB_TABLE=`; `properties.go` contains `MainDynamoDb`; `docker-compose.yml` contains `dynamodb-local:`;
  the getter contains `if endpoint != ""`), `@dynamodb_layout` (`persistence/item.go` contains `TransactWriteItems`,
  `ReturnValuesOnConditionCheckFailure`, `begins_with(#sk, :prefix)` and `IndexName`; does not contain `Scan(`;
  `model/item.go` contains `dynamodbav:"PK"`, `dynamodbav:"GSI1SK"`, `dynamodbav:"ttl,omitempty"`,
  `dynamodbav:"version"`; `entity/item.go` contains `Version`; `pkg/errs/factories.go` contains `func ConflictError`;
  paths `pkg/memorystore`, `internal/integration/persistence/memory`, `test/integration/mock/db.go` do not exist),
  `@dynamodb_contract_unchanged` (`entrypoint/dto/item.go` does not contain `Version`), `@dynamodb_fake`
  (`test/integration/mock/dynamodb.go` contains `func NewDynamoDb(`, `BeforeNextWrite`, `TransactionCanceledException`;
  `features/items/items_dynamodb.feature` exists), `@dynamodb_health` (`features/health/health.feature` contains
  `databases.main`; `persistence/dynamodb_health.go` contains `DescribeTable`), `@dynamodb_named`
  (`--with dynamodb:orders,dynamodb:audit` → `orders_dynamodb.go` with `GetOrdersDynamoDb`, `audit_dynamodb.go`,
  `ORDERS_DYNAMODB_TABLE=` and `AUDIT_DYNAMODB_TABLE=` in `.env.example`, `item_persistence.go` contains
  `database.GetAuditDynamoDb()`, `result.integrations` contains both), `@dynamodb_mixed_sql`
  (`--with dynamodb:orders,postgres:catalog` → `item_persistence.go` contains `database.GetOrdersDynamoDb()` and not
  `GetCatalogDb`; `catalog_db.go` contains `func GetCatalogDb() *gorm.DB`; `mock/db.go` exists;
  `features/items/items_persistence.feature` does not exist; `health.feature` contains `databases.orders` and
  `databases.catalog`; and with `--db-schema catalog=owned` `migrations/catalog/000001_init.up.sql` exists and
  Makefile contains `migrate-up-catalog:`), `@dynamodb_errors` (outline: `--with dynamodb,postgres` →
  `would both be the instance`; `--with dynamodb:main,postgres:main` → `is used twice`; `--with dynamodb:Orders` →
  `instance name`; `--with dynamodb --db-schema owned` → `not offered`; shaped like `@databases_invalid`: exit code
  2, `the stderr JSON field "error.field"` is `with` (or `db-schema` for the last), stderr contains the message, path
  `out` does not exist),
  `@dynamodb_skills` (`.claude/skills/dynamodb.md` contains `Access patterns`, `400 KB`, `version`, `Rule 14`,
  `TransactWriteItems`, `ttl`; `.claude/skills/mock-dynamodb.md` contains `BeforeNextWrite`; `CLAUDE.md` contains
  `.claude/skills/dynamodb.md` and `.claude/skills/mock-dynamodb.md`; `.claude/skills/replacing-a-client.md` contains
  `GetMainDynamoDb`), `@dynamodb_scope_guard` (outline over `--entrypoint api`, `--with postgres`, `--with sqs`:
  no file under `repo` matches `(?i)dynamo`; and `--with postgres` keeps `features/items/items_persistence.feature`).
  Reuse existing generic steps only (`the file … should contain`, `the path … should not exist`, `no file under … should
  match`, `the stdout JSON …`).
- [ ] T003 [P] Add to `test/integration/features/catalog/catalog.feature` a `@catalog_instances_dynamodb` scenario:
  `result.languages.0.blocks` contains an item where `id` is `dynamodb` and `instances` is `true`, and one where `id`
  is `dynamodb` and `status` is `available`.
- [ ] T004 [P] Add a `--with dynamodb` example (allowed `server=fiber,auth=jwt,dynamodb`) to
  `test/integration/features/generate/generate_vendor_neutrality.feature`, and set `allowedBy` of `DynamoDB`,
  `Dynamodb`, `dynamodb`, `dynamodbav` to `["dynamodb"]` and of `AWS`, `Aws`, `aws` to `["sqs", "dynamodb"]` in
  `test/integration/testdata/vendor_terms.json`. The existing all-blocks example does not select `dynamodb` and stays
  as it is.
- [ ] T005 [P] Add to `test/integration/features/gate/generated_repo_gate.feature`: `@gate` example
  `--with dynamodb`; `@gate_full` examples `--with dynamodb,redis,sqs`,
  `--server gin --with dynamodb:orders,postgres:catalog`, `--auth none --entrypoint api,worker --with dynamodb,rabbitmq`,
  `--with otel,dynamodb,http-client`, `--with dynamodb:orders,dynamodb:audit`.
- [ ] T006 Run `make bdd TAG="@dynamodb,@catalog_instances_dynamodb"` and the new vendor example; prove every new
  scenario is red (unknown block `dynamodb`); record the red run in the PR description.

**Checkpoint**: red suite in place.

---

## Phase 3: User Story 1 — generate an API whose items live in DynamoDB (P1) 🎯 MVP

**Goal**: `--with dynamodb` generates a green repository storing items single-table in DynamoDB.
**Independent test**: `@dynamodb_getter`, `@dynamodb_config`, `@dynamodb_layout`, `@dynamodb_fake`,
`@dynamodb_contract_unchanged` green; gate example `--with dynamodb` green.

### initializr — Domain (load `entities.md`, `enums.md`)

- [ ] T007 [US1] Add `Family string` to `BlockInstance` (betteralign order: after `Name`) in
  `internal/domain/entity/block_instance.go`, and set it from `block.Family` in `GenerationRequest.instances()` in
  `internal/domain/entity/generation_request.go`.

### initializr — Integration·Out renderer (load `persistence.md`, `models.md`, `dtos.md`, `adapters.md`)

- [ ] T008 [US1] In `internal/integration/renderer/database_context.go`: copy `Family` into `databaseContext`; for
  `Kind == "dynamodb"` set `Env = <NAME>_DYNAMODB`; mark `Primary` only on the first of all instances; `expand()`
  also replaces `__dynamodb__` with the instance name.
- [ ] T009 [US1] In `internal/integration/renderer/render_context.go`: add `Instances` (all contexts), `DynamoDbs`
  (`Kind == "dynamodb"`), `ItemsStore` (`memory`/`sql`/`dynamodb` from `Instances[0]`); restrict `Databases` and
  `OwnedDatabases` to `Family == "sql"`; `PrimaryDb = Instances[0]`; `lockSuffixes()` skips any integration that is the
  `Kind` of an `Instances` entry.
- [ ] T010 [US1] In `internal/integration/renderer/project_renderer.go` `renderSource`: paths containing
  `__dynamodb__` are rendered once per `DynamoDbs` entry with `Db` set (paths containing `__db` keep ranging
  `Databases`); run `make sort-imports`, `make bdd-fast` (existing scenarios stay green).

### Catalog

- [ ] T011 [US1] Add the `dynamodb` block to `templates/go/catalog.json` after `mysql`, exactly as in
  `contracts/cli-selection.md` (no `family`).

### Templates — Domain (`templates/go/base/internal/domain/**`)

- [ ] T012 [US1] In `templates/go/base/internal/domain/entity/item.go.tmpl` add `Version int64` (betteralign order,
  after the `time.Time` fields) inside `[[- if eq .ItemsStore "dynamodb"]]`.

### Templates — Packages (`pkg/**`; load `pkg-generic.md`, `pkg-errs.md`)

- [ ] T013 [P] [US1] Create `templates/go/blocks/dynamodb/pkg/aws/dynamodb.go.tmpl` with `DynamoDbApi`
  (contracts/fake-and-skills.md).
- [ ] T014 [P] [US1] Add `ConflictError(description, code string) BaseError` (status 409, `http.StatusConflict`)
  to `templates/go/base/pkg/errs/factories.go.tmpl` inside `[[if eq .ItemsStore "dynamodb"]]`; create
  `templates/go/blocks/dynamodb/pkg/errs/dynamodb_error.go.tmpl` (whole file gated `ItemsStore == "dynamodb"`) with
  `DynamoDbError(err error) BaseError` returning `InternalServerError(err, "IS-02500", "database error")`.

### Templates — Integration·Out (load `persistence.md`, `models.md`, `adapters.md` ; design in research R4–R6 and data-model.md)

- [ ] T015 [US1] Create `templates/go/blocks/dynamodb/internal/integration/persistence/model/item.go.tmpl` (gated
  `ItemsStore == "dynamodb"`): `Item` and `ItemName` rows with the attributes of data-model.md, `NewItem(entity.Item)`
  filling `PK`, `SK`, `GSI1PK`, `GSI1SK` inline, `NewItemName(name, itemId)`, `ToEntity()` (UTC times, `Version`).
- [ ] T016 [US1] Create `templates/go/blocks/dynamodb/internal/integration/persistence/item.go.tmpl` (gated
  `ItemsStore == "dynamodb"`): `NewItemPersistence(client aws.DynamoDbApi, table string[, cache redis.RedisHelper])`
  implementing `adapter.ItemPersistence` for a single writer (US2/US3 add the version check and the name guard):
  Create (`PutItem` with `attribute_not_exists(PK)`, `version` 1), FindById (`GetItem`, missing →
  `errs.NotFoundError("item not found", "ITM-06404")`, redis read-through as in the SQL file), FindAll (`Query`
  `IndexName: GSI1`, `#pk = :pk AND begins_with(#sk, :prefix)`, every page), Update (`UpdateItem` `SET` name,
  description, updated_at, `version = :next` with `attribute_exists(PK)`; missing → `ITM-07404`), Delete
  (`DeleteItem` with `attribute_exists(PK)`; missing → `ITM-08404`), redis eviction as in the SQL file; every
  expression inline (Rule 13); all other errors through `errs.DynamoDbError`.
- [ ] T017 [US1] Gate on `[[if eq .ItemsStore "sql"]]` the whole content of
  `templates/go/blocks/sql/internal/integration/persistence/item.go.tmpl` and `.../persistence/model/item.go.tmpl`;
  change the `[[- if not .Databases -]]` gate to `[[- if eq .ItemsStore "memory" -]]` in
  `templates/go/base/internal/integration/persistence/memory/item.go.tmpl`, `.../memory/item_record.go.tmpl`,
  `templates/go/base/pkg/memorystore/store.go.tmpl`,
  `templates/go/base/internal/infra/dependency/database/memory_store.go.tmpl`.

### Templates — Infrastructure (load `dependency-injection.md`, `properties.md`, `rest-router.md`)

- [ ] T018 [US1] Create `templates/go/blocks/dynamodb/internal/infra/dependency/database/__dynamodb___dynamodb.go.tmpl`:
  `Get[[.Db.Title]]DynamoDb() aws.DynamoDbApi` / `Set[[.Db.Title]]DynamoDb`, built like `GetSqs()` (cloned transport,
  region, `endpoint := properties.Properties().[[.Db.Title]]DynamoDb.EndpointUrl` and `BaseEndpoint` set inside
  `if endpoint != ""`, lifecycle `"[[.Db.Name]] dynamodb"` closing
  idle connections), with `otelaws.AppendMiddlewares(&awsConfig.APIOptions)` inside `[[if has "otel"]]`.
- [ ] T019 [US1] In `templates/go/base/internal/infra/properties/properties.go.tmpl`: a `[[range .DynamoDbs]]`
  field `<Title>DynamoDb *DynamoDbConnection`, exported type `DynamoDbConnection{Region, EndpointUrl, Table string}`
  (as SQL's `DbConnection`) and constructor `dynamoDbConnection(prefix, table string) *DynamoDbConnection` reading `<prefix>_REGION` (default `us-east-1`), `<prefix>_ENDPOINT_URL`
  (no default) and `<prefix>_TABLE` (default `[[.Name]]-<instance>`), all gated `[[if .DynamoDbs]]`.
- [ ] T020 [US1] In `templates/go/base/internal/infra/dependency/integration/item_persistence.go.tmpl` branch on
  `ItemsStore`: `memory` (today's else), `sql` (today's `.Databases` branch), `dynamodb`
  (`persistence.NewItemPersistence(database.Get[[.PrimaryDb.Title]]DynamoDb(), properties.Properties().[[.PrimaryDb.Title]]DynamoDb.Table[, redis…])`).

### Templates — Build files (load `makefile.md`)

- [ ] T021 [P] [US1] Add `dynamodb` to `templates/go/base/docker-compose.yml.tmpl` (service `dynamodb-local`,
  image `amazon/dynamodb-local:2.5.4`, port `8000:8000`) and to the compose conditions in
  `templates/go/base/Makefile.tmpl` (both `has` lists) and `templates/go/base/README.md.tmpl`.
- [ ] T022 [P] [US1] `templates/go/base/.env.example.tmpl`: `[[range .DynamoDbs]]` block with
  `<ENV>_REGION=us-east-1`, `<ENV>_ENDPOINT_URL=http://localhost:8000`, `<ENV>_TABLE=[[$.Name]]-<name>`;
  `templates/go/base/README.md.tmpl`: blocks-table row for `dynamodb`, its env vars, and the local table creation
  commands (`aws dynamodb create-table` with `PK`/`SK`, `GSI1` (`GSI1PK`/`GSI1SK`, projection ALL),
  `--billing-mode PAY_PER_REQUEST`, `--endpoint-url http://localhost:8000`, then `update-time-to-live` on `ttl`).
- [ ] T023 [P] [US1] `templates/go/base/go.mod.tmpl` and `templates/go/base/import-allowlist.txt.tmpl`: add the AWS
  SDK DynamoDB modules (and `otelaws` with `otel`) under `[[if .DynamoDbs]]`, mirroring the `sqs` entries.

### Templates — Tests (load the Tests block skills + `mock-generic.md`)

- [ ] T024 [US1] Create `templates/go/blocks/dynamodb/test/integration/mock/dynamodb.go.tmpl` — the fake exactly as
  in contracts/fake-and-skills.md (grammar from research R4).
- [ ] T025 [US1] Create `templates/go/blocks/dynamodb/test/integration/steps/given_dynamodb_steps_test.go.tmpl` and
  `then_dynamodb_steps_test.go.tmpl` with the step catalog of contracts/fake-and-skills.md (attribute-map based, no
  model import; each file under the ~200-line limit).
- [ ] T026 [US1] In `templates/go/base/test/integration/steps/step_definitions_test.go.tmpl`: field
  `dynamodbs map[string]*mock.DynamoDb` and `Set<Title>DynamoDb` wiring per `DynamoDbs` (table from
  `properties.Properties().<Title>DynamoDb.Table`), `Reset()` in `before()`, `registerGivenDynamoDbSteps` /
  `registerThenDynamoDbSteps` under `[[if .DynamoDbs]]`; switch the memory-store branches (`store` field, import,
  `SetMemoryStore`, `Reset`) to `ItemsStore == "memory"`; keep `dbs`, `mock.NewDb` and `Set<Title>Db` on
  `.Databases`, but the `db` field, the `items` model map and `registerGivenDbSteps`/`registerThenDbSteps` on
  `ItemsStore == "sql"` (secondaries built with `map[string]any{}`).
- [ ] T027 [US1] Gate `templates/go/blocks/sql/test/integration/steps/given_db_steps_test.go.tmpl`,
  `then_db_steps_test.go.tmpl` and `features/items/items_persistence.feature.tmpl` on `ItemsStore == "sql"`.
- [ ] T028 [US1] Create `templates/go/blocks/dynamodb/test/integration/features/items/items_dynamodb.feature.tmpl`
  (gated `ItemsStore == "dynamodb"`, Background as `items_persistence.feature.tmpl`) with `@dynamodb_create`,
  `@dynamodb_read_seeded`, `@dynamodb_list_index`, `@dynamodb_update`, `@dynamodb_delete`, `@dynamodb_unavailable`
  (contracts/fake-and-skills.md).
- [ ] T029 [US1] Run `make templates-gomod` (adds the `+dynamodb` atoms so generated `go.mod`/`go.sum` resolve), then
  generate `--with dynamodb` into a temp dir and run `make setup`, `make validate`, `make bdd`, `make unit` and
  `go mod tidy` (no change); `@dynamodb_getter`, `@dynamodb_config`, `@dynamodb_fake`,
  `@dynamodb_contract_unchanged` green (`@dynamodb_layout` stays red until T031/T033 add the transaction and the
  version check).

**Checkpoint**: MVP — a DynamoDB repository works for single-writer CRUD.

---

## Phase 4: User Story 2 — concurrent writers never overwrite each other (P1)

**Goal / independent test**: stale update/delete → 409 `ITM-12409`, deleted-under-update → 404, in the generated suite.

- [ ] T030 [US2] Add to `items_dynamodb.feature.tmpl`: `@dynamodb_stale_update`, `@dynamodb_stale_delete`,
  `@dynamodb_deleted_under_update` using the competing-writer steps; run the generated suite and prove the two stale
  scenarios red (single-writer persistence from T016 overwrites).
- [ ] T031 [US2] In `templates/go/blocks/dynamodb/internal/integration/persistence/item.go.tmpl` condition Update
  and Delete on `attribute_exists(PK) AND #version = :expected` (`:expected` = `item.Version`; Delete reads the row
  first with `GetItem` to learn it) with `ReturnValuesOnConditionCheckFailure: ALL_OLD`; a failed condition with an
  old row → `errs.ConflictError("item was changed by another request", "ITM-12409")`, without → the existing 404
  codes; generated suite green.

---

## Phase 5: User Story 3 — item names are unique (P2)

- [ ] T032 [US3] Add to `items_dynamodb.feature.tmpl`: `@dynamodb_rename`, `@dynamodb_duplicate_create`,
  `@dynamodb_duplicate_rename`, `@dynamodb_name_released` (contracts/fake-and-skills.md); prove the duplicate
  scenarios red.
- [ ] T033 [US3] In `persistence/item.go.tmpl` write the name guard (`model.NewItemName`) per decision R6: Create →
  `TransactWriteItems[Put item, Put guard]`; Update → `GetItem` current row, same name → the T031 `UpdateItem`,
  new name → `TransactWriteItems[Update item (version condition), Delete old guard, Put new guard
  (attribute_not_exists(PK))]`; Delete → `TransactWriteItems[Delete item (version condition), Delete guard]`;
  cancellation reasons mapped per action (item → `ITM-12409`/404, guard → `errs.ConflictError("item name already
  exists", "ITM-13409")`); generated suite and `@dynamodb_layout` green.

---

## Phase 6: User Story 4 — named instances, SQL mix, health (P2)

### Templates — Domain/Application (move from `blocks/sql` to `base`, gate `[[- if .Instances -]]`)

- [ ] T034 [US4] `git mv` `templates/go/blocks/sql/internal/domain/entity/health.go.tmpl`,
  `.../application/usecase/ping_databases.go.tmpl`, `.../application/service/check_health.go.tmpl`,
  `.../infra/dependency/application/check_health.go.tmpl`, `.../integration/adapter/database_health.go.tmpl` to the same
  paths under `templates/go/base/`, wrap each in `[[- if .Instances -]] … [[- end]]`; change
  `NewCheckHealthService(pingDatabases ...usecase.PingDatabases)` to merge every map; `GetCheckHealthService` passes
  `integration.GetDatabaseHealth()` under `[[if .Databases]]` and `integration.GetDynamoDbHealth()` under
  `[[if .DynamoDbs]]`.

### Templates — Integration·Out / Infrastructure

- [ ] T035 [US4] Create `templates/go/blocks/dynamodb/internal/integration/persistence/dynamodb_health.go.tmpl`
  (`NewDynamoDbHealth(tables map[string]DynamoDbTable)` where the table pairs client and table name;
  `Ping` → `DescribeTable` without error = up) and
  `templates/go/blocks/dynamodb/internal/infra/dependency/integration/dynamodb_health.go.tmpl` ranging `.DynamoDbs`.
- [ ] T036 [US4] In the api block replace the `.Databases` health gates with `.Instances`:
  `templates/go/blocks/api/internal/infra/dependency/entrypoint/health_controller.go.tmpl`,
  `.../entrypoint/dto/health.go.tmpl`, `.../entrypoint/route/health.go.tmpl`, `.../entrypoint/controller/health.go.tmpl`,
  and in `templates/go/blocks/api/test/integration/features/health/health.feature.tmpl` range `.Instances`; add
  `@health_dynamodb_down` (per first DynamoDB instance: `the dynamodb "<name>" is unavailable` → 503,
  `databases.<name>` `down`) inside `[[if .DynamoDbs]]`.
- [ ] T037 [US4] Run `make bdd TAG=@dynamodb` (`@dynamodb_named`, `@dynamodb_mixed_sql`, `@dynamodb_errors`,
  `@dynamodb_health` green) and `make bdd TAG=@databases` (SQL behaviour unchanged).

---

## Phase 7: User Story 5 — skills (P2)

- [ ] T038 [P] [US5] Write `templates/go/claude/skills/blocks/dynamodb/dynamodb.md` (outline in
  contracts/fake-and-skills.md; names no vendor outside the selection: no `SQS`, `LocalStack`, SQL product names).
- [ ] T039 [P] [US5] Write `templates/go/claude/skills/blocks/dynamodb/mock-dynamodb.md` matching T024's surface.
- [ ] T040 [US5] Route them in `templates/go/claude/root/CLAUDE.md.tmpl` (Integration·Out row:
  `.claude/skills/dynamodb.md` under `[[if .DynamoDbs]]`; Packages row: nothing new; Tests row:
  `.claude/skills/mock-dynamodb.md`; tree line: `memorystore` shown only when `ItemsStore == "memory"`; fakes sentence
  mentions the in-memory DynamoDB) and list each `Get<Title>DynamoDb` in
  `templates/go/claude/skills/core/replacing-a-client.md.tmpl`; run `make sync-skills`; `@dynamodb_skills` and
  `@skill_drift` green.

---

## Phase 8: User Story 6 — every combination green (P1)

- [ ] T041 [US6] Run `make templates-gomod` again after every import change (otel pair, health); commit the new `templates/go/modules/*dynamodb*` atoms and the updated
  `templates/go/modules/corrections.json`.
- [ ] T042 [US6] Run `make bdd TAG=@golden` (unchanged golden files — do not regenerate them), `make bdd` (incl.
  `--with dynamodb` `@gate`) and `make gate-full` (the five new examples); all green. The `dynamodb,redis,sqs` and `api,worker … dynamodb,rabbitmq`
  examples are what lock FR-013 (cache, publishers and the worker job reach items only through the unchanged ports).

---

## Phase 9: Polish

- [ ] T043 Run `/refactor-diff` until clean; `make validate`; confirm `git diff origin/main --stat` touches only the
  files listed in plan.md.
- [ ] T044 [P] Add one line to this repo's `CLAUDE.md` "Working on templates" naming the new render fields
  (`.Instances`, `.Databases` = SQL only, `.DynamoDbs`, `.ItemsStore` = `memory`/`sql`/`dynamodb`, path placeholder
  `__dynamodb__`) next to `has`/`option`.

---

## Dependencies & order

- Phase 2 (red) → Phase 3 (US1, MVP) → Phases 4, 5 (need T016/T024) → Phase 6 (needs renderer T008–T010) → Phase 7
  (independent of 4–6 once T024 exists) → Phase 8 (needs everything that changes imports) → Phase 9.
- Inside US1: T007 → T008–T010 → T011 → T012–T023 → T024–T028 → T029.

## Parallel opportunities

- T002–T005 (different feature files).
- T013/T014 (different packages); T021/T022/T023 (different build files); T038/T039.

## Implementation strategy

MVP = Phases 2–3 (DynamoDB items, single writer). Then US2 and US3 (behaviour on the same files), US4 (instances,
health), US5 (skills), US6 (lockfiles and full gate). Every phase ends green.
