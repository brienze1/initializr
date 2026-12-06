# Contract: the DynamoDB fake, its steps and the two skills

## `pkg/aws/dynamodb.go`

```go
type DynamoDbApi interface {
    GetItem(ctx context.Context, params *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
    PutItem(ctx context.Context, params *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
    UpdateItem(ctx context.Context, params *dynamodb.UpdateItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error)
    DeleteItem(ctx context.Context, params *dynamodb.DeleteItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error)
    Query(ctx context.Context, params *dynamodb.QueryInput, optFns ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error)
    TransactWriteItems(ctx context.Context, params *dynamodb.TransactWriteItemsInput, optFns ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error)
    DescribeTable(ctx context.Context, params *dynamodb.DescribeTableInput, optFns ...func(*dynamodb.Options)) (*dynamodb.DescribeTableOutput, error)
}
```

Each method is written one argument per line where the line would pass 150 characters (golines).

## `test/integration/mock/dynamodb.go` — `mock.DynamoDb`

Constructor: `NewDynamoDb(table string) *DynamoDb` (key schema `PK`/`SK`, index `GSI1` = `GSI1PK`/`GSI1SK`).

| Method | Behaviour |
|---|---|
| `GetItem` | row by `Key{PK,SK}`; missing → output with nil `Item` |
| `PutItem` | stores the row; honours `ConditionExpression` |
| `UpdateItem` | applies `SET` assignments to an existing or new row; honours `ConditionExpression`; on failure returns `*types.ConditionalCheckFailedException` with `Item` = old row when `ReturnValuesOnConditionCheckFailure = ALL_OLD` |
| `DeleteItem` | removes the row; honours `ConditionExpression` |
| `Query` | base table or `IndexName: GSI1`; `KeyConditionExpression` `#pk = :pk` [`AND #sk = :sk` \| `AND begins_with(#sk, :p)`]; results sorted by sort key ascending; one page (no `LastEvaluatedKey`) |
| `TransactWriteItems` | `Put`, `Update`, `Delete`, `ConditionCheck`; evaluates every condition against the state before the transaction; any failure → `*types.TransactionCanceledException` with one `CancellationReason` per action (`Code` `ConditionalCheckFailed` or `None`, `Item` = old row when `ALL_OLD` requested) and no change; otherwise applies all |
| `DescribeTable` | `TableName` equal to the fake's table → `TableStatus: ACTIVE`; other name → `*types.ResourceNotFoundException` |
| `Reset()` | clears rows, failure and hook |
| `Fail(message string)` | every later call returns `errors.New(message)` until `Reset` |
| `Row(pk, sk string) (map[string]any, bool)` | decoded row for assertions |
| `Rows() int` | row count |
| `BeforeNextWrite(hook func())` | runs `hook` once, outside the lock, right before the next `UpdateItem` or `TransactWriteItems` |

Every call checks `TableName` (wrong table → `ResourceNotFoundException`). Expression grammar is the one in
research R4; anything else returns `errors.New("unsupported expression: <expr>")`.

## Generated step catalog (generic, attribute-map based — never imports the item model)

| Step | Uses |
|---|---|
| `the dynamodb "<instance>" table contains` + JSON array of attribute maps | `PutItem` (through `attributevalue.MarshalMap`) |
| `the dynamodb "<instance>" is unavailable` | `Fail` |
| `another writer updates the dynamodb "<instance>" row "<pk>" "<sk>" attribute "<name>" to "<value>" before the next write` | `BeforeNextWrite` + `UpdateItem` (sets the attribute and increments `version`) |
| `another writer deletes the dynamodb "<instance>" row "<pk>" "<sk>" before the next write` | `BeforeNextWrite` + `DeleteItem` |
| `the dynamodb "<instance>" table should contain <n> rows` | `Rows` |
| `the dynamodb "<instance>" row "<pk>" "<sk>" should have "<attribute>" equal to "<value>"` | `Row` (values compared as strings; `{{saved}}` expansion) |
| `the dynamodb "<instance>" row "<pk>" "<sk>" should not exist` | `Row` |

## Generated feature `features/items/items_dynamodb.feature` (scenario tags)

`@dynamodb_create` (item + guard rows, version 1, GSI keys) · `@dynamodb_read_seeded` · `@dynamodb_list_index`
(two seeded rows listed through the index, a guard row never listed) · `@dynamodb_update` (version 2, same guard) ·
`@dynamodb_rename` (guard moved) · `@dynamodb_delete` (both rows gone) · `@dynamodb_stale_update` (409 `ITM-12409`,
other writer's value kept) · `@dynamodb_stale_delete` (409, row kept) · `@dynamodb_deleted_under_update` (404) ·
`@dynamodb_duplicate_create` (409 `ITM-13409`, 0 new rows) · `@dynamodb_duplicate_rename` (409, names kept) ·
`@dynamodb_name_released` (rename then create old name → 201; delete then create → 201) · `@dynamodb_unavailable`
(500 `IS-02500`). `features/health/health.feature` gains, per DynamoDB instance, `databases.<name>` `up` and a
`@health_dynamodb_down` scenario (`unavailable` → 503 with `databases.<name>` `down`, same shape as the existing
SQL down handling).

## Skills

`templates/go/claude/skills/blocks/dynamodb/dynamodb.md` (frontmatter name "DynamoDB single-table persistence"):

1. Access patterns first — list every read/write before choosing keys; table of the items example's patterns.
2. Keys — `PK`/`SK` with `<TYPE>#<id>` prefixes; one table per instance; secondary indexes (`GSI1`) for the other
   patterns; constant-partition listing is fine for small sets, shard it for large ones.
3. No `Scan` in a request path; `Query` with key conditions (`=`, `begins_with`); read every page.
4. Item size — 400 KB limit; keep rows small; large blobs elsewhere.
5. Conditional writes are the locking rule (core persistence Rule 14) on this store: no `Lock` port, no row locks;
   a `version` attribute read with the entity and checked on every update/delete; stale → 409.
6. Transactions for multi-row invariants (the name guard), max 100 actions, cancellation reasons mapped per action.
7. TTL attribute `ttl` (epoch seconds), deletion is lazy — filter expired rows if exact expiry matters.
8. Expressions inline with names/values maps (Rule 13); `attributevalue` + `dynamodbav` tags; times UTC.
9. The client is built only in `Get<Name>DynamoDb`; persistence receives `aws.DynamoDbApi` through its constructor.
10. Checklist.

`mock-dynamodb.md`: the fake's table above, the supported grammar, the step catalog, how to add an index or an
operation (extend the fake and this skill together), BDD-only (no emulator or container).
