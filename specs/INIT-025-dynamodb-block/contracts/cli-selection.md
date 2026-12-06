# Contract: selecting `dynamodb` (CLI / MCP, unchanged surface)

No new command, flag or JSON field. `dynamodb` is one more value of `--with` (MCP `with`).

## Catalog entry (`catalog -o json`)

```json
{
  "id": "dynamodb",
  "kind": "integration",
  "status": "available",
  "description": "DynamoDB single-table persistence with conditional writes; named instances (dynamodb:<name>) (in-memory DynamoDB in BDD)",
  "options": [],
  "skills": ["dynamodb.md", "mock-dynamodb.md"],
  "instances": true
}
```

Placed after `mysql` in `catalog.json` (block order drives text catalog order only).

## Selection outcomes

| Args | Result |
|---|---|
| `--with dynamodb` | instance `main`; items in DynamoDB; `result.integrations` contains `dynamodb` |
| `--with dynamodb:orders,dynamodb:audit` | two instances; items in `audit` |
| `--with dynamodb:orders,postgres:catalog` | items in `orders` (DynamoDB); `catalog` gets `GetCatalogDb`, `CatalogDb`, `CATALOG_DB_*`, health |
| `--with postgres:catalog,dynamodb:orders --db-schema catalog=owned` | as above, `catalog` owns migrations |
| `--with dynamodb,postgres` | exit ≠ 0, field `with`: `"dynamodb" and "postgres" would both be the instance "main": name them, e.g. postgres:<name>` (existing message) |
| `--with dynamodb:main,postgres:main` | existing "instance name \"main\" is used twice" |
| `--with dynamodb:Orders` | existing invalid instance name error |
| `--with dynamodb --db-schema owned` | existing "option \"db-schema\" is not offered by the selected blocks" |
| `--with dynamodb:orders,postgres --db-schema orders=owned` | existing "no instance named \"orders\" offers db-schema" |

## Generated layout (instance `<name>`, `<Title>` = capitalised name)

| Path | Present when |
|---|---|
| `internal/infra/dependency/database/<name>_dynamodb.go` — `Get<Title>DynamoDb() aws.DynamoDbApi`, `Set<Title>DynamoDb(aws.DynamoDbApi)` | each DynamoDB instance |
| `pkg/aws/dynamodb.go` — `DynamoDbApi` | any DynamoDB instance |
| `internal/integration/persistence/item.go`, `model/item.go` (DynamoDB versions) | primary is DynamoDB |
| `internal/integration/persistence/dynamodb_health.go`, `internal/infra/dependency/integration/dynamodb_health.go` | any DynamoDB instance |
| `pkg/errs/dynamodb_error.go`, `ConflictError` in `pkg/errs/factories.go` | primary is DynamoDB |
| `test/integration/mock/dynamodb.go`, `steps/given_dynamodb_steps_test.go`, `steps/then_dynamodb_steps_test.go` | any DynamoDB instance |
| `test/integration/features/items/items_dynamodb.feature` | primary is DynamoDB |
| `.claude/skills/dynamodb.md`, `.claude/skills/mock-dynamodb.md` | any DynamoDB instance |
| `docker-compose.yml` service `dynamodb-local` | any DynamoDB instance |
| `.env.example` `<NAME>_DYNAMODB_REGION/ENDPOINT_URL/TABLE` | each DynamoDB instance |
| `internal/integration/persistence/memory/**`, `pkg/memorystore/**` | **absent** whenever any instance exists |
| SQL `persistence/item.go`, `model/item.go`, `given_db_steps_test.go`, `then_db_steps_test.go`, `items_persistence.feature`, the `test.db` field and the `items` model in `mock.NewDb` | **only** when the primary is SQL |
| SQL `test/integration/mock/db.go`, `test.dbs`, `Set<Title>Db` wiring, getters, health pinger | any SQL instance (unchanged) |
