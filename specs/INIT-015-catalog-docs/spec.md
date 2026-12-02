# Feature Specification: Catalog, CLI, docs — replaceable clients, import boundaries, vendor neutrality

**Feature Branch**: `init-015`

**Created**: 2026-12-02

**Status**: Draft

**Input**: GitHub issue #11 (INIT-015 "Catalog, CLI, docs"), the last item of epic #4. Teams adopting a generated
repository must see every block in the catalog, preview any combination, know exactly how to replace any external
client by editing only the infrastructure construction code, and be protected by an automatic check that the inner
layers neither import unapproved third-party libraries nor break the dependency direction. Generated repositories
must contain no company, product or library-vendor names beyond the open-source modules the selection actually
imports (epic acceptance 4), and a seam test proves a client can be swapped by touching only the infrastructure
(epic acceptance 3). Depends on INIT-014 (#10, otel) being merged before implementation.

## Clarifications

### Session 2026-12-02

Owner (epic supervisor) decisions, taken during `/research-task`:

- Q: How far does vendor neutrality go? → A: Epic acceptance 4 is the bar: a term is allowed only when the selection
  imports that module. Core skills are rewritten neutral, vendor detail moves to block/option skills, Gin leaves the
  fiber rest-router skill; exemptions are a short explicit list (Spec Kit's generic Docker mention, Docker /
  docker-compose tooling in README, Makefile and compose).
- Q: Is the seam test (epic acceptance 3) in scope? → A: Yes, as a `@gate_full` scenario, one repo per server, with a
  database + broker + otel + jwt selection.
- Q: Import-boundary design? → A: Per-selection `import-allowlist.txt` (`<layer> <module-prefix>`) plus
  `make check-imports` in `make validate`, including the internal-direction rules; the new skill points at the
  allowlist as the conscious extension point.
- Q: Generated CLAUDE.md fixes and the text-catalog REQUIRES column? → A: In scope.

Settled from the code (no question needed):

- Q: Which selections does the vendor scan cover? → A: Generation alone is enough (no build), so it runs in the fast
  suite over: default, `--auth none`, `--server gin`, each available integration alone (postgres, mysql, redis, sqs,
  http-client, rabbitmq, otel), `--entrypoint api,worker --with rabbitmq`, and one selection with everything.
- Q: Which seam selection and which replacements? → A: `--with postgres,rabbitmq,otel` (jwt default), generated with
  `--git` so there is a baseline commit, once per server. Replacements are whole files copied from
  `test/integration/testdata/seam/<server>/`: the primary database getter (different connection/pool configuration),
  the broker connection and publisher getters (alternative construction of the same port types), the tracer provider
  getter (a no-op provider), and `GetApp`'s authenticated-group middleware list (an extra header-check middleware in
  a new `internal/infra/server/middleware/` file, which rejects only requests that carry a dedicated block header, so
  the suite stays green). The confinement check runs on `git status --porcelain` (so new files count) excluding the
  three paths and must be empty, while the unfiltered status must be non-empty; `go.mod` must not change (the
  alternatives use only modules the repo already requires).
- Q: How does the BDD suite of a generated repo reach a replaced getter? → A: The suite injects fakes through the
  `Set…` hooks (`SetMainDb`, `SetRabbitmqItemEventsPublisher`, `SetItemCommandsConsumer`, the tracer setter) and
  builds the app through `GetApp`; the replaced bodies must compile, keep their signatures and keep the hooks, and
  the middleware replacement is exercised by every HTTP scenario.
- Q: Where does the vendor fixture live? → A: `test/integration/testdata/vendor_terms.json` (initializr test data,
  never shipped).

## User Scenarios & Testing *(mandatory)*

The "users" are (a) humans and agents choosing what to generate with initializr, and (b) the teams that adopt a
generated repository and later replace how one of its external clients is built with their own platform library.

### User Story 1 - A team replaces a client by editing only the infrastructure (Priority: P1)

A team adopting a generated repository wants to build its database connection, broker connection, tracer provider or
authenticated-route middleware with its own platform library. The repository ships a skill that tells them, for each
kind of client it actually contains, the single function to edit, the type it must keep returning, the test hook that
must keep working, and the rule that only the infrastructure construction code may import the replacement library.
When they make the swap, nothing outside the infrastructure construction folders changes and the repository's own
BDD suite stays green.

**Why this priority**: It is the goal of the whole epic; acceptance 3 is proven here.

