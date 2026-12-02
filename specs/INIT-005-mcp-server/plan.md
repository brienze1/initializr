# Implementation Plan: MCP server over the same controllers

**Branch**: `init-005` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-005-mcp-server/spec.md`

## Summary

Add `initializr mcp`, a stdio MCP server built on the official Go MCP SDK. It offers two tools that mirror the CLI:
`catalog` and `new`. Both call the controllers the CLI already uses (`entrypoint.GetCatalogController()`,
`entrypoint.GetGenerateController()`) and wrap their results in the CLI envelopes (`dto.NewSuccessEnvelope`,
`dto.NewErrorEnvelope(dto.NewErrorResponse(err))`). The `new` tool decodes its arguments straight into
`dto.GenerateRequest`, so its input schema is inferred from that DTO and stays generic: the `options` map, plus
any field INIT-004 adds later. Unknown or mistyped arguments become `INIT-05400` errors routed through the shared
error handler, exactly like the CLI's unknown flags. The SDK is imported only by `internal/infra/server/mcp/`.
`cmd/` stays unchanged. BDD runs the real binary as a subprocess and talks JSON-RPC to it over stdin/stdout.

## Technical Context

**Language/Version**: Go 1.26 (toolchain go1.27.4, `go.mod`)

**Primary Dependencies**: cobra (existing), `github.com/modelcontextprotocol/go-sdk` v1.9.0 (new; latest tagged
release), `github.com/google/jsonschema-go` (pulled in by the SDK; used directly to infer the `new` input schema).

**Storage**: filesystem (generated repos), via the existing target persistence. Nothing new.

**Testing**: Godog BDD in `test/integration/` (real binary as a subprocess), `make bdd-fast`, `make validate`,
`make gate-full`.

**Target Platform**: macOS/Linux, single static binary (Homebrew).

**Project Type**: CLI + stdio MCP server over the same controllers.

**Performance Goals**: a tool call costs the same as the equivalent CLI command; the handshake answers in under 1 s.

**Constraints**: stdout carries protocol messages only; no prompts; no network; the SDK stays out of
domain/application/integration.

**Scale/Scope**: 2 tools, 1 client per process (stdio).

## Constitution Check

- [x] **I. Agent-first CLI**: tool calls never prompt. Results use the versioned JSON envelope, and errors use the
  structured contract with `isError` (exit codes don't apply inside a session; the process exits 0 on a clean close).
  `new` exposes `dryRun`. The entrypoint is a thin adapter onto the existing controllers.
- [x] **II. Green on arrival**: no template changes, so the gate is untouched and still runs in `make bdd` and
  `make gate-full`.
- [x] **III. Architecture skills**: new files go in `internal/infra/server/mcp/` (the router role, per
  `rest-router.md` Rule 1/4: `server.go` for setup and delegation, one file per tool) and
  `internal/infra/server/cli/mcp_command.go`. No new domain, application or integration code. Work goes block by
  block: Tests (red) → Infrastructure → Tests → Build/README.
- [x] **IV. BDD-first**: the feature files below cover every FR. Only the outermost boundary is faked (filesystem
  root); the MCP client in the steps is the test driver, not a mock. No unit tests.
- [x] **V. Only what was selected**: no change to generated repos.
- [x] **VI. No secrets**: no credentials are involved. Logs stay on stderr and are off unless `LOG_LEVEL` is set.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-005-mcp-server/
├── spec.md · plan.md · research.md · data-model.md · quickstart.md
├── contracts/mcp-tools.md
├── checklists/requirements.md · checklists/mcp.md
└── tasks.md
```

### Source Code (repository root)

