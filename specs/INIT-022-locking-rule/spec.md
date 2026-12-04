# Feature Specification: Shipped skills gain a row-locking rule

**Feature Branch**: `init-022`

**Created**: 2026-12-04

**Status**: Draft

**Input**: GitHub issue #44, "INIT-022 Skills: locking rule — one lock port, lock first, rows by PK or exact index".
It follows INIT-020 (#40, "the entity changes itself, persistence persists"), which left only a short note about
locking (`…ForUpdate` finds inside `InTransaction`).

## Context

initializr ships architecture skills and a `/refactor-diff` command into every generated Go repository, and uses the
same skills for its own code. An AI agent writing code in a generated repository follows those skills literally.

Today the skills say only "atomic changes lock, then save" and show a `FindByIdForUpdate` find. The first service
built from initializr (campaign-deliverables-api, PLT-2599) ended up with:

- **locks hidden inside finds** — about 25 `…ForUpdate` variants, so nobody could see where locking happened without
  reading every persistence method;
- **locks on every write path**, including single-writer jobs and consumers with no competing writer;
- **"row" locks that locked far more than a row** — InnoDB locks every row it *scans* plus the gaps, not the rows it
  returns: a two-column filter walked a one-column index and locked every action of the creator; a `LIKE '%code%'`
  with a subquery locked every action of the creator in every campaign; a filter on two single-column indexes locked
  every publication of the ad;
- **a shared lock on another service's table**;
- **two paths taking the same tables in opposite orders** — a deadlock.

The users of this feature are:

- AI agents and developers working in generated repositories, who read the skills and run `/refactor-diff`;
- initializr's maintainers, whose own repository carries a synced copy of the same skills and its own
  `/refactor-diff` command.

## Clarifications

### Session 2026-12-04

- Q: The shipped unit-testing skill forbids unit tests of services and reading files outside a temp dir, but the rule
  needs a test proving the lock is the first call of the transaction. How is lock-first verified? → A: A **static
  source check** — `test/unit/application/lock_first_test.go` parses the application layer's Go source (read-only,
  no database, no mocks) and fails when a transaction that locks does not lock first. The unit-testing skill gains
  this as its one named exception; the locking rule points to it.
- Q: The SQL skills serve both MySQL and PostgreSQL, but the issue's rationale (first plain read fixes the snapshot;
  an exact-index lock's gap lock blocks an insert) is InnoDB-specific. → A: **Dialect-aware.** The core rule stays
  vendor-neutral (lock first is correct on every dialect). Each database ships its own dialect note (see the
  implementation-time clarification below): on MySQL the exact-index lock's gap lock blocks the insert; on PostgreSQL
  it does not (no gap locks), so the missed-insert case locks, by primary key, a parent row that both writers lock.
- Q: Where are a lock's competing writer and, for non-PK locks, its exact index recorded? → A: A **one-line Go doc
  comment on each `Lock` interface method** names the competing writer and, for a non-PK lock, the exact index it
  matches. The `EXPLAIN` proof goes in the pull request description, not the code. The comments skill cites this as
  an allowed doc comment ("important constraints callers must know").
- Q: Does the core persistence skill name the client's locking clause? (Resolved from the code, not asked.) → A: No.
  The existing `@business_logic_scope_guard` scenario requires a repository without a database to ship no
  `clause.Locking` text, so the core rule says "the query builder's locking clause" and the SQL block's models skill
  names `clause.Locking`.
- Q: Is the worker block's `JobLock` (a Redis job-run lock in `persistence/job_lock.go`) affected? (Resolved from the
  code, not asked.) → A: No. It is a distributed run lock on the cache, not a database row lock. Rule 14 says so in
  one line so an agent does not fold it into `Lock` or rename it.
- Q: Does initializr's own `refactor-diff` command get the new check? (Resolved from precedent, not asked.) → A: Yes.
  INIT-020 added the cross-layer pass to both copies and a `@business_logic_refactor_diff_repo` scenario locks the
  repository copy; check 7 follows the same path.
