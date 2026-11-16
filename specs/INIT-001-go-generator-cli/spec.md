# Feature Specification: Go project generator CLI with selectable blocks

**Feature Branch**: `init-001`

**Created**: 2026-11-16

**Status**: Draft

**Input**: GitHub issue #1 — "INIT-001 Go project generator CLI with selectable blocks". Research and decisions:
`docs/research/001-foundations.md`.

## Clarifications

### Session 2026-11-16

- Q: Should generated repos include a container setup for running against real dependencies locally? → A: Yes — a
  compose file with only the selected dependencies (Postgres, Redis, an SQS emulator) and a make target to start
  them; the test suite never needs it.
- Q: How does the generated service manage its database schema with `postgres` selected? → A: Versioned SQL
  migrations (numbered up/down files) applied on startup and by a make target; the BDD in-memory database is still
  built from the models.
- Q: Should generated repos include a CI workflow? → A: No CI.
- Q: With no CI, how does the generated `/implement-task` end? → A: It opens a pull request and stops; it never
  merges.
- Q: Should the generated REST API be protected by authentication? → A: Yes — JWT bearer validation against a
  configurable JWKS URL, with per-route scopes; the health check stays public.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Generate a Go REST service with chosen integrations (Priority: P1)

A developer (or an AI agent acting for them) runs one command, naming the project, its module path, the REST API
entrypoint and any combination of integrations (Postgres, Redis, SQS publishing, outbound HTTP client). A new folder
appears on disk containing a complete Go service that builds, passes its own test suite and validation pipeline
straight away, and includes a health check and an example CRUD resource whose flow uses every integration chosen.

**Why this priority**: This is the product. Without a working generated repository nothing else has value.

**Independent Test**: Run the generate command for one combination of blocks into an empty temporary folder, then run
the generated repository's own build, test and validation commands; all succeed with no manual edits.

**Acceptance Scenarios**:

1. **Given** an empty target folder, **When** the user generates a Go project with the API entrypoint and no
   integrations, **Then** the folder contains a buildable service whose health check and CRUD example pass their
   end-to-end scenarios, with the example resource stored in-process (no external store).
2. **Given** an empty target folder, **When** the user generates a Go project with the API entrypoint and all four
   integrations, **Then** creating an example resource persists it in the database, caches it, publishes a
   "created" event and calls the outbound API, and the generated BDD suite asserts each of those effects against
   that integration's fake.
3. **Given** a generated project with only some integrations selected, **When** the user inspects it, **Then** no
   code, configuration, dependency, test, fake or skill belonging to an unselected integration is present.
4. **Given** any supported combination of blocks, **When** the generated repository's validation pipeline runs,
   **Then** it passes (formatting/imports, static checks, dead code, tests, coverage threshold).
5. **Given** a generated project, **When** a CRUD endpoint is called without a token, with an invalid/expired
   token, or with a valid token lacking the route's scope, **Then** it is rejected (401 / 403) and the BDD suite
   asserts each case; the health check answers without a token.

---

### User Story 2 - Drive the tool non-interactively as an AI agent (Priority: P1)

An AI agent discovers what can be generated, previews the result, generates it, and understands success or failure
purely from machine-readable output, without ever being prompted.

**Why this priority**: The tool's primary audience includes agents; a tool that blocks on a prompt or emits only
human prose is unusable for them.

**Independent Test**: From a non-interactive shell, list the catalog as JSON, run a dry run as JSON, run a real
generation as JSON, and trigger each error class; every response parses and carries the expected fields and exit
code.

**Acceptance Scenarios**:

1. **Given** the tool is installed, **When** the agent requests the catalog in JSON, **Then** it receives every
   language and block with its id, kind (entrypoint / integration), description, status (available / planned) and
   the options each accepts.
2. **Given** valid inputs, **When** the agent runs a dry run, **Then** it receives the full list of files that
   would be created and nothing is written to disk.
3. **Given** valid inputs and an empty target, **When** the agent generates with JSON output, **Then** it receives
   the target path, the selected blocks and the created file list, and the exit code is 0.
4. **Given** an invalid input (unknown block, planned-but-unavailable block, missing required flag, malformed
   module path, non-empty target), **When** the agent runs the command, **Then** it receives a structured error
   (code, message, offending field) and a non-zero exit code specific to the error class, and nothing is written.
5. **Given** a non-empty target folder, **When** the agent passes the force option, **Then** generation proceeds
   and the result lists which existing files were overwritten.

---

