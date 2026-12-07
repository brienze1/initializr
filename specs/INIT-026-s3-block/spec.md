# Feature Specification: s3 block — presigned upload and download with an in-process fake

**Feature Branch**: `init-026`

**Created**: 2026-12-06

**Status**: Draft

**Input**: GitHub issue #50 (INIT-026 "S3 block: presigned upload and download with an in-process fake"). "Add an `s3`
integration block (object storage): presigned upload and download URLs, plus basic object operations, behind a port
with an in-process fake. `--with s3`. One dependency getter that builds the standard `*s3.Client` and presign client.
Example adapter: presign PUT with an exact content type and expiry, presign GET with `response-content-disposition`,
and Head, Copy and Delete operations. In-memory fake behind the same client interface. Presigning is verifiable in
BDD: the fake signs deterministically, and the step definitions can 'upload' through the presigned URL with an
`httptest` server. Skills: a storage adapter skill (short expiries, keys never derived from user-supplied names,
metadata kept in the database) and a `mock-s3` skill matching the fake. Constraints: architecture unchanged, golden
test, neutral naming, BDD in-process only. Done when every allowed combination including `s3` passes `make validate`
and its BDD suite."

## Clarifications

### Session 2026-12-06

Decided by the task owner before specification:

- Q: Which example flow exercises every object operation (the generated `make validate` runs `deadcode`, so an
  unused Head/Copy/Delete fails the gate)? → A: **staging + confirm**. The API presigns a PUT to a server-generated
  staging key; a confirm call Heads the staged object (content type and size checks), Copies it to the item's final
  key, Deletes the staged object and stores the attachment metadata on the item; a download call presigns a GET with a
  content disposition; deleting an item deletes its object.
- Q: How many attachments per item? → A: **one**. The metadata (file name, content type, size, uploaded at) is part
  of the item; confirming again replaces it. No new entity or table.
- Q: Is the storage client traced when `otel` is also selected? → A: **yes** — the AWS SDK OpenTelemetry middleware
  is installed on the client's configuration in the storage getter, locked by the `otel`×`s3` pair atom.
