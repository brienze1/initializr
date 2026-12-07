---
name: Mock - DynamoDB
description: Use when writing BDD scenarios or steps that touch DynamoDB, or when persistence needs an operation the in-memory fake does not support yet.
version: 1.0.0
---

# Mock: DynamoDB (in-memory fake)

`test/integration/mock/dynamodb.go` is an in-memory table behind the same `aws.DynamoDbApi` interface the
persistence uses. BDD injects one per instance through `database.Set<Name>DynamoDb` — no emulator, no container.

## The fake

`mock.NewDynamoDb(table)` — key schema `PK`/`SK`, one index `GSI1` (`GSI1PK`/`GSI1SK`). Every call checks
`TableName` (another name → `ResourceNotFoundException`).

| Method | Behaviour |
|---|---|
| `GetItem` | row by `Key{PK,SK}`; missing → output with no `Item` |
| `PutItem` | stores the row; honours `ConditionExpression` |
| `UpdateItem` | applies `SET` assignments; honours `ConditionExpression`; a failed condition returns `*types.ConditionalCheckFailedException`, with the old row when `ReturnValuesOnConditionCheckFailure = ALL_OLD` |
| `DeleteItem` | removes the row; honours `ConditionExpression` |
| `Query` | table or `IndexName: GSI1`; `#pk = :pk` [`AND #sk = :sk` \| `AND begins_with(#sk, :prefix)`]; sorted by sort key ascending; one page |
| `TransactWriteItems` | `Put`, `Update`, `Delete`, `ConditionCheck`; every condition is evaluated before any write; a failure returns `*types.TransactionCanceledException` with one reason per action (`ConditionalCheckFailed` or `None`) and writes nothing |
| `DescribeTable` | `TableStatus: ACTIVE` |
| `Reset()` | clears rows, failure and hook (called before every scenario) |
| `Fail(message)` | every later call fails with `message` until `Reset` |
| `BeforeNextWrite(hook)` | runs `hook` once, right before the next `UpdateItem` or `TransactWriteItems` — the competing writer |
| `Row(pk, sk)` / `Rows()` | decoded row / row count, for assertions |

Supported condition grammar: `attribute_exists(x)`, `attribute_not_exists(x)`, `#n = :v`, joined with `AND`. Update
grammar: `SET #a = :v, #b = :w`. Anything else fails with `unsupported expression: …` — extend the fake and this
skill together, never work around it in persistence.

## Steps

| Step | Use |
|---|---|
| `the dynamodb "<instance>" table contains` + JSON array of attribute maps | seed rows (write the full keys) |
| `the dynamodb "<instance>" is unavailable` | store failure |
| `another writer updates the dynamodb "<instance>" row "<pk>" "<sk>" attribute "<name>" to "<value>" before the next write` | lost update: the other writer also bumps `version` |
| `another writer deletes the dynamodb "<instance>" row "<pk>" "<sk>" before the next write` | row deleted under a write |
| `the dynamodb "<instance>" table should contain <n> rows` | row count (guard rows count) |
| `the dynamodb "<instance>" row "<pk>" "<sk>" should have "<attribute>" equal to "<value>"` | attribute value, compared as text |
| `the dynamodb "<instance>" row "<pk>" "<sk>" should not exist` | row absent |

Steps take attribute maps and keys, never the persistence model, so they stay generic for every entity in the table.

## Adding an operation or an index

1. Add the method to `aws.DynamoDbApi` only if persistence calls it.
2. Implement it in the fake with the same semantics as the service (conditions, return values, errors).
3. Document it in the table above, and cover it with a scenario.
