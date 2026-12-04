# Contract: the text each shipped file must and must not contain

Each phrase below is a literal substring the implementation writes and `/create-tests` asserts with
`the file "<path>" should contain "<phrase>"` / `should not contain "<phrase>"`. No phrase contains a double quote
(the step pattern `"([^"]*)"` cannot match one).

Paths:

- `out/` — `new go --name orders --module github.com/acme/orders --dir out -o json`
- `pg/` — same with `--with postgres --dir pg`; `my/` — same with `--with mysql --dir my`
- `{{repo}}` — initializr's own checkout

## 1. `templates/go/claude/skills/core/persistence.md` → `out/.claude/skills/persistence.md`

### 1.1 New section, inserted after Rule 13 and before `## Code Examples`

The section MUST be titled `### Rule 14: Locking — One Port, Lock First, Rows by Primary Key or Exact Index` and
contain these numbered parts, in this order, each opening with the bold lead-in shown:

1. `**One lock port.**` — row locks go through one application port, `usecase.Lock`, implemented only in
   `internal/integration/persistence/lock.go` (adapter `adapter.LockPersistence`, struct `lockPersistence`,
   `NewLockPersistence`). One method per lockable table taking ids, or per exact unique/composite index taking that
   key. Services hold it in a field named `lock`. The query builder's locking clause appears in `lock.go` and nowhere
   else, always as an exclusive lock: `FOR UPDATE` only, `FOR SHARE` is forbidden. There are no `…ForUpdate` finds.
   `grep -rnE '\.lock\.[A-Z]' internal/application` lists every lock in the service. A `Lock` method returns only an
   error; no rows found is not an error (the plain find that follows reports it). Example interface:
   ```go
   type Lock interface {
       // races the stuck-order job against REST cancel
       Orders(ctx context.Context, ids ...string) error
       // matches uk(ad_id, live_creator_id) exactly; races REST approve against the review worker
       LiveActionsOfCreatorOnAd(ctx context.Context, adId, creatorId string) error
   }
   ```
2. `**Lock first.**` — the lock call(s) are the first statement(s) inside `InTransaction`, then a plain find, then the
   entity changes itself, then `Update`/`UpdateAll`. The transaction body is a function literal written inline in the
   `InTransaction` call (never a method value or named function), so `lock_first_test.go` can see it. A read before the lock can return a row another writer is about
   to change (and on databases whose first read fixes the transaction snapshot, every later read in the transaction
   is stale too), so nothing reads before the lock.
3. `**Rows known only by criteria.**` — read the ids with a plain find before `InTransaction`; inside it lock them by
   primary key, plain-find them by id, and let an entity method re-check the criteria, skipping rows that no longer
   match. A row inserted in between is missed; if that would change the outcome, use the remedy in your database's
   locking skill (`locking-<database>.md`: an exact-index lock, or a parent-row lock).
4. `**Lock only where a second writer can really race.**` — each `Lock` method's one-line doc comment names its
   competing writer (REST vs a worker, a newer review superseding an older one, a removal vs an upload). A
   single-writer path (one job, one consumer, no other writer of those rows) takes no lock and needs no transaction.
5. `**Rows, never tables.**` — lock by primary key, or by a `WHERE` that matches a unique or composite index exactly
   (every column of the index, equality only). Never a `LIKE`, a join, a subquery, a range, or a filter only one column
   of an index covers: the database locks every row it scans, not the rows it returns. Prove every non-PK lock with
   `EXPLAIN` against the production schema and put the output in the pull request description; the method's doc
   comment names the index.
6. `**Locks never cross a service boundary.**` — no lock on another service's table (not even a shared one), and no
   HTTP call, publish or other outbound call while a lock is held.
7. `**BDD cannot prove locks.**` — the in-memory BDD database ignores row locks.
   `test/unit/application/lock_first_test.go` (shipped in every repository) fails when a transaction that locks does
   anything before its lock, or when a lock is called outside `InTransaction`; keep it green.

