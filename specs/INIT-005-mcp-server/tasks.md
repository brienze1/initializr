---

description: "Task list for INIT-005 — MCP server over the same controllers"
---

# Tasks: MCP server over the same controllers

**Input**: Design documents from `specs/INIT-005-mcp-server/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/mcp-tools.md, quickstart.md

**Tests**: MANDATORY (constitution IV, BDD-first). Every user story starts with Godog feature files in
`test/integration/features/mcp/`. They are proven red before the infrastructure code exists (`/create-tests`), then
turned green (`/implement-task`).

**Organization**: tasks are grouped by user story. Within the work, the CLAUDE.md block order holds: Tests (red) →
Infrastructure → Tests (green) → Build/docs.

## Format: `[ID] [P?] [Story] Description`

---

## Phase 1: Setup

- [ ] T001 Add `github.com/modelcontextprotocol/go-sdk v1.9.0` to `go.mod`/`go.sum` (`go get …@v1.9.0`, then `go mod tidy` once the package is imported), keeping `github.com/google/jsonschema-go` as a direct requirement because `internal/infra/server/mcp/generate_tool.go` imports it

---

## Phase 2: Foundational (blocking all stories)

### BDD driver (Tests block: load bdd-testing.md, bdd-feature-files.md, bdd-step-definitions.md, testing-setup.md, mock-generic.md)

- [ ] T002 Create the generic JSON-RPC-over-stdio session in `test/integration/steps/mcp_client_test.go`: `startMcpSession(binary, dir, env)` starts `initializr mcp` with stdin/stdout pipes and a stderr buffer, `request(method, params)` writes one line with an incrementing id and reads lines until the response with that id arrives (60 s timeout; notifications are skipped and every stdout line is kept), `notify(method, params)` writes a notification, and `stop()` closes stdin, waits up to 30 s (kills on timeout) and returns exit code, stdout (all lines) and stderr
- [ ] T003 Extend `testUtils` in `test/integration/steps/step_definitions_test.go` with `mcp *mcpSession` and `response string`. Reset both in `before()`, add a `ctx.After` hook that stops a session still running, and register `registerWhenMcpSteps`
- [ ] T004 Create `test/integration/steps/when_mcp_steps_test.go` with the generic steps `I start the MCP server` (start + `initialize` with protocolVersion `2025-06-18` + `notifications/initialized`; the response is the initialize response), `I start the MCP server with args "<args>"` (extra args after `mcp`), `I list the MCP tools`, `I call the MCP tool "<name>"`, `I call the MCP tool "<name>" with arguments:` (docstring JSON, `{{root}}`/`{{repo}}` expanded) and `I stop the MCP server` (stores exit code/stdout/stderr in `t.result`). Each request stores the full JSON-RPC response message in `t.response`
- [ ] T005 [P] Add the `response` stream: `stream("response")` in `test/integration/steps/helpers_test.go` returns `t.response` (error "no MCP response" when empty). Widen the stream alternation to `(stdout|stderr|response)` in the JSON steps of `test/integration/steps/then_json_steps_test.go` and the save/compare JSON steps of `test/integration/steps/then_compare_steps_test.go`
- [ ] T006 Add the generic step `the (stdout|stderr|response) JSON field "<a>" should hold the JSON of the field "<b>"` (parses the string at `a` as JSON and deep-compares it with the value at `b`) in `test/integration/steps/then_json_steps_test.go`, and `every line of the (stdout|stderr) should be valid JSON` in `test/integration/steps/then_output_steps_test.go`

**Checkpoint**: steps compile and `make bdd-fast` stays green with no MCP feature present.

---

## Phase 3: User Story 1 - discover the tools (P1) 🎯 MVP

**Goal**: `initializr mcp` handshakes, lists `catalog` and `new` with schemas, writes only protocol to stdout and exits 0
on stdin close.

**Independent Test**: `make bdd TAG=@mcp_server`.

- [ ] T007 [US1] Write `test/integration/features/mcp/mcp_server.feature` (`@all @agent @mcp @mcp_server`): handshake → `result.serverInfo.name` is `initializr` and the version matches `initializr version -o json`'s `result.version` (save/compare steps); `tools/list` has 2 tools, `catalog` and `new` with descriptions, `catalog` has `annotations.readOnlyHint` true, and `new`'s `inputSchema.properties` contains `language,name,module,dir,entrypoint,with,options,dryRun,force` (field-exists steps), with `options.additionalProperties.type` `string` and no `required`; stop → exit code 0, every stdout line is valid JSON; with `LOG_LEVEL=DEBUG` after a catalog call, every stdout line is still JSON and stderr contains `Started`; an unknown tool name yields a JSON-RPC `error` and a following `catalog` call succeeds; `initializr mcp extra` exits 2 with `invalid_input`; a server started as `mcp -o json` handshakes normally (the flag has no effect on protocol output). Run and prove red
- [ ] T008 [US1] Load the Infrastructure block skills (dependency-injection.md, properties.md, rest-router.md + comments.md, naming-conventions.md, architecture.md), then create `internal/infra/server/mcp/server.go`: `Serve(ctx) error` builds `mcp.NewServer(&mcp.Implementation{Name: "initializr", Version: properties.Properties().Build.Version}, nil)`, calls `registerCatalogTool`/`registerGenerateTool` and runs on `&mcp.StdioTransport{}`. A nil error or `io.EOF` returns nil
- [ ] T009 [US1] Create `internal/infra/server/mcp/result.go`: `success(command string, result any) *mcp.CallToolResult` and `failure(ctx, command string, err error) *mcp.CallToolResult`. Both marshal the envelope (`dto.NewSuccessEnvelope` / `dto.NewErrorEnvelope(command, dto.NewErrorResponse(baseErr))`) into one `mcp.TextContent` and set `StructuredContent` to the envelope; `failure` sets `IsError`. A non-`errs.BaseError` is normalized as in `cli.rootCommand.asBaseError` (error handler, then `InternalServerError("INIT-11500")`)
- [ ] T010 [US1] Create `internal/infra/server/mcp/catalog_tool.go` (`registerCatalogTool(server)`: input schema `{"type":"object"}`, `Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}`, description from the contract; handler → `entrypoint.GetCatalogController().Handle(ctx)` → success/failure with command `catalog`) and `internal/infra/server/mcp/generate_tool.go` (`registerGenerateTool(server)`: schema `jsonschema.For[dto.GenerateRequest]`, `Required` cleared, descriptions from a map mirroring the CLI flag help; handler decodes `req.Params.Arguments` with `DisallowUnknownFields` into `dto.GenerateRequest` (empty/null arguments → zero request); a decode error → `failure` with `errs.BadRequestError(<decoder message>, "INIT-05400")`; else `entrypoint.GetGenerateController().Handle` → success/failure with command `new`)
- [ ] T011 [US1] Create `internal/infra/server/cli/mcp_command.go` (`newMcpCommand(root)`: `Use: "mcp"`, `Args: cobra.NoArgs`, `RunE` → `mcp.Serve(cmd.Context())`; sets `root.exitCode = exitSuccess`) and register it in `internal/infra/server/cli/root_command.go` `AddCommand(…, newMcpCommand(root))`
- [ ] T012 [US1] `make sort-imports`, then `make bdd TAG=@mcp_server` green

---

## Phase 4: User Story 2 - list the catalog (P1)

**Independent Test**: `make bdd TAG=@mcp_catalog`.

- [ ] T013 [P] [US2] Write `test/integration/features/mcp/mcp_catalog.feature` (`@all @agent @mcp @mcp_catalog`): `catalog` result → `result.isError` absent, `result.structuredContent.schemaVersion` `1`, `command` `catalog`, 1 language `go`, 10 blocks, `api` options `auth`/`server`; `result.content.0.type` `text` and `result.content.0.text` holds the JSON of `result.structuredContent`; and the saved `result.structuredContent.result` equals the stdout `result` of `catalog -o json`. Red before T010, green after it

---

## Phase 5: User Story 3 - generate a project (P1)

**Independent Test**: `make bdd TAG=@mcp_generate`.

- [ ] T014 [P] [US3] Write `test/integration/features/mcp/mcp_generate.feature` (`@all @agent @mcp @mcp_generate`): (1) default generate into `{{root}}/mcp` → envelope `command` `new`, `targetDir` `{{root}}/mcp`, `language` go, `entrypoint` api, `options.server` fiber, `options.auth` jwt, `dryRun` false, files `mcp/go.mod` and `mcp/cmd/server/main.go` exist; then `new go … --dir cli` via the CLI and a file comparison of `mcp` vs `cli` by relative path → no differences. (2) `with: ["postgres","redis"]` → integrations contain both. (3) `options: {"server":"gin","auth":"none"}` → result options gin/none, `go.mod` contains `gin-gonic/gin`, `go.mod` does not contain `jwx`. (4) `dryRun: true` → `dryRun` true, `created` non-empty, path not created. (5) non-empty dir + `force: true` → succeeds and the pre-existing unrelated file keeps its content. Red before T010, green after it

---

## Phase 6: User Story 4 - structured errors (P2)

**Independent Test**: `make bdd TAG=@mcp_errors`.

- [ ] T015 [P] [US4] Write `test/integration/features/mcp/mcp_errors.feature` (`@all @agent @mcp @mcp_errors`): missing name+module → `isError` true, `command` `new`, class `invalid_input`, 2 details (`name`/`module` required), path not created; missing language → field `language`; `new` with no arguments → 3 details (`language`, `name`, `module`); Scenario Outline of CLI-equivalent invalid inputs (planned block `with: ["grpc"]` → `with`, unknown block → `with`, `entrypoint: redis` → `entrypoint`, `name: Orders` → `name`, `module: github.com//orders` → `module`, `options: {"server":"echo"}` → `server` with code `INIT-01400`); non-empty target without force → `target_conflict` and the existing file unchanged; unknown argument `colour` and `with: "postgres"` (wrong type) → code `INIT-05400`, class `invalid_input`; after a failed call, `catalog` still succeeds. Red before T010, green after it

