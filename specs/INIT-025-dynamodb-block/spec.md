# Feature Specification: DynamoDB block — single-table persistence with an in-process fake

**Feature Branch**: `init-025`

**Created**: 2026-12-06

**Status**: Draft

**Input**: GitHub issue #49, "INIT-025 DynamoDB block: single-table persistence with an in-process fake".

## Context

initializr generates Go REST APIs whose `items` example is stored in memory (no database selected) or in a SQL
database (`postgres`, `mysql`, with named instances `<block>:<name>`). Teams on AWS that keep their data in a
key-value document store cannot generate a repository for that store today: they start from the SQL or in-memory
example and rewrite persistence, configuration, tests and skills by hand — and the result is usually a "SQL table in
disguise" (scans instead of keyed access, no concurrency control).

This feature adds a `dynamodb` integration block. A repository generated with it stores the items in one DynamoDB
table using **single-table design**, keeps the same ports and layers as the SQL blocks, guards concurrent writers
with **conditional writes**, and ships an **in-memory fake** of the store so its own BDD suite runs with no
container, emulator or network.

The users of this feature are:

- developers and AI agents who generate a repository with `--with dynamodb` and then extend it, reading the shipped
  skills to model new data;
- initializr's maintainers, whose gate must prove every combination with `dynamodb` is green on arrival.

## Clarifications

### Session 2026-12-06 (decided by the user before specification)

- Q: How does `dynamodb` coexist with the SQL blocks? → A: **Combinable.** It takes named instances like the SQL
  blocks (`dynamodb:<name>`) in the **same instance-name namespace** (selecting `dynamodb` and `postgres` unnamed is
  the existing "both would be the instance main" error). The **primary instance** — the first instance in sorted
  `--with` order, which is a DynamoDB instance whenever one is selected, since `dynamodb` sorts before `mysql` and
  `postgres` — holds the items. Every other instance (SQL or DynamoDB) gets only its construction point, its
  configuration and its health check.
- Q: How visible is the optimistic-concurrency version? → A: **Internal.** The item entity carries a version only in
  repositories whose primary instance is DynamoDB; the REST contract is unchanged; a lost race answers **409
  Conflict**.
- Q: How is the transactional write exercised by a single-item CRUD? → A: **Unique item names through a guard
  row.** Create, update (when the name changes) and delete write the item and its name-guard row in one
  transaction; a duplicate name answers **409 Conflict**. This applies only to repositories whose primary instance is
  DynamoDB.
- Q: Do DynamoDB instances join the health check? → A: **Yes.** Each DynamoDB instance is reported by name in the
  health check's databases, like every SQL instance, through a lightweight table-existence check.

### Session 2026-12-06 (speckit-clarify — resolved from the code, no question needed)

- Q: Which error codes do the new outcomes use? → A: Following the existing `ITM-NNsss` sequence (highest today
  `ITM-11500`): stale version `ITM-12409`, duplicate name `ITM-13409`; a store failure maps like the SQL `DbError`
  with its own internal code `IS-02500` ("database error"); a missing item answers 404 with the existing item codes (`ITM-06404` read, `ITM-07404` update, `ITM-08404`
  delete), as the in-memory store does.
- Q: How is the DynamoDB client traced when `otel` is selected? → A: Like redis and GORM: instrumented inside its own
  getter with the AWS SDK's OpenTelemetry middleware (telemetry skill: "instrument inside the client's own getter").
  `otel` already declares `"pairs": true`, so the `otel`+`dynamodb` pair atom follows automatically.
- Q: Which gate examples are added? → A: Precedent (mysql in `@gate`, mixes in `@gate_full`): `--with dynamodb` in
  `@gate`; in `@gate_full`: `--with dynamodb,redis,sqs`, `--server gin --with dynamodb:orders,postgres:catalog`,
  `--auth none --entrypoint api,worker --with dynamodb,rabbitmq`, `--with otel,dynamodb,http-client`,
  `--with dynamodb:orders,dynamodb:audit`.
