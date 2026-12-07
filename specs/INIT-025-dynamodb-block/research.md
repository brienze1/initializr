# Research: DynamoDB block (INIT-025)

Every decision below was settled from the code on `origin/main` (f89552a) or by the user (spec Clarifications).
Nothing is left open.

## R1 — How instances reach the templates

- **Fact**: `GenerationRequest.instances()` returns every selected block with `"instances": true`;
  `validateInstances` already enforces one shared namespace across them. The renderer turns all of them into
  `renderContext.Databases` (`newDatabaseContexts`), and ~40 template sites read `.Databases` as "the SQL
  instances" (`DbConnection` properties, `Get<Name>Db() *gorm.DB`, `mock.NewDb`, migrations, `.env` `_DB_HOST`).
- **Decision**: `entity.BlockInstance` gains `Family` (copied from the block by `instances()`). The renderer builds
  `Instances` (every instance, sorted as today), `Databases` (only `Family == "sql"`, so every existing `.Databases`
  site keeps its meaning and SQL output is unchanged) and `DynamoDbs` (`Kind == "dynamodb"`). `PrimaryDb` becomes
  `Instances[0]` (was `Databases[0]`). A new string `ItemsStore` is `"memory"` (no instance), `"sql"` or
  `"dynamodb"` (from `PrimaryDb`), and the templates that today branch on `.Databases` to pick the items store branch
  on `ItemsStore` instead.
- **Rationale**: smallest change that keeps SQL output byte-identical and the default output untouched.
- **Alternatives**: a template-side filter on `.Kind` at every site (40 edits, error-prone); a separate
  non-instance block (loses `dynamodb:<name>` parity required by the issue).

## R2 — Lockfile atoms

- **Fact**: `renderContext.lockSuffixes()` adds `instanceAtoms` and then every integration that is not a `Databases`
  kind. With `Databases` SQL-only, `dynamodb` would be added twice.
- **Decision**: `lockSuffixes()` skips integrations that are a kind of any `Instances` entry. The script
  (`scripts/lockfiles`) needs no code change: `dynamodb` has `instances: true`, no options, so its atom suffix is
  `dynamodb`; `otel` has `pairs: true`, so `+dynamodb+otel` pair atoms follow. `make templates-gomod` regenerates
  `templates/go/modules/` and `corrections.json`.

## R3 — Client and construction point