- Q: Local development emulator? → A: first answer was a MinIO service; MinIO no longer publishes images (Docker Hub
  `minio/minio` is gone, quay.io lists no tags), so the task owner chose **Lyrebird**
  (`ghcr.io/brienze1/lyrebird:0.2.9`, the owner's own MIT-licensed HTTP mock/proxy) with a generated seed file of S3
  mocks. Lyrebird is stateless by design: the local flow runs end to end against canned S3 responses (upload accepted,
  Head returns a fixed allowed content type and size, Copy/Delete succeed, download returns canned bytes); real
  storage behaviour is proven by the BDD fake. `lyrebird` becomes a vendor term allowed by `s3`.

Settled from code during `speckit-clarify` (no question needed):

- Concurrency of confirm vs. a concurrent item update: the existing update service is find → change → save with no
  lock or transaction (`templates/go/base/internal/application/service/update_item.go.tmpl`), and the lock-first rule
  only applies where a lock port exists; confirm follows the same pattern (last write wins), so no lock is added.
- Ports and the item-not-found code are reused: confirm, upload-url and download-url look the item up with the
  existing `FindItem` use case, so an unknown item returns the same 404 code as `GET /v1/items/{id}`.
- Error-code prefixes: `ITM-` is taken up to `ITM-11500` in the templates; attachment rules use the new `ATT-` prefix
  and storage failures the new `STO-` prefix, following the `<PREFIX>-<NN><status>` scheme of the other codes.
- Removing an attachment without deleting the item (`DELETE /v1/items/{id}/attachment`) is not part of the issue and
  is out of scope.
- `AWS_ENDPOINT_URL` defaults to the queue emulator (`:9324`) and `JWKS_URL` to `:9000`, so the storage emulator uses
  its own `S3_ENDPOINT_URL` on host port `9100`.

## User Scenarios & Testing *(mandatory)*

The "users" are developers (and AI agents) who generate a service with initializr and need file uploads, and the
clients (browsers, mobile apps, other services) of the generated service.

### User Story 1 - A client uploads a file to an item without streaming it through the service (Priority: P1)

A client asks the generated service for an upload URL for one of its items, uploads the file bytes directly to object
storage with that URL, then confirms the upload. The service verifies the uploaded object (it exists, its content type
is allowed, it is not too large), moves it to the item's permanent location and records the attachment on the item.

**Why this priority**: It is the feature: presigned upload is the reason to add object storage.

**Independent Test**: In the generated repo's BDD suite (no containers), a scenario requests an upload URL, uploads
bytes through it to the in-process fake, confirms, and then reads the item and sees the attachment metadata; the
storage fake holds the object at the item's final key and no longer holds the staged object.

**Acceptance Scenarios**:

1. **Given** an existing item, **When** the client calls `POST /v1/items/{id}/attachment/upload-url` with
   `{"content_type": "application/pdf"}`, **Then** the response is 200 with an `upload_id` (UUID), a `url`, the
   `method` `PUT`, the `headers` the upload must send (`Content-Type: application/pdf`) and an `expires_at` 5 minutes
   after the current time.
2. **Given** that upload URL, **When** the client PUTs bytes with `Content-Type: application/pdf` before it expires,
   **Then** storage accepts the upload (200) and holds it at the staging key `uploads/{item id}/{upload_id}`.
3. **Given** a staged upload, **When** the client calls `POST /v1/items/{id}/attachment` with
   `{"upload_id": "<id>", "file_name": "report.pdf"}`, **Then** the response is 200 with the item including
   `attachment` = `{file_name: "report.pdf", content_type: "application/pdf", size: <bytes>, uploaded_at: <now>}`;
   the object exists at `items/{id}/attachment`, the staged object no longer exists, and `GET /v1/items/{id}` returns
   the same attachment.
4. **Given** an item that already has an attachment, **When** a new upload is confirmed, **Then** the attachment
   metadata and the stored object are replaced.

---

### User Story 2 - A client downloads an item's attachment with its original name (Priority: P1)

A client asks the service for a download URL of an item's attachment and fetches the file directly from storage; the
browser saves it under the original file name.

**Why this priority**: Upload without download is half a feature; together they make the example complete.

**Independent Test**: A BDD scenario confirms an upload, requests a download URL, fetches it through the fake and
checks the bytes and the `Content-Disposition` header.

**Acceptance Scenarios**:

1. **Given** an item with an attachment named `report.pdf`, **When** the client calls
   `GET /v1/items/{id}/attachment/download-url`, **Then** the response is 200 with a `url` and an `expires_at`
   1 minute after the current time.
2. **Given** that URL, **When** the client GETs it before it expires, **Then** storage returns the uploaded bytes with
   `Content-Type: application/pdf` and
   `Content-Disposition: attachment; filename="report.pdf"; filename*=UTF-8''report.pdf`.
3. **Given** an item without an attachment, **When** the client requests a download URL, **Then** the response is
   404 with error code `ATT-04404`.

---

### User Story 3 - Uploads that break the rules are rejected (Priority: P1)

The service never trusts what was uploaded: wrong content types, oversized files, uploads that never happened,
tampered or expired URLs, and unsafe file names are all refused, and nothing invalid is ever promoted to an item.

**Why this priority**: The storage skill's security rules must be demonstrated by the example teams copy.

**Independent Test**: BDD scenarios for each rejection path, each asserting the status, the error code and that the
item and storage stay unchanged (scope guard).

**Acceptance Scenarios**:

1. **Given** an existing item, **When** an upload URL is requested for a content type not in the allowed list
   (e.g. `application/x-msdownload`), **Then** 400 `ATT-01400` and no URL is issued.
2. **Given** an upload URL signed for `application/pdf`, **When** the client PUTs with `Content-Type: image/png`,
   **Then** storage refuses it (403) and nothing is stored.
3. **Given** an upload URL, **When** the client PUTs after `expires_at`, or with a modified URL, **Then** storage
   refuses it (403) and nothing is stored.
4. **Given** no object at the staging key, **When** the client confirms that `upload_id`, **Then** 404 `ATT-02404`
   and the item is unchanged.
5. **Given** a staged object larger than the maximum size (default 10 MiB), **When** the client confirms it,
   **Then** 400 `ATT-03400`, the staged object is deleted and the item is unchanged.
6. **Given** a staged upload, **When** the client confirms with a `file_name` that is empty, longer than 255
   characters, or contains `/`, `\`, `"` or a control character, **Then** 400 (payload validation) and nothing changes.
7. **Given** a non-UUID item id or `upload_id`, **When** any attachment route is called, **Then** 400 and storage is
   never called; **Given** an unknown item id, **Then** 404 (the item's not-found code) and storage is never called.
8. **Given** the storage service is unavailable, **When** an attachment route needs it, **Then** 500 with a storage
   error code (`STO-01500` for upload-url, `STO-04500` for download-url, `STO-02500` for confirm) and the item is unchanged.

---

### User Story 4 - Deleting an item removes its file (Priority: P2)

When an item with an attachment is deleted, its stored object is deleted too, so storage never keeps orphaned files
of deleted items.

**Why this priority**: Data hygiene; small surface on top of stories 1–2.

**Independent Test**: A BDD scenario confirms an upload, deletes the item, and checks the object is gone from the
fake; a second scenario makes storage fail and checks the item is kept (500).

**Acceptance Scenarios**:

1. **Given** an item with an attachment, **When** `DELETE /v1/items/{id}` succeeds (204), **Then** the object at
   `items/{id}/attachment` no longer exists.
2. **Given** an item with an attachment and storage unavailable, **When** the item is deleted, **Then** 500
   `STO-03500` and the item still exists (the object is deleted before the item, so a retry finishes the job).
3. **Given** an item without an attachment, **When** it is deleted, **Then** storage is never called.

---

### User Story 5 - A team replaces the storage client by editing one function (Priority: P2)

A team that uses another S3-compatible store, its own credentials provider or its own platform library replaces the
body of the single storage getter; nothing else in the generated repo changes.

**Why this priority**: The "one replaceable construction point" rule every client block follows.

**Independent Test**: Generation scenarios prove the AWS S3 SDK is imported only by the getter, `pkg/aws` and the
test fake; the `replacing-a-client` skill documents the s3 getter.

**Acceptance Scenarios**:

1. **Given** a repo generated with `--with s3`, **When** I read
   `internal/infra/dependency/database/s3.go`, **Then** `GetS3()` builds the SDK configuration, the S3 client (region,
   endpoint, path-style addressing from properties) and its presign client inside one `sync.Once`, registers idle
   connection cleanup with the lifecycle registry, and `SetS3(...)` is the test hook that replaces both.
2. **Given** `--with otel,s3`, **When** I read the getter, **Then** the AWS SDK OpenTelemetry middleware is appended to
   the configuration before the clients are built; without otel it is absent.

---

### User Story 6 - Agents get storage guidance that matches the code (Priority: P3)

A developer or agent working in a generated repo with `s3` finds a storage skill with the rules (short expiries,
keys never derived from user input, metadata in the database, exact content type in the signature) and a `mock-s3`
skill that matches the fake and its steps.

**Why this priority**: Documentation on top of the working code.

**Independent Test**: The skills exist only with `s3`; `.claude/skills/` of initializr matches the template sources
(`@skill_drift`).

**Acceptance Scenarios**:

1. **Given** `--with s3`, **When** I list `.claude/skills/`, **Then** `storage.md`, `mock-s3.md` and
   `pkg-aws-s3.md` exist; without s3 none of the three exists (and `pkg-aws.md` ships only with sqs).
2. **Given** `--with s3`, **When** I read the generated `CLAUDE.md`, **Then** its block table routes storage files to
   `storage.md` and tests to `mock-s3.md`.

---

### Edge Cases

- **Empty `S3_ENDPOINT_URL`**: the client uses the SDK's regional endpoint (real AWS); only a non-empty value
  overrides it.
- **Confirm called twice with the same `upload_id`**: the second call finds no staged object → 404 `ATT-02404`; the
  attachment from the first call is kept.
- **Upload for item A confirmed on item B**: the staging key contains the item id, so the confirm on B finds nothing →
  404 `ATT-02404`.
- **Allowed content type at request time but the confirm's Head returns another type** (only possible by bypassing the
  signed URL): confirm rejects with 400 `ATT-01400` and deletes the staged object.
- **Item deleted between upload and confirm**: confirm returns the item not-found 404; the staged object is left to
  expire through the bucket lifecycle rule documented in the storage skill.
- **Empty file** (0 bytes): accepted — only the maximum size is enforced, and `size: 0` is recorded.
- **Item deletion interrupted after its object was deleted** (the item delete fails): 500; the item still references
  an attachment whose object is gone, so a download URL leads to a storage 404 until the delete is retried, which then
  succeeds (deleting a missing object is not an error).
- **Abandoned uploads** (URL issued, never confirmed): staged objects are not cleaned by the service; the storage
  skill documents a bucket lifecycle rule expiring `uploads/` after 1 day.
- **File names with non-ASCII characters** (`relatório.pdf`): accepted; the content disposition carries an ASCII
  fallback (`filename="relat_rio.pdf"`, non-ASCII bytes replaced by `_`) plus the RFC 5987 `filename*` with the
  percent-encoded UTF-8 name.
- **Redis selected**: the attachment is part of the cached item; confirm and delete go through the item persistence,
  which already evicts the cache, so reads never show a stale attachment.
- **SQL with an owned schema**: a new migration adds the nullable attachment columns to `items`; with an external
  schema the owner adds them (documented in the README).
- **sqs and s3 together**: both share `AWS_REGION`; each has its own endpoint variable (`AWS_ENDPOINT_URL` for the
  queue emulator, `S3_ENDPOINT_URL` for the storage emulator), so both emulators run side by side.
- **Events selected (sqs/rabbitmq)**: confirming an attachment publishes `item.updated` with the attachment in the
  payload; deleting publishes `item.deleted` as today.
- **Default output** (no `s3`): byte-identical; the golden test does not change.

## Requirements *(mandatory)*

### Functional Requirements

**Catalog and CLI**

- **FR-001**: The Go catalog MUST list an available integration block `s3` (no options, no instances) described
  neutrally as object storage with presigned upload and download for item attachments and an in-process fake in BDD,
  shipping the skills `storage.md`, `mock-s3.md` and `pkg-aws-s3.md`. `--with s3` combines with every server, auth,
  entrypoint and other integration block.

**Storage client (single construction point)**

- **FR-002**: With s3 the generated repo MUST contain one getter that builds, inside one `sync.Once`, the AWS SDK
  configuration (region from properties, a cloned default HTTP transport), the S3 client (path-style addressing from
  properties; the endpoint override set only when `S3_ENDPOINT_URL` is non-empty, so an empty value reaches real AWS) and the presign client built from that S3 client; it registers the transport's idle
  connection cleanup as `"s3"` in the lifecycle registry. Construction errors panic with a descriptive message like the
  other getters. A single `Set…` hook replaces both clients for tests without building anything.
- **FR-003**: With s3 and otel, the getter MUST append the AWS SDK OpenTelemetry middleware to the configuration
  before building the client, so every storage call is a client span of the global tracer provider.
- **FR-004**: The AWS S3 SDK MUST be imported only by `pkg/aws`, the storage getter and the test fake; the
  application and domain layers see only neutral ports.

**Storage port and adapter**

- **FR-005**: The application layer MUST define a neutral attachment-storage port with operations to: presign an
  upload of a key with an exact content type and an expiry; inspect an object (exists, content type, size); copy an
  object to another key; delete an object; presign a download of a key with a content disposition and an expiry.
  A missing object on inspect is reported as a distinct not-found outcome, not a generic failure.
- **FR-006**: The integration-layer implementation MUST pass the content type into the presigned PUT signature (so a
  different `Content-Type` is refused by storage), set `response-content-disposition` on the presigned GET, and map
  storage failures to `STO-01500` (upload presign), `STO-02500` (inspect), `STO-03500` (delete), `STO-04500` (download presign) and `STO-05500` (copy) — each code raised in one place.
- **FR-007**: Keys MUST be generated by the service only: staging `uploads/{item id}/{upload id}` with a server
  generated random (version 4) UUID upload id; final `items/{item id}/attachment`. No key ever contains a client-supplied file name.

**Example flow (items)**

- **FR-008**: With s3 the item MUST carry an optional attachment (file name, content type, size in bytes, uploaded
  at); the item response includes `attachment` only when present. Persistence stores it with the item (memory store,
  and SQL columns `attachment_file_name`, `attachment_content_type`, `attachment_size`, `attachment_uploaded_at`, all
  nullable).
- **FR-009**: `POST /v1/items/{id}/attachment/upload-url` (scope `items:write`) with `{"content_type": "..."}`
  (required) MUST check the item exists, check the content type is in the allowed list — exact, case-sensitive match of the whole value, so a value with
  parameters (`text/plain; charset=utf-8`) is allowed only if listed verbatim — (`ATT-01400` otherwise),
  generate the upload id, presign the PUT with the upload expiry, and return 200
  `{upload_id, url, method: "PUT", headers: {"Content-Type": ...}, expires_at}`.
- **FR-010**: `POST /v1/items/{id}/attachment` (scope `items:write`) with `{"upload_id": "<uuid>", "file_name": "..."}`
  MUST check the item exists, inspect the staged object (`ATT-02404` when absent), reject a content type outside the
  allowed list (`ATT-01400`) or a size above the maximum (`ATT-03400`) after deleting the staged object, copy it to the
  final key, set the attachment (uploaded at = current time) and the item's `updated_at`, save the item, publish
  `item.updated` (events selected), then delete the staged object and return 200 with the item. The order makes every
  failure recoverable: a copy failure changes nothing; a save or publish failure returns 500 with the staged object
  kept, so confirming again finishes the job; a failure deleting the staged object *after* the item was saved is logged
  at error level and not returned (the attachment is already consistent; the `uploads/` lifecycle rule removes the
  leftover).
- **FR-011**: `GET /v1/items/{id}/attachment/download-url` (scope `items:read`) MUST return 200 `{url, expires_at}` for
  an item with an attachment, presigned with the download expiry and the content disposition built from the stored
  file name (ASCII fallback + RFC 5987 `filename*`); `ATT-04404` when the item has no attachment.
- **FR-012**: `DELETE /v1/items/{id}` MUST, when the item has an attachment, delete its object before deleting the
  item; a storage failure returns 500 and keeps the item.
- **FR-013**: File names MUST be 1–255 characters without `/`, `\`, `"` or control characters (payload validation,
  400); item ids and upload ids MUST be UUIDs (path/payload validation, 400) before any storage call.
