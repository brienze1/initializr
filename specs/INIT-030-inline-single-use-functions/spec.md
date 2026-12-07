# Feature Specification: Inline single-use functions — route handlers, generated helpers, initializr's own code and the skills

**Feature Branch**: `init-030`

**Created**: 2026-12-07

**Status**: Draft

**Input**: GitHub issue #57 — "INIT-030 Inline single-use functions: route handlers, generated helpers and the skills".

## Context

Generated Go repositories carry a principle (architecture principle 12, "Every Line Earns Its Place — Inline
Single-Use Names") that forbids names whose only job is to name something used in one place. Readers apply it to
SQL fragments, cache keys and log fields, but not to functions, because the principle says "helper" and never says
"function" or "method". As a result:

- every route handler of a generated API is a named method used once, written at the bottom of the file, so a reader
  jumps from the declaration to the handler to see what a route does (INIT-023 chose named handler methods; this
  feature reverses that one choice and keeps everything else INIT-023 built);
- about 60 other private functions and methods in the generated production code, and a number of helpers in the
  generated test code, are each used from exactly one place;
- initializr's own code (the CLI that generates these repositories, governed by the same skills) has about 74 such
  functions.

The users of this feature are developers and AI agents who read and extend a generated repository, the initializr
maintainers, and the first adopter (campaign-deliverables-api), which is applying the same rule by hand.

## Clarifications

### Session 2026-12-07 (research step)

- Q: Does the change also cover initializr's own code, which the synced skills govern too? → A: Yes, in the same
  change (user).
- Q: Does it cover the generated test code? → A: Yes, except the step tables: Godog step functions and the
  `register*Steps` functions are a registration list of parallel per-case functions and stay (user).
- Q: How is the rule enforced from now on? → A: A detector shipped in every generated repository, which fails that
  repository's own validation when a single-use function appears; the same detector guards initializr's own code
  (user).
- Resolved from code: the issue's list was taken from generated v0.7.0. The current templates contain more single-use
  functions (lambda runtime, email, authentication, sqs, smtp, resend). The scope is every single-use function in
  the current templates, not only the issue's list.
- Resolved from code: `getItem` is shared by the public and the internal item routes, so it stays named.

### Session 2026-12-07 (clarify)

- Q: The shipped check runs inside one generated repository and cannot see other combinations. How are functions
  handled that are called once in one combination and several times in another (`dbConnection`, `postgresDsn` /
  `mySqlDsn` once per database instance; the scheduler's `stop` single-use only under the lambda runtime)? → A: The
  template writes the code inline in every combination where it is used once, and as a named function only where it
  is used two or more times. Single-use is judged per generated repository (user).
- Q: Is a function whose body uses `defer` an exception (inlining moves the deferred call to the caller's end)? And
  does the lifecycle registration of `stopConsumers` next to the scheduler's `stop` count as a registration list? →
  A: No to both — follow the issue strictly. A body with `defer` is inlined and keeps its behaviour by releasing
  explicitly (or by an immediately invoked function literal where the deferred call must also run on a panic or on
  several return paths); every function the issue lists is inlined except those its own exceptions name
  (`recoverPanic`, `safeRun`, and the goroutine/recover bodies `maintain`, `run`, `safeOutcome`); `stopConsumers`
  is inlined as a closure (user).

- Q: How deep is "three or more levels"? → A: Counted as control-statement nesting: the number of `if`, `for`,
  `range`, `switch`, type `switch` and `select` statements enclosing the call site inside its function declaration
  (function literals around it are not counted), plus the deepest such nesting inside the called function's body
  (function literals inside it are not descended into). If the sum is 3 or more, the function may stay named (resolved
  from the issue's wording; every generated and initializr function is decided against this count in research.md).
- Q: How is "one of a set of parallel per-case functions" recognised without judgement? → A: Structurally (exact rules
  in contracts/single-use-check.md): the single reference is an element of a composite literal holding another
  function value; or a value argument to a callee name that receives another package function as a value elsewhere
  in the package (never `Handle` — route handlers are always closures); or a call statement next to sibling calls of
  other package functions with the same arguments; or a call in one `case` of a switch whose other cases call other
  single-use functions (resolved from code: this matches the step tables `ctx.Step(re, fn)`, the
  `register*Steps(ctx, test)` list, the template `FuncMap` and the lambda event switch, and does not match a call
  inside a struct literal such as `[]worker.Job{countItemsJob()}`). The check is a floor: it allows a matching
  function to stay named but never forces it — `stopConsumers` matches (it is registered next to the scheduler's
  `stop`) and is still inlined by the user's decision above.
- Q: How are references counted? → A: By identifier within the defining package, across its production and test
  files (calls, method selectors and value uses). Name collisions between methods of different types only raise the
  count, so the check never flags a function wrongly; it uses the Go standard library parser only, like the lock-first
  check, so no dependency is added to any repository (resolved from code: `lock_first_test.go` imports only
  `go/ast`, `go/parser`, `go/token`).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read a route top to bottom (Priority: P1)

A developer opens a generated API's route file and reads each route as one block: group, verb, path, middlewares in
run order, then the handler body, without jumping elsewhere in the file.

**Why this priority**: Routes are the first thing a reader of an API opens and the issue's headline complaint.

**Independent Test**: Generate a default API, open the item and health route files, and confirm each route's handler
body sits inside its declaration and only the shared item lookup is a named function.

**Acceptance Scenarios**:

1. **Given** a newly generated API (either server), **When** the reader opens the item route file, **Then** create,
   list, update and delete handlers are written inside their declarations, and no named method exists for them.
2. **Given** the same repository, **When** the reader opens the internal item route file and the public item route
   file, **Then** both "get item" declarations call the one shared named lookup, which is the only named handler.
3. **Given** the same repository, **When** the reader opens the health route file, **Then** the health handler is
   written inside its declaration, in every combination (with and without databases or the worker).
4. **Given** the same repository, **When** any request is sent, **Then** status codes and bodies are exactly as before.

---

### User Story 2 - No single-use helpers anywhere in a generated repository (Priority: P1)

A developer reading any generated file (production or test) finds no private function or method whose only purpose
is to name code used in one place, except where a stated exception applies.

**Why this priority**: This is the rule itself; without it the route change is cosmetic.

**Independent Test**: Generate repositories covering every block and option, list every private function referenced
from exactly one place, and confirm each remaining one matches a stated exception.

**Acceptance Scenarios**:

1. **Given** a repository generated with any supported combination, **When** every private function and method is
   checked, **Then** none is referenced from exactly one place unless it runs in its own goroutine or `defer`,
   recovers a panic, is part of a set of parallel per-case functions picked by a switch, table or registration list,
   or inlining it would nest code three or more levels deep.
2. **Given** such a repository, **When** its own validation and BDD suite run, **Then** they pass unchanged.

---

### User Story 3 - The skills say it about functions (Priority: P1)

An AI agent following the generated skills learns that a function or method called from one place is written inline
at its caller, learns the exceptions, and learns that route handlers are inline closures.

**Why this priority**: The skills are law in generated repositories; without the rule in the skills, new code
reintroduces the pattern.

**Independent Test**: Generate a repository and read the architecture, router, services, webservices and properties
skills and the refactor command.

**Acceptance Scenarios**:

1. **Given** a generated repository, **When** the reader opens the architecture skill, **Then** principle 12 states
   that a function or method called from exactly one place is written inline at its caller and lists the exceptions.
2. **Given** an API with either server, **When** the reader opens the router skill, **Then** it states that route
   handlers are inline closures (citing principle 12), allows a named handler only when two or more routes share it,
   and every route example in it, in the controllers skill and in the dependency-injection skill follows that.
3. **Given** a generated repository, **When** the reader opens the services, webservices and properties skills,
   **Then** each carries the one-line rule.
4. **Given** a generated repository, **When** the reader opens the refactor command, **Then** its cross-layer inline
   check names single-use functions and methods.

---

### User Story 4 - A detector keeps the rule (Priority: P2)

A developer who adds a private function used in one place sees the generated repository's own validation fail,
naming the file, the line and the function.

**Why this priority**: Enforcement keeps the rule after this change lands; it depends on stories 1–3 being done.

**Independent Test**: In a generated repository, add a private function called once, run the repository's unit
tests, and confirm they fail naming it; remove it and confirm they pass.

**Acceptance Scenarios**:

1. **Given** a freshly generated repository, **When** its unit tests run, **Then** the single-use check passes.
2. **Given** a generated repository with an added private function called from one place, **When** its unit tests
   run, **Then** the check fails and names the file, line and function.
3. **Given** a generated repository with an added private function called from one place inside a `go` statement or
   `defer`, or containing `recover()`, **When** its unit tests run, **Then** the check passes.
4. **Given** a generated repository with an added private function called from two places, **When** its unit tests
   run, **Then** the check passes.

---

### User Story 5 - initializr's own code follows the rule (Priority: P2)

An initializr maintainer reading the CLI's own code finds no single-use private functions (other than the stated
exceptions), and initializr's own test suite fails when one is added.

**Why this priority**: The same skills govern initializr's code; leaving it non-compliant would contradict them.

**Independent Test**: Run initializr's own test suite; then add a single-use private function to the CLI code and
confirm the suite fails naming it.

**Acceptance Scenarios**:

1. **Given** initializr's own code, **When** its test suite runs, **Then** the single-use check over its own tree
   passes and every existing scenario still passes.
2. **Given** a single-use private function added to initializr's own code, **When** the check runs, **Then** it fails
   naming the file, line and function.
3. **Given** initializr's CLI, **When** any command runs, **Then** its output, exit codes and generated files are the
   same as before, except the generated files this feature deliberately changes.

### Edge Cases

- A function single-use in one block combination but used twice in another (for example one connection reader per
  database instance): the template writes it inline where it is used once and named where it is used twice or more.
- A function whose body uses `defer`: not an exception; inlining keeps behaviour by releasing explicitly or by an
  immediately invoked function literal.
- A method passed as a value (for example to a lifecycle registry or a step table) rather than called: a value
  reference counts as a reference. If it is the only reference and no exception applies, it is inlined as a closure.
- A function whose body contains `recover()`, or that is started with `go` or deferred: it stays named.
- A function whose only caller would end up nesting the code three or more levels deep after inlining: it stays
  named.
- A function referenced only from a generated test file while defined in production code: references are counted
  across production and test files of the same package.
- Exported functions and methods, and methods whose name is declared by an interface in the same package: out of scope
  (they are part of a contract, not a single-use name, and may be reached through dynamic dispatch).
- A private function with no reference at all: not this feature's concern (dead code is caught by the existing
  dead-code check).
- The detector's own helpers and the existing lock-first check's helpers: they follow the rule too.
- A template whose output differs by server or block: each rendered variant is checked.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Every generated route handler MUST be written inline in its route declaration, in both servers and
  every combination; a named handler MUST exist only when two or more routes share it (`getItem`).
- **FR-002**: Every unexported function or method in a generated repository (production and test code) that is
  referenced from exactly one place in that repository MUST be inlined at that place, unless an exception applies;
  a template whose function is single-use in some combinations and multi-use in others MUST render it inline where
  it is single-use and named where it is used two or more times. Every function named in issue #57 MUST be inlined
  unless exception (a) applies to it.
- **FR-003**: The exceptions MUST be exactly: (a) it is started with `go` or `defer`, or its body calls `recover()` (a
  body that merely uses `defer` is not an exception);
  (b) it is one of a set of parallel per-case functions picked by a switch, a table or a registration list, recognised
  as defined in Clarifications (Godog step functions and `register*Steps` functions are this case); (c) inlining it
  would nest the code three or more levels deep, counted as defined in Clarifications. Giving code a name MUST NOT be a reason to keep a function.
- **FR-004**: Inlining MUST NOT change behaviour: every generated repository's own validation and BDD suite and every
  initializr gate MUST pass; the golden default output MUST be regenerated deliberately and only for the files this
  feature changes.
- **FR-005**: The generated architecture skill principle 12 MUST state that a function or method called from exactly
  one place is written inline at its caller, and MUST list the exceptions of FR-003.
- **FR-006**: The generated router skill (both server variants) MUST state that route handlers are inline closures
  citing principle 12, MUST update Rule 4's text and every route example, and MUST allow a named handler only when two
  or more routes share it; the controllers and dependency-injection skills' route-file examples MUST match.
- **FR-007**: The generated services, webservices and properties skills MUST each carry the one-line rule.
- **FR-008**: The generated refactor command's cross-layer inline check MUST include single-use functions and
  methods.
- **FR-009**: Every generated repository MUST ship a single-use check that runs with the repository's unit tests
  (and therefore its validation), reports every violation with file, line and name, and recognises the exceptions of
  FR-003 structurally (`go`/`defer`/`recover()`, step/registration lists, nesting depth), using only the Go standard
  library so no dependency is added.
- **FR-010**: The generated unit-testing skill MUST describe the shipped single-use check next to the lock-first
  check.
- **FR-011**: initializr's own code (`cmd/`, `internal/`, `pkg/`, `scripts/`, `test/`) MUST follow FR-002/FR-003, and
  initializr's own BDD suite MUST run the shipped check's source (the template file itself, so there is no second copy
  to drift) over a copy of initializr's tree; initializr keeps no unit test outside domain and `pkg/`
  (constitution IV).
- **FR-012**: initializr's synced `.claude/skills/` MUST match the changed template skills.
- **FR-013**: The change MUST NOT add a file, dependency or skill to a repository for a block that was not selected;
  the check lives in `base/` because it applies to every repository and holds nothing block-specific.

### Key Entities

- **Single-use function**: an unexported function or method, defined in a package, with exactly one reference
  (call or value use) across that package's files, judged per repository.
- **Exception**: one of the three structural reasons of FR-003 that allows a single-use function to stay named.
- **Single-use check**: the shipped static check that lists single-use functions without an exception; one source,
  `templates/go/base/test/unit/architecture/single_use_test.go.tmpl`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In repositories generated for the covered combinations, the number of single-use private functions
  without an exception is 0 (from about 60 production functions plus test helpers today).
- **SC-002**: In initializr's own code, the number of single-use private functions without an exception is 0 (from
  about 74 today).
- **SC-003**: Every route in a generated API can be read from its declaration alone: 0 handler bodies live outside
  their declaration except the one shared lookup.
- **SC-004**: Adding one single-use private function to a generated repository or to initializr makes its check fail
  in 100% of cases, naming the function.
- **SC-005**: 100% of existing initializr scenarios and generated-repository gates pass after the change.

## Assumptions

- "Referenced" counts calls and value uses (a function passed as an argument) within the defining package, across
  production and test files.
- Exported functions and methods, interface-satisfying methods, `main` and `init` are not candidates.
- The lock-first check precedent (a shipped static check under `test/unit/`) is the model for the new check.
- The golden default output changes for the files this feature edits; regenerating it is part of the change.
- campaign-deliverables-api applies the rule by hand; nothing in this feature touches that repository.
