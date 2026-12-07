# Feature Specification: Typed path variables — one generic declaration validates and reads (templates and skills)

**Feature Branch**: `init-031`

**Created**: 2026-12-07

**Status**: Draft

**Input**: GitHub issue #62 — "INIT-031 Typed path variables: one generic declaration validates and reads, adding a
type is one value (templates and skills)".

## Context

Every generated Go REST API (the `api` block) validates its path variables with an injected path validator that takes
a runtime enum value and a name. Three defects follow from that design:

1. **Only one enum value is checked.** The validator parses UUIDs; any other enum value passes with no check at all,
   so a value added to the enum and never added to the validator validates nothing, silently.
2. **The reader guesses the type.** The validator always stores a string, and every route reads the value back with a
   bare type assertion that nothing ties to the declared type. In a generated service that added an integer kind,
   switching one variable from integer to UUID compiled and panicked on the first request.
3. **The declaration says nothing about the result.** A reader cannot tell from the validation call what the handler
   gets back, and generated services grew several competing ways to read an id that disagree on details such as
   whether `0` is accepted.

The users of this feature are developers and AI agents who write routes in a generated repository (from its skills),
and the initializr maintainers, whose own skills share the same router/controller guidance.

## Clarifications

### Session 2026-12-07 (specify)

- Q: The issue's skills section teaches a kind that accepts `0` and a route-specific refusal, but its template scope
  lists only three kinds and the detailed refusal, while "done when" requires every skill example to compile against
  the templates. What ships? → A: The templates ship all four kinds (positive integer, non-negative integer, UUID,
  non-empty text) and both refusal forms (detailed and route-specific); the skills document exactly what ships (user).
- Q: What does a route pass as its own refusal? → A: An error value; when the variable fails its rule the route's
  middleware returns exactly that error instead of the detailed 400 (user).
- Resolved from the issue: the handler receives the typed value and passes it to the controller unchanged, so
  controllers that take a path id take the typed value (a UUID for the item id), never a raw string. The domain and
  application layers keep their existing string ids; the controller converts when it calls the service.
- Resolved from code: today's detailed 400 is `invalid path variable <name>` with the route's error code and the
  details `{attribute: <name>, messages: [<rule>]}`; the new detailed refusal keeps exactly that shape, so the
  public behaviour of every existing route (status, code, message, details) is unchanged.

### Session 2026-12-07 (clarify)

No question needed the user; each candidate was settled from the issue or the code:

