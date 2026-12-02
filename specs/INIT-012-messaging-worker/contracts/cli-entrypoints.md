# Contract: combinable entrypoints and new blocks (CLI, MCP, catalog)

## `initializr new go --entrypoint <list>`

- `<list>`: comma-separated entrypoint ids; whitespace and case ignored; duplicates dropped; empty → `api`.
- Normalized to catalog order: `worker,api` → `api,worker`.
- Help text: `entrypoint blocks, comma-separated (default api), e.g. api,worker`.

Success JSON (`-o json`): `result.entrypoint` is the normalized string, e.g. `"api,worker"`; default `"api"`.

Errors (validation class, field `entrypoint`, existing exit code):

| Input | Message |
|---|---|
| `worker` | `entrypoint "worker" needs "api": use --entrypoint api,worker` |
| `api,redis` | `block "redis" is not an entrypoint` |
| `api,lambda` | `block "lambda" is planned and not available yet` |
| `api,nope` | `unknown block "nope"` |

`--with rabbitmq` is a plain integration (no options, no instances).

## MCP `new` tool

- Argument `entrypoint` stays a string. Description: `entrypoint blocks, comma-separated (default api), e.g. api,worker`.
- Same normalization, result and errors as the CLI.

## `initializr catalog`

- 13 Go blocks: 8 available (`api`, `postgres`, `mysql`, `redis`, `sqs`, `http-client`, `rabbitmq`, `worker`), 5 planned.
- Order: existing blocks keep indexes 0–5; `rabbitmq` is 6, `worker` 7, then the planned ones.
- `worker`: `kind: entrypoint`, `status: available`, `requires: ["api"]`, `options: []`.
- `rabbitmq`: `kind: integration`, `status: available`, `options: []`.
- `requires` is omitted for blocks with none.