- **FR-014**: Properties MUST gain, with s3 only: `S3_ENDPOINT_URL` (default `http://localhost:9100`),
  `S3_USE_PATH_STYLE` (default `true`), `ATTACHMENTS_BUCKET` (default `<name>-attachments`),
  `ATTACHMENTS_UPLOAD_URL_TTL` (default `5m`), `ATTACHMENTS_DOWNLOAD_URL_TTL` (default `1m`),
  `ATTACHMENTS_MAX_SIZE` (bytes, default `10485760`) and `ATTACHMENTS_ALLOWED_CONTENT_TYPES` (comma-separated, default
  `application/pdf,image/png,image/jpeg,text/plain`); `AWS_REGION` (default `us-east-1`) is shared with sqs.
  Unparsable values fall back to the defaults, as do TTLs that are not positive or exceed 7 days (the presigning
  maximum) and a non-positive maximum size. `.env.example` and the README configuration table list them.
- **FR-015**: With s3 and sqs/rabbitmq, confirming an attachment MUST publish `item.updated` (payload includes the
  attachment); with redis the cached item MUST be evicted by the same persistence path as an update.

**Local development**

- **FR-016**: With s3, `docker-compose.yml` MUST add a `lyrebird` service (`ghcr.io/brienze1/lyrebird:0.2.9`, data
  plane on host port 9100, control plane on 9101) mounting the generated seed file `local/lyrebird/s3.yaml`, whose
  mocks answer, for the default bucket with path-style URLs: PUT of a staging key (200), HEAD of a staging key (200,
  `Content-Type: application/pdf`, `Content-Length: 1024`), PUT with `x-amz-copy-source` (200, `CopyObjectResult`
  XML), DELETE (204) and GET of a final key (200, `application/pdf`, canned body). `.env.example` holds dummy signing
  keys (`AWS_ACCESS_KEY_ID=local`, `AWS_SECRET_ACCESS_KEY=local`; Lyrebird does not verify signatures); the README
  says the local storage is a stateless mock. No real credential is ever written.

