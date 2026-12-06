# Contract: `--deploy` option

## CLI

```
initializr new go --name <n> --module <m> --runtime lambda [--entrypoint api[,worker]] [--with …] --deploy lambda-cloudformation
```

| Input | Result |
|---|---|
| no `--deploy` / `--deploy none` | no deploy files; output identical to before INIT-027 |
| `--runtime lambda --deploy lambda-cloudformation` | deploy files (see container-image.md, cloudformation-template.md, origin-secret.md) |
| `--deploy lambda-cloudformation` without `--runtime lambda` | exit code of validation errors; error field `deploy`, message `option "deploy" is not offered by the selected blocks`; nothing written |
| `--runtime lambda --deploy cdk` | validation error, field `deploy`, message `unknown deploy "cdk": use one of none, lambda-cloudformation`; nothing written |
| `… --deploy lambda-cloudformation --dry-run -o json` | JSON `files` includes the 9 deploy files `Dockerfile`, `.dockerignore`, `cloudformation/template/cloudformation.yml`, `cloudformation/parameters/dev.json`, `cloudformation/parameters/prod.json`, `.claude/skills/deploy-lambda-cloudformation.md`, `internal/integration/entrypoint/middleware/origin_secret.go`, `internal/infra/dependency/entrypoint/origin_secret.go`, `test/integration/features/origin/origin_secret.feature`; nothing written |

Route declaration (`internal/integration/entrypoint/route/generate.go`), next to `server`:

```
{Name: "deploy", Flag: "deploy", Option: "deploy", Kind: inputkind.Text, Help: "deploy artifacts of the lambda runtime: none or lambda-cloudformation (default none)"}
```

## MCP

Tool `new`, `options: {"deploy": "lambda-cloudformation"}` (or the `deploy` input) with `runtime: "lambda"` — same
files and errors as the CLI.

## Catalog

`initializr catalog -o json` lists the option under the `lambda` runtime block:
`{"name":"deploy","default":"none","values":["none","lambda-cloudformation"], "description": "…"}`.
