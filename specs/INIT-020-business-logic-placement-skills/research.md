# Research: Skills that keep business logic out of persistence

Every decision below is settled. Each one was taken from the code, from the issue and its comments, or from the user
(Clarifications in [spec.md](spec.md)).

## R1 — Which GOOD pattern ships

- **Decision**: the entity changes itself, and persistence only persists. Entity methods mutate their own fields and
  set `UpdatedAt` from `timeutils.Now()`. The service saves the entity. Atomic changes use `InTransaction`, then
  `…ForUpdate`, then the entity's change, then `Update`. Bulk changes use `FindAll…ForUpdate`, then a domain decision,
  then `UpdateAll`.
- **Rationale**: the owner's comment (2026-12-04 13:44) says a transition handed to persistence created
  `NewActionChanges` and `ActionTransitionKind`, so persistence learned the business vocabulary. The issue body was
  updated to this rule (13:52).
- **Alternatives rejected**: "the entity returns `Transition`/`Criteria`, persistence applies it with a race-guard
  `WHERE`" (the first proposal). It is now BAD 5.

## R2 — Vendor-neutral wording in the core skills

- **Decision**: core examples use the existing `dbclient.Client` placeholder and generic builder calls (`Where`,
  `First`, `Select("*").Omit("created_at").Updates(...)`). The user-level `.Error` suffix and the `*gorm.DB`/`gorm.`
  names are dropped. The transaction helper appears as `conn(ctx, p.db)`, with a note that the database block's
  `models.md` shows how it is built.
- **Rationale**: `test/integration/testdata/vendor_terms.json` bans `GORM`/`Gorm`/`gorm`/`SQLite` unless postgres or
  mysql is selected, and the core skills ship in every repository. The core persistence skill already says client
  specifics live in `models.md` (line 11).
- **Alternatives rejected**: copying the user-level text verbatim. It would fail `@vendor_neutrality_selection`.

## R3 — Numbering

- **Decision**: persistence keeps Rules 11 (portable SQL) and 12 (instances), and the inline rule becomes **Rule 13**.
  The template's architecture skill has principles 1–11 (no user-level principle 12 about `test/unit`), so the new
  principles are **12, "Every Line Earns Its Place — Inline Single-Use Names"** and **13, "Port Behaviour, Never Copy
  Legacy Code"**. Every cross-reference uses these numbers: refactor-diff, pkg-logger, and the persistence checklist.
- **Rationale**: the issue says "core `persistence.md` already has Rules 11–12, so the inline rule becomes Rule 13",
  and `grep '^### ' templates/go/claude/skills/core/architecture.md` shows 11 principles.

## R4 — Scope of the inline rule (Rule 13 and principle 12)

- **Decision**:
  - Rule 13 covers the text of a query or key that persistence builds against its store: SQL conditions, column
    names, expressions, lock strengths, table aliases, cache/store key prefixes and stored marker values. It also
    covers log field maps.
  - Principle 12 also forbids a single-use intermediate variable that adds a line and nothing else.
  - Names fixed by an external protocol, tool or configuration stay allowed: an API version, a header, a content
    type, a timeout or TTL, git's `.git` directory, the `origin` remote, a date format.
  - Existing protocol and configuration constants are not retrofitted.
- **Rationale**: these are the user's answers, recorded in Clarifications. Applied to initializr's own code, the
  constants in `internal/integration/persistence/git.go`, `target.go`, `webservice/github.go`,
  `infra/dependency/http/client.go`, `infra/server/cli/presenter.go` and `renderer/database_context.go` are all
  protocol or configuration names, so **no change to initializr's own Go code**. `cleanupField` is an error-detail
  attribute (a response contract), not a log map. `grep -rnE ':= map\[string\]any\{' internal pkg cmd` finds only
  `internal/infra/server/cli/route_command.go` (`arguments`), which is built as the controller's JSON input and is not
  logged. So initializr's own code has no log-only variable either.
- **Shipped payload consequences** (all decided):
  - `itemCachePrefix` (sql + memory item persistence, used 3× each) is inlined as `"item:"+id`.
  - `jobLockPrefix` and `jobLockValue` (`job_lock.go`) are inlined as `"jobs:lock:"+job` and `"locked"`.
  - In `pkg/http/client.go`, `request := map[string]any{...}` exists only to be logged (3 log calls), so the map
    literal is written inline in each call.
  - `dateTimeFormat` (DTOs), `defaultTtl` (`pkg/redis`), `contentType`, `retryCountHeader`, `retrySuffix` and
    `deadLetterSuffix` (`pkg/rabbitmq`) are protocol or configuration constants and stay.

## R5 — The SQL item `Update` and the model timestamps

- **Decision**:
  - `Update` writes the whole entity row by id:
    `i.db.WithContext(ctx).Model(&model.Item{}).Where("id = ?", item.Id).Select("*").Omit("created_at").Updates(model.NewItem(item)).Error`.
  - The model tags become `gorm:"column:created_at;autoCreateTime:false"` and
    `gorm:"column:updated_at;autoUpdateTime:false"`.
  - The in-memory variant already saves the full record, so it does not change.
