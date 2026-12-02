# Feature Specification: MCP server over the same controllers

**Feature Branch**: `init-005`

**Created**: 2026-12-02

**Status**: Draft

**Input**: GitHub issue #15 — "INIT-005 MCP server over the same controllers": expose initializr to AI agents as an
MCP server. `initializr mcp` serves the Model Context Protocol over stdio; tools mirror the CLI (catalog listing and
project generation with every `new` input, incl. dry-run, force and the generic block-options map); results reuse
the CLI JSON envelope and error contract; no prompts; the entrypoint wires the existing controllers; BDD drives the
server over stdio; the README explains how to register it with Claude Code.

## Clarifications

### Session 2026-12-02

All five candidate questions were settled from the code and the issue; none needed the user.

- Q: What are the tools called? → A: `catalog` and `new`, the CLI command names. The issue says the tools "mirror the
  CLI", and the envelope's `command` field (`dto.NewSuccessEnvelope(command, …)`) then equals the tool name.
- Q: Does a missing `language` default to `go`? → A: No. `initializr new` without a language fails with `INIT-02400`
  on field `language` (checked against the built binary), and the tool behaves the same way.
- Q: Who rejects bad arguments, the protocol layer's schema validation or initializr? → A: initializr. Missing fields
  go to the shared controller validation (FR-008). Unknown or mistyped arguments get the CLI's unknown-flag code
  `INIT-05400` (`root_command.go` `asBaseError`) (FR-007). The SDK's own schema errors would not use the error
  contract.
- Q: Do concurrent tool calls need locking? → A: No. The controllers and services are stateless singletons. Two
  generations into the same directory are already handled by target inspection plus rollback, as for two CLI
  processes.
- Q: Tool annotations? → A: `catalog` is marked read-only. `new` keeps the protocol default (it may write, and with
  `force` it may overwrite).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - An agent discovers initializr's tools (Priority: P1)

An AI agent host (e.g. Claude Code) starts `initializr mcp` as a local stdio MCP server and asks which tools it
offers. It gets exactly the tools that mirror the CLI commands, each with a description and an input schema that
names every input the matching CLI command accepts, so the agent can call them without reading CLI help.

**Why this priority**: without discovery no other story works; it also proves the server starts, completes the
protocol handshake and speaks only protocol on stdout.

**Independent Test**: start the binary, complete the handshake, list the tools, close stdin; the server reports its
name and version, lists the tools and exits with code 0.

**Acceptance Scenarios**:

1. **Given** the server was started with `initializr mcp`, **When** the client completes the handshake, **Then** the
   server identifies itself as `initializr` with the same version `initializr version` prints.
2. **Given** a ready session, **When** the client lists the tools, **Then** exactly two tools are listed — `catalog`
   and `new` — each with a non-empty description.
3. **Given** a ready session, **When** the client inspects the `new` tool's input schema, **Then** it declares
   `language`, `name`, `module`, `dir`, `entrypoint`, `with` (list of strings), `options` (object of string values),
   `dryRun` and `force` (booleans), and marks none of them required (required-ness is enforced by the shared
   validation, see FR-008).
4. **Given** a ready session, **When** the client closes stdin, **Then** the server exits with code 0, and its stdout
   contained only protocol messages.

---

### User Story 2 - An agent lists the catalog (Priority: P1)

The agent calls the `catalog` tool and receives the same languages, blocks and block options as
`initializr catalog -o json`, in the same envelope.

**Why this priority**: the agent needs the catalog to choose blocks and option values before generating.

**Independent Test**: call `catalog` and compare the result with the CLI's JSON catalog.

**Acceptance Scenarios**:

1. **Given** a ready session, **When** the client calls `catalog` with no arguments, **Then** the result is not an
   error and its structured content is the envelope `{schemaVersion: "1", command: "catalog", result: {...}}` with
   the Go language, its 10 blocks and the `api` block's `auth` and `server` options.
2. **Given** the same call, **When** the client reads the result's text content, **Then** it is the same envelope
   serialised as JSON (clients that ignore structured content still get it).
3. **Given** the CLI's `catalog -o json` result and the tool's result, **When** they are compared, **Then** the
   `result` objects are equal.

---

### User Story 3 - An agent generates a project (Priority: P1)