- Q: The issue says "the generated `transaction.go` stays as it is". (Resolved from the code, not asked.) → A: No
  template ships a `transaction.go`; the transaction adapter exists only as how-to text in the SQL models skill. That
  how-to (`InTransaction`, `conn`) stays unchanged, with no generic deadlock retry.
- Q: Does every generated repository ship the lock-first check as real code, or only as skill text? → A: **Every
  generated repository ships it** — `test/unit/application/lock_first_test.go` comes from the base template, runs in
  `make unit` / `make tests`, passes while no transaction locks, and enforces the rule from the first lock on with no
  agent action. It also proves its own detector against inline source cases, so it is never only vacuous.
- Q: (Raised during implementation.) The shared SQL `models.md` ships to every SQL repository, and the existing
  `@vendor_neutrality_selection` scenario (constitution V) fails a PostgreSQL-only repository that names MySQL, and
  vice versa — so the dialect note cannot live in `models.md`. Where does it ship? → A: **Per-database skill.**
  `models.md` keeps the vendor-neutral row-lock how-to and points to `locking-<database>.md`;
  `templates/go/claude/skills/blocks/mysql/locking-mysql.md` and `blocks/postgres/locking-postgres.md` ship only
  with their database (listed in `catalog.json`, referenced from the generated `CLAUDE.md` Integration·Out row).
- Q: Which lock strengths may `lock.go` use? → A: **`FOR UPDATE` only.** Every `Lock` method takes an exclusive row
  lock; `FOR SHARE` is forbidden (two shared holders upgrading to write deadlock, and read-then-write always needs the
  exclusive lock).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - The persistence skill carries a complete locking rule (Priority: P1)

An agent about to make a write atomic in a generated repository reads the persistence skill. It finds a Locking rule
(Rule 14) that tells it:

1. **One lock port.** Row locks go through one application port, `usecase.Lock`, implemented only in
   `internal/integration/persistence/lock.go`, one method per lockable table, taking ids or an exact index key. The
   locking clause appears there and nowhere else, always as an exclusive lock (`FOR UPDATE`; `FOR SHARE` is
   forbidden); there are no `…ForUpdate` finds; one grep over `internal/application` lists every lock in the service.
2. **Lock first.** The lock call is the first statement inside `InTransaction`, then a plain find, then the entity
   changes itself, then `Update`/`UpdateAll`.
3. **Rows known only by criteria.** Read the ids before the transaction; inside it, lock them by primary key, plain-find
   them, and let an entity method re-check the criteria, skipping rows that no longer match. When a row inserted in
   between would change the outcome, use the database-specific remedy documented in the database block's skill.
4. **Lock only where a second writer can really race.** Each lock names its competing writer; a single-writer path
   takes no lock and no transaction.
5. **Rows, never tables.** Lock by primary key or by a filter that matches a unique or composite index exactly; never
   a `LIKE`, a join, a subquery, a range, or a filter only one column of an index covers. Every non-PK lock is proven with
   `EXPLAIN` against the production schema.
6. **Locks never cross a service boundary.** No lock on another service's table and no outbound call (HTTP, publish)
   while a lock is held.
7. **BDD cannot prove locks.** The in-memory BDD database ignores row locks, so the shipped static unit test
   (`test/unit/application/lock_first_test.go`) proves the lock is the first call of each locking transaction.

**Why this priority**: this is the rule the reported service lacked; every other change points at it.

**Independent Test**: generate a default repository and read its persistence skill: Rule 14 and each of its seven
parts are present, the BAD shapes from the reported service are shown, and the skill still names no database vendor
or client-specific locking clause.

**Acceptance Scenarios**:

1. **Given** a default generated repository, **When** its persistence skill is read, **Then** it contains a
   "Rule 14: Locking" with the seven parts above, an example `Lock` interface whose methods take ids or an exact index
   key and carry a doc comment naming the competing writer, and BAD examples of a `…ForUpdate` find, a lock after a
   find, a non-exact-index lock and a lock on another service's table.
2. **Given** a default generated repository, **When** its persistence skill is read, **Then** the Anti-Pattern 3 GOOD
   example locks with `s.lock.Orders(ctx, id)` followed by `FindById`, and no text recommends a `…ForUpdate` find
   (it appears only as a forbidden shape).
3. **Given** a default generated repository, **When** its persistence checklist is read, **Then** it has a locks line
   covering: locks only in `lock.go`, first statement of the transaction, writer named, PK or exact index, no
   `…ForUpdate` finds.
4. **Given** a repository generated without a database, **When** its persistence skill is read, **Then** it contains
   no client-specific locking clause name.

---

### User Story 2 - The SQL models skill shows how to build the lock port, per dialect (Priority: P1)

An agent in a repository generated with MySQL or PostgreSQL reads the SQL block's models skill to build the lock. It
finds that the client's locking clause belongs in `lock.go` (no longer in a `…ForUpdate` find), an example lock
method by primary key and one by exact index key, and a pointer to its database's locking skill
(`locking-mysql.md` or `locking-postgres.md`), which says what an exact-index lock does and does not block.

**Why this priority**: without the client-level how-to, the rule cannot be applied in the repositories that have a
database, which are the only ones where it matters.

**Independent Test**: generate a repository with a SQL database and read its models skill and its locking skill.

**Acceptance Scenarios**:

1. **Given** a repository generated with PostgreSQL or MySQL, **When** its models skill is read, **Then** it shows the
   locking clause inside `lock.go` methods (by primary key and by exact index key), says `lock.go` is the only file
   that uses the locking clause, and no longer describes `FindByIdForUpdate` / `FindAll…ForUpdate` as the locking
   read.
2. **Given** a MySQL repository, **When** its `locking-mysql.md` is read, **Then** it explains REPEATABLE READ and
   that an exact-index lock's gap lock blocks a concurrent insert; **given** a PostgreSQL repository, its
   `locking-postgres.md` explains READ COMMITTED, no gap locks, and that the missed-insert case locks a parent row by
   primary key that both writers lock. Each repository ships only its own database's locking skill, and a repository
   without a database ships none.
3. **Given** the same repository, **When** its models skill is read, **Then** the transaction adapter how-to
   (`InTransaction`, `conn`) is unchanged and adds no deadlock retry.

---

### User Story 3 - Entities, comments and unit-testing skills agree with the rule (Priority: P2)

An agent reading the neighbouring skills finds no contradiction with Rule 14:

- the entities skill says atomic decisions run on rows the service locked through the `Lock` port;
- the comments skill lists the `Lock` method doc comment (competing writer, exact index) as an allowed Go doc comment;
- the unit-testing skill allows exactly one non-domain unit test: the shipped static lock-first check in
  `test/unit/application/lock_first_test.go`, which reads the application layer's source and touches no database.

**Why this priority**: an agent loads these skills in other blocks; a contradiction there would make it undo Rule 14.

**Independent Test**: generate a default repository and read the three skills.

---

### User Story 5 - Every generated repository enforces lock-first from day one (Priority: P1)

A developer generates a repository and later adds the first locking transaction. Without anyone remembering a rule,
`make unit` (and `make validate`) fails if a transaction that locks does something else first, or if a lock call sits
outside a transaction. In a fresh repository the check passes and proves its own detector on inline source cases.

**Why this priority**: a rule an agent must remember to enforce is the rule the reported service broke; shipping the
check makes it mechanical.

**Independent Test**: generate a repository for any selection; `test/unit/application/lock_first_test.go` exists,
and the generated repository's `make validate` and unit tests pass.

**Acceptance Scenarios**:

1. **Given** a repository generated with any selection, **When** its tree is listed, **Then**
   `test/unit/application/lock_first_test.go` exists.
2. **Given** a freshly generated repository, **When** its unit tests run, **Then** the lock-first test passes, and its
   detector cases (lock first → pass; find before lock → fail; lock after another statement → fail; lock outside a
   transaction → fail; transaction without a lock → pass) all hold.
3. **Given** every generated-repo gate combination, **When** the gate runs, **Then** it stays green with the new file.

**Acceptance Scenarios**:

1. **Given** a default generated repository, **When** its entities skill is read, **Then** Rule 5's atomic decisions
   run on rows locked through the `Lock` port and it no longer says "loaded `ForUpdate`".
2. **Given** a default generated repository, **When** its comments skill is read, **Then** Rule 2 names the `Lock`
   method doc comment as an allowed case.
3. **Given** a default generated repository, **When** its unit-testing skill is read, **Then** it names
   `test/unit/application/lock_first_test.go` as the one allowed static source check, and its Rule 1 scope and
   checklist allow it.

---

### User Story 4 - `/refactor-diff` checks locks across layers (Priority: P2)

An agent running `/refactor-diff` in a generated repository, or in initializr itself, runs a seventh mandatory
cross-layer check, **Locks**: every lock lives in `lock.go`, is the first statement of its transaction, names its
competing writer, locks by primary key or exact index, and no `…ForUpdate` find exists. The report lists the result of
all seven checks.

**Why this priority**: the per-file scan cannot see a lock placed after a find in another file; the cross-layer pass
is where it is caught.

**Independent Test**: generate a default repository and read its `refactor-diff` command; read initializr's own copy.

**Acceptance Scenarios**:

1. **Given** a default generated repository, **When** its `refactor-diff` command is read, **Then** its cross-layer
   pass has a check 7 **Locks** and the report section asks for all seven checks.
2. **Given** initializr's own repository, **When** its `refactor-diff` command is read, **Then** it has the same check
   7 **Locks**.
3. **Given** the existing check 3 (**Transactions**), **When** it is read, **Then** it no longer prescribes `…ForUpdate`
   and instead locks through the `Lock` port.

---

### Edge Cases

- A repository without a database: Rule 14 still ships in the core persistence skill (vendor-neutral), the SQL models
  skill does not exist, and no client-specific locking clause name appears.
- The worker block's `JobLock` (Redis run lock): untouched; Rule 14 states it is not a row lock and stays separate.
- A path whose rows are known only by criteria and where a concurrent insert would change the outcome: the
  database's locking skill decides the remedy (MySQL exact-index lock; PostgreSQL parent-row lock).
- A single-writer job or consumer: takes no lock and no transaction — the rule says so explicitly.
- initializr's own `.claude/skills/` copy: synced from the templates, so the drift scenarios stay green only when both
  are updated together.
- Generated Go code: only one new test file (`test/unit/application/lock_first_test.go`); no production Go changes.
  The golden checksums change for that file and the edited skill and command files.
- A transaction body passed as a method value (`InTransaction(ctx, s.cancel)`): forbidden by Rule 14 part 2; the
  check reports its locks as `lock outside InTransaction`.
- A row deleted between reading the ids and locking: the lock skips it (no rows is not an error), the plain find does
  not return it, and the entity logic acts only on what it found.
- A transaction that takes several locks: all lock calls form the leading run of statements; any lock after the
  first non-lock statement fails the check.
- A generated repository with no transactions: the check passes on the real tree and still runs its detector cases.
- The check file must stay vendor-neutral (it names no database client), since it ships in repositories without one.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The shipped core persistence skill MUST contain a "Rule 14: Locking" stating the one-lock-port rule: an
  application port `usecase.Lock`, implemented only in `internal/integration/persistence/lock.go`, one method per
  lockable table taking ids or an exact index key; the locking clause appears only there; no `…ForUpdate` finds;
  services hold the port in a field named `lock` and only application services call it, so a grep for `.lock.` calls
  in `internal/application` lists every lock.