**BDD (in-process only)**

- **FR-017**: With s3 the generated test suite MUST contain an in-memory fake implementing the same client interfaces
  as the real S3 and presign clients, holding objects per bucket and key, signing presigned URLs deterministically and
  serving them from an `httptest` server that enforces the signature, the signed content type and the expiry
  (against the test clock); it is injected once through the getter's `Set…` hook and reset before every scenario;
  it can be switched to fail every call.
- **FR-018**: Generic storage steps MUST let scenarios upload through a saved presigned URL (with a content type and
  body), download through a saved URL, assert the response status, body and headers of storage, assert an object
  exists / does not exist at a key (with saved values interpolated), seed an object at a key, make storage
  unavailable, and make only object deletion fail.
- **FR-019**: With s3 the generated repo MUST ship `test/integration/features/items/items_attachments.feature`
  covering stories 1–4 rendered per selection (auth scopes, http-client background as the other item features do).

**Skills, lockfiles, golden, neutrality**

- **FR-020**: New shipped skills `blocks/s3/storage.md` (port, adapter, key rules, expiries, content type in the
  signature, metadata in the database, lifecycle rule for `uploads/`, never logging presigned URLs) and
  `blocks/s3/mock-s3.md` (the fake and its steps) and `blocks/s3/pkg-aws-s3.md` (the S3 helper in `pkg/aws`); `pkg-aws.md`
  stays sqs-only and unchanged (a block has one family, research R12);
  the generated `CLAUDE.md` routes the files; the `replacing-a-client` skill lists the s3 getter. `make sync-skills`
  keeps initializr's `.claude/skills/` in sync.