The agent calls the `new` tool with the same inputs it would pass to `initializr new` and the project is generated
exactly as the CLI would generate it; the result is the CLI's `new` envelope.

**Why this priority**: generation is the product's purpose; this is the story that makes the server useful.

**Independent Test**: call `new` with `language`, `name`, `module` and `dir`; the target directory holds the generated
repository and the result lists what was created.

**Acceptance Scenarios**:

1. **Given** an empty workspace, **When** the client calls `new` with `language: go`, `name: orders`,
   `module: github.com/acme/orders` and an absolute `dir`, **Then** the result is the envelope
   `{schemaVersion: "1", command: "new", result: {...}}` with `targetDir` equal to that dir, `language: go`,
   `entrypoint: api` and the default options, and the files exist on disk.
2. **Given** the same inputs, **When** the CLI generates into another directory, **Then** both directories contain the
   same files with the same content (MCP and CLI produce identical output).
3. **Given** `with: ["postgres", "redis"]`, **When** `new` is called, **Then** the result lists both integrations and
   their files are generated.
4. **Given** `options: {"server": "gin", "auth": "none"}`, **When** `new` is called, **Then** the result's options are
   `server: gin`, `auth: none` and the generated repository uses gin and no JWT code.
5. **Given** `dryRun: true`, **When** `new` is called, **Then** the result has `dryRun: true`, lists the files that
   would be created, and nothing is written.
6. **Given** a non-empty target directory, **When** `new` is called with `force: true`, **Then** generation succeeds
   and pre-existing unrelated files stay unchanged.

---

### User Story 4 - An agent gets structured errors and self-corrects (Priority: P2)

When a call is invalid, the tool result is flagged as an error and carries the CLI's error envelope
`{schemaVersion, command, error: {code, class, message, field, details}}`, so the agent can see what to fix. The
server never prompts and never crashes on bad input; the session stays usable.

**Why this priority**: agents iterate on errors; an opaque or protocol-level failure stops them.

**Independent Test**: call `new` with missing or invalid inputs and assert the error envelope; then call `catalog` in
the same session and assert it still succeeds.

**Acceptance Scenarios**:

1. **Given** a call to `new` without `name` and `module`, **When** it runs, **Then** the result is an error whose
   envelope has `command: new`, `error.class: invalid_input` and two details (`name: required`,
   `module: required`), and nothing is written.
2. **Given** a call without `language`, **Then** the error is `invalid_input` on field `language`.
3. **Given** an invalid input the CLI rejects (planned block, unknown block, uppercase name, malformed module,
   unknown option value such as `options: {"server": "echo"}`), **Then** the error has the same `code`, `class` and
   `field` the CLI reports for the equivalent flags.
4. **Given** a non-empty target directory and no `force`, **Then** the error class is `target_conflict` and the
   directory stays unchanged.
5. **Given** an argument the tool does not declare (e.g. `colour`) or an argument of the wrong type (e.g. `with` as a
   string), **Then** the result is an `invalid_input` error envelope with code `INIT-05400` (the code the CLI uses
   for unknown flags), and nothing is written.
6. **Given** any failed call, **When** the client then calls `catalog`, **Then** it succeeds (the session survives).

---

### User Story 5 - A human registers the server with Claude Code (Priority: P3)

A developer reads the README and registers the server with one command.

**Why this priority**: documentation; no behaviour depends on it.

**Independent Test**: the README contains the registration command and the tool list.

**Acceptance Scenarios**:

1. **Given** the README, **When** a developer looks for MCP usage, **Then** it shows
   `claude mcp add initializr -- initializr mcp`, names the `catalog` and `new` tools, and states that relative `dir`
   values resolve against the server's working directory.

---

### Edge Cases

- Client closes stdin before or after the handshake → the server exits 0 without writing anything but protocol
  messages.
- `LOG_LEVEL=INFO` (or DEBUG) is set → controller logs go to stderr only; stdout still carries only protocol messages.
- A call names an unknown tool → standard protocol error from the MCP layer (not a tool result); the session
  survives.
- `options` names an option no selected block declares → same `invalid_input` error the CLI gives (the shared
  validation decides; the server does not filter option names).
- `new` called with no arguments (or `null`) → treated as an empty request: the same all-missing-fields
  `invalid_input` error (`language`, `name`, `module`) the CLI gives.
