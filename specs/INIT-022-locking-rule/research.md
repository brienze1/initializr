# Research: Shipped skills gain a row-locking rule

Every decision below is settled from the repository (fresh `origin/main`, `efe710e`) or by the owner (spec
Clarifications). Nothing is left open.

## R1 — Where `…ForUpdate` is prescribed today

- **Decision**: edit exactly these places:
  - `templates/go/claude/skills/core/persistence.md` — Rule 11 bullet "A row lock goes through the query builder's
    locking clause…" (line ~310), Anti-Pattern 3 GOOD example (`s.findOrder.FindByIdForUpdate`, line ~694), the
    paragraph after it ("how a `…ForUpdate` read locks its rows", line ~716), bullets "Atomic changes lock, then save."
    and "Bulk changes too." (lines ~727–731), the naming bullet listing `FindByIdForUpdate` (line ~734), checklist.
  - `templates/go/claude/skills/blocks/sql/models.md` — "Allowed GORM methods" `Clauses()` bullet (line ~358) and
    "Transactions and locking reads" section (lines ~396–425).
  - `templates/go/claude/skills/core/entities.md` Rule 5 "Atomic decisions" bullet (line ~134).
  - `templates/go/claude/commands/refactor-diff.md.tmpl` and `.claude/commands/refactor-diff.md` Step 5 check 3
    (line ~67) and Step 7 "each of the six Step 5 checks".
- **Rationale**: `grep -rnE 'ForUpdate|clause\.Locking|FOR UPDATE|FOR SHARE' templates/` returns exactly these.
- **Alternatives**: none — every hit must change or the skills contradict Rule 14.

## R2 — Vendor neutrality of the core rule

- **Decision**: the core persistence skill says "the query builder's locking clause"; only `blocks/sql/models.md`
  names `clause.Locking`. The shipped test names no client.
- **Rationale**: `@business_logic_scope_guard` asserts `out/.claude/skills/persistence.md` does not contain
  `clause.Locking` for a repo without a database; `@vendor_neutrality_selection` scans every shipped file for vendor
  terms not allowed by the selection.
- **Alternatives**: naming GORM in core — rejected, breaks both scenarios and constitution V.

## R3 — Port location and name

- **Decision**: `usecase.Lock` in `internal/application/usecase/lock.go`; the integration adapter
  `adapter.LockPersistence` (in `internal/integration/adapter/lock_persistence.go`) embeds it; the implementation is
  `lockPersistence` in `internal/integration/persistence/lock.go`, constructed by `NewLockPersistence(db)`. Services
  hold it in a field named `lock`, so calls read `s.lock.Orders(ctx, id)`.
- **Rationale**: `adapters.md` Rules 2–3 — the integration layer implements use case interfaces and its adapter
  aggregates them; `persistence.md` Rule 3 names persistence structs `<name>Persistence` with
  `New<Name>Persistence`. The `lock` field name is what the issue's grep and the shipped check key on.
- **Alternatives**: `adapter.Lock` without a use case interface — rejected, contradicts `adapters.md` Rule 3.

## R4 — Lock method shape

- **Decision**: `Orders(ctx context.Context, ids ...string) error` (ids as strings — `persistence.md` Rule 11 "store
  ids as strings") or an exact index key (`LiveActionsOfCreatorOnAd(ctx, adId, creatorId string) error`). It returns
  only an error; it locks with `FOR UPDATE`, selects only the primary key, orders by it, and finds into a throwaway
  slice of models. No rows found is not an error — the following plain find reports not-found.
- **Rationale**: the caller re-reads with a plain find right after, so returning rows would duplicate the find and
  reintroduce "locks hidden in finds". Ordering by primary key makes two callers locking overlapping id sets take
  the rows in the same order inside one statement (no new cross-table order rule — that stays out of scope).
- **Alternatives**: returning entities — rejected (the reported `…ForUpdate` shape).

## R5 — Lock strength

- **Decision**: `FOR UPDATE` only (owner). `FOR SHARE` / `clause.Locking{Strength: "SHARE"}` forbidden.

## R6 — Dialect semantics (owner: dialect-aware)

- **Decision**: core says "lock first" without naming isolation levels beyond "a read before the lock can return a
  stale row" (MySQL REPEATABLE READ fixes the snapshot at the first read; under PostgreSQL READ COMMITTED a find
  before the lock is simply already stale). `models.md` adds: MySQL/InnoDB — the exact-index lock is a next-key lock
  whose gap lock blocks a concurrent insert into that key; PostgreSQL — no gap locks, so for the missed-insert case
  lock a parent row by primary key that both the inserting and the deciding path lock first.
- **Rationale**: InnoDB locking and PostgreSQL row-locking semantics (InnoDB next-key locks; PostgreSQL row-level
  locks only on existing tuples).

**Revised during implementation (owner):** the note cannot live in the shared `models.md` — it ships to every SQL
repository and `@vendor_neutrality_selection` forbids naming an unselected vendor. It ships per database as
`blocks/mysql/locking-mysql.md` and `blocks/postgres/locking-postgres.md` (the renderer copies
`claude/skills/blocks/<integration>/` only for selected integrations — `internal/integration/renderer/source.go`).

## R7 — Lock-first verification (owner: ship a static check in every repo)

- **Decision**: `templates/go/base/test/unit/application/lock_first_test.go.tmpl`, `package application_test`,
  stdlib only. Behaviour in `contracts/lock-first-check.md`.
- **Rationale**: base templates always render `internal/application/` (it holds the item adapters/services), so the
  walk root always exists. The test package imports no project package, so it compiles in every combination and
  adds nothing to `-coverpkg=./internal/...`. `deadcode -test` sees its helpers reached from `Test…` functions.
- **Template safety**: rendered with `[[ ]]` delimiters — the source must not contain `[[`; inline source cases use
  raw strings with no `[[`.

## R8 — Lock method doc comment (owner)

- **Decision**: one line per `Lock` interface method: the competing writer, and for a non-PK lock the exact index,
  e.g. `// matches uk(ad_id, live_creator_id) exactly; races the review worker against REST approve`.
  `comments.md` Rule 2 "When to add" gains this case. `EXPLAIN` output goes in the PR description.

## R9 — `JobLock`

- **Decision**: untouched; Rule 14 adds one line: "`JobLock` (worker block, on the cache) is a job-run lock, not a row
  lock; it stays its own port." Source: `templates/go/blocks/worker/internal/integration/{adapter,persistence}/job_lock.go.tmpl`.

## R10 — Transaction adapter and `transaction.go`

- **Decision**: no template ships `transaction.go` (`find templates -name '*transaction*'` → none); the how-to in
  `models.md` (`InTransaction`, `conn`) stays byte-identical, no deadlock retry.

## R11 — Other text that says "unit tests only for domain and pkg"

- **Decision**: also update `templates/go/claude/skills/core/bdd-testing.md` line 9, `templates/go/claude/root/CLAUDE.md.tmpl`
  line 25 and `templates/go/base/README.md.tmpl` line 135 to include the lock-first check.
- **Rationale**: `grep -rn -i 'unit test' templates/go` — otherwise the shipped docs contradict the shipped file.

## R12 — BDD for the shipped test's behaviour

- **Decision**: a `@gate`-tagged feature generates a default repo, writes violating/compliant service files with the
  existing step `the file "…" exists with content`, and runs `go test ./test/unit/application/ -count=1` with
  `I run "…" in "…"`. No new step definitions.
- **Rationale**: running Go inside a generated repo is what `@gate` scenarios already do; `make bdd-fast` keeps
  skipping them.
