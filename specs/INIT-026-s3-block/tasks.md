---

description: "Tasks for INIT-026 — s3 block"
---

# Tasks: s3 block — presigned upload and download with an in-process fake

**Input**: Design documents from `specs/INIT-026-s3-block/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/generated-http.md, contracts/generated-s3-block.md

**Tests**: MANDATORY (constitution IV, BDD-first). initializr's own scenarios (`generate_s3.feature` and the new rows)
and the generated repo's `items_attachments.feature` are written first and proven red before the templates exist.

**Organization**: by user story; inside each phase, work follows CLAUDE.md's block order (Domain → Application →
Integration·In → Integration·Out → Infrastructure → Packages → Tests → Build) and loads that block's skills. Template
paths are relative to `templates/go/`. After each batch of template changes: `make sort-imports` and generate one s3
repo to compile it (`initializr new go … --with s3` + `make validate` in it) before moving on.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1–US6 from spec.md)

---

## Phase 1: Setup (red scenarios + catalog)

**Purpose**: initializr scenarios that pin the block, proven red; the catalog entry that makes `--with s3` valid.

- [x] T001 Write `test/integration/features/generate/generate_s3.feature` (`@all @s3`) with the scenarios listed in plan.md's "BDD features" table: `@s3_example_files` (every new file of plan.md's Source Code exists with `--with s3`: `pkg/aws/s3.go`, `internal/infra/dependency/database/s3.go`, `internal/integration/persistence/attachment.go`, `internal/integration/entrypoint/route/item_attachment.go`, `test/integration/mock/s3.go`, `test/integration/features/items/items_attachments.feature`, `test/unit/domain/attachment_test.go`), `@s3_getter` (getter contains `func GetS3() aws.S3Clients`, `func SetS3(clients aws.S3Clients)`, `s3.NewPresignClient(`, `lifecycle.GetRegistry().Register("s3"`, `UsePathStyle`, `if endpoint != ""`), `@s3_sdk_boundary` (`no file under "out/internal/integration"`, `out/internal/application`, `out/internal/domain` should match `aws-sdk-go-v2`), `@s3_otel` (with `otel,s3` the getter contains `otelaws.AppendMiddlewares(&awsConfig.APIOptions)` and `go.mod` contains `otelaws`; with `s3` only it does not), `@s3_configuration` (`.env.example` contains `S3_ENDPOINT_URL=http://localhost:9100`, `S3_USE_PATH_STYLE=true`, `ATTACHMENTS_BUCKET=orders-attachments`, `ATTACHMENTS_UPLOAD_URL_TTL=5m`, `ATTACHMENTS_DOWNLOAD_URL_TTL=1m`, `ATTACHMENTS_MAX_SIZE=10485760`, `ATTACHMENTS_ALLOWED_CONTENT_TYPES=application/pdf,image/png,image/jpeg,text/plain`; README lists them), `@s3_sqs_shared` (with `sqs,s3` the properties file contains `ItemsQueueUrl` and `S3EndpointUrl`, `.env.example` contains `AWS_ENDPOINT_URL=http://localhost:9324` and `S3_ENDPOINT_URL`), `@s3_local_mock` (`docker-compose.yml` contains `ghcr.io/brienze1/lyrebird:0.2.9`, `"9100:8080"`, `./local/lyrebird:/config:ro`; `local/lyrebird/s3.yaml` contains `x-amz-copy-source` and `/orders-attachments/uploads/*/*`; Makefile has `compose-up`), `@s3_migrations` (outline: `--with postgres --db-schema owned` → `migrations/000002_add_item_attachment.up.sql` contains `attachment_uploaded_at TIMESTAMPTZ`; mysql → `DATETIME(6)`; `--with postgres` external → path `out/migrations` does not exist; `--with postgres:orders,mysql:catalog --db-schema catalog=owned` → no `migrations/catalog/000002_add_item_attachment.up.sql`), `@s3_events` (with `s3,rabbitmq` the item payload DTO contains `Attachment`), `@s3_bdd_files` (step files and `items_attachments.feature` tags), `@s3_no_url_logging` (no file under `out/internal/integration` or `out/pkg/aws` should match `[Ll]ogger\.[A-Za-z]+\([^)]*[Uu]rl`, and `out/internal/integration/entrypoint/controller/item_attachment.go` should contain `"expires_at"`), `@s3_scope_guard` (default and `--with sqs` outputs: no `pkg/aws/s3.go`, no `lyrebird`, `dto/item.go` does not contain `Attachment`, `sqs.go` still declares `loggerAdapter`). Reuse only existing generic steps.
- [x] T002 [P] Add s3 rows to `test/integration/features/catalog/catalog.feature`: totals 15 blocks / 10 available / 5 planned, outline row `| s3 | integration | available |`, and `blocks.9.id` is `s3`; add the table line assertion `(?m)^s3\s+integration\s+available\s+-\s+Object storage`.
- [x] T003 [P] Add s3 rows to `test/integration/features/generate/generate_selection.feature`: selection/absence outlines `| s3 | internal/integration/persistence/attachment.go … | items_attachments.feature | ATTACHMENTS_BUCKET |` (match the existing column layout), dependency outline `| s3 | github.com/aws/aws-sdk-go-v2/service/s3 |`, make-target outline `| s3 | compose-up |`, skill outline rows `storage.md`, `mock-s3.md`, `pkg-aws-s3.md`.
- [x] T004 [P] Add rows to `test/integration/features/generate/template_integrity.feature`: `@template_no_collisions` `| s3 |`; `@template_block_skills` `| s3 | storage.md |`, `| s3 | mock-s3.md |`, `| s3 | pkg-aws-s3.md |`; `@template_catalog_overlays` count 10 + directory `templates/go/blocks/s3`; `@template_lockfile_atoms` rows `api.auth-jwt.server-fiber+s3`, `api.auth-jwt.server-gin+s3`, `api.auth-none.server-fiber+s3`, `api.auth-none.server-gin+s3`, `api.auth-jwt.server-fiber+otel+s3`.
- [x] T005 [P] Add the row `| --with s3 | ## Object storage | internal/infra/dependency/database/s3.go | GetS3() aws.S3Clients | SetS3 |` to `test/integration/features/generate/generate_replacing_a_client.feature`.
- [x] T006 [P] Add vendor-neutrality rows to `test/integration/features/generate/generate_vendor_neutrality.feature` (`| --with s3 | server=fiber,auth=jwt,s3 |`, `| --server gin --auth none --with s3,sqs,otel | server=gin,auth=none,s3,sqs,otel |`) and update `test/integration/testdata/vendor_terms.json`: `AWS`, `Aws`, `aws`, `S3` allowed by `sqs` and `s3`; new terms `Lyrebird`, `lyrebird`, `otelaws` (`otelaws` allowed by `otel`), `Lyrebird`/`lyrebird` allowed by `s3`.
- [x] T007 [P] Add gate rows to `test/integration/features/gate/generated_repo_gate.feature`: `@gate` `| --with s3 |`; `@gate_full` `| --server gin --auth none --with s3 |`, `| --with postgres,redis,s3 --db-schema owned |`, `| --server gin --with mysql,sqs,s3 --db-schema owned |`, `| --entrypoint api,worker --with otel,s3,rabbitmq,redis |`, `| --auth none --with otel,s3,http-client |`.
- [x] T008 Run `make bdd TAG='@s3,@catalog,@selection,@template_integrity,@replacing_a_client_kinds,@vendor_neutrality'` and record that every new row/scenario is red (unknown block `s3`), then add the s3 entry of contracts/generated-s3-block.md to `templates/go/catalog.json` right after `otel`.

---

## Phase 2: Foundational (blocking prerequisites for every story)

**Purpose**: domain types, the storage port + adapter, the getter, properties, the fake and the harness — everything
the attachment flows share.

### Domain (load `entities.md`, `comments.md`, `naming-conventions.md`, `architecture.md`)

- [x] T009 [P] Create `blocks/s3/internal/domain/entity/attachment.go.tmpl` (`Attachment`, `NewAttachment`, `ContentDisposition`, `AttachmentStagingKey`, `AttachmentKey` per data-model.md and research R8).
- [x] T010 [P] Create `blocks/s3/internal/domain/entity/attachment_policy.go.tmpl`, `attachment_upload.go.tmpl`, `attachment_download.go.tmpl`, `stored_object.go.tmpl` per data-model.md.
- [x] T011 Edit `base/internal/domain/entity/item.go.tmpl`: with `has "s3"` add `Attachment *Attachment`, `Attach`, `HasAttachment` (betteralign field order).

### Application (load `usecases.md`, `services.md`, `adapters.md`, `entities.md`)

- [x] T012 [P] Create the five use-case interfaces in `blocks/s3/internal/application/usecase/` (`presign_attachment_upload.go.tmpl`, `find_stored_object.go.tmpl`, `copy_stored_object.go.tmpl`, `delete_stored_object.go.tmpl`, `presign_attachment_download.go.tmpl`) with the signatures of data-model.md.

### Integration·Out (load `persistence.md`, `models.md`, `dtos.md`, `adapters.md`)

- [x] T013 [P] Create `blocks/s3/internal/integration/adapter/attachment_persistence.go.tmpl` (`AttachmentPersistence` embedding the five use cases).
- [x] T014 Create `blocks/s3/internal/integration/persistence/attachment.go.tmpl` (`NewAttachmentPersistence(s3 aws.S3HelperAdapter, bucket string)`; uuid upload id; error mapping `ATT-02404`, `STO-01500/02500/03500` per research R6; logs keys/sizes, never URLs).
- [x] T015 [P] Edit `base/internal/integration/persistence/memory/item_record.go.tmpl` (s3: `attachmentRecord`, nil ⇄ no attachment) and `blocks/sql/internal/integration/persistence/model/item.go.tmpl` (s3: four nullable `attachment_*` columns per data-model.md).
- [x] T016 [P] Create `blocks/s3/__dbmigrations__/000002_add_item_attachment.up.sql.tmpl` and `.down.sql.tmpl` (guard `and .Db.Owned .Db.Primary`, postgres and mysql column types of data-model.md).

### Packages (load `pkg-generic.md`, `pkg-aws.md`; `pkg-aws-s3.md` is authored in T041 and must match this file)

- [x] T017 Create `blocks/s3/pkg/aws/s3.go.tmpl` per contracts/generated-s3-block.md (`S3Api`, `S3PresignApi`, `S3Clients`, `S3Object`, `PresignedRequest`, `ErrObjectNotFound`, `S3HelperAdapter`, `S3(...)`; `loggerAdapter` declared only `[[- if not (has "sqs")]]`).

### Infrastructure (load `dependency-injection.md`, `properties.md`, `rest-router.md`)

- [x] T018 Edit `base/internal/infra/properties/properties.go.tmpl`: `Aws` struct for `has "sqs" "s3"` with per-field guards, `S3EndpointUrl`/`S3UsePathStyle` (s3), new `Attachments` struct and parsing (`parseInt64`, `parseBool`, `splitList`; TTLs ≤ 0 or > 7 days and max size ≤ 0 fall back to the defaults) per research R10; `strconv` import condition includes s3.
- [x] T019 Create `blocks/s3/internal/infra/dependency/database/s3.go.tmpl` (`GetS3`/`SetS3` per contracts/generated-s3-block.md; otelaws under `has "otel"`; `BaseEndpoint` only when non-empty).
- [x] T020 [P] Create `blocks/s3/internal/infra/dependency/integration/attachment_persistence.go.tmpl` (`GetAttachmentPersistence`) and `blocks/s3/internal/infra/dependency/application/attachment_policy.go.tmpl` (`attachmentPolicy()` from properties).
- [x] T021 Edit `base/go.mod.tmpl` (s3 requires: aws-sdk-go-v2, config, service/s3; with otel the otelaws module) and run `make templates-gomod` to create the `+s3` and `+otel+s3` atoms under `templates/go/modules/` and refresh `corrections.json`. (After rebasing onto INIT-029 the corrections file no longer exists; the generator tidies each repository.)

### Tests — harness (load `bdd-testing.md`, `bdd-step-definitions.md`, `testing-setup.md`, `mock-generic.md`)

- [x] T022 Create `blocks/s3/test/integration/mock/s3.go.tmpl` (`mock.S3` per research R4 and contracts/generated-s3-block.md, including `FailDeletes`).
- [x] T023 Edit `base/test/integration/steps/step_definitions_test.go.tmpl` (s3: `s3` field, `mock.NewS3(test.time.Now)`, `database.SetS3(aws.S3Clients{Client: test.s3, Presign: test.s3})`, `t.s3.Reset()` in `before`, `ATTACHMENTS_BUCKET=attachments` in `resetEnv`, register the three storage step groups).
- [x] T024 [P] Create `blocks/s3/test/integration/steps/given_storage_steps_test.go.tmpl`, `when_storage_steps_test.go.tmpl`, `then_storage_steps_test.go.tmpl` with exactly the steps of contracts/generated-s3-block.md (each file under the size limit of `bdd-step-definitions.md`).

**Checkpoint**: `initializr new go … --with s3` compiles and `make validate` passes in it (deadcode: the port is wired in Phase 3).

---

## Phase 3: User Story 1 — upload and confirm (Priority: P1) 🎯 MVP

**Goal**: a client gets an upload ticket, uploads to storage, confirms, and the item carries the attachment.

**Independent Test**: generated `@attachments_upload_confirm` and `@attachments_replace` pass against the fake.

- [x] T025 [US1] Write `blocks/s3/test/integration/features/items/items_attachments.feature.tmpl` Background (same auth/http-client rendering as `blocks/sqs/test/integration/features/items/items_events.feature.tmpl`) and scenarios `@attachments_upload_confirm` (spec US1 scenarios 1–3: ticket fields, `expires_at` = now + 5m, upload 200, staged object at `uploads/{{item_id}}/{{upload_id}}`, confirm 200 with `attachment.*`, object at `items/{{item_id}}/attachment` with the content, staged object gone, `GET /v1/items/{{item_id}}` shows the attachment — the scenario also calls `GET /v1/items/{{item_id}}` once before confirming, so with redis the cached item must be evicted; rendered with `[[if has "sqs"]]` it asserts `the sqs queue "items" should have the 2 message published` (1 = `item.created`) with `type` `item.updated` and `item.attachment.file_name` `report.pdf`) and `@attachments_replace` (US1 scenario 4); generate a repo and prove them red.
- [x] T026 [US1] Create services + adapters `blocks/s3/internal/application/{adapter,service}/request_attachment_upload.go.tmpl` and `confirm_attachment.go.tmpl` (order of plan.md "Implementation notes" / spec FR-010; events publish `item.updated` under `has "sqs" "rabbitmq"`; the final staged delete logs its failure with `logger.Error` and returns the item).
- [x] T027 [US1] Create DTOs `blocks/s3/internal/integration/entrypoint/dto/{attachment,create_attachment_upload,attachment_upload,confirm_attachment}.go.tmpl`, edit `blocks/api/internal/integration/entrypoint/dto/item.go.tmpl` (s3: `Attachment *Attachment` omitempty) and `blocks/api/internal/integration/entrypoint/validator/custom.go.tmpl` (s3: register `file_name` per research R7).
- [x] T028 [US1] Create `blocks/s3/internal/integration/adapter/item_attachment_controller.go.tmpl`, `blocks/s3/internal/integration/entrypoint/controller/item_attachment.go.tmpl` (`RequestUpload`, `Confirm`) and `blocks/s3/internal/integration/entrypoint/route/item_attachment.go.tmpl` (upload-url and confirm routes with codes `ATT-05400..08400`); edit `blocks/api/internal/integration/entrypoint/route/router.go.tmpl` (s3: `itemAttachment` registered on `v1` after `r.item`).
- [x] T029 [US1] Edit `blocks/messaging/internal/integration/publisher/dto/item_payload.go.tmpl` (s3: `Attachment *ItemAttachmentPayload` omitempty).
- [x] T030 [US1] Create `blocks/s3/internal/infra/dependency/application/request_attachment_upload.go.tmpl`, `confirm_attachment.go.tmpl`, `blocks/s3/internal/infra/dependency/entrypoint/item_attachment_controller.go.tmpl`; edit `options/server/fiber/internal/infra/dependency/server/router.go.tmpl` and `options/server/gin/internal/infra/dependency/server/router.go.tmpl` (s3: pass `route.ItemAttachment(...)`).
- [x] T031 [US1] Generate `--with s3` (fiber) and `--server gin --auth none --with s3`; run `make validate`, `make bdd TAG=@items_attachments` in each until `@attachments_upload_confirm` and `@attachments_replace` are green.

---

## Phase 4: User Story 2 — download with the original name (Priority: P1)

**Goal**: download URL with content disposition; 404 without attachment.

**Independent Test**: `@attachments_download` and `@attachments_download_none` pass; domain unit test passes.

- [x] T032 [US2] Add `@attachments_download` (spec US2 scenarios 1–2, including the `Content-Disposition` header and body) and `@attachments_download_none` (`ATT-04404`) to `items_attachments.feature.tmpl`; create `blocks/s3/test/unit/domain/attachment_test.go.tmpl` (ASCII name, non-ASCII `relatório.pdf` → `relat_rio.pdf` + `filename*=UTF-8''relat%C3%B3rio.pdf`, policy allow/deny, key functions); prove red.
- [x] T033 [US2] Create `blocks/s3/internal/application/{adapter,service}/get_attachment_download.go.tmpl`, `blocks/s3/internal/integration/entrypoint/dto/attachment_download.go.tmpl`, the controller method `Download` and the download-url route (`ATT-09400`), and `blocks/s3/internal/infra/dependency/application/get_attachment_download.go.tmpl`.
- [x] T034 [US2] Regenerate and run `make bdd TAG=@items_attachments` and `make unit` until green.

---

## Phase 5: User Story 3 — rejected uploads (Priority: P1)

**Goal**: every rejection path of spec US3 with scope guards.

**Independent Test**: the rejection scenarios pass; each asserts the item and storage are unchanged.

- [x] T035 [US3] Add scenarios `@attachments_content_type_rejected`, `@attachments_upload_wrong_content_type`, `@attachments_upload_expired` (`the clock is advanced by "6m"`), `@attachments_upload_tampered` (URL + `&tampered=true`), `@attachments_confirm_missing`, `@attachments_confirm_other_item`, `@attachments_confirm_too_large` (seeded object of 10485761 bytes; staged object deleted), `@attachments_invalid_file_name` (outline: empty, 256 chars, `a/b.pdf`, `a\b.pdf`, `a"b.pdf`, a tab), `@attachments_invalid_ids` (outline over the three routes with non-UUID item id and non-UUID upload id), `@attachments_unknown_item`, `@attachments_storage_unavailable` (upload-url → `STO-01500`, confirm → `STO-02500`), `@attachments_confirm_cleanup_failure` (`the storage fails to delete objects` after the upload: confirm returns 200 with the attachment, the final object exists and the staged object is still there) to `items_attachments.feature.tmpl`; prove the ones not already green are red.
- [x] T036 [US3] Run `make bdd TAG=@items_attachments` in the fiber and gin s3 repos; every rejection scenario must pass with the codes of research R6 (the fake's 403 rules of R4 and the `file_name` tag of R7 already implement them); a failure is a bug in the Phase 2–4 file the scenario names and is fixed there.

---

## Phase 6: User Story 4 — deleting an item deletes its file (Priority: P2)

**Goal**: object deleted before the item; storage failure keeps the item.

**Independent Test**: `@attachments_delete_item`, `@attachments_delete_item_storage_failure`, `@attachments_delete_item_without_attachment` pass.

- [x] T037 [US4] Add the three delete scenarios (spec US4 1–3; the "never called" check asserts the storage unavailable flag does not fail a delete of an item without attachment) to `items_attachments.feature.tmpl`; prove red.
- [x] T038 [US4] Edit `base/internal/application/service/delete_item.go.tmpl` (s3: always load the item, delete `entity.AttachmentKey(id)` when `HasAttachment`, then delete the item) and `base/internal/infra/dependency/application/delete_item.go.tmpl` (s3: pass `integration.GetAttachmentPersistence()`); green.

---

## Phase 7: User Story 5 — replaceable storage client (Priority: P2)

**Goal**: the getter is the only construction point; otel traces it; the replacing-a-client skill documents it.

**Independent Test**: `@s3_getter`, `@s3_sdk_boundary`, `@s3_otel` and the replacing-a-client row pass.

- [x] T039 [US5] Edit `claude/skills/core/replacing-a-client.md.tmpl`: s3-only section `## Object storage` (file `internal/infra/dependency/database/s3.go`, `GetS3() aws.S3Clients`, hook `SetS3`, what a replacement must return).
- [x] T040 [US5] Run `make bdd TAG='@s3_getter,@s3_sdk_boundary,@s3_otel,@replacing_a_client_kinds'` and generate `--with otel,s3` to confirm `make validate`/`make bdd` green with otelaws.

---

## Phase 8: User Story 6 — skills and docs (Priority: P3)

**Goal**: storage and mock skills that match the code; routing in the generated `CLAUDE.md`; local mock and docs.

**Independent Test**: selection/integrity skill rows, `@skill_drift`, `@s3_local_mock`, `@s3_configuration` pass.

- [x] T041 [P] [US6] Create `claude/skills/blocks/s3/storage.md` (port + adapter in `persistence/`, key rules, short expiries, content type in the signature, metadata in the database, confirm order, `uploads/` lifecycle rule of 1 day, CORS is infrastructure, never log URLs/bodies), `claude/skills/blocks/s3/mock-s3.md` (the fake and the steps table of contracts/generated-s3-block.md), `claude/skills/blocks/s3/pkg-aws-s3.md` (the helper API); each ends with the comments-skill checklist line like `mock-sqs.md`.
- [x] T042 [US6] Edit `claude/root/CLAUDE.md.tmpl` (s3: `aws` in the pkg list when `has "sqs" "s3"`, `storage.md` in the Integration·Out row, `pkg-aws-s3.md` in Packages, `mock-s3.md` in Tests, "the object storage via an in-process fake" in the faked-boundary sentence, compose condition includes s3).
- [x] T043 [P] [US6] Edit `base/docker-compose.yml.tmpl` (s3: `lyrebird` service), create `blocks/s3/local/lyrebird/s3.yaml.tmpl` (the five mocks of contracts/generated-s3-block.md), edit `base/Makefile.tmpl` (compose targets with s3), `base/.env.example.tmpl` (s3 variables, `AWS_REGION` rendered once for `has "sqs" "s3"`, dummy `local` keys), `base/README.md.tmpl` (block row, configuration rows, compose condition, "local storage is a stateless mock" note, external-schema columns note).
- [x] T044 [US6] Run `make sync-skills` (copies the s3 skills into `.claude/skills/`), edit initializr `README.md` (`--with` row adds `s3` and "object storage with presigned upload/download"), and run `make bdd TAG='@selection,@template_integrity,@skill_drift,@s3_local_mock,@s3_configuration,@vendor_neutrality'` until green.

---

## Phase 9: Polish & cross-cutting

- [x] T045 Run `make templates-gomod` again (final imports) and `make bdd TAG=@golden` to confirm `test/integration/testdata/golden/` is unchanged.
- [x] T046 Run `make bdd` (`@gate` incl. `--with s3`) and `make gate-full` (the five s3 rows) until green.
- [x] T047 Run `/refactor-diff` until clean, then `make validate` in initializr.

---

## Dependencies & Execution Order

- Phase 1 → Phase 2 → Phase 3 (MVP) → Phases 4, 5, 6 (each needs Phase 3's controller/route files; 4/5/6 touch different scenarios and may run in any order, 5 after 4 because it reuses the download route) → Phase 7 → Phase 8 → Phase 9.
- Within Phase 2: Domain (T009–T011) → Application (T012) → Integration·Out (T013–T016) → Packages (T017) → Infrastructure (T018–T021) → Tests (T022–T024).
- T021 (lockfiles) must run before any generated repo is built.

### Parallel opportunities

- Phase 1: T002–T007 in parallel after T001.
- Phase 2: T009/T010, T012/T013, T015/T016, T020, T024 are [P].
- Phase 8: T041 and T043 in parallel.

### Example (Phase 1)

```text
T002 catalog.feature   T003 generate_selection.feature   T004 template_integrity.feature
T005 replacing_a_client.feature   T006 vendor neutrality + fixture   T007 gate rows
```

## Implementation Strategy

- **MVP**: Phases 1–3 (block selectable, upload + confirm green in fiber and gin).
- Then download (4), rejections (5), delete (6), replaceability/otel (7), skills/local mock (8), full gate (9).
- Every phase ends with a generated repo green on `make validate` + its BDD so the branch stays shippable.
