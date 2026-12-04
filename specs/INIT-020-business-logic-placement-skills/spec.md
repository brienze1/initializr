# Feature Specification: Skills that keep business logic out of persistence

**Feature Branch**: `init-020`

**Created**: 2026-12-04

**Status**: Draft

**Input**: GitHub issue #40, "INIT-020 skills: forbid business logic in persistence, named SQL fragments and
log-only variables; add a cross-layer refactor pass". This includes the owner's two comments of 2026-12-04, which
replace the first GOOD pattern ("the entity returns a Transition") with "the entity changes itself, persistence only
persists".

## Context

initializr ships a set of architecture skills and a `/refactor-diff` command into every generated Go repository. It
also uses the same skills for its own code. An AI agent writing or refactoring code in a generated repository follows
those skills literally. A service generated from initializr still shipped with:

- state transitions written as column maps inside persistence (a `MarkStuckAsFailed` method that chooses status,
  result, "decided by" and timestamps);
- business definitions (what "stuck", "open" and "active" mean) written into query criteria;
- business decisions taken inside persistence transactions (which pending row survives, which creators lose rows);
- entities with zero or one method, whose rules all lived in persistence;
- a "transition" or change set handed from the entity to persistence (`ActionTransition` + `ActionTransitionKind` +
  `NewActionChanges`), so persistence learned the business vocabulary;
- constants that only name a SQL fragment, a lock strength or an expression alias;
- variables built only to be logged;
- repository method shapes copied from a legacy service (`MarkStuckAsFailed`, `ApproveAndClearManualRecognition`,
  `ResetApprovalForResend`).

The skills let all of this through:

- The persistence skill shows only one shape of business logic and no correct pattern.
- Its query-builder rule recommends reusable "scopes", and the SQL block's models skill shows a scope helper that
  encodes a business criterion.
- The entities skill lets an anemic entity pass through its "pure value object" allowance.
- Nothing forbids named fragments or log-only variables.
- `/refactor-diff` checks each file only against its own block's skills, so logic in the wrong layer is never
  compared across layers.

The users of this feature are:

- AI agents and developers working in generated repositories, who read the skills and run `/refactor-diff`;
- initializr's maintainers, whose own repository uses the same skills.

## Clarifications

### Session 2026-12-04

- Q: Do cache-key prefixes and stored lock values (`itemCachePrefix = "item:"`, `jobLockPrefix`, `jobLockValue`) fall
  under the inline rule? → A: Yes. Rule 13 covers cache and store key fragments and stored marker values as well as
  SQL. The shipped constants are inlined.
- Q: Does initializr's own `refactor-diff` command, which is specific to this repository, also get the cross-layer
  pass? → A: Yes, the same pass.
- Q: How far does the principle "Every Line Earns Its Place — inline single-use names" reach? → A: It covers fragments
  and intermediates. It forbids a name whose only job is to label a query/store fragment, column, lock, alias or log
  field map, and a single-use intermediate variable that adds a line and nothing else. Named protocol and
  configuration constants (API version, header name, content type, timeout, TTL) stay allowed, and existing ones are
  not retrofitted.
- Q: The corrected GOOD pattern locks rows inside a transaction (`InTransaction` + `…ForUpdate`). No generated
  repository ships a transaction adapter or a locking read. Should the skills only document it, or should the SQL
  block ship it? → A: The skills document it. The core persistence skill shows the pattern without naming a vendor.
  The SQL block's models skill documents how to build it when a repository needs it: the transaction carried in the
  context, and the builder's locking clause, which the in-memory BDD database ignores. No Go code is shipped for it.