It MUST end with one line: `JobLock` (the worker block's run lock on the cache) is not a row lock and stays its own
port. It MUST include a BAD block showing: a `FindByIdForUpdate` find, a find before the lock, a lock by
`LIKE`/subquery, and a lock on another service's table; and a GOOD block showing the lock-first transaction.

MUST contain (phrases, literal):

| Phrase | FR |
|---|---|
| `### Rule 14: Locking` | FR-001 |
| `**One lock port.**` | FR-001 |
| `internal/integration/persistence/lock.go` | FR-001 |
| `usecase.Lock` | FR-001 |
| `**Lock first.**` | FR-002 |
| `never a method value or named function` | FR-002 |
| `**Rows known only by criteria.**` | FR-003 |
| `**Lock only where a second writer can really race.**` | FR-004 |
| `takes no lock and needs no transaction` | FR-004 |
| `**Rows, never tables.**` | FR-005 |
| `always exclusive, never a shared lock` | FR-005 |
| `EXPLAIN` | FR-005 |
| `**Locks never cross a service boundary.**` | FR-006 |
| `**BDD cannot prove locks.**` | FR-007 |
| `test/unit/application/lock_first_test.go` | FR-007 |
| `is not a row lock` | FR-008 |
| `s.lock.Orders(ctx, id)` | FR-010 |
| `Every lock is in lock.go` | FR-011 |

MUST NOT contain (literal):

| Phrase | FR |
|---|---|
| `clause.Locking` | FR-009 (existing guard) |
| `reads with` | FR-010 (old "reads with `…ForUpdate`") |
| `FindAll…ForUpdate` | FR-010 |
| `s.findOrder.FindByIdForUpdate` | FR-010 |

Part 1 therefore reads "…always exclusive, never a shared lock: `FOR UPDATE` only, `FOR SHARE` is forbidden."

### 1.2 Rule 11 bullet

Replace "A row lock goes through the query builder's locking clause (see the database block's `models.md`); the
in-memory substitute ignores it, so a locking read stays portable." with: "A row lock goes through the query
builder's locking clause, only in `lock.go` (Rule 14); the in-memory substitute ignores it, so the lock stays portable
— and BDD cannot prove it."

### 1.3 Anti-Pattern 3

- GOOD service example becomes:
  ```go
  // service: lock first, plain find, let the entity decide and change, save the entity
  return s.transaction.InTransaction(ctx, func(ctx context.Context) error {
      if err := s.lock.Orders(ctx, id); err != nil {
          return err
      }
      order, err := s.findOrder.FindById(ctx, id)
      if err != nil {
          return err
      }
      if !order.FailAsStuck(timeutils.Now()) {
          return nil
      }
      return s.updateOrder.Update(ctx, order)
  })
  ```
- The paragraph after it ends "…shows how the transaction adapter and `conn` are built and how `lock.go` takes the
  row lock."
- Bullet `**Atomic changes lock, then save.**` (title kept): "…the service opens `InTransaction`, locks the rows
  through the `Lock` port first (Rule 14), plain-finds them, lets the entity decide and change, then saves.
  Persistence never carries the guard."
- Bullet `**Bulk changes too.**`: "Lock every matching row through the `Lock` port (ids read before the transaction —
  Rule 14), plain-find them, let a domain function or each entity decide and change them, save exactly those with
  `UpdateAll`. Persistence never decides which rows win or survive."
- Naming bullet lists `(`Update`, `UpdateAll`, `FindById`, `FindAllByStatus`)` — `FindByIdForUpdate` removed.

### 1.4 Quick Reference Checklist — new line after "Methods are named after the data operation…"

`- [ ] Every lock is in lock.go behind usecase.Lock, is the first statement of its InTransaction, names its competing
writer, locks by primary key or an exact index with FOR UPDATE, and no …ForUpdate find exists (Rule 14)` — written
with backticks around code terms; the asserted phrase `Every lock is in lock.go` stays backtick-free.

## 2. `templates/go/claude/skills/blocks/sql/models.md` → `pg/` and `my/` `.claude/skills/models.md`