```text
internal/infra/server/
├── cli/
│   ├── root_command.go        ← AddCommand(newMcpCommand(root))         (1-line additive change)
│   └── mcp_command.go         ← NEW `mcp`: cobra.NoArgs, RunE → mcp.Serve(cmd.Context())
└── mcp/                       ← NEW — the MCP "router"; the only package importing the SDK
    ├── server.go              ← Serve(ctx): mcp.NewServer(initializr, build version), register tools,
    │                             Run on StdioTransport; a clean stdin close returns nil
    ├── result.go              ← success/failure → *mcp.CallToolResult (envelope as text + structured content,
    │                             IsError); asBaseError fallback via entrypoint.GetErrorHandler()
    ├── catalog_tool.go        ← registerCatalogTool: input schema {"type":"object"}, ReadOnlyHint;
    │                             handler → GetCatalogController().Handle
    └── generate_tool.go       ← registerGenerateTool: schema = jsonschema.For[dto.GenerateRequest] with Required
                                  cleared + property descriptions; decode (DisallowUnknownFields) → dto.GenerateRequest
                                  → GetGenerateController().Handle; decode error → BadRequestError INIT-05400

test/integration/
├── features/mcp/
│   ├── mcp_server.feature     ← handshake, tools/list + schemas, stdout hygiene (also with LOG_LEVEL), clean exit,
│   │                             unknown tool keeps the session alive
│   ├── mcp_catalog.feature    ← catalog envelope, text == structured, equals the CLI result
│   ├── mcp_generate.feature   ← generate, identical to the CLI files, with/options, dryRun, force
│   └── mcp_errors.feature     ← missing fields, CLI-equivalent invalid inputs (outline), conflict, unknown/mistyped
│                                 argument INIT-05400, session survives
└── steps/
    ├── step_definitions_test.go  ← testUtils gains mcp *mcpSession + response; After hook stops a leftover server
    ├── mcp_client_test.go        ← NEW: generic JSON-RPC-over-stdio session (start, request, notify, stop)
    ├── when_mcp_steps_test.go    ← NEW: generic MCP steps (start/list/call/call-with-arguments/stop)
    ├── helpers_test.go           ← stream("response") returns the last JSON-RPC response
    ├── then_json_steps_test.go   ← stream alternation (stdout|stderr|response); "should hold the JSON of" step
    ├── then_compare_steps_test.go← stream alternation extended to response
    └── then_output_steps_test.go ← "every line of the (stdout|stderr) should be valid JSON"

README.md                         ← "Use from an AI agent (MCP)" section
go.mod / go.sum                   ← + github.com/modelcontextprotocol/go-sdk v1.9.0
```

**Structure Decision**: MCP is a second "router" next to the CLI under `internal/infra/server/`, as `rest-router.md`
prescribes for framework adapters: the framework (SDK) is confined to `infra/server/<transport>/`, setup is split
from the per-controller registration files, and integration code stays framework-free. `cmd/initializr/main.go`
does not change. `application.Run` already routes `mcp` through cobra, so the issue's "imported only by
`internal/infra/` and `cmd/`" holds with the SDK in infra alone.

## Design decisions (detail in research.md)

1. **Raw `Server.AddTool`, not the generic `mcp.AddTool[In,Out]`**: the generic helper validates arguments against
   the schema before our handler runs and returns SDK-shaped errors. That would break FR-005/FR-007/FR-008: missing
   fields must come from the shared validator (all at once), and unknown fields must give `INIT-05400`.
2. **The input schema is inferred from `dto.GenerateRequest`** (json tags: `language,name,module,dir,entrypoint,
   with,options,dryRun,force`) with `Required` cleared and `additionalProperties: false` kept, so hosts see the closed
   set. Descriptions come from a map in `generate_tool.go` that mirrors the CLI flag help. New DTO fields (INIT-004,
   FR-013) show up in the schema automatically, and the descriptions map gets an entry for each.
3. **Results**: `Content: [TextContent{JSON envelope}]`, `StructuredContent: envelope`, `IsError` on failure. The
   envelope `command` is the tool name (`catalog` / `new`), the same value the CLI writes.
4. **Errors**: controller errors are already `errs.BaseError` after the error handler. Decode errors are built as
   `errs.BadRequestError(<decoder message>, "INIT-05400")` and pass through `entrypoint.GetErrorHandler().Handle`
   (same path as the CLI's `asBaseError`). A non-`BaseError` falls back to `InternalServerError("INIT-11500")`.
5. **Lifecycle**: `Serve` runs until the session ends. Stdin EOF ends the session without error (`Run` returns nil
   when `ss.Wait()` does; the implementation also treats `io.EOF` as clean). Any other error returns through cobra to
   the presenter, which writes it to stderr, never stdout.
6. **Logging**: `pkg/logger` already writes to stderr, and the SDK logger is left nil (discarded). Nothing writes to
   stdout except the transport.

## Complexity Tracking

No constitution violations.
