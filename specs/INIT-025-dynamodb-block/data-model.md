# Data Model: DynamoDB block (INIT-025)

## initializr (generator side)

### `entity.BlockInstance` (domain)

| Field | Type | Change |
|---|---|---|
| `Options` | `map[string]string` | unchanged |
| `Block` | `string` | unchanged |
| `Name` | `string` | unchanged |
| `Family` | `string` | **new** — copied from the catalog block by `GenerationRequest.instances()`; `"sql"` for postgres/mysql, `""` for dynamodb |
| `Named` | `bool` | unchanged |

Field order follows betteralign (strings before bool).

### `renderer.databaseContext` (integration)

Unchanged fields plus `Family string`. `Env` stays `<NAME>_DB` for SQL; DynamoDB contexts use `Env =
<NAME>_DYNAMODB`. `expand(path)` also replaces `__dynamodb__` with the instance name.

### `renderer.renderContext` (integration)

| Field | Meaning |
|---|---|
| `Instances []databaseContext` | **new** — every instance, sorted as today (selection order after `Normalize` sort) |
| `Databases []databaseContext` | now only `Family == "sql"` (same content as today for every existing selection) |
| `DynamoDbs []databaseContext` | **new** — `Kind == "dynamodb"` |
| `PrimaryDb databaseContext` | now `Instances[0]` (identical to today when no DynamoDB is selected) |
| `ItemsStore string` | **new** — `"memory"` (no instance) · `"sql"` · `"dynamodb"` (from `PrimaryDb`) |
| `OwnedDatabases` | unchanged (SQL only) |

`lockSuffixes()`: an integration is appended as a plain suffix only when it is not the `Kind` of any `Instances`
entry. Template paths containing `__db` expand per `Databases` (unchanged); paths containing `__dynamodb__` expand
per `DynamoDbs`, with `.Db` set to that instance.

## Generated DynamoDB repository

### `entity.Item` (domain, only when `ItemsStore == "dynamodb"`)

Adds `Version int64` (0 for a new entity, the stored version after `FindById`). `ApplyChanges` does not touch it.
Not present in any DTO.

### Item row (`model.Item`, `dynamodbav` tags)

| Attribute | Type | Value |
|---|---|---|
| `PK` | S | `ITEM#<id>` |
| `SK` | S | `ITEM` |
| `GSI1PK` | S | `ITEM` |
| `GSI1SK` | S | `ITEM#<created_at UTC RFC3339Nano>#<id>` |
| `id` | S | uuid |
| `name` | S | |
| `description` | S | |
| `created_at` | S | UTC RFC3339Nano (attributevalue encodes `time.Time`) |
| `updated_at` | S | UTC RFC3339Nano |
| `version` | N | 1 on create, +1 per update |
| `ttl` | N | epoch seconds, `omitempty`; never set by items |

Methods: `NewItem(entity.Item) Item` (fills keys), `ToEntity() entity.Item`.

### Name guard row (`model.ItemName`)

| Attribute | Type | Value |
|---|---|---|
| `PK` | S | `ITEMNAME#<name>` |
| `SK` | S | `ITEMNAME` |
| `item_id` | S | owning item id |

Invariant: exactly one guard per stored item, holding the item's current name; created, moved and removed in the
same transaction as the item.

### State transitions of an item

```text
(absent) --create [name free]--> v1 + guard(name)
vN --update same name [version matches]--> vN+1
vN --update new name [version matches, new name free]--> vN+1 + guard(new), guard(old) removed
vN --delete [version matches]--> (absent), guard removed
any write with stale version --> 409 ITM-12409, nothing changes
create/rename to a taken name --> 409 ITM-13409, nothing changes
```

### Properties (`<Title>DynamoDb *DynamoDbConnection`, built by `dynamoDbConnection(prefix, table)`)

| Field | Env | Default |
|---|---|---|
| `Region` | `<NAME>_DYNAMODB_REGION` | `us-east-1` |
| `EndpointUrl` | `<NAME>_DYNAMODB_ENDPOINT_URL` | empty — `BaseEndpoint` set only when non-empty; `.env.example` sets `http://localhost:8000` |
| `Table` | `<NAME>_DYNAMODB_TABLE` | `<service name>-<instance name>` |

### Fake (`mock.DynamoDb`, test harness only)

One per instance: table name, key schema (`PK`/`SK`), index `GSI1` (`GSI1PK`/`GSI1SK`), rows
`map[string]map[string]types.AttributeValue` keyed `PK + "|" + SK`, a failure message, a one-shot
`beforeNextWrite func()`, guarded by a mutex. Surface in [contracts/fake-and-skills.md](contracts/fake-and-skills.md).
