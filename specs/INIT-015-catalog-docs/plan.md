# Implementation Plan: Catalog, CLI, docs — replaceable clients, import boundaries, vendor neutrality

**Branch**: `init-015` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-015-catalog-docs/spec.md`

## Summary

The last item of epic #4. Seven slices, mostly template payload plus initializr test data:

1. **Text catalog** — `internal/infra/server/cli/presenter.go` `catalogText` prints `ID KIND STATUS REQUIRES
   DESCRIPTION` (`-` when a block requires nothing). JSON unchanged.
2. **`replacing-a-client.md`** — new core skill template `templates/go/claude/skills/core/replacing-a-client.md.tmpl`,
   rendered per selection: one section per client kind present (see [contract](contracts/generated-seams.md)).
3. **Import boundary** — `templates/go/base/import-allowlist.txt.tmpl` (rendered per selection) and a
   `check-imports` target in `templates/go/base/Makefile.tmpl`, called from `validate` right after `vet`.
   Implementation: `go list -f` over `./internal/... ./pkg/...` piped into an awk program kept in
   `scripts/check-imports.awk` (generated file), no new tool.
4. **Vendor neutrality** — rewrite the 20 core skills listed in research R4 with neutral names; move the vendor
   detail they carried into the matching block/option skills; remove Gin from `options/server/fiber/rest-router.md`
   (and Fiber from the gin one). New fixture `test/integration/testdata/vendor_terms.json` and a generic step that
   scans a directory against it.
5. **items_crud.feature** — fix the trim markers in `blocks/api/test/integration/features/items/items_crud.feature.tmpl`.
6. **Docs** — `templates/go/claude/root/CLAUDE.md.tmpl` (auth wording, compose row incl. rabbitmq, the new skill, the
   check), `templates/go/base/README.md.tmpl` (the check and the allowlist), initializr `README.md` (every block,
   option and flag, gate counts).
7. **Seam test** — `@gate_full` scenario outline in `test/integration/features/gate/seam.feature` with replacement
   files in `test/integration/testdata/seam/{fiber,gin}/`.

The golden (`test/integration/testdata/golden/default.{files,sha256}`) is regenerated on purpose: default output
changes in skills, CLAUDE.md, README.md, Makefile, items_crud.feature, plus the new skill, allowlist and awk script.

## Technical Context

**Language/Version**: Go 1.26 (initializr and generated repos); POSIX sh + awk in the generated Makefile.

**Primary Dependencies**: none new. The seam replacements use only modules each repo already requires
(`gorm.io/gorm`, `gorm.io/driver/postgres`, the otel `trace/noop` package from `go.opentelemetry.io/otel/trace`).

**Storage**: N/A.

**Testing**: initializr Godog suite — `make bdd-fast` (catalog, dry-run, vendor scan, replacing-a-client,
import-boundary generation checks, golden), `make bdd` (`@gate`: every gate repo runs `make validate`, which now
includes `check-imports`), `make gate-full` (`@gate_full`, incl. the boundary-violation scenarios and the seam).

**Target Platform**: macOS/Linux dev and CI (GitHub Actions ubuntu).

**Project Type**: CLI code generator.

**Constraints**: epic #4 — architecture unchanged, single construction point per client, neutral naming, BDD
in-memory, no plugin systems. Default output changes only as listed above.

**Scale/Scope**: 1 presenter function, 1 new skill template, 1 allowlist template, 1 awk script template, 1 Makefile
target, ~20 core skills + ~10 block/option skills reworded, 1 fixture, 1–2 generic steps, 5 feature files.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI**: only the text catalog gains a column; JSON and exit codes unchanged; no prompts.
- [x] **II. Green on arrival**: `check-imports` runs inside every gate repo's `make validate`; the seam repos run
  `make bdd` after the swap; all existing gate rows stay.
- [x] **III. Architecture skills are law**: the skills' rules keep their meaning — only examples/names become neutral;
  `check-imports` codifies architecture.md's "Dependency Rule" section verbatim (domain/application/integration/pkg
  rows, the `infra/properties` exception).
- [x] **IV. BDD-first**: every slice has a red scenario first (catalog text, vendor scan, skill content, allowlist,
  violations, golden, CLAUDE.md, seam).
- [x] **V. Only what was selected**: the allowlist, the new skill sections and every vendor term follow the
  selection; the vendor scan is the enforcement.
- [x] **VI. No secrets**: nothing secret added; seam fixtures use placeholder values only.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-015-catalog-docs/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── generated-seams.md        (replacing-a-client.md content, allowlist, check-imports)
│   ├── vendor-terms.md           (fixture format + scan step)
│   └── cli-catalog-text.md       (text catalog table)
├── checklists/
│   ├── requirements.md
│   └── catalog-docs.md
└── tasks.md
```

### Source Code (repository root)