**Independent Test**: For one repository per HTTP server (fiber, gin) generated with a database, a broker, telemetry and
JWT auth, replace the bodies of the database getter, the broker getters, the tracer setup and the authenticated-group
middleware with alternative constructions; the list of changed files contains only paths under
`internal/infra/dependency/`, `internal/infra/server/` and `cmd/`, and the repository's BDD suite passes.

**Acceptance Scenarios**:

1. **Given** a generated repository, **When** I open `.claude/skills/replacing-a-client.md`, **Then** it has one section
   per client kind present in that repository (database instance(s), cache, broker, tracer, auth middleware, outbound
   HTTP client), each naming the getter/function file and symbol, the returned type, and the `Set…` test hook (for the
   authenticated-group middleware, which has no setter, the HTTP scenarios that exercise it).
2. **Given** a default repository (no integration blocks), **When** I read the skill, **Then** it lists only the kinds
   that repository has (authenticated-group middleware, token validation with jwt, outbound HTTP client) and
   mentions no unselected client.
3. **Given** the skill, **When** I read its rules, **Then** it states that nothing outside `internal/infra/dependency`,
   `internal/infra/server` and `cmd/` may import a replacement library, and points at `import-allowlist.txt` as the
   only conscious way to let an inner layer import a new module.
4. **Given** a generated repository per server with a database, a broker, telemetry and JWT auth, **When** the seam
   replacements are applied, **Then** the changed files are confined to the three infrastructure paths and `make bdd`
   stays green.

---

### User Story 2 - The quality gate rejects layer-boundary violations (Priority: P1)

A developer (or an agent) working in a generated repository adds an import that breaks the architecture — a
third-party library in the domain, an integration file reaching into the infrastructure, a helper package importing
another helper package. `make validate` fails and names the offending package and import. A team that really needs a
module in an inner layer adds it to one file, `import-allowlist.txt`, which makes that decision visible in review.

**Why this priority**: Without it the seam in story 1 erodes silently; it is the automatic protection the epic asks
for.

**Independent Test**: Generate a repository; `make check-imports` passes. Add a file that violates each rule;
`make check-imports` (and so `make validate`) fails naming the import. Add the module to the allowlist; it passes.

**Acceptance Scenarios**:

1. **Given** any generated repository from the gate combinations, **When** `make validate` runs, **Then** it runs
   `check-imports` and passes.
2. **Given** a generated repository, **When** a domain or application package imports a third-party module,
   **Then** `make check-imports` exits non-zero and prints the package and the import.
3. **Given** a generated repository, **When** an integration package imports a third-party module not in the
   allowlist, **Then** the check fails; **When** a line `integration <module-prefix>` is added to
   `import-allowlist.txt`, **Then** the check passes.
4. **Given** a generated repository, **When** a domain package imports the application layer, an application package
   imports the integration or infrastructure layer, an integration package imports infrastructure other than
   `internal/infra/properties`, or a `pkg/<x>` package imports `internal/` or another `pkg/<y>`, **Then** the check
   fails.
5. **Given** two selections, **When** I read their `import-allowlist.txt`, **Then** each lists only modules that
   repository's inner layers actually import (e.g. the JWT library only with `--auth jwt`, the ORM only with a
   database).

---

### User Story 3 - No vendor names leak into a generated repository (Priority: P1)

A team generates a repository and finds no company, product or library-vendor name in it except those of the
open-source modules its selection actually imports: a default repository never mentions caches, queues, databases or
cloud products it does not use; a fiber repository never mentions the other HTTP framework. The architecture skills
keep their meaning, written with neutral names (database client, cache, queue, broker, tracer); vendor-specific
guidance lives in the block and option skills that are only shipped with their block or option.

**Why this priority**: Epic acceptance 4 and the epic's neutrality constraint.

**Independent Test**: For each gate combination, scan every generated file (`go.mod`/`go.sum` excluded) for the terms of
a vendor-term fixture; a term may appear only when the block or option that imports it is selected, or in a path on
the fixture's short exemption list.

**Acceptance Scenarios**:

1. **Given** a default repository, **When** it is scanned, **Then** no cache, queue, broker, cloud, SQL-database, ORM,
   in-memory-substitute or other-framework vendor term appears.
2. **Given** a repository with `--with redis`, **When** it is scanned, **Then** cache vendor terms appear and every other
   unselected block's terms do not.