- **FR-021**: Lockfile atoms MUST be added for every base with `+s3` and, through the existing `otel` pairing, every
  `+otel+s3`; `make templates-gomod` verifies every combination including s3.
- **FR-022**: Default output MUST stay byte-identical (golden unchanged); every output without s3 MUST be unchanged.
- **FR-023**: No company or product names in generated output beyond the imported modules and the selected emulator;
  the vendor-terms fixture allows `S3` and the AWS terms with `s3`, and `lyrebird`/`Lyrebird` with `s3`.
- **FR-024**: Presigned URLs and object bodies MUST never be logged by generated code (keys, sizes and content types
  may be): the attachment controller's `Finished` logs for upload-url and download-url log
  `{"id", "upload_id" (upload only), "expires_at"}` instead of the response DTO, and neither `pkg/aws/s3.go` nor the
  storage adapter passes a URL to a log call.

### Key Entities

- **Attachment**: optional part of an item — file name (display only), content type, size in bytes, uploaded at.
- **Upload ticket**: response of the upload-url call — upload id, URL, method, required headers, expiry. Not stored.
- **Staged object**: bytes at `uploads/{item id}/{upload id}` between upload and confirm.
- **Stored object**: bytes at `items/{item id}/attachment` after confirm.
- **Storage fake**: test-only in-process object store with deterministic presigning and an HTTP endpoint.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every gate combination that includes s3 (fiber and gin, jwt and none, with and without a database,
  redis, events, worker and otel) builds, passes `make validate` and `make bdd` with no containers, and `go mod tidy`
  leaves `go.mod`/`go.sum` unchanged.