- Resolved from the issue: no shipped detector (like INIT-030's single-use check) enforces the review findings —
  the compiler enforces the typed read, and the skills list the remaining shapes as review and refactor-loop
  findings. The issue's done-when names only the grep, compiling examples and the golden files.
- Resolved from code: the item id is declared once, at package level in the route package (`route/item.go`), and
  the internal-item and s3 attachment routes (same package) reuse that declaration; the `s3` attachment route
  already depends on `item.go` for its scope constants, so no new coupling appears.
- Resolved from code: `entrypoint/enums/` holds only the path-variable enum (`var_type.go`, `vartype/value.go`), so
  removing the enum removes the whole folder from generated repositories.
- Resolved from the issue: the text kind refuses only the empty value; a whitespace-only value is non-empty and
  accepted (a route needing more declares its own kind).
- Resolved from code: the server's recover middleware already returns 500 for a handler panic in both server
  options, so an unvalidated read needs no extra handling.

### Session 2026-12-07 (plan)

- Q: The rest-router skills also document skill-only query and form validators built on the same enum (8 values,
  switch chains), which the issue's done-when grep forces to change. What do the skills say about query/form
  values? → A: Rewrite them to the same typed pattern, reusing the path-variable kinds; still skill-only (not
  generated), no enum and no switch (user).

- Q: The issue asks for generated unit tests of each kind, but the generated unit-testing skill (Rule 1) and
  constitution IV allow unit tests only for domain logic and `pkg/` helpers, and only the UUID kind is reachable
  through a generated route. How is that resolved? → A: The kinds move to a framework-free `pkg/` package (their
  parse rules and rule texts), unit-tested under the existing `pkg/` rule; the entrypoint path-variable package
  wraps a kind with a name and the middleware (user).
- Resolved as a consequence of that decision: the entrypoint wrapper (detailed refusal, route-specific refusal, typed
  read, panic on an unvalidated read) gets no unit test — entrypoint code is covered by BDD only. The detailed
  refusal is proven at runtime by each generated repository's item BDD scenarios (invalid id → 400); the
  route-specific refusal and the unvalidated-read panic, which no generated route exercises, are locked by
  initializr's content assertions on the generated source and by the compiler.
- Resolved from the `pkg/` rules: the kinds package exposes a generic interface (`Kind[T]` with `Parse` and `Rule`)
  backed by an unexported implementation (Rule 4), imports nothing from `internal/` or other `pkg/` packages
  (Rules 2–3), and is named `varkind` because the same kinds also serve the skill-only query and form values.
  Adding a kind is one value in that package.

### Out of scope

- Migrating existing generated services (generated repositories are fire-and-forget).
- Changing the domain/application id type (stays a string).
- A shipped static check for the review findings.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Declare a path variable once and read it typed (Priority: P1)

A developer adding a route to a generated API declares the path variable once, with its kind and name. The route
validates it with that declaration and reads it back with the same declaration, getting a typed value (for example a
UUID) with no type assertion.

**Why this priority**: This is the defect the issue exists to remove: a reader that guesses the type and panics at
runtime when the declaration changes.

**Independent Test**: Generate a default repository; the item routes declare `id` once as a UUID variable, validate
and read it through that declaration, and the generated repository builds, passes its own BDD suite (invalid id →
400 naming `id` and the UUID rule; valid id → 200/204/404 as before) and contains no bare path-variable assertion.

**Acceptance Scenarios**:

1. **Given** a default generated repository, **When** a client calls `GET /v1/items/not-a-uuid`, **Then** the
   response is 400 with the route's error code, message `invalid path variable id` and details
   `{attribute: "id", messages: ["must be a valid UUID"]}` — unchanged from today.
2. **Given** a default generated repository, **When** a client calls `GET /v1/items/<existing uuid>`, **Then** the
   item is returned as today.
3. **Given** a route that reads its variable through the declaration, **When** the developer changes the
   declaration's kind (UUID → positive integer), **Then** every reader that relied on the old type fails to compile.
4. **Given** a route that reads a declared variable without validating it, **When** that route is called, **Then**
   the read panics with a message naming the variable; the server's recover middleware turns it into a 500 on the
   route's first call, so that route's own BDD scenario fails (a programming error, never a silent wrong value).

---

### User Story 2 - Add a new kind as one value (Priority: P2)

A developer whose service needs another kind of path variable (a slug, a date) adds one kind value: a parse function
and the rule shown in the 400. No enum, no `if` chain, no second place to keep in sync.

**Why this priority**: Removes the silent "new enum value validates nothing" failure mode.

**Independent Test**: The generated kinds package (`pkg/varkind`) ships four kinds, each a single value; the
generated repository's `pkg/` unit tests exercise every kind's edge inputs and pass under the repository's own
`make validate`.

**Acceptance Scenarios**:

1. **Given** the positive-integer kind, **When** it reads `0`, `-1`, `abc`, ` 5`, `+5`, `18446744073709551616`
   (overflow) or an empty value, **Then** each is refused with the rule `must be a positive integer`; `42` is
   accepted as the number 42.
2. **Given** the non-negative-integer kind, **When** it reads `0`, **Then** it is accepted as 0; `-1`, `abc`, ` 5`,
   `+5`, overflow and empty are refused with `must be a non-negative integer`.
3. **Given** the UUID kind, **When** it reads a valid UUID, **Then** it is accepted as that UUID; an invalid one is
   refused with `must be a valid UUID`.
4. **Given** the text kind, **When** it reads an empty value, **Then** it is refused with `must not be empty`; any
   non-empty value is accepted unchanged.

---

### User Story 3 - A route-specific refusal (Priority: P2)

A route whose contract returns its own refusal (for example a fixed message ported from another service) validates
the variable with that error instead of the detailed 400, and still reads the typed value through the same
declaration.

**Why this priority**: Without it, services keep a second validator for fixed-message routes — one of the three
competing ways the issue describes.

**Independent Test**: The generated path-variable source contains the route-specific validation that returns the
given error unchanged and shares the parse-and-store step with the detailed one (initializr content assertions);
the generated repository compiles and passes `make validate`.

**Acceptance Scenarios** (verified by source assertions and the compiler, not at runtime — see Clarifications):

1. **Given** a variable validated with a route-specific error, **When** the value breaks the kind's rule, **Then**
   the middleware returns exactly that error and does not continue the chain.
2. **Given** the same route, **When** the value is valid, **Then** the chain continues and the handler reads the
   typed value.

---

### User Story 4 - Skills teach only the new pattern (Priority: P1)

An AI agent writing a route in a generated repository (or working in initializr itself) follows the skills. The
skills teach declare → validate → read typed, how to pick a kind by contract, how to add a kind, and they list the
old pattern's shapes as review findings, so a route written from them never brings the old pattern back.

**Why this priority**: Until the skills change, every route written from them reintroduces the defect.

**Independent Test**: `grep -rE 'vartype|VarType|PathValidator' templates/go/claude .claude` finds nothing; the
skills' route examples match the generated templates; the skill-drift scenarios pass.

**Acceptance Scenarios**:

1. **Given** the generated and initializr skills, **When** searched for the old enum, validator and getter names,
   **Then** nothing is found.
2. **Given** the rest-router skill (fiber and gin variants), **When** read, **Then** it shows the declaration,
   `Validate(code)`, `ValidateWith(refusal)` and `Get(ctx)`, the kind-by-contract guidance, the "new kind is one
   value" rule and the review findings.
3. **Given** the dependency-injection skill, **When** read, **Then** it states that path variables need no getter
   and no injected validator, and its examples carry no path-validator getter.

### Edge Cases

- A value with a leading/trailing space, a `+` sign or leading `-` is refused by both integer kinds; leading zeros
  (`007`) are accepted as their numeric value (decimal parse).
- A value above the largest unsigned 64-bit integer is refused (overflow), not wrapped.
- The UUID kind accepts exactly what the UUID library's parse accepts today (canonical, braced and `urn:uuid:`
  forms), so no existing caller is newly refused.
