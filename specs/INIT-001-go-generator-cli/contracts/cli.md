# Contract: `initializr` CLI (schemaVersion "1")

All commands accept `-o, --output text|json` (default `text`). The tool never prompts. In `json` mode, success is
one JSON object on stdout; errors are one JSON object on stderr. In `text` mode errors are one line on stderr:
`error [<code>] <message>` (+ ` (field: <field>)` when set).

## Output conventions

- Text output has no colours or ANSI escapes and no spinners; it is identical on a TTY and in a pipe.
- `schemaVersion` changes only on a breaking change (field removed, renamed or retyped, or meaning changed).
  Adding fields is non-breaking and keeps the version; clients must ignore unknown fields.
- Text-mode success for `new`: `Created <N> files in <targetDir>` (dry run: `Would create <N> files in <targetDir>`,
  plus `Would overwrite <M> files` when `--force` applies), then a `Next steps:` block with `cd <dir>`, `make setup`,
  `make bdd`.

## Exit codes

| Code | Class | When |
|---|---|---|
| 0 | — | success (including dry run) |
| 1 | `internal` | unexpected failure (template render bug, panic recovered) |
| 2 | `invalid_input` | unknown command/flag, missing required flag, invalid name/module, unknown or planned block, kind mismatch |
| 3 | `target_conflict` | target directory exists and is not empty, `--force` not given |
| 4 | `filesystem` | target is a file, not writable, write failed (rolled back) |

## Error envelope

```json
{
  "schemaVersion": "1",
  "command": "new",
  "error": {
    "code": "INIT-01400",
    "class": "invalid_input",
    "message": "block \"grpc\" is planned and not available yet",
    "field": "with",
    "details": [{"field": "name", "message": "required"}]
  }
}
```

`field` names the offending input: a flag name without dashes (`name`, `module`, `dir`, `entrypoint`, `with`,
`output`) or `language` for the positional argument; target conflicts and target filesystem errors use `dir`.
Running `initializr` with no command is `invalid_input` (exit 2) and prints the error plus a usage hint on stderr;
`--help` / `-h` print help on stdout and exit 0.

`details` lists every field error when more than one input is invalid (FR-006); `field`/`message` mirror the first.
Error code numbering follows `pkg-errs.md` / `error-handler.md` (`INIT-{NN}{HTTP status}`, e.g. `INIT-01400`; statuses map to classes: 400 `invalid_input`, 409 `target_conflict`, 507 `filesystem`, anything else `internal`); the concrete table is defined in
code under `internal/` per those skills and asserted by BDD by code.

## `initializr catalog`

Text: one table per language (`ID  KIND  STATUS  DESCRIPTION`). JSON:

```json
{
  "schemaVersion": "1",
  "command": "catalog",
  "result": {
    "languages": [
      {
        "id": "go",
        "name": "Go",
        "blocks": [
          {"id": "api", "kind": "entrypoint", "status": "available", "description": "REST API (Fiber) with JWT auth", "options": []},
          {"id": "postgres", "kind": "integration", "status": "available", "description": "…", "options": []},
          {"id": "redis", "kind": "integration", "status": "available", "description": "…", "options": []},
          {"id": "sqs", "kind": "integration", "status": "available", "description": "…", "options": []},
          {"id": "http-client", "kind": "integration", "status": "available", "description": "…", "options": []},
          {"id": "kafka-consumer", "kind": "entrypoint", "status": "planned", "description": "…", "options": []},
          {"id": "sqs-consumer", "kind": "entrypoint", "status": "planned", "description": "…", "options": []},
          {"id": "grpc", "kind": "entrypoint", "status": "planned", "description": "…", "options": []},
          {"id": "cli", "kind": "entrypoint", "status": "planned", "description": "…", "options": []},
          {"id": "lambda", "kind": "entrypoint", "status": "planned", "description": "…", "options": []}
        ]
      }
    ]
  }
}
```

## `initializr new <language>`

| Flag | Required | Default | Notes |
|---|---|---|---|
| `<language>` (arg) | yes | — | `go` |
| `--name` | yes | — | `^[a-z][a-z0-9-]{1,48}[a-z0-9]$` |
| `--module` | yes | — | valid Go module path |
| `--dir` | no | `./<name>` | created with parents if missing |
| `--entrypoint` | no | `api` | must be an available entrypoint |
| `--with` | no | none | comma-separated and/or repeated; case-insensitive; duplicates collapse |
| `--dry-run` | no | false | writes nothing |
| `--force` | no | false | allow non-empty target; overwrites only generated paths |

Success JSON (same shape for dry run, with `dryRun: true` and nothing written):

```json
{
  "schemaVersion": "1",
  "command": "new",
  "result": {
    "targetDir": "/abs/path/orders",
    "language": "go",
    "entrypoint": "api",
    "integrations": ["http-client", "postgres", "redis", "sqs"],
    "dryRun": false,
    "created": ["CLAUDE.md", "Makefile", "go.mod", "…"],
    "overwritten": []
  }
}
```

`integrations` and file lists are sorted. Paths are relative to `targetDir`, slash-separated.

Rollback: on a filesystem error during writing, files and directories created by this run are removed; paths that
existed before are never deleted. Files overwritten under `--force` before the failure are not restored (reported
in the error `details`).

## `initializr version`

JSON: `{"schemaVersion":"1","command":"version","result":{"version":"0.1.0","commit":"…","date":"…"}}`.
Values are injected at build time (`-ldflags`); a plain `go install` build reports `version: "dev"`.