### User Story 3 - Start an AI session in the generated repo and be guided correctly (Priority: P2)

A person who may not know how to code opens the generated repository, starts an AI coding session and asks for a
change in plain English. The session finds a `CLAUDE.md` that describes this specific repository (its blocks,
layout, commands) and routes it to the right task-flow commands and skills, so the change is made following the
architecture and BDD-first rules.

**Why this priority**: This is the differentiator over a plain template, but it builds on Story 1's output.

**Independent Test**: Generate a project with a subset of blocks and inspect its AI workspace: the `CLAUDE.md` names
exactly the selected blocks, every skill and command it references exists in the repo, no skill for an unselected
block is present, and Spec Kit is initialized.

**Acceptance Scenarios**:

1. **Given** a generated project, **When** the AI workspace is inspected, **Then** it contains the Go core skills,
   the skills of the selected blocks only, the task-flow commands (`/research-task`, `/spec-task`,
   `/create-tests`, `/implement-task`, `/refactor-diff`), the Spec Kit setup and a `CLAUDE.md`.
2. **Given** a generated project, **When** its `CLAUDE.md` is read, **Then** it states the project name, module
   path, selected blocks, repository layout, how to build/test/validate, the block-based skill loading rule with a
   table listing only skills present in the repo, and the task flow.
3. **Given** a generated project, **When** its `README.md` is read, **Then** a human learns what the service is,
   which blocks it uses, how to configure, run, test and validate it, and how to work with it through an AI session.

---

### User Story 4 - Maintain generators and skills from one source (Priority: P3)

A maintainer of initializr changes a Go skill or a template and gets an immediate signal if any supported block
combination stops producing a green repository, and the Go skills used by initializr's own repository never drift
from the ones shipped to generated repositories.

**Why this priority**: Protects the quality guarantee over time; not needed for the first generation to work.

**Independent Test**: Break one template file, run initializr's own test suite and see the generate → build → test
gate fail for the affected combinations; edit one skill in one location only and see the drift check fail.

**Acceptance Scenarios**:

1. **Given** the generator test gate, **When** it runs, **Then** it generates every supported combination in the
   test matrix and runs each generated repository's validation, failing on the first combination that is not green.
2. **Given** the Go skill set exists in both initializr's own AI workspace and the Go generator, **When** the two
   copies differ, **Then** initializr's own validation fails and names the differing files.

---

### Edge Cases

- Target folder exists and is empty → generation proceeds; target exists and contains only hidden OS files
  (e.g. `.DS_Store`) → treated as non-empty (no special casing).
- Target path does not exist → it is created, including missing parent folders.
- Target path is a file, or not writable → structured error, non-zero exit, nothing written.
- The same integration given twice → treated once. Block ids are case-insensitive.
- A block marked "planned" in the catalog is requested → error naming the block and stating it is not available yet.
- No entrypoint given → the default `api` is used (the only available entrypoint).
- Project name with characters not allowed in a folder/service name, or a module path that is not a valid Go module
  path → validation error before anything is written.
- Generation fails halfway (e.g. disk full) → files written by this run are removed so the target is left as it was
  found; the error reports the cause.
- Dry run combined with force → still writes nothing; the listing marks files that would be overwritten.

## Requirements *(mandatory)*

### Functional Requirements

**Command surface**

- **FR-001**: The tool MUST provide a command that lists the catalog of languages and blocks, in human-readable form
  by default and as JSON on request.
- **FR-002**: The catalog MUST include, per block: id, kind (entrypoint or integration), language, short
  description, status (`available` or `planned`), and the options it accepts. In this version Go is the only
  language; `api` is the only available entrypoint; `postgres`, `redis`, `sqs` and `http-client` are the available
  integrations; consumer (Kafka, SQS), gRPC, CLI and serverless entrypoints are listed as `planned`.
- **FR-003**: The tool MUST provide a generate command taking: language (`go`), project name, module path, target
  directory (default: a folder named after the project in the current directory), entrypoint (default `api`), and a
  list of integrations (default: none).
- **FR-004**: The generate command MUST support a dry-run mode that reports every file it would create (and which
  would be overwritten) without writing anything.
- **FR-005**: Every command MUST support JSON output with a stable, versioned schema; errors in JSON mode MUST be a
  JSON object on the error stream with an error code, message and the offending field when applicable.
- **FR-006**: The tool MUST never prompt for input. Missing required input is an error that names every missing
  field.
- **FR-007**: The tool MUST use distinct non-zero exit codes per error class: invalid input, target conflict
  (non-empty target without force), filesystem failure, internal error.