- A variable read on a route that never validated it panics with the variable's name; the panic is recovered by
  the server's existing recover middleware (fiber `recover.New()`, gin `gin.RecoveryWithWriter`) like any other
  panic (500), so the route's own BDD scenario fails on its first call.
- Two variables with the same name declared with different kinds on one route are not supported; one name is
  declared once per route.
- A variable validated on a route whose path does not declare that parameter reads an empty value, which every
  shipped kind refuses, so every request to that route gets the refusal (a visible programming error, never a
  silent default).
- A route-specific refusal built with a nil error panics at route registration (FR-004), so the service fails at
  startup instead of answering with an empty response.
- The validated value is stored under a key private to the path-variable package, so it cannot collide with the
  payload validator's or context middleware's stored values, and nothing outside the package can read it untyped.
- Generated repositories without the `s3` block have no attachment routes; the item routes still use the
  declaration. Both server options (fiber, gin) produce the same behaviour.

## Requirements *(mandatory)*

### Functional Requirements

**Generated kinds and path-variable packages (api block)**

- **FR-001**: The api block MUST generate a framework-free kinds package (`pkg/varkind`) exposing a generic kind
  (parse text into a typed value; the rule text shown when a value breaks it), and a path-variable package in the
  entrypoint layer (`internal/integration/entrypoint/pathvar`) exposing a generic variable (a name plus a kind),
  created by one constructor taking the kind and the name.
- **FR-002**: The kinds package MUST ship exactly four kinds: positive integer (unsigned 64-bit, rejects 0; rule
  `must be a positive integer`), non-negative integer (unsigned 64-bit, accepts 0; rule
  `must be a non-negative integer`), UUID (rule `must be a valid UUID`) and text (non-empty string; rule
  `must not be empty`).
- **FR-003**: A variable MUST provide a detailed validation middleware taking an error code: on a value that breaks
  the rule it returns a 400 with message `invalid path variable <name>`, the given code and details
  `{attribute: <name>, messages: [<rule>]}`; on a valid value it stores the parsed typed value and continues.
- **FR-004**: A variable MUST provide a route-specific validation middleware taking an error value: on a value that
  breaks the rule it returns exactly that error; on a valid value it behaves as FR-003. A nil error is a programming
  error (it would end the chain without a response): building the middleware with a nil refusal MUST panic with a
  message naming the variable, at route registration, before any request is served.
- **FR-005**: A variable MUST provide a typed read that returns the parsed value with no assertion at the call site;
  reading a variable whose validation middleware did not run on the request MUST panic with a message naming the
  variable.
- **FR-006**: The parsed value MUST be stored under a key private to the package.
- **FR-007**: The kinds package MUST import only the standard library and the UUID library (no `internal/`, no other
  `pkg/`); the path-variable package MUST depend only on the integration adapter (middleware types), the kinds
  package and the `errs` package — nothing to inject, no dependency getter.

**Generated routes and controllers**

- **FR-008**: The item routes (public and internal) and, when the `s3` block is selected, the item-attachment routes
  MUST declare the item id once as a UUID variable, validate it with the detailed middleware and their existing
  error codes (`ITM-02400`, `ITM-03400`, `ITM-05400`, `ITM-06400`, `ATT-05400`, `ATT-07400`, `ATT-09400`), and read
  it through the declaration.