- **FR-002**: Rule 14 MUST state lock first: the lock call is the first statement inside `InTransaction`, followed by
  a plain find, the entity's own change, and `Update`/`UpdateAll`, with the reason (a read before the lock can fix a
  stale snapshot). The transaction body is a function literal written inline in the `InTransaction` call — never a
  method value or a named function — so the lock-first check can see it.
- **FR-003**: Rule 14 MUST state the rows-known-only-by-criteria procedure (ids read before the transaction, locked by
  primary key inside it, plain find, entity re-checks the criteria and skips non-matching rows) and point to the
  database block's skill for the missed-insert remedy.
- **FR-004**: Rule 14 MUST state that a lock is taken only where a second writer can race, that each `Lock` method's
  one-line doc comment names the competing writer (and, for a non-PK lock, the exact index it matches), and that a
  single-writer path takes no lock and no transaction.
- **FR-005**: Rule 14 MUST forbid locks by `LIKE`, join, subquery, range or a filter only one column of an index covers,
  forbid shared locks (`FOR SHARE`) — every lock is exclusive — and require every non-PK lock to be proven with
  `EXPLAIN` against the production schema, with the proof in the pull request description.
- **FR-006**: Rule 14 MUST forbid locks on another service's tables, and any outbound call (HTTP, publish, other
  services) while a lock is held.
- **FR-007**: Rule 14 MUST state that BDD cannot prove locks and that `test/unit/application/lock_first_test.go`, a
  static check of the application layer's source, proves the lock is the first call of each locking transaction.
- **FR-008**: Rule 14 MUST state that the worker block's `JobLock` is a run lock on the cache, not a row lock, and is
  outside the rule.
- **FR-009**: Rule 14 and the rest of the core persistence skill MUST NOT name a database vendor's client locking
  clause (`clause.Locking`) — it refers to "the query builder's locking clause".
- **FR-010**: The persistence skill's Anti-Pattern 3 GOOD example MUST lock with `s.lock.Orders(ctx, id)` followed by
  `FindById`; its bullets and its "name methods after the data operation" list MUST stop recommending `…ForUpdate`
  finds and point to Rule 14.
- **FR-011**: The persistence skill's Quick Reference Checklist MUST gain a locks line covering FR-001, FR-002, FR-004
  and FR-005.
- **FR-012**: The SQL block's models skill MUST move the locking read into `lock.go` (examples by primary key and by
  exact index key using the client's locking clause), state that no other file uses the clause, drop the
  `…ForUpdate` locking-read description, and keep the transaction adapter how-to unchanged with no deadlock retry.
- **FR-013**: The dialect note MUST ship per database, never in the shared `models.md` (constitution V):
  `locking-mysql.md` (MySQL block: InnoDB, REPEATABLE READ — an exact-index lock's gap lock blocks a concurrent
  insert; `EXPLAIN` expectations; deadlock error) and `locking-postgres.md` (PostgreSQL block: READ COMMITTED, no gap
  locks — the missed-insert case locks a parent row by primary key that both writers lock; `EXPLAIN` expectations;
  deadlock error). `models.md` points to `locking-<database>.md`; both are listed in `catalog.json` and in the
  generated `CLAUDE.md` Integration·Out row when their database is selected.
- **FR-014**: The shipped entities skill's Rule 5 MUST say atomic decisions run on rows the service locked through the
  `Lock` port, not rows "loaded `ForUpdate`".
- **FR-015**: The shipped comments skill's Rule 2 MUST list the `Lock` method doc comment (competing writer, exact
  index) as an allowed Go doc comment.