- Q: Does a vendor-neutrality example change? → A: Yes. `vendor_terms.json` today allows `DynamoDB`/`Dynamodb`/
  `dynamodb`/`dynamodbav` for nothing; they become allowed by `dynamodb`, and a `--with dynamodb` example is added.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Generate an API whose items live in DynamoDB (Priority: P1)

A developer runs `initializr new go --name orders --module github.com/acme/orders --with dynamodb`. The repository
stores items in one DynamoDB table, single-table style; its `make validate` and BDD suite pass immediately, with no
container or AWS account.

**Why this priority**: this is the block's reason to exist; every other story builds on it.

**Independent Test**: generate with `--with dynamodb`, run `make setup`, `make validate`, `make bdd`, `make unit`;
all pass; `go mod tidy` changes nothing; `git status` stays clean after `make validate`.

**Acceptance Scenarios**:

1. **Given** a repository generated with `--with dynamodb`, **When** an item is created, read, listed, updated and
   deleted through the REST API in its BDD suite, **Then** every call behaves as in the in-memory and SQL variants
   (same status codes, same response bodies) and the stored rows follow the single-table key layout.
2. **Given** that repository, **When** items are listed, **Then** they are read with a keyed query on a secondary
   index (never a full-table scan), using a key-prefix condition.
3. **Given** that repository, **When** its tree is listed, **Then** it contains exactly one construction point for
   the DynamoDB client of each instance, a setter used by tests, the in-memory fake under `test/integration/mock/`,
   and the two DynamoDB skills; it contains no SQL code, no in-memory store, no migrations and no docker-compose
   service for a SQL database.
4. **Given** that repository, **When** its BDD suite runs, **Then** no container, emulator, network endpoint or AWS
   credential is used.

---

### User Story 2 - Concurrent writers never overwrite each other (Priority: P1)

Two writers read the same item and both update it. The second write is rejected instead of silently overwriting
the first.

**Why this priority**: lost updates are the most common correctness bug in key-value stores; the issue requires the
locking rule (INIT-022) to be expressed as conditional writes.

**Independent Test**: in the generated BDD suite, arrange for another writer to change an item between the
service's read and its write; the update answers 409 and the other writer's change survives.

**Acceptance Scenarios**:

1. **Given** an item whose stored version changed after the service read it, **When** the update is written,
   **Then** the API answers 409 Conflict with a dedicated item error code and the stored item keeps the other
   writer's values.
2. **Given** an item whose stored version changed after the service read it, **When** the item is deleted,
   **Then** the API answers 409 Conflict and the item still exists.
3. **Given** an unchanged item, **When** it is updated, **Then** the update succeeds and the stored version
   increases by one.
4. **Given** an item that another writer deleted after the service read it, **When** the update is written,
   **Then** the API answers 404 Not Found.

---

### User Story 3 - Item names are unique (Priority: P2)

Creating an item, or renaming one, to a name another item already holds is rejected; the guard is released when the
item is renamed or deleted.

**Why this priority**: it is the single-table pattern that needs a multi-row transaction, so the example teaches it
with real behaviour.

**Independent Test**: create two items with the same name; the second answers 409; delete the first; creating the
name again succeeds.

**Acceptance Scenarios**:

1. **Given** an item named `book`, **When** another item named `book` is created, **Then** the API answers 409
   Conflict with a dedicated item error code and no row is written.
2. **Given** items `book` and `pen`, **When** `pen` is renamed to `book`, **Then** the API answers 409 Conflict and
   both items keep their names.
3. **Given** an item `book` renamed to `novel`, **When** a new item named `book` is created, **Then** it succeeds.
4. **Given** an item `book` that was deleted, **When** a new item named `book` is created, **Then** it succeeds.
5. **Given** an item updated without changing its name, **When** the update is written, **Then** the name guard is
   untouched and the update succeeds.

---

### User Story 4 - Named instances and mixing with SQL (Priority: P2)

A developer selects several stores, e.g. `--with dynamodb:orders,postgres:catalog` or
`--with dynamodb:orders,dynamodb:audit`. Each instance gets its own construction point, configuration section and
environment prefix; the primary instance holds the items; every instance appears in the health check.