- "Allowed GORM methods": `` `Clauses()` — only in `lock.go`, for the row lock (`clause.Locking{Strength: "UPDATE"}`, below) ``.
- Section renamed `### Transactions and row locks (only when a use case needs an atomic change)`. Intro: "`persistence.md`
  Rule 14: an atomic change opens a transaction, locks its rows through the `Lock` port first, plain-finds them, lets
  the entity decide and change, then saves." The adapter and `conn` bullets and the Go block are unchanged.
- Bullet "The locking read" replaced by `**The row lock**` bullet + example:
  ```go
  func (p *lockPersistence) Orders(ctx context.Context, ids ...string) error {
      logger.Debug(ctx, "Started", map[string]any{"ids": ids})
      if err := conn(ctx, p.db).Clauses(clause.Locking{Strength: "UPDATE"}).Model(&model.Order{}).Select("id").
          Where("id IN ?", ids).Order("id").Find(&[]model.Order{}).Error; err != nil {
          return errs.DbError(err)
      }
      logger.Debug(ctx, "Finished", map[string]any{"ids": ids})
      return nil
  }

  func (p *lockPersistence) LiveActionsOfCreatorOnAd(ctx context.Context, adId, creatorId string) error {
      // same shape: Where("ad_id = ? AND live_creator_id = ?", adId, creatorId) — every column of uk(ad_id, live_creator_id)
  }
  ```
  Text: `lock.go` is the only file that calls `Clauses(clause.Locking…)`; `Strength: "UPDATE"` only — `"SHARE"` is
  forbidden; it selects only the primary key and orders by it; SQLite in BDD ignores the clause; `SKIP LOCKED` /
  `NOWAIT` stay forbidden.
- New bullet `**Your database's locking skill**`: what a lock scans, what it blocks and how to read its `EXPLAIN`
  differ per database; `locking-<database>.md` (shipped with your database block) gives the isolation level, the
  `EXPLAIN` to expect and the missed-insert remedy of `persistence.md` Rule 14 part 3. `models.md` names no vendor
  (it ships to every SQL repository — constitution V, `@vendor_neutrality_selection`).

MUST contain (literal): `the only file that calls`, `### Transactions and row locks`, `**The row lock**`,
`locking-<database>.md`, `InTransaction`, `func conn(ctx context.Context, db *gorm.DB) *gorm.DB`, `clause.Locking`.
The quoted strength (`Strength: "UPDATE"`) contains double quotes, so `/create-tests` asserts it with the docstring
step `the file "…" should contain the text`.
MUST NOT contain (literal): `ForUpdate`, `### Transactions and locking reads`, `reads with`.

## 2b. Per-database locking skills

- `templates/go/claude/skills/blocks/mysql/locking-mysql.md` (ships with `mysql`): InnoDB REPEATABLE READ (first plain
  read fixes the snapshot); next-key locks on every scanned index record; `EXPLAIN` must show `type` `const`/`eq_ref`
  on the named index; missed inserts → the exact-index lock's gap lock blocks them; deadlock error 1213, no generic
  retry. MUST contain `REPEATABLE READ`, `gap lock blocks`, `Rule 14`.
- `templates/go/claude/skills/blocks/postgres/locking-postgres.md` (ships with `postgres`): READ COMMITTED; `FOR
  UPDATE` locks returned rows but the scan must be an index scan on the named index; no gap locks → missed inserts:
  `lock a parent row` by primary key that both paths lock, or a unique constraint; deadlock SQLSTATE `40P01`, no
  generic retry. MUST contain `READ COMMITTED`, `lock a parent row`, `Rule 14`.
- Each repository has only its own file (`the path "…/locking-<other>.md" should not exist`); a repository without a
  database has neither. Both are listed in `catalog.json` `skills` of their block and in the generated `CLAUDE.md`
  Integration·Out row (`.claude/skills/locking-<db>.md`), and in `template_integrity.feature` `@template_block_skills`.

## 3. `templates/go/claude/skills/core/entities.md` Rule 5

"Atomic decisions" bullet ends: "…as pure functions the **service** calls on rows it locked through the `Lock` port
(first statement of `InTransaction`, see `persistence.md` Rule 14) and then plain-found; the changed entities are then
saved". MUST contain (literal) `rows it locked through the`; MUST NOT contain `it loaded`.

