# Research: INIT-015 Catalog, CLI, docs

All facts verified on `origin/main` ac1636f unless marked "INIT-014" (read from `origin/init-014` spec/contracts).

## R1 — Catalog and dry run are already generic

- Decision: change only the text table (`internal/infra/server/cli/presenter.go` `catalogText`, header at line 65) to add
  REQUIRES; keep JSON as is.
- Rationale: `catalog -o json` already serialises every block of `templates/go/catalog.json` with `kind`, `status`,
  `options`, `requires`, `instances`, `family` (`features/catalog/catalog.feature`). `--dry-run` computes the plan from
  the same renderer as a real run (`@dry_run_lists_files`). otel appears automatically once INIT-014 adds it to
  `catalog.json` (its own scenarios already assert it).
- Alternatives: a separate `catalog --block <id>` detail view — rejected, not asked for.

## R2 — Rendering a per-selection skill

- Decision: `templates/go/claude/skills/core/replacing-a-client.md.tmpl`.
- Rationale: `internal/integration/renderer/source.go` maps `claude/skills/core` → `.claude/skills` and renders
  `*.tmpl` with `[[ ]]` (shared skills `github-issues.md.tmpl`, `speckit-specify/SKILL.md.tmpl` already do). `has`,
  `option`, `.Databases`, `.OwnedDatabases` are available. `scripts/sync-skills.sh` copies `*.md` only, so drift checks
  are unaffected.
- Alternatives: one static core skill with every kind — rejected: it would mention unselected vendors (fails R4's scan);
  per-block skill fragments — rejected: the reader wants one file.

## R3 — What the inner layers import today

`go list` over a repo generated with `postgres,mysql:b,redis,sqs,http-client,rabbitmq --entrypoint api,worker`:

- `internal/domain`, `internal/application`: stdlib + `pkg/*` + inner layers only.
- `internal/integration`: `gorm.io/gorm` (persistence, sql blocks), `github.com/google/uuid` (persistence, middleware),
  `github.com/go-playground/validator/v10` (entrypoint/validator), `github.com/lestrrat-go/jwx/v2/{jwk,jws,jwt}`
  (entrypoint/middleware/authorization.go, auth jwt), `internal/infra/properties` (webservice/jwk.go,
  webservice/enrichment.go, middleware/authorization.go — the exception in architecture.md "Dependency Rule").
- `pkg/<x>`: imports no `internal/` and no other `pkg/`.
- INIT-014 adds `internal/integration/publisher/traced.go` (otel) — it will import `go.opentelemetry.io/otel` packages,
  so the otel allowlist line is `integration go.opentelemetry.io/otel`.
- Decision: allowlist rows are rendered from the selection with these conditions; the gate (every combination runs
  `make validate` → `check-imports`) proves the rendered list is sufficient, and the allowlist BDD scenario proves it is
  not over-broad (e.g. no jwx line with `--auth none`, no gorm line without a database).

## R4 — Vendor names in the default output

Whole-word scan of a default repo (`go.mod`/`go.sum` excluded) found mentions only in skills, ~400 in total:

| Core skill | Terms |
|---|---|
| dependency-injection.md | redis/Redis (37), gorm (17), SQLite, mysql, miniredis, sqs |
| persistence.md | gorm/GORM (43), redis (7), SQLite, MySQL, Postgres, S3 |
| bdd-testing.md | AWS, DynamoDB, MongoDB, S3, SNS, SQS, Redis, SQLite, miniredis, MySQL, Postgres, Rekognition, SES |
| mock-generic.md | AWS, Redis, S3, DynamoDB, MongoDB, Rekognition, SES, SNS, SQS, MySQL, RabbitMQ, SQLite, gorm, miniredis |
| properties.md | Aws/AWS/aws, S3, redis/Redis, sqs/Sqs, gorm, secretsmanager |
| bdd-step-definitions.md | redis, sqs/SQS, SNS |
| architecture.md | redis, AWS/aws, GORM, RabbitMQ, SNS, SQLite, SQS |
| testing-setup.md | MySQL, Redis, SQLite, RabbitMQ, S3, miniredis |
| controllers.md (api block) | Gin, AWS, RabbitMQ, SQS |
| pkg-generic.md | redis/Redis |
| adapters.md, entities.md, dtos.md, error-handler.md, pkg-errs.md, pkg-lifecycle.md, pkg-logger.md, naming-conventions.md, webservices.md, bdd-feature-files.md | gorm/GORM, Redis, MongoDB, dynamodbav, sqs, Gin, mysql |
| options/server/fiber/rest-router.md | Gin |
| shared speckit-specify/SKILL.md | Redis (1) |
| shared speckit-implement/SKILL.md | Docker (generic ignore-file list) — exempt |

- Decision: rewrite neutral; move vendor-specific examples to the block skills; `speckit-specify` loses its Redis
  example (shared file, initializr-owned). Exemptions limited to the list in [contracts/vendor-terms.md](contracts/vendor-terms.md).
- Fiber is the default server, so "Fiber"/"fiber" is allowed by `server=fiber`; "gin"/"Gin" by `server=gin`.
- GORM and SQLite: GORM is imported only with a sql block; SQLite (the BDD substitute) likewise.
- Rationale: epic acceptance 4 and supervisor decision (spec Clarifications).

## R5 — check-imports implementation

- Decision: `go list -f` + an awk program shipped as `scripts/check-imports.awk`.
- Rationale: needs no tool install (`make setup` unchanged), runs in a second, readable by teams. A Go program in the
  generated repo would add a `main` package that `deadcode`/coverage must account for.
- Alternatives: `depguard` via golangci-lint — rejected: new tool and vendor name; inline awk in the Makefile —
  rejected: unreadable with Make escaping.

## R6 — items_crud.feature trim markers

- Rendered today (default): `Background:` and `Given …` at column 0, and `@items_create` glued to the Background's last
  line (verified by rendering default and `--auth none --with http-client`).
- Cause: `[[ if … -]]` trims the following newline *and* the next line's indentation.
- Decision: restructure so the action delimiters trim only the newline before them (`[[- …]]` at line ends) and the
  literal indentation stays; scenarios assert the exact Background block for the four auth × http-client combos.

## R7 — Seam test mechanics

- `I run "<cmd>" in "<dir>"` expands `{{repo}}` (used by `golden_output.feature`), so fixture files can be copied from
  `test/integration/testdata/seam/<server>/` with `cp -R`.
- `--git` creates a baseline commit, so `git status --porcelain` lists modified and new files; pathspec exclusions
  `:!internal/infra/dependency :!internal/infra/server :!cmd` leave only out-of-bounds changes.
- Generated BDD injects fakes through `SetMainDb`, `SetRabbitmqItemEventsPublisher`, `SetItemCommandsConsumer`,
  `SetTracerProvider` (INIT-014) and builds the router through `GetApp`, so the replaced getter bodies compile and
  keep their setters, and the header-check middleware runs on every HTTP scenario.
- Decision: alternative constructions use only already-required modules (go.mod unchanged — it is outside the allowed
  paths).