Grouped by block (CLAUDE.md block table; template paths routed as the generated repo's path).

```text
internal/infra/server/cli/presenter.go                                   [Infra]      REQUIRES column
templates/go/
├── base/
│   ├── Makefile.tmpl                                                    [Build]      check-imports, validate
│   ├── import-allowlist.txt.tmpl                                        [Templates]  NEW per selection
│   ├── scripts/check-imports.awk.tmpl                                   [Build]      NEW
│   └── README.md.tmpl                                                   [Templates]  check + allowlist section
├── blocks/api/test/integration/features/items/items_crud.feature.tmpl   [Tests]      indentation
└── claude/
    ├── root/CLAUDE.md.tmpl                                              [Templates]  auth, compose, skill, check
    ├── skills/core/replacing-a-client.md.tmpl                           [Skills]     NEW per selection
    ├── skills/core/*.md                                                 [Skills]     neutral names (R4 list)
    ├── skills/blocks/<block>/*.md                                       [Skills]     receive vendor detail
    └── skills/options/server/{fiber,gin}/rest-router.md                 [Skills]     no cross-framework names
.claude/skills/                                                          synced by make sync-skills
README.md                                                                [Docs]       blocks/options/flags, gates
test/integration/
├── steps/then_terms_steps_test.go                                       [Tests]      NEW generic scan step
├── testdata/vendor_terms.json                                           [Tests]      NEW fixture
├── testdata/seam/{fiber,gin}/...                                        [Tests]      NEW replacement files
├── testdata/golden/default.{files,sha256}                               [Tests]      regenerated on purpose
└── features/
    ├── catalog/catalog.feature                                          [Tests]      REQUIRES column, otel
    ├── generate/generate_dry_run.feature                                [Tests]      every-block dry run
    ├── generate/generate_vendor_neutrality.feature                      [Tests]      NEW
    ├── generate/generate_replacing_a_client.feature                     [Tests]      NEW
    ├── generate/generate_import_boundary.feature                        [Tests]      NEW (+@gate_full violations)
    ├── generate/generate_docs.feature                                   [Tests]      NEW CLAUDE.md + items_crud
    └── gate/seam.feature                                                [Tests]      NEW @gate_full
```

**Structure Decision**: Only one initializr production file changes (the presenter, Infrastructure block). The
renderer already renders `*.tmpl` in `claude/skills/core` (shared skills use `.md.tmpl` today) and writes nothing for
an empty render, so no renderer change. `scripts/sync-skills.sh` copies only `*.md`, so the `.md.tmpl` skill is not
copied into initializr's own `.claude/skills/` (initializr is not a generated service; correct).

## Design

### Text catalog (`presenter.go` `catalogText`)

Header `ID\tKIND\tSTATUS\tREQUIRES\tDESCRIPTION`; REQUIRES is `strings.Join(block.Requires, ",")` or `-`.

### `import-allowlist.txt` (rendered per selection)

```
# Third-party modules the inner layers may import. One "<layer> <module-prefix>" per line.
# Layers: domain, application, integration. Infrastructure (internal/infra, cmd) may import anything.
# Adding a line is a conscious architecture decision: say why in the pull request.
integration github.com/google/uuid
integration github.com/go-playground/validator/v10
integration github.com/lestrrat-go/jwx/v2          (auth jwt)
integration gorm.io/gorm                           (any sql block)
```

Plus `integration go.opentelemetry.io/otel` with otel and sqs or rabbitmq (INIT-014's `internal/integration/publisher/traced.go`). Every
gate combination runs `make validate`, which proves the rendered list is sufficient (research R3).

### `make check-imports`

```make
check-imports:
	@go list -f '{{.ImportPath}}{{range .Imports}} {{.}}{{end}}' ./internal/... ./pkg/... \
		| awk -v module=$(shell go list -m) -f scripts/check-imports.awk import-allowlist.txt -
```

The awk program loads the allowlist (first file), then for each package line classifies the package's layer from
its path (`internal/domain`, `internal/application`, `internal/integration`, `internal/infra`, `pkg/<x>`, other
`internal/*`), classifies each import (stdlib = first path element without a dot; internal = prefixed by the module;
else third-party) and prints `<package>: imports <import> (<rule>)` for each violation; exits 1 if any. Rules exactly
as spec FR-006. `cmd/` and `internal/infra/**` are unrestricted.

`validate` order: sort-imports, fix-struct-alignment, vet, **check-imports**, check-dead-code, dependency-check, tests,
validate-coverage.

### `replacing-a-client.md` sections (per selection)

See [contracts/generated-seams.md](contracts/generated-seams.md). Kinds and their getters (verified on
origin/main ac1636f, tracer from INIT-014's contract):

| Kind | Present when | File / function | Returns | Test hook |
|---|---|---|---|---|
| SQL database (per instance) | postgres/mysql | `internal/infra/dependency/database/<name>_db.go` `Get<Name>Db` | `*gorm.DB` | `Set<Name>Db` |
| Cache | redis | `.../database/redis.go` `GetRedis` | `redis.UniversalClient` | `SetRedis` |
| Queue client | sqs | `.../database/sqs.go` `GetSqs` | `aws.SqsApi` | `SetSqs` |
| Broker connection | rabbitmq | `.../database/rabbitmq.go` `GetRabbitmq` | `rabbitmq.Connection` | publisher/consumer setters |
| Message publishers/consumers | sqs/rabbitmq (+worker) | `.../messaging/*.go` | `adapter.MessagePublisher[T]` / `adapter.MessageConsumer[T]` | `Set…Publisher` / `Set…Consumer` |
| Tracer provider | otel | `.../telemetry/tracer_provider.go` `GetTracerProvider` | `trace.TracerProvider` | `SetTracerProvider` |
| Authenticated-group middleware | api | `.../server/router.go` `GetApp` middleware list; `internal/infra/server/middleware/` | `adapter.Middleware` | exercised by every HTTP scenario |
| Token validation | auth jwt | `.../entrypoint/authorization_validator.go` `GetAuthorizationValidator` | `adapter.AuthorizationValidator` | JWKS `httptest` server via the env var |
| Outbound HTTP client | api | `.../http/client.go` `GetHttpClient` | `httpClient.Client` | `SetHttpClient` (INIT-014 adds it) |

Names that are vendor names appear only in sections present for their block, so the skill passes the vendor scan.

### Vendor neutrality

Fixture `vendor_terms.json`:

```json
{
  "terms": [
    {"term": "Redis", "allowedBy": ["redis"]},
    {"term": "gin", "match": "word", "allowedBy": ["server=gin"]},
    ...
  ],
  "exemptions": [
    {"path": ".specify/**", "terms": ["Docker", "docker"]},
    {"path": ".claude/skills/speckit-*/**", "terms": ["Docker", "docker"]},
    {"path": "README.md", "terms": ["Docker", "docker", "docker-compose"]},
    {"path": "Makefile", "terms": ["docker"]},
    {"path": "docker-compose.yml", "terms": ["*"]}
  ]
}
```

New generic step: `^no file under "([^"]*)" should contain a term of the fixture "([^"]*)" not allowed by "([^"]*)"$`
— the third argument is the selection tokens (`redis,server=gin,auth=jwt`, the same tokens the fixture uses). Whole-word,
case-sensitive match; `go.mod`/`go.sum` excluded; on failure lists `path:line: term`. Lives in a new
`then_terms_steps_test.go` (keeps `then_files_steps_test.go` under the size limit).

Rewording principle (R4): keep every rule; replace vendor examples with neutral ones (`Get<Name>Db` / `*gorm.DB` →
"the database client getter returning the library's standard type"; Redis → cache; SQS/SNS/S3 → queue / topic / object
storage; MongoDB/DynamoDB → document store; RabbitMQ → broker; miniredis/SQLite → in-memory substitute). Where a core
skill needs a concrete example, it uses the in-process `memorystore` (always generated) or a neutral placeholder
type. Vendor-specific examples removed from core move into the block skills (`mock-redis.md`, `pkg-redis.md`,
`mock-sqs.md`, `pkg-aws.md`, `models.md`/`mock-database.md`, `pkg-rabbitmq.md`/`mock-broker.md`, otel's `telemetry.md`)
when they are not already there.

### items_crud.feature.tmpl

Replace the `[[ if … -]]` trims so indentation is emitted literally (e.g. `[[- if …]]` trimming the preceding newline
and keeping the line's own indentation), producing for jwt + http-client:

```
Feature: Item CRUD

  Background:
    Given the header contains a token with the scopes "items:read items:write"
    And the "POST" request to "/v1/validate-item" returns status 200 with the following response
      """
      {"valid": true}
      """

  @items_create
```

and for `--auth none` without http-client no Background and exactly one blank line between `Feature:` and
`@items_create`.

### Seam test

`features/gate/seam.feature`, `@gate_full`, outline over `server` ∈ {fiber, gin}:

```
When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --with postgres,rabbitmq,otel --git --dir repo -o json"
Then the exit code should be 0
When I run "cp -R {{repo}}/test/integration/testdata/seam/<server>/. ." in "repo"
Then the exit code should be 0
When I run "git status --porcelain" in "repo"
Then the stdout should match "\S"
When I run "git status --porcelain -- . :!internal/infra/dependency :!internal/infra/server :!cmd" in "repo"
Then the stdout should be empty
When I run "make setup" / "make bdd" in "repo"
Then the exit code should be 0
```

Replacement files (per server where the file differs): `internal/infra/dependency/database/main_db.go` (explicit
`postgres.Config`, `gorm.Config{PrepareStmt: true}`, pool limits — keeps `SetMainDb` and the closer),
`internal/infra/dependency/database/rabbitmq.go` (constructs through an alternative path of the same
`rabbitmq.Connection` type — keeps registration), `internal/infra/dependency/messaging/rabbitmq_item_events.go`
(alternative construction of the publisher, same setter), `internal/infra/dependency/telemetry/tracer_provider.go`
(`noop.NewTracerProvider()`, keeps `SetTracerProvider`), `internal/infra/dependency/server/router.go` (adds
`middleware.NewHeaderCheck()` to the authenticated-group list) + new `internal/infra/server/middleware/header_check.go`
(implements `adapter.Middleware`; rejects with 403 only requests carrying `X-Blocked-By-Platform`). The files are
written against the generated output after INIT-014 merges (exact bodies copied from that output and altered).

## Complexity Tracking

None — no constitution violation.
