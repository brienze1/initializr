# Implementation Plan: s3 block — presigned upload and download with an in-process fake

**Branch**: `init-026` | **Date**: 2026-12-06 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-026-s3-block/spec.md`

## Summary

A new available integration block, `s3` (`--with s3`), no options, no instances. It is a template-only change in
initializr: a catalog entry, a new overlay `templates/go/blocks/s3/`, a new skill folder
`templates/go/claude/skills/blocks/s3/`, `has "s3"` branches in shared base/api templates, lockfile atoms, and the
initializr BDD rows that pin it. No initializr Go code changes (the renderer already expands `__dbmigrations__` for
every source and `scripts/lockfiles` already pairs every add-on with `otel`).

In a generated repo with s3:

- `GetS3()` (`internal/infra/dependency/database/s3.go`) builds the AWS config, the S3 client and its presign client
  in one `sync.Once` (otelaws with otel; endpoint override only when non-empty) and returns `aws.S3Clients`;
  `SetS3` is the test hook.
- `pkg/aws/s3.go` wraps the SDK in a neutral `S3HelperAdapter` (presign put/get, head, copy, delete).
- `internal/integration/persistence/attachment.go` implements the five storage use cases on top of the helper, behind
  `adapter.AttachmentPersistence`.
- Domain gains `Attachment`, `AttachmentPolicy`, `AttachmentUpload`, `AttachmentDownload`, `StoredObject` and
  `Item.Attachment`; application gains three services (request upload, confirm, download) and the delete-item service
  deletes the object first.
- Three routes in `route/item_attachment.go` with an `ItemAttachment` controller and DTOs; a guarded `file_name`
  validator tag.
- Item persistence (memory record, SQL model, owned-schema migration `000002`) stores the attachment; events carry it.
- BDD: `mock.S3` fake (deterministic signing, `httptest` server enforcing signature/content type/expiry), generic
  storage steps, `items_attachments.feature`; a domain unit test for the attachment rules.
- Local dev: Lyrebird with seeded S3 mocks in compose; skills `storage.md`, `mock-s3.md`, `pkg-aws-s3.md`.

The default output is byte-identical (golden unchanged).

## Technical Context

**Language/Version**: Go 1.26 (initializr and generated repos).

**Primary Dependencies** (generated repo, s3 only; versions settled by `make templates-gomod`):
`github.com/aws/aws-sdk-go-v2` (≈v1.48), `…/config` (≈v1.33), `…/service/s3`; with otel
`go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws` (≈v0.72, matching the other
contrib modules). `github.com/google/uuid` (already present) for upload ids. initializr gains no dependency.

**Storage**: generated repos — S3 (bucket from `ATTACHMENTS_BUCKET`); attachment metadata in the item store.

**Testing**: initializr Godog suite (`make bdd-fast`, `make bdd` → `@gate`, `make gate-full` → `@gate_full`); generated
repo `make validate`, `make bdd`, `make unit`, `go mod tidy` no-op.

**Target Platform**: generated services against AWS S3 or any S3-compatible store (path-style configurable).

**Project Type**: CLI code generator — template work under `templates/go/`.

**Performance Goals**: bytes never transit the service (presigned URLs); `make templates-gomod` grows from 2^10 to
2^11 combinations per base (parallel) plus 4 `+s3` and 4 `+otel+s3` atoms per auth/server base (16 new atom
folders).

**Constraints**: architecture unchanged; one construction point; neutral naming; BDD in-process only; golden
unchanged; integration layer imports only allow-listed modules (`import-allowlist.txt`), so the SDK stays in `pkg/aws`
and infra.

**Scale/Scope**: ≈45 new template files, ≈25 edited template files, 3 skills, 1 new initializr feature, rows in 6
existing initializr features, 1 fixture, README row.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI** — `--with s3` is a new value of an existing flag; catalog JSON shape unchanged;
  generation stays offline (lockfiles embedded).
- [x] **II. Green on arrival** — `@gate` gains `--with s3`; `@gate_full` gains five s3 rows (gin, `--auth none`, owned
  postgres + redis, owned mysql + sqs, worker + otel + rabbitmq + redis, otel + http-client); `make templates-gomod`
  tidies every combination with s3.
- [x] **III. Architecture skills** — every file placed per `architecture.md`'s table (research R1): entities in
  `domain/entity`, use-case interfaces in `application/usecase`, services + adapters in `application/service` and
  `application/adapter`, storage implementation in `integration/persistence`, controller/DTO/route in
  `integration/entrypoint`, getters in `infra/dependency/*`, SDK wrapper in `pkg/aws`, fake in
  `test/integration/mock`. Work is ordered block by block (tasks.md).
- [x] **IV. BDD-first** — initializr: `generate_s3.feature` and the new rows are written red first; generated repo:
  `items_attachments.feature` drives the example, only the outermost boundary (S3 clients) is faked; the only unit test
  is domain logic (`test/unit/domain/attachment_test.go`).
- [x] **V. Only what was selected** — everything is in `blocks/s3/` or behind `has "s3"`; skills ship only with s3;
  `pkg-aws.md` stays sqs-only; default and every non-s3 output unchanged.
- [x] **VI. No secrets** — only dummy local signing keys (`local`/`local`) for a mock that does not verify signatures;
  presigned URLs are never logged.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-026-s3-block/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── generated-http.md
│   └── generated-s3-block.md
├── checklists/
└── tasks.md
```

### Source Code — by block (CLAUDE.md block order)

**Domain** (`templates/go/…/internal/domain/**` → `entities.md`)

```text
templates/go/blocks/s3/internal/domain/entity/attachment.go.tmpl            (new)
templates/go/blocks/s3/internal/domain/entity/attachment_policy.go.tmpl     (new)
templates/go/blocks/s3/internal/domain/entity/attachment_upload.go.tmpl     (new)
templates/go/blocks/s3/internal/domain/entity/attachment_download.go.tmpl   (new)
templates/go/blocks/s3/internal/domain/entity/stored_object.go.tmpl         (new)
templates/go/base/internal/domain/entity/item.go.tmpl                       (edit: has "s3" field + Attach/HasAttachment)
```

**Application** (`usecases.md`, `services.md`, `adapters.md`)

```text
templates/go/blocks/s3/internal/application/usecase/{presign_attachment_upload,find_stored_object,copy_stored_object,delete_stored_object,presign_attachment_download}.go.tmpl (new)
templates/go/blocks/s3/internal/application/adapter/{request_attachment_upload,confirm_attachment,get_attachment_download}.go.tmpl (new)
templates/go/blocks/s3/internal/application/service/{request_attachment_upload,confirm_attachment,get_attachment_download}.go.tmpl (new)
templates/go/base/internal/application/service/delete_item.go.tmpl         (edit: delete object first)
```

**Integration·In** (`controllers.md`, `error-handler.md`, `dtos.md`, `adapters.md`; routes per `rest-router.md`)

```text
templates/go/blocks/s3/internal/integration/entrypoint/route/item_attachment.go.tmpl        (new)
templates/go/blocks/s3/internal/integration/entrypoint/controller/item_attachment.go.tmpl   (new)
templates/go/blocks/s3/internal/integration/entrypoint/dto/{attachment,create_attachment_upload,attachment_upload,confirm_attachment,attachment_download}.go.tmpl (new)
templates/go/blocks/s3/internal/integration/adapter/item_attachment_controller.go.tmpl      (new)
templates/go/blocks/api/internal/integration/entrypoint/dto/item.go.tmpl                    (edit: attachment field)
templates/go/blocks/api/internal/integration/entrypoint/route/router.go.tmpl                (edit: itemAttachment routes on v1)
templates/go/blocks/api/internal/integration/entrypoint/validator/custom.go.tmpl            (edit: file_name tag)
```

**Integration·Out** (`persistence.md`, `models.md`, `dtos.md`, `adapters.md`; publisher dto per `publishers.md`)

```text
templates/go/blocks/s3/internal/integration/adapter/attachment_persistence.go.tmpl     (new)
templates/go/blocks/s3/internal/integration/persistence/attachment.go.tmpl         (new)
templates/go/base/internal/integration/persistence/memory/item_record.go.tmpl      (edit)
templates/go/blocks/sql/internal/integration/persistence/model/item.go.tmpl        (edit)
templates/go/blocks/s3/__dbmigrations__/000002_add_item_attachment.{up,down}.sql.tmpl (new)
templates/go/blocks/messaging/internal/integration/publisher/dto/item_payload.go.tmpl (edit)
```

**Infrastructure** (`dependency-injection.md`, `properties.md`, `rest-router.md`)

```text
templates/go/blocks/s3/internal/infra/dependency/database/s3.go.tmpl                          (new)
templates/go/blocks/s3/internal/infra/dependency/integration/attachment_persistence.go.tmpl       (new)
templates/go/blocks/s3/internal/infra/dependency/application/{request_attachment_upload,confirm_attachment,get_attachment_download}.go.tmpl (new)
templates/go/blocks/s3/internal/infra/dependency/integration/attachment_validator.go.tmpl (new)
templates/go/blocks/s3/internal/integration/validator/attachment.go.tmpl                (new)
templates/go/blocks/s3/internal/application/usecase/validate_attachment.go.tmpl          (new)
templates/go/blocks/s3/internal/integration/adapter/attachment_validator.go.tmpl         (new)
templates/go/blocks/s3/internal/infra/dependency/entrypoint/item_attachment_controller.go.tmpl (new)
templates/go/base/internal/infra/dependency/application/delete_item.go.tmpl                   (edit)
templates/go/base/internal/infra/properties/properties.go.tmpl                                (edit: Aws for sqs|s3, Attachments)
templates/go/options/server/{fiber,gin}/internal/infra/dependency/server/router.go.tmpl       (edit: route.ItemAttachment)
```

**Packages** (`pkg-generic.md` + `pkg-aws.md` + `pkg-aws-s3.md` once written in T041)

```text
templates/go/blocks/s3/pkg/aws/s3.go.tmpl   (new)
```

**Tests** (`bdd-*`, `testing-setup.md`, `mock-generic.md` + `mock-s3.md`, `unit-testing.md`)

```text
templates/go/blocks/s3/test/integration/mock/s3.go.tmpl                                   (new)
templates/go/blocks/s3/test/integration/steps/{given,when,then}_storage_steps_test.go.tmpl (new)
templates/go/blocks/s3/test/integration/features/items/items_attachments.feature.tmpl     (new)
templates/go/blocks/s3/test/unit/domain/attachment_test.go.tmpl                           (new)
templates/go/base/test/integration/steps/step_definitions_test.go.tmpl                    (edit)
```

**Build / config / docs (templates)**

```text
templates/go/catalog.json                                  (edit)
templates/go/base/go.mod.tmpl                              (edit)
templates/go/base/.env.example.tmpl                        (edit)
templates/go/base/docker-compose.yml.tmpl                  (edit: lyrebird)
templates/go/blocks/s3/local/lyrebird/s3.yaml.tmpl         (new)
templates/go/base/Makefile.tmpl                            (edit: compose targets with s3)
templates/go/base/README.md.tmpl                           (edit: block row, env rows, run, external-schema note)
templates/go/claude/root/CLAUDE.md.tmpl                    (edit: routing rows)
templates/go/claude/skills/core/replacing-a-client.md.tmpl (edit: "## Object storage" section, s3 only)
templates/go/claude/skills/blocks/s3/{storage,mock-s3,pkg-aws-s3}.md (new)
templates/go/modules/*+s3/, *+otel+s3/   (generated by make templates-gomod; corrections.json was removed by INIT-029)
```

**initializr itself** (Tests block, Build block)

```text
test/integration/features/generate/generate_s3.feature                 (new, @s3)
test/integration/features/catalog/catalog.feature                      (edit: 15/10/5, s3 row, blocks.9)
test/integration/features/generate/generate_selection.feature          (edit: s3 rows)
test/integration/features/generate/generate_vendor_neutrality.feature  (edit: s3 rows)
test/integration/features/generate/generate_replacing_a_client.feature (edit: s3 row)
test/integration/features/generate/template_integrity.feature          (edit: s3 rows, 10 available)
test/integration/features/gate/generated_repo_gate.feature             (edit: gate rows)
test/integration/testdata/vendor_terms.json                            (edit)
.claude/skills/{storage,mock-s3,pkg-aws-s3}.md                         (make sync-skills)
README.md                                                              (edit: --with row)
```

**Structure Decision**: a new block overlay plus guarded edits of shared templates, exactly as the sqs/redis/otel
blocks did; no new folder kind in the generated architecture (research R1).

### BDD features that lock each requirement

| Requirement | Locked by |
|---|---|
| FR-001 | `catalog.feature`, `template_integrity.feature`, `generate_selection.feature` |
| FR-002, FR-003, FR-004 | `generate_s3.feature` (`@s3_getter`, `@s3_otel`, `@s3_sdk_boundary`); gate rows |
| FR-005–FR-013 | generated `items_attachments.feature` (run by every gate row with s3); `@s3_example_files` |
| FR-014, FR-016 | `generate_s3.feature` (`@s3_configuration`, `@s3_local_mock`) |
| FR-015 | `generate_s3.feature` (`@s3_events`); gate rows with sqs/rabbitmq/redis |
| FR-017–FR-019 | `generate_s3.feature` (`@s3_bdd_files`); gate rows run them |
| FR-020 | `template_integrity.feature`, `generate_selection.feature`, `generate_replacing_a_client.feature`, `@skill_drift` |
| FR-021 | `template_integrity.feature` (`@template_lockfile_atoms`), gate `go mod tidy` check |
| FR-022 | `golden_output.feature` (unchanged), `@s3_scope_guard` |
| FR-023 | `generate_vendor_neutrality.feature` + fixture |
| FR-024 | `generate_s3.feature` (`@s3_no_url_logging`: storage files never pass the URL to `logger.`) |

## Implementation notes per block

- **Domain**: `AttachmentPolicy.AllowsContentType` is exact, case-sensitive match on the media type as sent; the
  service rejects with `errs.BadRequestError("content type not allowed", "ATT-01400")`.
- **Application**: confirm's order is fixed (spec FR-010): find item → find staged object → (reject: delete staged,
  return error) → copy → attach → update → publish → delete staged (failure logged at error level, not returned). Delete-item: find → delete object (when attached) → delete item →
  publish. No lock/transaction (spec Clarifications).
- **Integration·In**: the router gains `itemAttachment Routes` (s3 only) registered on `v1` right after `r.item`;
  the controller follows `controllers.md`, except that `RequestUpload` and `Download` log `Finished` with
  `map[string]any{"id": id, "upload_id": …, "expires_at": …}` (never the DTO, which holds the URL — FR-024); `Confirm`
  logs the item DTO as usual.
- **Integration·Out**: `NewAttachmentPersistence` gets the bucket as a string; it never logs URLs. Memory record and SQL
  model map nil ⇄ no attachment.
- **Infrastructure**: properties parse `ATTACHMENTS_MAX_SIZE` with `strconv.ParseInt` and `S3_USE_PATH_STYLE` with
  `strconv.ParseBool`, falling back to defaults; `strconv` import condition extends to s3; `AllowedContentTypes` splits
  on `,` and trims. The `Aws` struct's guard becomes `has "sqs" "s3"` with per-field guards.
- **Packages**: `pkg/aws/s3.go` is in package `aws` next to `sqs.go`; both declare `loggerAdapter` — the s3 file must
  not redeclare it when sqs is selected: `s3.go` declares the identical `loggerAdapter` (Debug, Error) only under
  `[[- if not (has "sqs")]]`, so `sqs.go` and every sqs-only output stay byte-identical (FR-022).
- **Tests**: the fake's server is started once in `NewS3` and lives for the suite; `Reset` keeps the server.
