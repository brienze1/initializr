# Research: MCP server over the same controllers

## R1 — MCP library

- **Decision**: `github.com/modelcontextprotocol/go-sdk` v1.9.0, package `mcp`.
- **Rationale**: it is the official SDK named in the issue, and v1.9.0 is the latest tag (`go list -m -versions`). Its
  API was read from the module source: `mcp.NewServer(*Implementation, *ServerOptions)`,
  `(*Server).AddTool(*Tool, ToolHandler)`, `(*Server).Run(ctx, &mcp.StdioTransport{})`, `CallToolResult{Content,
  StructuredContent, IsError}`, `ToolAnnotations{ReadOnlyHint}`. Requires Go ≥ 1.25; the repo uses 1.26.
- **Alternatives**: `mark3labs/mcp-go` (community, not official); a hand-rolled JSON-RPC loop (reimplements the
  protocol and its version negotiation).

## R2 — Typed `mcp.AddTool[In,Out]` vs raw `Server.AddTool`

- **Decision**: raw `Server.AddTool`.
- **Rationale**: the typed helper validates arguments against the inferred schema and turns failures into SDK errors
  before the handler runs. The spec needs (a) every missing required field reported at once by the shared validator,
  with `INIT-02400` details, and (b) unknown or mistyped arguments reported as `INIT-05400` in the CLI error envelope.
  With the raw handler, initializr owns decoding and every error goes through the shared error handler.
- **Alternatives**: the typed helper with a permissive schema. Rejected: it still auto-builds results and drops the
  envelope `command`.

## R3 — Input schema of `new`

- **Decision**: `jsonschema.For[dto.GenerateRequest](nil)`, then clear `Required` and set a description per
  property. Decoding uses `encoding/json` with `DisallowUnknownFields` into `dto.GenerateRequest`.
- **Rationale**: the DTO's json tags are already the agent-facing names (the CLI's JSON output uses the same
  casing). The `options` field is `map[string]string`, which gives `{"type":"object","additionalProperties":
  {"type":"string"}}`. That is generic, so INIT-011's per-instance `db-schema` needs no server change. Fields INIT-004
  adds to the DTO appear automatically (FR-013).
- **Alternatives**: a separate input struct in infra. Rejected: it duplicates the DTO and drifts when #14 or INIT-011
  add inputs.

## R4 — Result shape

- **Decision**: the envelope is serialised as one `TextContent` and also returned as `StructuredContent`. `IsError`
  is true on failure. No `OutputSchema`, because the result is either the success or the error envelope.
- **Rationale**: the MCP spec says tool errors belong in the result (`isError`) so the model can self-correct.
  Clients that ignore structured content still read the JSON text.

## R5 — Lifecycle and stdout hygiene

- **Decision**: `Serve` returns nil when the client closes stdin (`io.EOF` is treated as clean). The SDK's own
  logger stays unset. `pkg/logger` already writes to stderr.
- **Rationale**: FR-001/FR-009. The coverage-instrumented binary flushes coverage on a normal exit, which keeps the
  BDD coverage numbers meaningful.

## R6 — BDD driver

- **Decision**: a minimal JSON-RPC-over-stdio client in the step package (`exec.Cmd` + stdin pipe + line scanner,
  60 s per-response timeout). It does not use the SDK client.
- **Rationale**: it tests the wire format the hosts see and keeps the SDK out of the tests. It reuses
  `t.environment(true)` so coverage and env-var steps work as they do for the CLI.
- **Alternatives**: the SDK's `CommandTransport` client. Rejected: it hides the raw messages that the
  stdout-hygiene scenarios must inspect.

## R7 — INIT-004 (#14) and INIT-011

- **Decision**: no remote tool unless #14 is on `main` at the pre-PR rebase. Because the schema is inferred from the
  DTO, its new inputs appear on `new` automatically. Its flags are the only thing that might need a description entry.
- **Fact**: on 2026-12-02 neither #14 nor an INIT-004 PR is merged (`gh pr list`).