## 4. `templates/go/claude/skills/core/comments.md` Rule 2

"When to add a Go doc comment" gains: "- A `Lock` port method: one line naming its competing writer and, for a
non-primary-key lock, the exact index it matches (`persistence.md` Rule 14)". MUST contain (literal)
`port method: one line naming its competing writer`.

## 5. `templates/go/claude/skills/core/unit-testing.md`

- Rule 1 "Unit tests MAY cover" gains: "- The lock-first check, `test/unit/application/lock_first_test.go` — shipped
  with the repository; a static check of the application layer's source (`persistence.md` Rule 14). It is the only
  unit test outside domain and `pkg/`; never add another test under `test/unit/application/`."
- Rule 1 title becomes `### Rule 1: Scope — Domain, pkg/ and the Lock-First Check`.
- Rule 2 tree gains `├── application/      ← package application_test — lock_first_test.go only (shipped)`.
- Rule 4 gains: "The lock-first check is the one exception: it reads `internal/application/` source files, read-only."
- Checklist line becomes: `File lives in test/unit/domain/ or test/unit/pkg/ (or is the shipped test/unit/application/lock_first_test.go)`
  with backticks.
- MUST contain `### Rule 1: Scope — Domain, pkg/ and the Lock-First Check`, `lock_first_test.go`,
  `never add another test under`.

## 6. Cascading docs

| File | Old | New |
|---|---|---|
| `core/bdd-testing.md` line 9 | "Unit tests are allowed only for domain logic and `pkg/` helpers — see" | "Unit tests are allowed only for domain logic, pkg/ helpers and the shipped lock-first check — see" (no backticks, so the asserted phrase matches) |
| `root/CLAUDE.md.tmpl` line 25 | "unit tests for domain logic and pkg/ helpers only" | "unit tests for domain logic, pkg/ helpers and the lock-first check only" |
| `base/README.md.tmpl` line 135 | "unit tests for domain logic and pkg/ helpers" | "unit tests for domain logic, pkg/ helpers and the lock-first check" |

MUST contain (`out/`): `.claude/skills/bdd-testing.md` → `pkg/ helpers and the shipped lock-first check`;
`CLAUDE.md` and `README.md` → `pkg/ helpers and the lock-first check`.

## 7. `refactor-diff` — `templates/go/claude/commands/refactor-diff.md.tmpl` and `.claude/commands/refactor-diff.md`

- Check 3 becomes: "3. **Transactions**: for every transaction, is a business decision made inside persistence? → the
  service locks through the `Lock` port first, plain-finds, a pure domain function decides, the changed entities are
  saved (`persistence.md` Anti-Pattern 3 BAD 4, Rule 14)."
- New check after 6: "7. **Locks**: every row lock is a `usecase.Lock` method implemented in
  `internal/integration/persistence/lock.go` — the only file with the locking clause, `FOR UPDATE` only; every lock
  call is the first statement of its `InTransaction` (`test/unit/application/lock_first_test.go` green); every `Lock`
  method's doc comment names its competing writer, and a non-PK one its exact index (with `EXPLAIN` in the PR); no
  lock on a single-writer path, on another service's table, or held across an outbound call; no `…ForUpdate` find
  exists (`persistence.md` Rule 14)."
- Step 7 report: "each of the seven Step 5 checks".

MUST contain (both `out/.claude/commands/refactor-diff.md` and `{{repo}}/.claude/commands/refactor-diff.md`):
`**Locks**`, `locks through the`, `each of the seven Step 5 checks`, and still the six existing check names.
MUST NOT contain: `each of the six Step 5 checks`, `service locks with`.

## 8. Unchanged on purpose

- `models.md` transaction adapter + `conn` code block (byte-identical).
- `templates/go/blocks/worker/**/job_lock.go.tmpl`, `blocks/worker/jobs.md`.
- initializr's own `internal/`, `cmd/`, `pkg/`, `.claude/skills/unit-testing.md` other than via sync.