- **Rationale**:
  - The corrected rule says persistence writes the full row by id, NULLs included, with no `autoUpdateTime`
    stamping.
  - The current `Update` writes a hand-picked column map (`Updates(map[string]any{"name":…, "description":…,
    "updated_at":…})`).
  - GORM's struct update stamps `UpdatedAt` with `time.Now()` whenever `AutoUpdateTime > 0`, and a field named
    `UpdatedAt` gets that by convention. See `gorm.io/gorm@v1.31.2/callbacks/update.go`, `ConvertToAssignments`
    around line 279. So without the tag, the row would carry the wall clock, not the entity's `timeutils.Now()`.
  - `Omit("created_at")` keeps the creation time as it was stored.
  - `Select("*")` makes zero values and NULLs written, as the rule requires.
- **Behaviour proof**: a new generated scenario `@persistence_update` in
  `templates/go/blocks/sql/test/integration/features/items/items_persistence.feature.tmpl`. It seeds a row, advances
  the mock clock by `30m` (less than the BDD JWT's 3600 s lifetime), sends `PUT`, saves the response `updated_at`,
  then `GET`s and expects the same `updated_at`. It also expects the db columns `name`/`description` to be updated.
  - Today's column map already passes the entity's `updated_at`, so the scenario is **green before the change**. It
    is the behaviour guard for the refactor.
  - It was proven sensitive in a generated `--with postgres` repository (`/create-tests`, 2026-12-04). With the
    whole-row `Updates(model.NewItem(item))` and without `autoUpdateTime:false`, it fails with
    `expected "…14:39:34.562Z", got "…14:09:34.562Z"` (wall clock, not the mock clock). With the tag, it passes.
  - The red evidence for FR-014 is `@persistence_compliance_sql_update`.
  - The DTO formats milliseconds (`2006-01-02T15:04:05.000Z`), and SQLite keeps sub-second precision, so the round
    trip is exact.
- **Alternatives rejected**: keeping the column map (it violates the new rule in shipped code), and `Save` (it
  rewrites `created_at` and is an upsert, which changes behaviour on a missing id).

## R6 — Transactions and locking: documented, not shipped

- **Decision**:
  - The core persistence skill shows the pattern without naming a vendor.
  - The SQL block's `models.md` gets a short how-to section:
    - a `Transaction` adapter (`InTransaction(ctx, fn)`) implemented in integration persistence with `db.Transaction`;
    - the transaction put in the context;
    - a `conn(ctx, db)` helper that every persistence method uses to pick up the transaction or fall back to the
      client;
    - the locking read `Clauses(clause.Locking{Strength: "UPDATE"})`, written inline per Rule 13.
  - The core Rule 11 (portable SQL) allows the builder's locking clause and keeps `SKIP LOCKED`/`NOWAIT` hints
    forbidden.
- **Rationale**: this is the user's decision. The sample item flow needs no transaction, and an unused adapter would
  fail `make check-dead-code`. The in-memory substitute (`glebarez/sqlite` v1.11.0, `sqlite.go` line 115) ignores
  `clause.Locking`, so the read stays portable to BDD.

## R7 — `refactor-diff` cross-layer pass placement

- **Decision**:
  - The template gets a new `## Step 5 — Cross-layer pass (mandatory, once per run)` after Step 4 (per block). The
    old Steps 5–6 become 6 (Verify and loop, which re-runs Step 4 **and** Step 5) and 7 (Final gate and report).
  - The report bullet list gains "cross-layer pass results (all six checks, including those that found nothing)".
  - The six checks are worded from the user-level `refactor-loop.md` §3a (2026-12-04 version), with references
    changed to persistence Anti-Pattern 3 BAD 5, Rule 13, entities Rule 5, and architecture principles 12 and 13.
  - initializr's `.claude/commands/refactor-diff.md` gets the identical step. Its only existing difference, the
    exclusion of template payloads in Step 2, is kept.
- **Rationale**: issue item 4, and the user's answer on the repository's own command.

## R8 — Entities pure-value allowance

- **Decision**: keep the "Pure value objects are allowed" paragraph, narrowed. The allowance covers only a value that
  no layer ever transitions, classifies or filters by a business rule, after grepping its status enums and fields in
  `internal/integration/persistence/` and `internal/application/`. The "never invent methods nobody calls"
  (`make check-dead-code`) sentence stays.
- **Rationale**: removing the allowance would push agents to add dead methods. The issue asks to close the loophole,
  not to forbid value objects.

## R9 — How the change is verified

- **Decision**: BDD only. A new `workspace/workspace_business_logic_rules.feature` asserts the contract phrases
  ([contracts/skill-text.md](contracts/skill-text.md)). A new `generate/generate_persistence_compliance.feature`
  asserts the shipped code. The generated `@persistence_update` scenario runs through the gate. Golden checksums are
  regenerated from `new go --name orders --module github.com/acme/orders` (the documented procedure in `CLAUDE.md`).
  No new step definitions are needed: `the file "…" should (not) contain "…"`, `no file under "…" should match "…"`
  and `{{repo}}` path expansion already exist.
- **Golden files that change**: `.claude/skills/{persistence,entities,pkg-logger,architecture}.md`,
  `.claude/commands/refactor-diff.md` and `pkg/http/client.go`. The default memory `item.go` is unchanged because its
  constants render only with redis. `default.files` is unchanged.