3. **Given** a `--server gin` repository, **When** it is scanned, **Then** the fiber framework name does not appear, and
   vice versa.
4. **Given** the exemption list, **When** I read it, **Then** it holds only: the upstream Spec Kit files' generic
   container-tool mention, and the container tooling (Docker / docker-compose) in README, Makefile and the compose
   file.

---

### User Story 4 - The catalog and dry run describe everything that can be generated (Priority: P2)

A human or agent runs `initializr catalog` (text or JSON) and sees every block with kind, status, options and what it
requires, and runs `new --dry-run` for any combination to see exactly the files a real run would create.

**Why this priority**: The JSON catalog and dry run already cover every block; only the text catalog's missing
REQUIRES column and the INIT-014 block remain.

**Independent Test**: `initializr catalog` shows a REQUIRES column with `api` for `worker`; the JSON catalog lists the
otel block; a dry run with every available block lists the same files a real run creates.

**Acceptance Scenarios**:

1. **Given** the text catalog, **When** I read the block table, **Then** its header is `ID KIND STATUS REQUIRES
   DESCRIPTION` and the worker row shows `api` in REQUIRES; blocks that require nothing show `-`.
2. **Given** the JSON catalog, **When** I read the blocks, **Then** `otel` is an available integration block.
3. **Given** a selection with every available block and both entrypoints, **When** I dry-run it and then run it for real,
   **Then** the created-file lists are identical and the dry run wrote nothing.

---

### User Story 5 - Generated docs and examples are accurate (Priority: P2)

A developer reads the generated `CLAUDE.md`, `README.md` and the example feature file and they match the generated
code; a user reads initializr's README and finds every block, option and flag.

**Why this priority**: Correctness of docs that agents follow literally.

**Independent Test**: Generate with `--auth none` and with rabbitmq and read `CLAUDE.md`; read the rendered
`items_crud.feature`; compare the golden output.

**Acceptance Scenarios**:

1. **Given** `--auth none`, **When** I read the generated `CLAUDE.md`, **Then** it does not claim JWT authentication; with
   `--auth jwt` it does.
2. **Given** `--with rabbitmq`, **When** I read the generated `CLAUDE.md`, **Then** the `make compose-up` row is present.
3. **Given** any repository, **When** I read the generated `CLAUDE.md`, **Then** it lists `replacing-a-client.md` and
   describes `make check-imports` as part of `make validate`.
4. **Given** any selection, **When** I read the rendered `items_crud.feature`, **Then** `Background:` is indented two
   spaces, its steps four, and a blank line separates the Background from the first scenario tag; the golden output
   is regenerated on purpose to pin this.
5. **Given** initializr's README, **When** I read it, **Then** it documents `--with` (every available integration,
   named instances `<block>:<name>`), `--entrypoint api,worker`, `--server`, `--auth`, `--db-schema`, the otel block,
   and the correct number of gate combinations.

---

### Edge Cases

- **Default repository**: `replacing-a-client.md` lists the authenticated-group middleware, token validation (jwt) and
  the HTTP client; with `--auth none` it lists only the middleware seam (the group stays even without auth) and the
  HTTP client.
- **Named database instances** (`mysql:a,mysql:b`): the skill lists one database section per instance getter.
- **Allowlist with a module used only by tests**: the check reads non-test imports only; test-only imports are not
  checked.
- **A vendor term that is also an English word or a Go identifier fragment** (e.g. "session" containing "ses"): the
  fixture matches whole words, case-sensitive per term, so substrings never count.
- **A module path in `go.mod` / `go.sum`**: excluded from the vendor scan — they are the imported modules themselves.
- **The vendor scan on initializr's own `.claude/skills/`**: out of scope (initializr itself is not generated output),
  but its synced copies follow from the templates so `@skill_drift` stays green.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The text catalog MUST show a REQUIRES column (comma-separated block ids, `-` when none) between STATUS
  and DESCRIPTION. The JSON catalog shape stays unchanged.
- **FR-002**: The catalog (both outputs) and the dry run MUST cover every block in `catalog.json`, including `otel` from
  INIT-014.
- **FR-003**: Every generated repository MUST contain `.claude/skills/replacing-a-client.md`, rendered for its
  selection, with one section per client kind present: each SQL database instance, the cache, the broker
  publisher/consumer construction, the queue client, the tracer provider, the authenticated-group middleware, token
  validation (jwt), and the outbound HTTP client. Each section names the file, the function, the returned type, and the test hook.