- **FR-008**: The tool MUST refuse to generate into a non-empty target unless the force option is given; with force
  it overwrites only files it generates and leaves other existing files untouched.
- **FR-009**: If generation fails after writing has started, the tool MUST remove the files and folders it created
  in that run and restore nothing else (it never deletes pre-existing files).
- **FR-010**: The tool MUST report its own version.

**Generated repository — code**

- **FR-011**: The generated repository MUST follow the custom Clean Architecture defined by the Go skill set
  (domain, application, integration, infrastructure layers; reusable helpers in a separate package area), with
  every file placed where the skills require.
- **FR-012**: It MUST expose a health check endpoint (liveness only — it does not probe dependencies) and an example
  CRUD resource (create, read one, list, update, delete) through the REST entrypoint. List returns all items, newest
  first, without pagination in v1.
- **FR-012a**: The CRUD endpoints MUST require a JWT bearer token validated against a JSON Web Key Set fetched from a
  configurable URL; read routes require an `items:read` scope and write routes an `items:write` scope. Missing or
  invalid tokens are rejected with 401, insufficient scope with 403. The health check is public.
  Token rules: asymmetric signatures only (RS256, ES256 — `none` and HMAC algorithms rejected); `exp` and `nbf`
  enforced with 30 s clock skew; `iss` and `aud` validated when `JWT_ISSUER` / `JWT_AUDIENCE` are configured;
  scopes read from the space-delimited `scope` claim. Keys are cached for 10 minutes and refetched once when a token
  carries an unknown `kid`; if no key set can be loaded the request fails with 503. The `Authorization` header and
  token values are never logged.
- **FR-013**: With `postgres` selected, the example resource MUST be persisted in the database, and its schema MUST
  be managed by versioned SQL migrations (numbered up and down files) applied on service startup and by a make
  target. Without it, the
  example resource MUST be held in an in-process store behind the same application contract.
- **FR-014**: With `redis` selected, reads of the example resource MUST be served through a cache that is filled on
  read and invalidated on update and delete. Cache failures are non-fatal: they are logged and the request is served
  from the store.
- **FR-015**: With `sqs` selected, creating, updating and deleting the example resource MUST publish a corresponding
  event message. If publishing fails after the change is stored, the request fails with 500 and an error code, the
  change stays stored (no distributed transaction in v1), and the README names the outbox pattern as the upgrade
  path.
- **FR-016**: With `http-client` selected, creating the example resource MUST call an outbound HTTP API (an
  enrichment/notification call configured by URL) and handle its failure with a defined error response.
- **FR-017**: The generated repository MUST contain no code, configuration, dependency, test, fake, documentation or
  skill belonging to an unselected block.
- **FR-018**: All runtime configuration (ports, connection strings, queue URL, outbound URL) MUST come from
  environment-based properties with documented defaults for local development; no secrets are written into the
  generated files.
- **FR-018a**: For each selected integration that has a local runtime (Postgres, Redis, SQS via an emulator), the
  generated repository MUST include a compose file defining exactly those services and a make target to start and
  stop them. With no such integration selected, no compose file is generated. The test suite MUST NOT depend on it.
- **FR-018b**: The generated repository MUST NOT contain a CI workflow.

**Generated repository — tests and validation**

- **FR-019**: The generated repository MUST contain a BDD integration suite whose scenarios enter through the REST
  entrypoint and cover: the health check; every CRUD operation including not-found and validation-error cases; and,
  authentication (401 / 403 / public health check); and, per selected integration, an assertion of its effect (row stored, cache hit/invalidation, message published,
  outbound call made and outbound failure handled).
- **FR-020**: In the BDD suite, each selected integration MUST be replaced only at the outermost boundary by its own
  in-process fake (in-memory database for Postgres, in-process Redis, SQS fake, local HTTP server for the outbound
  API and for the JSON Web Key Set, with test tokens signed by a key the suite controls); persistence, services, use cases and controllers MUST NOT be faked.
- **FR-021**: The generated repository MUST contain a unit test area covering domain logic and reusable helper
  packages, with at least one passing example of each.
- **FR-022**: The generated repository MUST contain a Makefile with the validation pipeline described by the Go
  `makefile` skill, and `make validate` MUST pass immediately after generation for every supported block
  combination.

**Generated repository — AI workspace and docs**

- **FR-023**: The generated repository MUST contain the Go core skills plus exactly the skills of the selected
  blocks.