**Why this priority**: named instances are how the SQL blocks already work; parity keeps the catalog coherent.

**Independent Test**: generate with `--with dynamodb:orders,postgres:catalog`; the items persistence uses the
`orders` DynamoDB instance; the `catalog` SQL instance has a getter and properties; health lists both.

**Acceptance Scenarios**:

1. **Given** `--with dynamodb`, **When** generated, **Then** the instance is `main` with getter
   `GetMainDynamoDb` and setter `SetMainDynamoDb`, properties section `MainDynamoDb` and environment prefix
   `MAIN_DYNAMODB_` (region, endpoint, table).
2. **Given** `--with dynamodb:orders,dynamodb:audit`, **When** generated, **Then** each instance has its own
   getter, properties section and environment prefix, and the items live in `audit` (first in sorted order).
3. **Given** `--with dynamodb,postgres` (both unnamed), **When** generated, **Then** generation fails with the
   existing "would both be the instance main" error naming the fix.
4. **Given** `--with dynamodb:orders,postgres:catalog`, **When** generated, **Then** the items use the DynamoDB
   instance and the SQL instance contributes only its getter, configuration and health check (no SQL items
   persistence).
5. **Given** `--with postgres:catalog,dynamodb:orders --db-schema catalog=owned`, **When** generated, **Then** the
   SQL instance keeps its migrations and the option is not offered for the DynamoDB instance (naming a DynamoDB
   instance in `--db-schema` is the existing "no instance named … offers db-schema" error).
6. **Given** any repository with DynamoDB instances, **When** the health check runs in its BDD suite, **Then** each
   DynamoDB instance is reported under its name, and an unreachable table reports that instance down.

---

### User Story 5 - Agents model new data correctly from the shipped skills (Priority: P2)

An agent asked to add an entity to a DynamoDB repository reads the shipped skills and finds how to model it:
access patterns first, key design, secondary indexes, item size, conditional writes for concurrency, transactions
for multi-row invariants, and how to drive the fake in BDD.

**Why this priority**: the skills are law in generated repositories; without them the agent falls back to SQL habits.

**Independent Test**: generate with `--with dynamodb`; read the DynamoDB persistence skill and the mock skill;
check the generated `CLAUDE.md` routes the persistence block to them.

**Acceptance Scenarios**:

1. **Given** a DynamoDB repository, **When** its DynamoDB persistence skill is read, **Then** it covers: list access
   patterns before keys; partition/sort key and index design; key prefixes per entity type; no full-table scans in
   request paths; the 400 KB item-size limit and keeping items small; conditional writes with a version attribute
   as the locking rule's equivalent (no lock port, no row locks); transactions for multi-row invariants such as
   unique values; the TTL attribute; and that the client is built only in its getter.
2. **Given** that repository, **When** its mock skill is read, **Then** it documents exactly the operations,
   expression features, seeding helpers, race hooks and failure injection the shipped fake supports.
3. **Given** that repository, **When** its generated `CLAUDE.md` is read, **Then** the Integration·Out row for
   persistence lists the DynamoDB skills, and the core persistence skill's locking rule is not contradicted (the
   DynamoDB skill says how Rule 14 applies).
4. **Given** a repository without `dynamodb`, **When** its files are searched, **Then** no DynamoDB term, skill,
   dependency, fake or configuration appears.

---

### User Story 6 - Maintainers keep every combination green (Priority: P1)

A maintainer runs initializr's own gate. Every combination including `dynamodb` generates a green repository; the
default output is byte-identical to before.

**Why this priority**: constitution II (Green on Arrival) and V (Only What Was Selected).

**Independent Test**: `make bdd` (with the new `@gate` example) and `make gate-full` (with the new `@gate_full`
examples) pass; the golden scenario passes unchanged; `make templates-gomod` adds the DynamoDB atoms.

**Acceptance Scenarios**:

1. **Given** the default selection, **When** generated, **Then** its checksums match the unchanged golden files.
2. **Given** the catalog, **When** listed, **Then** `dynamodb` is an available integration with instances, its
   description and its skills.
