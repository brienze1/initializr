# Contract: `--runtime` (CLI, MCP, catalog, result)

## CLI

```
initializr new go --name <n> --module <m> [--entrypoint api[,worker]] [--runtime server|lambda] ...
```

| Input | Result |
|---|---|
| no `--runtime` / `--runtime server` | today's output; result `"runtime": "server"` |
| `--runtime lambda` | lambda overlay; result `"runtime": "lambda"` |
| `--runtime LAMBDA ` | normalized to `lambda` |
| `--runtime banana` | exit code of validation errors; `{"field":"runtime","message":"unknown runtime \"banana\": use one of server, lambda"}` |
| `--runtime api` | same message (not a runtime block) |
| option of the lambda block without `--runtime lambda` (INIT-027) | `option "<name>" is not offered by the selected blocks` |

## MCP `new` tool

Key `"runtime"` (string), with the same values, defaults and errors as the CLI. The help text comes from the same
`route.Generate` input.

## Catalog

`initializr catalog --output json` → `languages[go].blocks` contains
`{"id":"lambda","kind":"runtime","status":"available","requires":["api"],...}`. No block with `kind: entrypoint` has
the id `lambda`. The human table shows `lambda  runtime  available  api  …`.

## Generate result JSON

```json
{ "language": "go", "entrypoint": "api,worker", "runtime": "lambda", "integrations": [...], "options": {...}, ... }
```