- **FR-024**: It MUST contain the task-flow commands (`/research-task`, `/spec-task`, `/create-tests`,
  `/implement-task`, `/refactor-diff`) adapted to the generated project (its repository slug and issue-id prefix,
  derived from the project name). Because generated repositories have no CI, the generated `/implement-task` MUST end
  by opening a pull request and stopping — it never merges, and its gate before the pull request is a green local
  `make validate` and BDD run.
- **FR-025**: It MUST contain an initialized Spec Kit setup (templates, scripts, `speckit-*` skills) with an empty
  `specs/` folder.
- **FR-026**: It MUST contain a `CLAUDE.md` rendered for that repository as described in User Story 3, scenario 2.
- **FR-027**: It MUST contain a `README.md` for humans as described in User Story 3, scenario 3.

**initializr's own repository**

- **FR-028**: Skills and commands MUST be organized per language (a Go set now; other languages add their own) with
  language-neutral parts (Spec Kit, issue-flow guidance) kept once and shared.
- **FR-029**: initializr's own repository MUST use the Go skill set from the same single source shipped to generated
  repositories, and its validation MUST fail when the two differ.
- **FR-030**: initializr's own test suite MUST include a generate → build → test gate. All 16 combinations of the
  four integrations on the `api` entrypoint are supported. `make validate` runs the 6-combination gate (API alone,
  API with each integration alone, API with all integrations); `make gate-full` runs all 16 and MUST pass before a
  release and before this feature is merged.
- **FR-031**: The tool MUST be a single self-contained binary that needs no container runtime and no network access
  to generate a repository (templates and skills are embedded). Building/testing the generated repository may
  download its Go dependencies.
- **FR-032**: The Go skill set MUST gain a rule describing unit tests (scope: domain logic and helper packages,
  location, style) so the BDD-only rule no longer contradicts the generated unit test area.

### Key Entities

- **Language**: a generator family (`go` now). Owns a core skeleton, a core skill set, command set and the blocks it
  supports.
- **Block**: a selectable unit of a language — an entrypoint or an integration. Has id, kind, status, description,
  options, the files it contributes, the dependencies it adds, the skills it brings and the test fakes it needs.
- **Catalog**: the list of languages and blocks with their status; the single source the CLI (and later an MCP
  server) reads.
- **Generation request**: language, project name, module path, target directory, entrypoint, integrations, dry-run,
  force, output format.
- **Generation result**: target path, selected blocks, files created/overwritten, or a structured error.
- **Generated repository**: the output — code skeleton, tests, Makefile, AI workspace, docs.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of supported block combinations in the test matrix produce a repository whose own validation
  passes on the first run, with zero manual edits.
- **SC-002**: Generating a repository takes under 2 seconds on a typical developer laptop (excluding the generated
  repository's own dependency download and tests).
- **SC-003**: An AI agent with no prior knowledge can go from "what can you generate?" to a generated repository
  using only the tool's JSON output, with zero prompts and zero parsing of human prose.
- **SC-004**: 0 files belonging to unselected blocks appear in any generated repository (verified across the whole
  test matrix).
- **SC-005**: Every skill and command referenced from a generated `CLAUDE.md` exists in that repository (0 dangling
  references across the test matrix).
- **SC-006**: A drift between initializr's own Go skills and the shipped Go skills is detected by validation 100% of
  the time.

## Assumptions

- Users have Go installed to build and run the *generated* repository; initializr itself is a standalone binary.
- Running the generated service locally against real dependencies needs a container runtime on the user's machine
  (only for the optional compose file); initializr itself and the generated test suite need none.
- The JWT issuer is outside the generated service: it only validates tokens. Issuing tokens is the user's identity
  provider's job; the README explains how to point the JWKS URL at it.
- The example resource is a generic, fixed-name resource ("item"), the same in every generated repository, easy to
  study and to delete; naming it from user input is out of scope.
- The issue-id prefix for a generated repository is derived from the project name (uppercased, letters only,
  truncated) and documented in its `CLAUDE.md`; users can change it by editing that file.
- "Validation pipeline" for the immediate-pass guarantee means `make validate` (steps 1–7 of the makefile skill);
  mutation testing is a separate, slower target and not part of the guarantee.
- Distribution via Homebrew is a follow-up; this version must be installable with `go install` and runnable as a
  plain binary.
- Out of scope: git init, creating a remote repository, pushing, an MCP server, other languages, other entrypoints,
  interactive prompts, updating a previously generated repository when templates change.