3. **Given** the lockfile atoms, **When** listed, **Then** each entrypoint base has a `+dynamodb` atom (and the
   `otel` pair atom with `dynamodb`), and `go mod tidy` in every gated DynamoDB combination changes nothing.

### Edge Cases

- `--with dynamodb:Orders` or an invalid name → existing invalid-instance-name error.
- `--with dynamodb:main,postgres:main` → existing "instance name used twice" error.
- `--db-schema owned` with only `dynamodb` selected → existing "option not offered by the selected blocks" error.
- Store unreachable on create/read/list/update/delete → 500 with the block's internal error code, logged; never a
  panic.
- Transaction cancelled by the item's own condition vs by the name guard → 409 with distinct codes (stale version vs
  duplicate name); a cancellation for any other reason → 500.
- Listing an empty table → `200` with an empty list.
- Name uniqueness is an exact, case-sensitive match on the name as stored (`Book` and `book` are different names),
  matching every other store, which never normalises names.
- A stored item without a guard row (written outside the service, e.g. seeded data) can still be renamed and
  deleted: removing a guard is unconditional, so a missing guard is not an error.
- Delete's version check covers the window between the persistence read and the write; the `item.deleted` event
  payload comes from the service's earlier read, as it does for every store today.
- Reading a missing item → 404 with the existing item-not-found semantics.
- With `redis`, the read-through cache still applies (cache hit skips the store; update/delete evict).
- With `otel`, the DynamoDB client is instrumented inside its getter through the global tracer provider like every
  other client (the BDD fake bypasses the SDK, so no DynamoDB span is asserted).
- With `worker`, the scheduled count job lists items through the same keyed index query.

## Requirements *(mandatory)*

### Functional Requirements

**Selection and catalog**

- **FR-001**: The catalog MUST list `dynamodb` as an available integration that takes named instances, with a
  description naming single-table persistence and the in-memory fake, and its two skills.
- **FR-002**: `dynamodb` and `dynamodb:<name>` MUST follow the existing instance rules (name pattern, one shared
  namespace with SQL instances, default name `main`), and MUST combine with every other available block.
- **FR-003**: The primary instance (first instance in sorted selection order) MUST hold the items; every other
  instance MUST get only its construction point, configuration and health check.

**Construction and configuration**

- **FR-004**: Each DynamoDB instance MUST have exactly one construction point that builds the standard AWS SDK v2
  DynamoDB client from configuration and returns it behind a client interface, plus a setter tests use to install
  the fake. It MUST register idle-connection cleanup with the lifecycle registry like the other AWS client.
- **FR-005**: Each instance MUST have its own configuration section and environment prefix `<NAME>_DYNAMODB_` with
  region, endpoint URL and table name (no credentials), listed in `.env.example` and the README. The endpoint
  override is empty by default and applied only when set, so a deployed service reaches the real store with no
  configuration; `.env.example` sets the local endpoint for `make compose-up` work.
- **FR-006**: Local development MUST be supported by a DynamoDB-compatible local service in `docker-compose.yml`
  (used only by `make compose-up`, never by tests), with the README giving the table definition (keys, index, TTL
  attribute).

**Items persistence (primary instance)**

- **FR-007**: Items MUST be stored single-table: partition key `PK = ITEM#<id>`, sort key `SK = ITEM`; a name guard
  row `PK = ITEMNAME#<name>`, `SK = ITEMNAME`; a global secondary index whose partition key is constant for items and
  whose sort key orders them by creation, queried with a key-prefix (`begins_with`) condition to list items.
- **FR-008**: The item row MUST carry a numeric version (1 on create, +1 per update) and declare a TTL attribute that
  items leave unset.
- **FR-009**: Create MUST write the item and its name guard in one transaction, each conditioned on not existing;
  a duplicate name MUST answer 409 Conflict.
- **FR-010**: Update MUST be conditioned on the item existing with the version the service read; when the name is
  unchanged it is a single conditional update; when it changes, the conditional item update, the old guard's removal
  and the new guard's conditional insert happen in one transaction. A stale version MUST answer 409; a missing item
  404; a taken name 409.
