# Contract: generated-repo seams (skill, allowlist, check-imports, CLAUDE.md, items_crud)

## `.claude/skills/replacing-a-client.md` (all repos)

Sections, in order, each only when present:

1. Intro + **the rule**: a team replaces *how* a client is built by editing only the body of its getter (and, for
   HTTP middleware, `internal/infra/server/**`); only `internal/infra/dependency`, `internal/infra/server` and `cmd/`
   may import the replacement library; the getter keeps its signature (the library's standard type), its `Set…` hook
   and its closer registration (`lifecycle.GetRegistry().Register`).
2. `## Database — <name>` per SQL instance (sql): `internal/infra/dependency/database/<name>_db.go`, `Get<Name>Db() *gorm.DB`, `Set<Name>Db`.
3. `## Cache` (redis): `database/redis.go`, `GetRedis() redis.UniversalClient`, `SetRedis`.
4. `## Queue client` (sqs): `database/sqs.go`, `GetSqs() aws.SqsApi`, `SetSqs`.
5. `## Broker` (rabbitmq): `database/rabbitmq.go` `GetRabbitmq() rabbitmq.Connection`; publishers/consumers in
   `internal/infra/dependency/messaging/` with their setters.
6. `## Tracer provider` (otel): `telemetry/tracer_provider.go`, `GetTracerProvider() trace.TracerProvider`, `SetTracerProvider`.
7. `## Authenticated route group middleware` (api): `internal/infra/dependency/server/router.go` `GetApp` middleware
   list, implementations in `internal/infra/server/middleware/` as `adapter.Middleware`.
8. `## Token validation` (auth jwt): `entrypoint/authorization_validator.go`, `GetAuthorizationValidator() adapter.AuthorizationValidator`.
9. `## Outbound HTTP client` (api): `http/client.go`, `GetHttpClient() httpClient.Client`, `SetHttpClient`.
10. `## When an inner layer needs a new module`: `import-allowlist.txt`, one line per module, reviewed consciously;
    `make check-imports` enforces it.

## `import-allowlist.txt`

Header comment (3 lines, see plan) + rows: `integration github.com/google/uuid` and
`integration github.com/go-playground/validator/v10` (all), `integration github.com/lestrrat-go/jwx/v2` (auth jwt),
`integration gorm.io/gorm` (any sql), `integration go.opentelemetry.io/otel` (otel with sqs or rabbitmq — INIT-014's `internal/integration/publisher/traced.go`).

## `make check-imports`

- In `.PHONY`; `validate` runs it after `vet`.
- Output on violation: one line per offence `<package> imports <path>: <reason>`; final line
  `Import boundary violations found`; exit 1. Success: `Import boundaries respected.`

## Generated `CLAUDE.md`

- First paragraph: `REST API with JWT authentication` only with `--auth jwt`; with `--auth none` `REST API (no
  authentication on the authenticated route group)`.
- Build table: `make compose-up` row under exactly the Makefile's `compose-up` condition (today postgres, mysql, redis,
  sqs, rabbitmq); new row
  `make check-imports`; `make validate` description mentions import boundaries.
- Skills: the Infrastructure row lists `.claude/skills/replacing-a-client.md`.

## `items_crud.feature`

`  Background:` (2 spaces), steps at 4, docstrings at 6, one blank line before `  @items_create`; no Background when
neither jwt nor http-client.