- **FR-004**: The skill MUST state the import rule (only `internal/infra/dependency`, `internal/infra/server`, `cmd/` may
  import a replacement library), point at `import-allowlist.txt` as the conscious extension point, and tell the
  reader to keep registering the client's closer in the lifecycle registry (INIT-013) where it applies.
- **FR-005**: Every generated repository MUST contain `import-allowlist.txt` at its root, one `<layer> <module-prefix>`
  per line (`#` comments and blank lines ignored; layer is `domain`, `application` or `integration`), listing only
  modules that the selection's inner layers import.
- **FR-006**: Every generated repository MUST have a `make check-imports` target, run by `make validate`, that fails
  (non-zero, naming package and import) on: a non-stdlib import outside the module that is not allowlisted for the
  importing layer in domain, application or integration; domain importing anything internal but domain; application
  importing internal integration or infra; integration importing internal infra other than
  `internal/infra/properties`; `pkg/<x>` importing `internal/` or another `pkg/<y>`. It needs no tool beyond the Go
  toolchain and a POSIX shell.
- **FR-007**: The core skills shipped to every repository MUST use neutral names for databases, caches, queues,
  brokers, cloud services, ORMs, in-memory substitutes and HTTP frameworks; vendor-specific guidance MUST live in the
  block or option skill shipped only with that block or option. The rules each skill states keep their meaning.
- **FR-008**: A vendor-term fixture MUST map every vendor term to the block(s)/option value(s) whose imports allow it,
  and hold a short explicit exemption list (path + term); a BDD scenario MUST prove, for the gate combinations, that no
  generated file (`go.mod`/`go.sum` excluded) contains an unallowed term.
- **FR-009**: The rendered `items_crud.feature` MUST indent `Background:` by two spaces and its steps by four, and
  keep a blank line before the first scenario tag, for every auth/http-client combination; the golden output MUST be
  regenerated to pin it.
- **FR-010**: The generated `CLAUDE.md` MUST describe authentication per `--auth`, include `make compose-up` for every
  block that ships compose services (incl. rabbitmq), list `replacing-a-client.md`, and mention `make check-imports`.
- **FR-011**: initializr's README MUST document every available block, option and flag and the correct gate counts.
- **FR-012**: A `@gate_full` seam scenario per server (fiber, gin) MUST generate a repository with a database, a broker,
  otel and jwt, replace the bodies of the database getter, the broker getters, the tracer provider getter and the
  authenticated-group middleware with alternative constructions, and prove that the changed files are confined to
  `internal/infra/dependency/**`, `internal/infra/server/**`, `cmd/**` and that `make bdd` passes.
- **FR-013**: Default output changes only where this spec says so (skills, CLAUDE.md, items_crud.feature, the new skill,
  the allowlist, the Makefile target); the golden is regenerated on purpose and the changed files are listed in the PR.

### Key Entities

- **Client kind**: database instance, cache, broker, queue, tracer provider, auth middleware, outbound HTTP client —
  each with exactly one construction function in the infrastructure layer.
- **Import allowlist**: per-repository list of `(layer, module prefix)` pairs the inner layers may import.
- **Vendor-term fixture**: `term → allowing blocks/options` plus exemptions `(path pattern, term)`; test data in
  initializr, not shipped.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 0 unallowed vendor terms across every gate combination's generated output.
- **SC-002**: The seam replacement changes 0 files outside the three infrastructure paths, on both servers, and the
  repository's BDD suite passes after it.
- **SC-003**: Each of the 5 boundary-violation kinds makes `make validate` fail; all gate combinations pass it.
- **SC-004**: A team can find the function to edit for any client kind in the generated repository from one skill file.
- **SC-005**: `make validate`, `make bdd` and `make gate-full` of initializr stay green.

## Assumptions

- INIT-014 (otel) merges first and provides `GetTracerProvider() trace.TracerProvider` / `SetTracerProvider` in
  `internal/infra/dependency/telemetry/tracer_provider.go`; this spec's tracer section and seam test use that shape.
- Vendor-name detection uses whole-word matching; English words or identifiers that merely contain a vendor substring
  do not count.
- The check-imports implementation reads `go list` output for non-test packages; it ignores `test/`.
- Docker / docker-compose are tooling, not imported vendors, and stay allowed in README, Makefile and compose files.
