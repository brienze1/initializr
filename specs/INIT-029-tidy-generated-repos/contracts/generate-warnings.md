# Contract: generation warnings (CLI `new`, MCP `new`)

## JSON result (`-o json` stdout, MCP `structuredContent`)

`result.warnings` is always present:

```json
{
  "schemaVersion": "1",
  "command": "new",
  "result": {
    "targetDir": "/abs/repo",
    "...": "unchanged fields",
    "warnings": []
  }
}
```

When tidying could not run (any failure: no `go` on PATH, proxy unreachable, timeout, non-zero exit):

```json
"warnings": [
  {
    "code": "INIT-48502",
    "message": "go mod tidy did not run in /abs/repo (<reason>); go.mod and go.sum hold the locked atom union — run go mod tidy there once online"
  }
]
```

- `<reason>`: trimmed last non-empty line of `go mod tidy`'s stderr; if stderr is empty, the Go error text (e.g.
  `exec: "go": executable file not found in $PATH`); on timeout, `timed out after 5m0s`.
- Exit code: `0`. MCP: `isError` absent. `schemaVersion` stays `"1"` (additive field).
- Dry run: `warnings` is `[]`, tidy never runs.

## Text output

- stdout: unchanged (`Created N files in <dir>`, publication lines, Next steps).
- stderr: one line per warning, `Warning: <message>`; nothing when there are no warnings.

## Tidy invocation (outer boundary)

- Command: `go mod tidy`, working directory = target directory.
- Environment: the caller's environment, unchanged.
- Timeout: 5 minutes.
- Failure: `go.mod`/`go.sum` are restored to their pre-tidy bytes, then the warning is added.
- JSON mode prints nothing extra on stderr.
- Order: after all files are written, before the `--git` commit / `--github` push.
