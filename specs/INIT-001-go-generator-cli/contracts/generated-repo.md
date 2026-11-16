# Contract: generated Go repository

What `initializr new go` produces. `[block]` marks paths present only when that block is selected.

## Layout

```
<name>/
├── cmd/server/main.go
├── internal/
│   ├── domain/entity/item.go                         (+ item validation rules)
│   ├── domain/enums/…                                (event type enum [sqs])
│   ├── application/usecase/…                         (create/get/list/update/delete item, list JWK)
│   ├── application/service/item_service.go           (orchestration; .tmpl — calls only selected adapters)
│   ├── application/adapter/…                         (store, cache [redis], publisher [sqs], enricher [http-client], jwk)
│   ├── integration/entrypoint/controller/…           (health, item, error handler)
│   ├── integration/entrypoint/dto/…
│   ├── integration/persistence/…  [postgres]         (item persistence + model, migrations runner)
│   ├── integration/persistence/memory/… (no postgres) (in-memory item store)
│   ├── (cache lives inside item persistence)  [redis]
│   ├── integration/publisher/…    [sqs]
│   ├── integration/webservice/jwk/…                  (JWKS fetch — part of `api`)
│   ├── integration/webservice/enrichment.go + dto/ [http-client]
│   └── infra/                                        (server/router + authorization validator, properties, dependency/, application.go)
├── pkg/                                              (errs, logger, timeutils, utils; http [http-client or api]; redis [redis]; aws [sqs]; dbutils [postgres])
├── migrations/000001_create_items.{up,down}.sql  [postgres]
├── test/
│   ├── integration/
│   │   ├── features/health/health.feature
│   │   ├── features/items/items_crud.feature
│   │   ├── features/items/items_auth.feature
│   │   ├── features/items/items_persistence.feature [postgres]
│   │   ├── features/items/items_cache.feature       [redis]
│   │   ├── features/items/items_events.feature      [sqs]
│   │   ├── features/items/items_enrichment.feature  [http-client]
│   │   ├── steps/…                                   (generic step catalog per bdd-step-definitions.md)
│   │   └── mock/…                                    (jwks + api mock; database [postgres]; redis [redis]; sqs [sqs])
│   └── unit/
│       ├── domain/item_test.go
│       └── pkg/…_test.go                             (at least one helper)
├── docker-compose.yml   [postgres|redis|sqs]          (only the selected services)
├── .env.example                                      (names + local defaults only, no secrets)
├── Makefile                                          (makefile.md pipeline + bdd, unit, run, setup; compose-up/down [any compose]; migrate-up/down [postgres])
├── go.mod / go.sum
├── .gitignore
├── CLAUDE.md
├── README.md
├── specs/.gitkeep
├── .specify/…                                        (Spec Kit, constitution template filled for the generated repo)
└── .claude/
    ├── skills/                                       (Go core skills + selected blocks' skills + speckit-* + github-issues.md)
    └── commands/                                     (research-task, spec-task, create-tests, implement-task, refactor-diff)
```

No `.github/workflows/` (clarification Q3).

## HTTP surface

| Method | Path | Auth | Success | Errors |
|---|---|---|---|---|
| GET | `/health` | public | 200 `{"status":"ok"}` | — |
| POST | `/v1/items` | `items:write` | 201 item | 400 validation, 401, 403, 502 outbound [http-client] |
| GET | `/v1/items` | `items:read` | 200 `{"items":[…]}` | 401, 403 |
| GET | `/v1/items/:id` | `items:read` | 200 item | 400 bad id, 404, 401, 403 |
| PUT | `/v1/items/:id` | `items:write` | 200 item | 400, 404, 401, 403 |
| DELETE | `/v1/items/:id` | `items:write` | 204 | 404, 401, 403 |

Error body per `error-handler.md`. Additional failure responses: 503 when the JWT key set cannot be loaded; 500
when an event cannot be published after the change was stored [sqs]. `/health` is liveness only.

## Files

Regular files are written with mode `0644`, directories `0755`, and shell scripts (`.specify/scripts/bash/*.sh`)
`0755`.

## Configuration (environment, via `properties.md`)

| Var | Block | Default (local dev) |
|---|---|---|
| `PORT` | api | `8080` |
| `JWT_ISSUER`, `JWT_AUDIENCE` | api | empty (not validated when empty) |
| `JWKS_URL` | api | `http://localhost:9000/.well-known/jwks.json` |
| `DATABASE_URL` | postgres | `postgres://app:app@localhost:5432/<name>?sslmode=disable` |
| `REDIS_ADDR` | redis | `localhost:6379` |
| `ITEMS_QUEUE_URL`, `AWS_REGION`, `AWS_ENDPOINT_URL` | sqs | ElasticMQ local URL, `us-east-1`, `http://localhost:9324` |
| `OUTBOUND_API_URL`, `OUTBOUND_API_TIMEOUT` | http-client | `http://localhost:9001`, `2s` |

The compose file's Postgres password `app` is a local-development default, documented as such; no other credential
appears in generated files (constitution VI).

## Make targets that must pass right after generation

`make setup` (installs goimports, betteralign, deadcode, godog deps), `make validate` (makefile.md steps 1–7), `make
bdd`, `make unit`, and `go mod tidy` must produce no diff.

## AI workspace

- `CLAUDE.md` sections: project summary (name, module, entrypoint, integrations); layout (only present paths);
  architecture rules; **Skills — work in blocks** with the block table listing only skills present; how to change
  code; review checklist; commands/task flow with issue prefix and repo slug; conventions; build/test/validate.
- Commands: same flow as initializr's, rendered with `<PREFIX>` and repo slug; `/implement-task` stops after opening
  the pull request (gate: local `make validate` + `make bdd` green).
- `CLAUDE.md` references skills by repository path (`.claude/skills/<file>.md`) and commands by their slash name
  (`/implement-task`); every referenced skill and command exists in the repo (SC-005).