- **SC-002**: A client completes upload → confirm → download of a file in 3 service calls plus 2 direct storage
  calls, verified end to end by the generated BDD suite.
- **SC-003**: 100% of the rejection paths of story 3 are covered by generated BDD scenarios, each with a scope guard
  proving the item and storage stay unchanged.
- **SC-004**: Replacing the storage client touches exactly one file (the getter); a search proves no other generated
  production file imports the S3 SDK outside `pkg/aws`.
- **SC-005**: The default output's golden checksums are unchanged.
- **SC-006**: Zero vendor terms outside those allowed by the selection in any generated file.

## Assumptions

- Browser CORS configuration of the bucket is out of scope (documented in the storage skill as the team's
  infrastructure concern); the example targets any HTTP client.
- Server-side encryption, multipart uploads, presigned POST policies and checksums are out of scope; size is enforced
  at confirm time because a presigned PUT cannot cap the size.
- The bucket is private (all public access blocked); objects are reachable only through presigned URLs, served over
  HTTPS by real S3 (the local mock is plain HTTP). The storage skill states it; bucket provisioning is infrastructure
  (INIT-027 for the lambda deploy artifacts).
- Rate limiting of upload-url requests is out of scope, like every other generated route (none is rate limited).
- Credentials come from the AWS SDK default chain; the `.env.example` keys are local-only emulator values.
- The bucket exists (created by infrastructure; locally the stateless mock accepts any bucket); the service never
  creates buckets.
- No DynamoDB/Lambda (INIT-024/025) interaction: those blocks may later share `pkg/aws`; this spec only adds files and
  properties guarded by `s3`.