- **FR-009**: Controllers that take the item id (item get/update/delete; attachment request-upload/confirm/download)
  and their controller adapter interfaces MUST take the typed UUID; controllers convert it to the string id the
  application services take. No controller parses a path string.
- **FR-010**: The route constructors and the server wiring (fiber and gin) MUST no longer receive a path validator.
- **FR-011**: The old enum type, its value package, the path-validator adapter interface, the path-validator
  middleware and its dependency getter MUST no longer be generated.
- **FR-012**: The HTTP behaviour of every existing route (status codes, error codes, messages, details) MUST be
  unchanged.

**Generated tests**

- **FR-013**: The api block MUST generate `pkg/` unit tests for the kinds package covering, per kind: positive
  integer — `0`, `-1`, `abc`, ` 5`, `+5`, overflow, empty refused and a valid value parsed; non-negative integer —
  `0` accepted plus the same refusals; UUID — valid and invalid; text — empty and valid; and each kind's rule text.
  The entrypoint path-variable package gets no unit test (entrypoint code is BDD-covered; see Clarifications).

**Skills**

- **FR-014**: The generated skills (fiber and gin `rest-router.md`, `controllers.md`, core `architecture.md`, core
  `dependency-injection.md`) and initializr's own `.claude/skills` copies (`rest-router.md`, `controllers.md`,
  `architecture.md`, `dependency-injection.md`) MUST teach: declare a variable with its kind; validate with
  `Validate(code)` or `ValidateWith(refusal)`; read with `Get(ctx)`; a new kind is one value in `pkg/varkind` (parse
  func + rule), no enum and no `if` chain; pick the kind by contract (positive integer for ids that can never be 0, non-negative
  integer when callers may send 0 and expect it to reach the lookup, UUID and other kinds as needed; a ported route
  keeps the kind its original parsed).
- **FR-015**: The skills MUST list as review findings: a raw stored-value assertion for a path variable; reading the
  raw path parameter outside the path-variable package and the context adapter; a controller that parses a path
  string; a typed read of a variable the route never validated. The refactor loop MUST flag the same four shapes:
  a "Path variables" item in Step 5 (cross-layer pass) of the generated `refactor-diff` command
  (`templates/go/claude/commands/refactor-diff.md.tmpl`) and of initializr's own `.claude/commands/refactor-diff.md`.
- **FR-015a**: The rest-router skills (fiber and gin) MUST describe query and form values with the same typed
  pattern — declared once with a kind from the kinds package (plus a fallback), validated with `Validate(code)` /
  `ValidateWith(refusal)` and read typed with `Get(ctx)`; a missing or empty value yields the fallback, a present
  value that breaks the rule is refused — marked as add-when-needed (not generated); the enum value list and its
  switch-based conversion are removed.
- **FR-016**: The dependency-injection skill MUST state that path variables need no getter and no injected
  validator, and its examples MUST carry no path-validator getter.
- **FR-016a**: The unit-testing and architecture skills MUST show the kinds package and its unit test as an ordinary
  `pkg/` package and test (no new exception to the unit-test scope).
- **FR-017**: No file under `templates/go/claude` or `.claude` may mention the old enum, its value package or the
  path-validator interface; the synced skills MUST stay identical to their template sources.

**Golden output**

- **FR-018**: The default golden files MUST be regenerated to the new default output.

### Key Entities

- **Kind** (`pkg/varkind`): a named way to read a request variable — the parse from text to a typed value and the
  one-line rule shown when the text breaks it.
- **Variable**: a path variable's name bound to one kind; it validates (detailed or route-specific refusal) and reads
  the typed value.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a default generated repository, zero route handlers read a path variable through a type assertion
  (0 matches for a path-variable stored-value assertion in `internal/integration/entrypoint/route/`).
- **SC-002**: Changing a variable's kind in a generated repository turns every mismatched reader into a compile
  error (0 runtime panics from a type mismatch possible).
- **SC-003**: Adding a kind touches exactly one place (one value in the kinds package).
- **SC-004**: `grep -rE 'vartype|VarType|PathValidator' templates/go/claude .claude` returns 0 matches.
- **SC-005**: Every gated combination (fiber and gin, with and without `s3`) generates, builds, passes `make
  validate` and its own BDD and unit tests, with every existing route's error responses unchanged.

## Assumptions

- The generated domain and application layers keep string item ids; this feature changes only the entrypoint and
  its wiring (and the controller signatures that receive the id).
- The UUID library already in every api-block lockfile is reused; no new dependency is added.
- The server's existing recover middleware (fiber and gin) already turns a handler panic into a 500; no change there.
- Generated repositories are fire-and-forget: existing generated services are not migrated by initializr (the
  campaign-deliverables-api reference migration is done by hand in that repository).