- Q: Which GOOD pattern ships? (Resolved from the issue's comments, not asked.) → A: The entity changes itself and
  persistence only persists. The earlier "entity returns a Transition/Criteria, persistence applies it with a
  race-guard `WHERE`" pattern is forbidden (BAD 5) and appears nowhere as GOOD.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - The persistence skill names every shape of misplaced business logic (Priority: P1)

An agent writing a persistence method in a generated repository reads the persistence skill. It finds:

- the five shapes of forbidden business logic:
  1. a decision on the loaded entity;
  2. a state transition written as a column map;
  3. a business criterion written into the query criteria;
  4. a decision taken inside a transaction;
  5. a transition or change set handed to persistence;
- the correct pattern: the entity changes its own fields and its update timestamp from the application clock, the
  service saves the entity, and atomic changes lock, then change, then save;
- generic persistence: writes take entities, and finds take plain filter values;
- the rule that methods are named after the data operation;
- a rule that queries and log field maps are written inline.

**Why this priority**: persistence is where the reported service went wrong. Without this story the other changes
have nothing to point at.

**Independent Test**: generate a repository and read its persistence skill. The five shapes, the good pattern, the
naming rule, the inline rule and the extended checklist are present, and the skill still names no database vendor.

**Acceptance Scenarios**:

1. **Given** a default generated repository, **When** its persistence skill is read, **Then** its business-logic
   anti-pattern lists five shapes, including a transition/change set handed to persistence. Its GOOD example has the
   entity changing itself, the service saving it, and persistence writing the entity generically.
2. **Given** a default generated repository, **When** its persistence skill is read, **Then** it forbids
   `*Transition`/`*Changes` structs passed to persistence, enums that name operations, `New<Entity>Changes` builders,
   `Transition` methods and methods named after business events.
3. **Given** a default generated repository, **When** its persistence skill is read, **Then** it contains Rule 13,
   which requires queries and log field maps to be written inline, and it no longer recommends reusable query scopes.
4. **Given** a repository generated with a SQL database, **When** its models skill is read, **Then** it no longer
   lists scopes for reusable query conditions and has no scope helper example. It documents the transaction and
   locking-read how-to, and it says models only convert between entity and row, with no automatic timestamp stamping.
5. **Given** a repository generated with any selection, **When** any shipped file is searched for database-vendor
   terms its selection does not allow, **Then** none appears.

---

### User Story 2 - Entities change themselves and own criteria and atomic decisions (Priority: P1)

An agent deciding whether an entity may have no methods reads the entities skill. It learns three things:

- Entities own their state changes: they mutate their own fields and never return a transition for persistence to
  interpret. They also own business criteria and atomic decisions, the latter as pure functions the service calls on
  rows it loaded with a lock.
- An entity is anemic when any layer, persistence included, decides its states or criteria.
- Before claiming that no rule is attached, the agent searches for the entity's status values in persistence and
  application code.

**Why this priority**: the anemic-entity allowance is the loophole that let rules sit in persistence.

**Independent Test**: read the generated entities skill. It has the three behaviour kinds, the "any layer" definition
and the search instruction. The pure-value-object allowance is narrowed to values that no layer transitions,
classifies or filters by a business rule.

**Acceptance Scenarios**:

1. **Given** a default generated repository, **When** its entities skill is read, **Then** Rule 5 lists state changes
   made by the entity on itself, business criteria and atomic decisions as entity behaviour, and defines anemia
   across every layer.
2. **Given** a default generated repository, **When** its entities skill is read, **Then** the "no methods" allowance
   applies only to values that no layer transitions, classifies or filters by a business rule.

---

### User Story 3 - The logging and architecture skills forbid single-use names (Priority: P2)

An agent writing a log call reads the logger skill and learns that the field map is a literal inside the call, never a
variable built only to be logged. Passing a value the code already has is fine. The architecture skill states two new
principles:

- every line earns its place (inline single-use names, scoped as in Clarifications);
- port behaviour, never copy legacy code.

**Why this priority**: these are smaller readability rules that apply across layers. They matter, but on their own
they do not move logic between layers.

**Independent Test**: read the generated logger and architecture skills and confirm the new key rule and the two new
principles.

**Acceptance Scenarios**:

1. **Given** a default generated repository, **When** its logger skill is read, **Then** its key rules forbid a
   variable built only to be logged.
2. **Given** a default generated repository, **When** its architecture skill is read, **Then** it lists the principles
   "Every Line Earns Its Place" and "Port Behaviour, Never Copy Legacy Code".

---

### User Story 4 - `/refactor-diff` runs a mandatory cross-layer pass (Priority: P2)

An agent runs `/refactor-diff` in a generated repository, or in initializr's own repository. After the per-block
scans, it runs a cross-layer pass over the whole scope and reports the result even when the pass finds nothing. The
pass checks six things:

- every write takes entities (no transition or changes structs, operation enums or change builders);
- where the query criteria are defined;
- decisions inside transactions;
- thin entities, found by searching their status values in persistence and application code;
- fragments and log maps are written inline;
- method names copied from a legacy service or named after a business event.

**Why this priority**: the per-file scan cannot see logic in the wrong layer. This pass catches regressions after the
skills are fixed.

**Independent Test**: generate a repository and read `.claude/commands/refactor-diff.md`. The cross-layer step
exists, lists the six checks and requires its result in the report. initializr's own command has the same step.

**Acceptance Scenarios**:

1. **Given** a default generated repository, **When** its `refactor-diff` command is read, **Then** it contains a
   mandatory cross-layer pass with the six checks and requires a report entry even when nothing is found.
2. **Given** initializr's own repository, **When** its own `refactor-diff` command is read, **Then** it contains the
   same mandatory cross-layer pass. This command is not synced from the template, so it is edited alongside it.

---

### User Story 5 - Shipped code and this repository comply with the new rules (Priority: P2)

Every Go file initializr ships complies with the tightened persistence, entity and logging rules, and initializr's own
synced skills match the shipped ones. A generated repository's own `/refactor-diff` then finds nothing to fix on day
one, and the skill-drift check stays green.

**Why this priority**: a generated repository whose shipped code violates its own skills teaches the agent the wrong
baseline (Constitution II and III).

**Independent Test**: generate repositories for the gate combinations and check three things: no shipped file builds a
variable only to log it, the drift check reports no difference, and the default golden output matches the
regenerated checksums.

**Acceptance Scenarios**:

1. **Given** a default generated repository, **When** its outbound HTTP client file is read, **Then** every log call
   carries its field map inline and no variable exists only to be logged.
2. **Given** a repository generated with a cache (with and without a SQL database, and with the worker), **When** its
   persistence files are read, **Then** cache-key prefixes and the stored lock value are written inline at each use.
   No `itemCachePrefix`, `jobLockPrefix` or `jobLockValue` constant remains.
3. **Given** a repository generated with a SQL database, **When** its item persistence and item model are read,
   **Then** `Update` writes the whole entity row by id (all columns except creation time) instead of a column map, and
   the model turns off the client's automatic creation and update timestamps. The timestamps come from the entity on
   the application clock. The repository's own BDD suite stays green.
4. **Given** initializr's repository after the change, **When** the skill-drift check runs, **Then** it reports no
   differences.

### Edge Cases

- A status guard in a query is not how atomicity is achieved. An atomic change locks the rows, lets the entity decide
  and change, and then saves. Persistence never carries the guard.
- A bulk change loads and locks every matching row, lets a domain function or each entity decide, and saves exactly
  those rows with `UpdateAll`.
- Passing a value the code already holds (a request, an entity, metadata) to a log call is not a log-only variable.
- A condition that repeats across several persistence methods is still written inline each time.
- A value object that no layer transitions, classifies or filters by a business rule may still have no methods. The
  skill must not push agents to invent unused methods, which the dead-code check rejects.
- Core skills are shipped to repositories with no database, so their examples must not name a vendor. Only the SQL
  block's skill names its client library.
- The locking read must stay portable. The builder's locking clause is allowed: the in-memory SQLite substitute
  ignores it, which was verified in the `glebarez/sqlite` dialector. Vendor-only variants such as `SKIP LOCKED` stay
  forbidden.
- A named protocol or configuration constant (API version, header, content type, timeout, TTL) is not a violation of
  principle 12.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The shipped persistence skill MUST list five forbidden shapes of business logic in Anti-Pattern 3:
  a decision on the loaded entity, a state transition written as a column map, a business criterion written into
  query criteria, a decision taken inside a transaction, and a transition or change set handed to persistence.
- **FR-002**: The shipped persistence skill MUST show the GOOD pattern:
  - entity methods mutate the entity's own fields, including the update timestamp taken from the application clock;
  - the service saves the entity;
  - for an atomic change, the service runs a transaction, reads with a locking `…ForUpdate` find, lets the entity
    decide and change, then calls `Update`;
  - a change to several rows locks all matching rows and saves exactly those with `UpdateAll`.
- **FR-003**: The shipped persistence skill MUST require generic persistence:
  - `Create`, `Update` and `UpdateAll` take entities and write the whole row by id, NULLs included;
  - finds take plain filter values chosen above persistence;
  - models only convert between entity and row, with no `New<Entity>Changes` builders and no automatic timestamp
    stamping by the database client.
- **FR-004**: The shipped persistence skill MUST forbid:
  - `*Transition`/`*Changes` structs passed to persistence;
  - enums that name operations;
  - `Transition` methods;
  - methods named after business events.

  Methods MUST be named after the data operation (`Update`, `UpdateAll`, `FindByIdForUpdate`, `FindAllByStatus`).
- **FR-005**: The shipped persistence skill MUST add Rule 13: queries and log field maps are written inline. No
  constant, variable or helper may exist only to name a SQL fragment, column, expression, lock strength, alias, cache
  or store key fragment, stored marker value, or log field map, even when the same text repeats.
- **FR-006**: The shipped persistence skill MUST NOT recommend reusable query scopes or shared conditions; Rule 10's
  scopes bullet is removed. The shipped SQL models skill MUST NOT list scopes for reusable conditions and MUST NOT
  show a scope helper example.
- **FR-007**: The shipped persistence skill's checklist MUST cover:
  - the five shapes;
  - writes that receive entities;
  - plain filter values;
  - naming after the data operation;
  - the inline rule.
- **FR-008**: The shipped persistence skill's portability rule (Rule 11) MUST allow a row lock through the query
  builder's locking clause and keep vendor-only lock variants forbidden. The shipped SQL models skill MUST document:
  - how to build the transaction adapter (the transaction carried in the context, persistence picking it up);
  - the locking read with the builder's locking clause, which the in-memory BDD database ignores;
  - turning off the client's automatic timestamps on models.
- **FR-009**: The shipped entities skill's Rule 5 MUST:
  - list as entity behaviour:
    - state changes the entity makes to its own fields, never a transition returned for persistence and never an
      enum that names operations;
    - business criteria;
    - atomic decisions, as pure functions the service calls on rows it loaded with a lock inside a transaction;
  - define an anemic entity as one whose states or criteria any layer, persistence included, decides;
  - require searching for the entity's status values in persistence and application code before claiming that no
    rule is attached;
  - narrow the no-methods allowance to values that no layer transitions, classifies or filters by a business rule.

  The anemic anti-pattern MUST also name persistence as a place logic leaks into.
- **FR-010**: The shipped logger skill's key rules MUST say that the field map is a literal inside the log call and
  never a variable built only to be logged. Passing a value the code already has is allowed.
- **FR-011**: The shipped architecture skill MUST add two principles:
  - Principle 12, "Every Line Earns Its Place — Inline Single-Use Names", scoped as in Clarifications;
  - Principle 13, "Port Behaviour, Never Copy Legacy Code": parity is rows, contracts and messages, never function
    shapes.
- **FR-012**: The shipped `refactor-diff` command MUST include a mandatory cross-layer pass over the whole scope,
  recorded in the report even when it finds nothing. The pass has six checks:
  1. writes take entities (no transition or changes structs, operation enums or change builders);
  2. where criteria come from;
  3. decisions inside transactions;
  4. thin entities;
  5. inline fragments and log maps;
  6. names copied from a legacy service or named after a business event.

  The report section MUST list the cross-layer results.
- **FR-013**: The shipped core skills MUST remain free of database-vendor terms.
- **FR-014**: Every Go file initializr ships MUST comply with the new persistence, entity and logging rules:
  - the outbound HTTP client MUST log with inline field maps;
  - the item persistence (SQL and in-memory variants) and the worker job-lock persistence MUST write their cache-key
    prefixes and stored lock value inline;
  - the SQL item persistence `Update` MUST write the whole entity row by id (all columns except creation time);
  - the SQL item model MUST turn off the client's automatic creation and update timestamps.
- **FR-015**: initializr's own synced skills MUST equal the shipped ones, so the drift check stays green. The default
  golden output MUST be regenerated deliberately to reflect the changed skill, command and code files.
- **FR-016**: initializr's own `.claude/commands/refactor-diff.md` MUST contain the same cross-layer pass as the
  shipped command.

### Key Entities

- **Shipped skill**: a markdown rule file under the templates that is copied into generated repositories and synced
  into this repository.
- **Shipped command**: the `refactor-diff` command template rendered into generated repositories.
- **Golden output**: the pinned checksums and file list of the default generation.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Each of the eight failure shapes listed in the Context is explicitly forbidden by at least one shipped
  skill or command, and each comes with a correct alternative (100%).
- **SC-002**: No shipped skill file recommends a reusable query scope, shows a named condition helper, or shows a
  transition or change set handed to persistence as GOOD.
- **SC-003**: No shipped Go file builds a variable only to be logged or names a query, cache-key or log fragment
  through a constant.
- **SC-004**: No database-vendor term appears in a repository generated without a database. The vendor-neutrality
  check is green for every covered selection.
- **SC-005**: The skill-drift check, the golden-output check and every gate combination pass after the change.

## Assumptions

- The user-level skills cited in the issue (`~/.claude-bl/skills/{persistence,entities,pkg-logger,architecture,
  refactor-loop}.md`, as corrected on 2026-12-04) are the source for wording. The template copies adapt them in two
  ways:
  - examples that name no vendor (`dbclient.Client`, query-builder calls);
  - the template's own numbering: persistence Rule 13, and architecture principles 12 and 13, because the template
    has 11 principles today.
- The pure-value-object allowance in the entities skill is narrowed, not removed. Removing it would push agents to add
  unused methods that fail the dead-code check.
- Wording is verified by BDD scenarios that generate a repository and assert that key phrases are present or absent.
  No unit tests are added.
- No change to the CLI surface, the catalog or the structure of generated repositories.