- **FR-011**: Delete MUST remove the item (conditioned on the version read) and its guard in one transaction; a stale
  version MUST answer 409; a missing item 404.
- **FR-012**: The item entity MUST carry its version only in repositories whose primary instance is DynamoDB; the
  REST DTOs, routes and documented contract MUST be unchanged.
- **FR-013**: The redis read-through cache, the event publishers and the worker job MUST keep working on top of the
  DynamoDB persistence.

**Health**

- **FR-014**: Every DynamoDB instance MUST appear by name in the health check's databases, up when its table can be
  described, down otherwise; SQL instances keep their current behaviour.

**Fake and BDD**

- **FR-015**: The generated repository MUST ship an in-memory fake implementing the client interface: GetItem,
  PutItem, UpdateItem, DeleteItem, Query (base table and secondary index, equality and `begins_with` key
  conditions), condition expressions (`attribute_exists`, `attribute_not_exists`, equality), TransactWriteItems
  (all-or-nothing with per-item cancellation reasons) and DescribeTable, plus test helpers to reset, seed, inspect,
  inject a failure and simulate a concurrent writer.
- **FR-016**: Every client-interface method of the fake MUST be reachable from the generated code or its BDD steps,
  so the generated `deadcode -test` check passes.
- **FR-017**: The generated BDD suite MUST cover create/read/list/update/delete, the stored key layout, the index
  query, stale-version conflicts on update and delete, the deleted-under-update 404, duplicate-name conflicts on
  create and rename, guard release on rename and delete, store failures, and health for DynamoDB instances — all
  in-process.

**Skills**

- **FR-018**: A DynamoDB persistence skill MUST ship only with `dynamodb`, covering the topics of User Story 5 #1,
  and MUST state how the core locking rule maps to conditional writes.
- **FR-019**: A mock skill for the fake MUST ship only with `dynamodb` and match the fake's surface exactly.
- **FR-020**: The generated `CLAUDE.md` MUST route the persistence and mock work of DynamoDB repositories to these
  skills.

**Guards**

- **FR-021**: The default output MUST stay byte-identical (golden checksums unchanged); repositories without
  `dynamodb` MUST contain no DynamoDB term, dependency, file or skill; repositories with it MUST name no vendor their
  selection does not import.
- **FR-022**: Lockfile atoms for `dynamodb` (per entrypoint base, and paired with `otel`) MUST be generated, and every
  allowed combination including `dynamodb` MUST pass its generated `make validate`, BDD and unit tests with `go mod
  tidy` stable.

### Key Entities

- **DynamoDB instance**: a named store selection; has a construction point, a configuration section (region,
  endpoint, table) and a health entry; the primary one holds items.
- **Item row**: an item stored under its single-table keys, with name, description, timestamps, version, index keys
  and an optional TTL attribute.
- **Name guard row**: one row per item name, referencing the item id; exists exactly while an item holds that name.
- **Fake table**: the in-memory stand-in for a table and its secondary index, used only by the BDD suite.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of gated combinations that include `dynamodb` generate a repository whose own validation, BDD
  and unit suites pass on first run with zero manual edits.
- **SC-002**: The default repository is byte-identical to the current golden output (0 changed files).
- **SC-003**: 0 files, dependencies or skill mentions of DynamoDB in repositories generated without it.
- **SC-004**: The generated DynamoDB BDD suite runs with 0 containers, emulators or network calls.
- **SC-005**: 100% of lost-update and duplicate-name races exercised by the generated suite end in a 409 with the
  other writer's data intact.
- **SC-006**: Listing items performs 0 full-table scans.

## Assumptions

- The DynamoDB table is owned by infrastructure outside the service (like the SQL `external` schema mode): the
  service never creates tables in production; the README documents the definition for local use.
- The GSI and attribute names (`GSI1`, `GSI1PK`, `GSI1SK`, `ttl`, `version`) are fixed by the example; teams rename
  them with their own data.
- The listing index uses a constant partition for items; the skill states this is fine for the example and names
  the hot-partition trade-off for large data sets.
- Pagination of list results is out of scope; the example reads every page of the index query.