- **Decision**: `pkg/aws/dynamodb.go` declares `DynamoDbApi` with exactly the seven methods used (GetItem, PutItem,
  UpdateItem, DeleteItem, Query, TransactWriteItems, DescribeTable), satisfied by `*dynamodb.Client`, mirroring
  `pkg/aws/sqs.go`'s `SqsApi`. `internal/infra/dependency/database/<name>_dynamodb.go` (path placeholder
  `__dynamodb__`) holds `Get<Title>DynamoDb() aws.DynamoDbApi` / `Set<Title>DynamoDb`, built like `GetSqs()`
  (`config.LoadDefaultConfig` with region and a cloned transport, `BaseEndpoint` from properties only when non-empty,
  lifecycle registration closing idle connections). With `otel`, `otelaws.AppendMiddlewares(&awsConfig.APIOptions)` inside the
  getter (telemetry skill: instrument in the client's own getter).
- **Naming**: `DynamoDb` follows the repo's `MySql`/`Sqs` casing (naming-conventions skill).

## R4 — Expressions

- **Decision**: expressions are written inline as strings with `ExpressionAttributeNames`/`Values` (persistence
  Rule 13: queries inline, no named fragments); no expression builder. Values are (un)marshalled with
  `feature/dynamodb/attributevalue` and `dynamodbav` tags. The fake therefore parses a small, documented grammar:
  - condition: `attribute_exists(#n)`, `attribute_not_exists(#n)`, `#n = :v`, joined by `AND`;
  - key condition: `#pk = :pk` optionally `AND #sk = :sk` or `AND begins_with(#sk, :prefix)`;
  - update: `SET #a = :a, #b = :b, ...`.
  Anything else returns a validation error from the fake, so an agent extending the code sees it immediately.

## R5 — Single-table layout

- Item row: `PK = ITEM#<id>`, `SK = ITEM`, `GSI1PK = ITEM`, `GSI1SK = ITEM#<created_at RFC3339Nano UTC>#<id>`,
  `id`, `name`, `description`, `created_at`, `updated_at`, `version` (number), `ttl` (number, `omitempty`, unset).
- Guard row: `PK = ITEMNAME#<name>`, `SK = ITEMNAME`, `item_id`.
- List: `Query` on `GSI1` with `#pk = :pk AND begins_with(#sk, :prefix)` (names `GSI1PK`/`GSI1SK`, values `ITEM`/`ITEM#`), reading every
  page (`LastEvaluatedKey`), results mapped to entities (order is creation order; the list service already sorts).

## R6 — Concurrency and uniqueness (user decisions applied)

- `entity.Item` gains `Version int64` only when `ItemsStore == "dynamodb"`; `NewItem` leaves it 0; DTOs unchanged.
- **Create**: `TransactWriteItems[Put item (attribute_not_exists(PK)), Put guard (attribute_not_exists(PK))]`,
  version 1. Cancellation on index 1 → `ITM-13409`.
- **Update**: `GetItem` current row (missing → 404 `ITM-07404`); if the name is unchanged → `UpdateItem SET name,
  description, updated_at, GSI keys untouched, version = :next` with condition `attribute_exists(PK) AND #version =
  :expected` and `ReturnValuesOnConditionCheckFailure = ALL_OLD`; if changed → `TransactWriteItems[Update item (same
  condition), Delete old guard, Put new guard (attribute_not_exists(PK))]`. Failed condition with no old item → 404
  `ITM-07404`; with an old item → 409 `ITM-12409`; guard cancellation → 409 `ITM-13409`.
- **Delete**: `GetItem` (missing → 404 `ITM-08404`), then `TransactWriteItems[Delete item (attribute_exists(PK)
  AND #version = :expected), Delete guard]`; failed item condition → 409 `ITM-12409` (or 404 if gone).
- Guard deletes (rename, delete) carry no condition, so items without a guard (seeded data) still rename and
  delete. Names compare exactly (case-sensitive), as stored.
- Delete's expected version is the one the persistence `GetItem` reads, so the check covers persistence read →
  write; the delete service's own earlier `FindById` (the event payload) is not version-checked, as for every store.
- Any other error → `errs.DynamoDbError(err)` → 500 `IS-02500` "database error", logged.
- `pkg/errs` gains `ConflictError(description, code)` (status 409) and `DynamoDbError` only in DynamoDB-items
  repositories (template-gated), so default and SQL output are unchanged and no dead code ships.

## R7 — Health

- **Fact**: health lives in the `sql` family (`blocks/sql`): `entity.Health`, `usecase.PingDatabases`,
  `service.check_health`, `adapter.DatabaseHealth`, gorm `persistence.database_health`, infra getters; the api block
  gates its health route/controller/DTO on `.Databases`.
- **Decision**: move the store-neutral files (`entity/health.go`, `usecase/ping_databases.go`,
  `adapter/database_health.go` (application side `check_health.go` adapter), `service/check_health.go`,
  `dependency/application/check_health.go`) from `blocks/sql/` to `base/`, gated `[[if .Instances]]`. The gorm
  pinger stays in `blocks/sql` (`persistence/database_health.go`, `dependency/integration/database_health.go`,
  ranging `.Databases`); the DynamoDB block adds `persistence/dynamodb_health.go` (`DescribeTable` per instance,
  up when it returns without error) and `dependency/integration/dynamodb_health.go`. `NewCheckHealthService` takes
  `...usecase.PingDatabases` and merges the maps; `GetCheckHealthService` passes the SQL and/or DynamoDB health
  getters present. The api block's `.Databases` gates on health become `.Instances`.

## R8 — The fake and reachability

- `test/integration/mock/dynamodb.go`: `DynamoDb` struct per instance, created with its table name and key schema
  (`PK`/`SK`, index `GSI1` = `GSI1PK`/`GSI1SK`); rows stored as `map[string]types.AttributeValue` keyed by `PK|SK`.
  Implements `DynamoDbApi` plus helpers `Reset()`, `Fail(message)`, `Rows()`/`Row(pk, sk)` for assertions and
  `BeforeNextWrite(func())` that runs once before the next UpdateItem/TransactWriteItems (simulated competing
  writer). Transactions validate every condition first and apply all or nothing, returning
  `*types.TransactionCanceledException` with one `CancellationReason` per action (`ConditionalCheckFailed` /
  `None`, `Item` = old row when requested). Conditional failures outside transactions return
  `*types.ConditionalCheckFailedException` with `Item` when `ALL_OLD` was requested.
- **Reachability under `deadcode -test`**: GetItem, UpdateItem, Query, TransactWriteItems, DescribeTable are called by
  production code; PutItem by the seeding step ("the dynamodb table contains"); DeleteItem and UpdateItem by the
  competing-writer steps. Every method is reachable.

## R9 — Local development

- `docker-compose.yml` adds `dynamodb-local` (`amazon/dynamodb-local:2.5.4`, port 8000) when `dynamodb` is selected;
  compose/README/Makefile `compose-up`/`compose-down` conditions add `dynamodb`. README documents the table
  definition (`aws dynamodb create-table ... --attribute-definitions PK,SK,GSI1PK,GSI1SK ... --global-secondary-indexes
  GSI1 ...` and `update-time-to-live ... AttributeName=ttl`). Tests never use it (constitution IV, issue constraint).
- Properties per instance: `<Title>DynamoDb *DynamoDbConnection{Region, EndpointUrl, Table}` from
  `<NAME>_DYNAMODB_REGION` (default `us-east-1`), `<NAME>_DYNAMODB_ENDPOINT_URL` (default **empty**),
  `<NAME>_DYNAMODB_TABLE` (default `<service name>-<instance>`). The getter sets `BaseEndpoint` **only when the
  endpoint is non-empty**, so a deployed service reaches real AWS with no override; `.env.example` sets
  `http://localhost:8000` for local `make compose-up` work. This deliberately departs from the SQS precedent
  (`AWS_ENDPOINT_URL` defaults to localhost) at the request of INIT-027 (Lambda deploy artifacts), which asked
  INIT-024 to move SQS to the same rule. No credentials anywhere (constitution VI); the SDK default chain supplies
  them.

## R10 — Vendor neutrality and skills

- `test/integration/testdata/vendor_terms.json` lists `DynamoDB`, `Dynamodb`, `dynamodb`, `dynamodbav` with
  `allowedBy: []`; they become `["dynamodb"]`. The fixture allows `AWS`, `Aws`, `aws` only for `sqs`; they become
  `["sqs", "dynamodb"]`. `SQS`/`SNS`/`S3`/`LocalStack` stay `sqs`-only, so shipped DynamoDB text and code never
  name them (the skills say "no emulator or container", not a product name).
- Skills: `templates/go/claude/skills/blocks/dynamodb/dynamodb.md` (persistence) and `mock-dynamodb.md`, listed in
  `catalog.json`, synced into `.claude/skills/` by `make sync-skills` (the script copies `blocks/*/*.md`), routed in
  the generated `CLAUDE.md` Integration·Out and Tests rows; `replacing-a-client.md.tmpl` lists the DynamoDB getters.

## R11 — Contract shared with INIT-027 (deploy artifacts)

INIT-027 writes the CloudFormation table and IAM for DynamoDB repositories; whichever of INIT-025/INIT-027 merges
second writes the stack's DynamoDB section. The contract it relies on is pinned here:

- Table per instance: property `<Title>DynamoDb.Table`, env `<NAME>_DYNAMODB_TABLE` (`MAIN_DYNAMODB_TABLE` for
  plain `--with dynamodb`); region `<NAME>_DYNAMODB_REGION`; endpoint `<NAME>_DYNAMODB_ENDPOINT_URL`, empty by
  default (R9).
- Keys: `PK` (S, HASH), `SK` (S, RANGE); index `GSI1` with `GSI1PK` (S, HASH), `GSI1SK` (S, RANGE), projection
  `ALL`; TTL attribute `ttl`. Every instance's table uses this schema (secondary instances carry no rows yet).
- Operations production code calls: `GetItem`, `UpdateItem`, `Query` (on `GSI1`), `TransactWriteItems` (with `Put`,
  `Update`, `Delete` actions — IAM needs `PutItem`, `UpdateItem`, `DeleteItem`; `ConditionCheckItem` is not used but
  harmless), and `DescribeTable` (health). No batch operations, no `Scan`. `PutItem`/`DeleteItem` direct calls exist
  only in the BDD steps, against the fake.
