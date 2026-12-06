---
name: DynamoDB single-table persistence
description: Use when writing or changing persistence backed by DynamoDB — keys, indexes, queries, conditional writes, transactions, item models.
version: 1.0.0
---

# DynamoDB Single-Table Persistence

Applies to `internal/integration/persistence/**` and `internal/integration/persistence/model/**` when the store is
DynamoDB. `persistence.md` still holds for everything it does not override here (adapters, error mapping, logging,
expressions inline). Load `models.md` for the conversion rules; this skill replaces its relational-model sections.

## Rule 1: Access patterns first

List every read and write the feature needs **before** choosing keys. Each pattern must be served by `GetItem`, or by a
`Query` on the table or on a secondary index — never by a `Scan`. The items example:

| Access pattern | Operation | Key condition |
|---|---|---|
| read an item by id | `GetItem` | `PK = ITEM#<id>`, `SK = ITEM` |
| list items, newest first | `Query` on `GSI1` | `GSI1PK = ITEM` and `begins_with(GSI1SK, ITEM#)` |
| is a name taken? | conditional `Put` of the guard | `PK = ITEMNAME#<name>`, `SK = ITEMNAME` |
| create / update / delete | `TransactWriteItems` / `UpdateItem` | item row + guard row, each conditioned |

A new pattern that no key serves needs a new key or index design — add it to this table in the same change.

## Rule 2: Keys

- One table per instance; every entity type shares it. Partition key `PK`, sort key `SK`, both strings.
- Key values carry a type prefix: `<TYPE>#<id>` (`ITEM#…`, `ITEMNAME#…`). The prefix keeps types apart in one table
  and lets `begins_with` select one type.
- Other patterns use secondary indexes (`GSI1PK`/`GSI1SK`, then `GSI2…`). The sort key orders the results: put the
  ordering value first (`ITEM#<created_at RFC3339Nano>#<id>`), ids last to break ties.
- A constant index partition (`GSI1PK = ITEM`) is fine for small sets; for large ones shard it
  (`ITEM#<hash(id) % N>`) and query every shard.
- Key builders live in the model (`model.NewItem`), never spread over persistence methods.

## Rule 3: Query, never Scan

- No `Scan` in a request path. `Query` with a key condition (`=`, `begins_with`) on the table or an index.
- Read every page: loop while `LastEvaluatedKey` is set, passing it as `ExclusiveStartKey`.

## Rule 4: Item size

An item is limited to **400 KB**. Keep rows small: no unbounded lists inside an item, large blobs go to object storage
with only their key stored here.

## Rule 5: Conditional writes are the locking rule

`persistence.md` Rule 14 (one `Lock` port, lock first) is how a relational store keeps two writers from interleaving.
On DynamoDB there are no row locks and no `Lock` port: the same guarantee comes from **conditional writes**.

- Every row carries a numeric `version` attribute, read with the entity (`entity.Item.Version`) and never exposed by
  the API.
- Create writes `version = 1` conditioned on `attribute_not_exists(PK)`.
- Update and delete are conditioned on `attribute_exists(PK) AND #version = :expected`; update writes `version + 1`.
- Ask for `ReturnValuesOnConditionCheckFailure: ALL_OLD`: no old item means the row is gone (404), an old item means
  another writer won (409 `ConflictError`, the stale-version code). The other writer's change is never overwritten.
- Never read-modify-write without the version condition, and never retry a conditional failure blindly.

## Rule 6: Transactions for multi-row invariants

- An invariant spanning rows (the unique item name) is a guard row written in the same `TransactWriteItems` as the
  item: `Put` guard on create (`attribute_not_exists(PK)`), `Delete` old guard + `Put` new guard on rename, `Delete`
  guard on delete. Guard removal is unconditional, so items without a guard can still be renamed and deleted.
- At most 100 actions per transaction, each on a different row.
- A cancelled transaction returns `*types.TransactionCanceledException`; map its `CancellationReasons` **per action
  index** (`Code == "ConditionalCheckFailed"`) to the matching error — stale item vs taken name are different codes.
- Any other error maps to `errs.DynamoDbError` (500).

## Rule 7: TTL

The model declares a `ttl` attribute (epoch seconds, `dynamodbav:"ttl,omitempty"`). Setting it lets the table delete
the row after that time. Deletion is lazy (it can lag for hours): when exact expiry matters, filter expired rows in the
read.

## Rule 8: Expressions and models

- Expressions are written inline at the call (`persistence.md` Rule 13) with `ExpressionAttributeNames` (`#name`) and
  `ExpressionAttributeValues` (`:value`) maps — never concatenate values into an expression.
- Models use `dynamodbav` tags and convert with `attributevalue.MarshalMap` / `UnmarshalMap` /
  `UnmarshalListOfMaps`. Times are stored UTC.

## Rule 9: The client

The client is built in one place, `Get<Name>DynamoDb()` in `internal/infra/dependency/database/<name>_dynamodb.go`,
and reaches persistence as `aws.DynamoDbApi` (`pkg/aws`) through the constructor, with the table name from
properties. Add a method to `aws.DynamoDbApi` only when persistence calls it, and add it to the BDD fake in the same
change (`mock-dynamodb.md`). The service never creates tables: infrastructure owns them.

## Checklist

- [ ] Every access pattern is listed and served by `GetItem` or `Query` — no `Scan`
- [ ] Keys carry type prefixes; key builders live in the model
- [ ] Every update and delete is conditioned on `version`; lost races answer 409, missing rows 404
- [ ] Multi-row invariants use one `TransactWriteItems`; cancellation reasons are mapped per action
- [ ] Rows stay well under 400 KB
- [ ] Expressions use names/values maps, written inline
- [ ] New client methods are added to `aws.DynamoDbApi` and to the fake together
