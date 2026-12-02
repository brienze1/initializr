# Contract: `initializr mcp` (stdio)

Transport: MCP over stdio, newline-delimited JSON-RPC 2.0. Server info: `{"name": "initializr", "version": "<build version>"}`.
Capabilities: `tools` only.

## Tool `catalog`

- Description: list the languages, blocks and block options that can be generated (same as `initializr catalog -o json`).
- Annotations: `readOnlyHint: true`.
- Input schema: `{"type": "object"}`; arguments are ignored.
- Result: success envelope, `command: "catalog"`, `result` = the CLI's catalog result.

## Tool `new`

- Description: generate a new repository (same as `initializr new`).
- Input schema (properties, none required, `additionalProperties: false`):

| Property | Type | CLI equivalent |
|---|---|---|
| `language` | string | `<language>` arg |
| `name` | string | `--name` |
| `module` | string | `--module` |
| `dir` | string | `--dir` (relative to the server's working dir; default `./<name>`) |
| `entrypoint` | string | `--entrypoint` (default `api`) |
| `with` | string[] | `--with` |
| `options` | object<string,string> | block option flags (`--server`, `--auth`, …) |
| `dryRun` | boolean | `--dry-run` |
| `force` | boolean | `--force` |

- Success: envelope `command: "new"`, `result` = the CLI's `new` result (`targetDir`, `language`, `entrypoint`,
  `integrations`, `options`, `created`, `overwritten`, `fileCount`, `dryRun`).
- Failure: `isError: true`, error envelope `command: "new"`:
  - missing `language`/`name`/`module` → `INIT-02400` `invalid_input`, one detail per missing field;
  - catalog/option/name/module violations → the same codes and fields as the CLI;
  - non-empty target without `force` → `target_conflict`;
  - unknown argument or wrong type → `INIT-05400` `invalid_input`.

## Protocol-level errors

An unknown tool name is a JSON-RPC error from the SDK, not a tool result. The session continues.

## Process

`initializr mcp` takes no positional arguments. It exits 0 when the client closes stdin; requests still unanswered at
that moment are dropped (hosts keep stdin open while they wait for answers). Stdout carries protocol
messages only; logs (`LOG_LEVEL`) go to stderr.