---

## Phase 7: User Story 5 - register with Claude Code (P3)

- [ ] T016 [US5] Add a "Use from an AI agent (MCP)" section to `README.md`: `claude mcp add initializr -- initializr mcp`, the `catalog`/`new` tools with their inputs (link the contract's table content inline), the envelope/`isError` behaviour, and the rule that a relative `dir` resolves against the server's working directory (pass absolute paths)

---

## Phase 8: Polish & cross-cutting

- [ ] T017 Self-review against the CLAUDE.md checklist: the SDK is imported only under `internal/infra/` (`grep -rn modelcontextprotocol internal pkg cmd`), step files are under 200 lines, the steps are generic, and no comments break comments.md
- [ ] T018 `make validate` green (sort-imports, betteralign, vet, deadcode, govulncheck, tests and coverage ≥ 65%)
- [ ] T019 Rebase onto a freshly fetched `origin/main` before the PR. If INIT-004 (#14) merged, add description entries for its new `dto.GenerateRequest` fields in `generate_tool.go` and a schema-property assertion per field in `mcp_server.feature` (FR-013). On conflicts in `internal/infra/`, `cmd/` or the DTO, keep both sides
- [ ] T020 `make gate-full` green

---

## Dependencies & Execution Order

- T001 → T002–T006 (Foundational) → T007 (red) → T008–T011 → T012.
- T013, T014 and T015 are written red right after T006, in parallel with T007. They go green with T010 and need no
  extra production code.
- T016 is independent. T017 → T018 → T019 → T020 come last.

## Parallel Example

```text
After T006: T007, T013, T014, T015 (four different .feature files) can be written in parallel.
T005 can run alongside T002–T004 (different files); T006 follows T005 (same JSON step file).
```

## Implementation Strategy

MVP = US1 + US2 (discovery plus catalog over the real binary). US3 makes the server useful, and US4 hardens it. All
stories ship in one PR (`init-005`), with validate and gate-full green.