- Relative `dir` → resolved against the server process's working directory (the CLI's rule); omitted `dir` →
  `./<name>` in that working directory.
- `options` map grows later (e.g. per-instance `db-schema` with INIT-011) → no server change is needed: the map is
  passed through as-is.
- `initializr mcp -o json` / extra positional args → `mcp` takes no positional args (CLI invalid_input exit 2, like
  every other command); `-o` is accepted and has no effect on protocol output.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: `initializr mcp` MUST serve MCP over stdio (newline-delimited JSON-RPC on stdin/stdout) until the client
  closes stdin, then exit 0.
- **FR-002**: The server MUST identify itself as `initializr` with the build version (`initializr version`).
- **FR-003**: The server MUST offer exactly the tools `catalog` (no inputs) and `new` (inputs: `language`, `name`,
  `module`, `dir`, `entrypoint`, `with`, `options`, `dryRun`, `force`), each with a description. `options` MUST be a
  generic name→string map, passed through unchanged. `catalog` MUST carry the read-only tool annotation.
- **FR-004**: A successful tool call MUST return the CLI success envelope (`schemaVersion`, `command` = tool name,
  `result` = the same result object the CLI's JSON output carries) as structured content AND as JSON text content.
- **FR-005**: A failed tool call MUST return a result flagged as an error, carrying the CLI error envelope
  (`schemaVersion`, `command`, `error.code/class/message/field/details`) as structured content and JSON text content.
- **FR-006**: Tool calls MUST run through the same controllers, validation and services as the CLI — no generation,
  validation or catalog logic in the MCP entrypoint. Identical inputs MUST give identical results and files.
- **FR-007**: Unknown or mistyped arguments MUST produce an `invalid_input` error envelope with code `INIT-05400`.
- **FR-008**: Missing required inputs MUST be reported by the shared validation (all missing fields at once), not by
  the protocol layer's schema validation.
- **FR-009**: The server MUST NOT prompt and MUST NOT write anything but protocol messages to stdout; logs go to
  stderr.
- **FR-010**: A failed or panicking call MUST NOT end the session.
- **FR-011**: The README MUST document registration with Claude Code (`claude mcp add initializr -- initializr mcp`),
  the tools and the `dir` resolution rule.
- **FR-012**: The MCP library MUST be imported only by the infrastructure layer and `cmd/`.
- **FR-013**: If remote repository creation (INIT-004, #14) is on `main` when this task rebases before its PR, its new
  generation inputs MUST be exposed on the `new` tool too (same names as the CLI flags, camelCase); otherwise
  nothing about remote creation is added.

### Key Entities

- **Tool**: name (= the CLI command it mirrors), description, input schema.
- **Generate tool input**: the CLI `new` inputs — language, name, module, dir, entrypoint, with, options, dryRun,
  force.
- **Envelope**: the existing CLI success/error envelopes (schema version "1").

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An agent can go from registering the server to a generated repository with 2 tool calls (`catalog`,
  `new`) and no human input.
- **SC-002**: For every input set covered by the BDD suite, the MCP result object equals the CLI JSON result object
  (for `new`, apart from `targetDir` when the two runs target different directories) and the generated files are
  byte-identical.
- **SC-003**: 100% of invalid inputs covered by the BDD suite return a structured error envelope; 0 end the session or
  write files.
- **SC-004**: The server's stdout contains 0 non-protocol lines in every scenario, including with logging enabled.

## Assumptions

- Tool names mirror the CLI command names (`catalog`, `new`) so the envelope's `command` equals the tool name and an
  agent's knowledge of the CLI transfers directly.
- `language` has no default, as in the CLI (`initializr new` without a language is `invalid_input`).
- The `new` input names follow the generate request's JSON field names (`dryRun`, not `dry-run`), consistent with
  the JSON the CLI emits.
- The official Go MCP SDK is the protocol library (issue scope).
- No version tool: the server's version is part of the handshake.
- Remote creation (INIT-004) is not on `main` when this spec is written (verified: no INIT-004 PR merged); FR-013
  covers it landing first.
- Trust model: the server is a local child process of the agent host, running as the invoking user with the same
  filesystem permissions as the CLI; whoever can talk to its stdin can already run the CLI. Hence no auth (issue:
  out of scope).
- Out of scope: HTTP/SSE transport, auth, prompts, resources.