- **FR-016**: The shipped unit-testing skill MUST allow exactly one non-domain, non-pkg unit test: the shipped static
  lock-first check in `test/unit/application/lock_first_test.go` that parses the application layer's Go source
  read-only; its scope, location tree, no-I/O rule and checklist MUST agree with that exception. Every other shipped
  text that limits unit tests to domain and `pkg/` — the BDD testing skill's intro, the generated `CLAUDE.md`
  `test/unit/` line and the generated `README.md` `make unit` line — MUST name the lock-first check too.
- **FR-017**: The shipped `refactor-diff` command and initializr's own `.claude/commands/refactor-diff.md` MUST gain
  cross-layer check 7 **Locks** (every lock in `lock.go`, first statement, writer named, PK or exact index, no
  `…ForUpdate` finds), check 3 MUST lock through the `Lock` port instead of `…ForUpdate`, and the report MUST list all
  seven checks.
- **FR-018**: initializr's own `.claude/skills/` MUST stay identical to the templates after the change (sync), and the
  default-output golden checksums MUST be regenerated for the changed skill and command files only.
- **FR-019**: No generated production Go code, no global lock-order rule and no generic deadlock retry in
  `InTransaction` are added.
- **FR-020**: Every generated repository MUST ship `test/unit/application/lock_first_test.go` (base template). It MUST
  parse every non-test `.go` file under `internal/application/` read-only and fail when, inside a function literal
  passed to `InTransaction`, a lock call (a call on a `lock` field, `x.lock.Method(...)`) is not part of the leading
  run of statements; and when a lock call appears outside any `InTransaction` function literal. It MUST also run its
  detector on inline source cases (pass: lock first, several leading locks, transaction without a lock; fail: find
  before lock, lock after another statement, lock outside a transaction — which also covers a lock inside a method
  passed to `InTransaction` as a method value). It MUST name no database vendor or client,
  and MUST pass `make validate` of every generated combination.

### Key Entities

- **Lock port**: the application-layer interface `usecase.Lock`; one method per lockable table; arguments are ids or
  an exact index key; each method's doc comment names its competing writer (and its exact index if not PK).
- **Lock implementation**: `internal/integration/persistence/lock.go`, the only file using the query builder's locking
  clause.
- **Locking transaction**: an `InTransaction` callback whose first statement is a lock call.
- **Lock-first check**: `test/unit/application/lock_first_test.go`, a static source test shipped in every generated
  repository.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a default generated repository, the persistence skill contains Rule 14 with all seven parts, and
  `…ForUpdate` appears only inside BAD examples or prohibitions — 0 places recommend it across all shipped skills and
  commands.
- **SC-002**: In repositories generated with each SQL database (PostgreSQL, MySQL), the models skill documents the lock
  port and the repository has exactly its own database's locking skill; in a repository without a database, 0 shipped files name the client locking clause.
- **SC-003**: The shipped and the repository `refactor-diff` commands both list 7 cross-layer checks.
- **SC-004**: initializr's full BDD suite, the skill-drift scenarios and the golden-output scenario pass, and every
  generated-repo gate combination stays green with the shipped lock-first test.
- **SC-005**: An agent following only the shipped skills can answer, for any lock, "where is it, why is it there, what
  rows does it lock" from one grep and one file — the reported failure ("nobody could see where locking happens") is
  closed.

## Assumptions

- The rule is documentation shipped to generated repositories plus one shipped test. No generated repository contains
  a lock or a transaction today, so no production template Go code changes (models skill: "add these pieces only when
  a use case needs them"); the lock-first test needs no production code to compile.
- The reference implementation (campaign-deliverables-api `persistence/lock.go`, `.claude/skills/persistence.md`
  Rule 14) informs wording only; nothing is copied verbatim from that private service.
- Out of scope (decided in the issue): a global lock-order rule and a generic deadlock retry in `InTransaction`.
- Default MySQL isolation (REPEATABLE READ) and PostgreSQL isolation (READ COMMITTED) are assumed in the per-database
  locking skills.
