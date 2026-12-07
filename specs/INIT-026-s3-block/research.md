# Research: s3 block

Every decision below is settled from the code on `origin/main` (f89552a) or by the task owner (spec Clarifications).
No open item remains.

## R1 — Where the storage adapter lives

- **Decision**: `internal/integration/persistence/attachment.go` (implementation) behind
  `internal/integration/adapter/attachment_persistence.go` (integration adapter embedding the use-case interfaces); the S3
  calls go through a neutral helper in `pkg/aws/s3.go`, exactly like the sqs publisher goes through
  `pkg/aws/sqs.go` (`aws.SqsHelperAdapter`).
- **Rationale**: `architecture.md`'s location table has no storage folder; object storage is persistence of item files
  ("Database access → `internal/integration/persistence/`"). Adding a new folder would mean editing the core
  `architecture.md`, which ships in the default output and would change the golden (FR-022 forbids it).
  `import-allowlist.txt` only lets the integration layer import validator, uuid, jwx, gorm and (otel) the otel API, so
  the S3 SDK must stay in `pkg/aws` and `internal/infra` — the helper pattern gives exactly that.
- **Alternatives**: `internal/integration/storage/` (rejected: golden change + new skill routing in core);
  `internal/integration/webservice/` (rejected: webservices.md is about HTTP APIs with DTOs).

## R2 — Getter shape: one getter for two clients

- **Decision**: `internal/infra/dependency/database/s3.go` with `GetS3() aws.S3Clients` and
  `SetS3(clients aws.S3Clients)`; `aws.S3Clients` is a struct `{Client S3Api; Presign S3PresignApi}` declared in
  `pkg/aws/s3.go`. Inside one `sync.Once`: `config.LoadDefaultConfig` (region, cloned default transport,
  `otelaws.AppendMiddlewares(&awsConfig.APIOptions)` with otel), `s3.NewFromConfig` with `BaseEndpoint` and
  `UsePathStyle` from properties, `s3.NewPresignClient(client)`, and lifecycle registration `"s3"` closing idle
  connections. Package `database` mirrors `GetSqs`/`GetRedis`.
- **Rationale**: the issue asks for "one dependency getter that builds the standard `*s3.Client` and presign client";
  the presign client must be built from the same client so it shares endpoint and path style. One setter keeps
  dependency-injection rule 5 (setter assigns the parameter, never builds).
- **Alternatives**: two getters (rejected: two construction points, the presign client could drift from the client).

## R3 — Presigning details (AWS SDK for Go v2)

- **Decision**: `PresignPutObject(ctx, &s3.PutObjectInput{Bucket, Key, ContentType}, s3.WithPresignExpires(ttl))` —
  the SDK adds `content-type` to the signed headers, so storage refuses a different `Content-Type`.
  `PresignGetObject(ctx, &s3.GetObjectInput{Bucket, Key, ResponseContentDisposition}, s3.WithPresignExpires(ttl))`.
  The helper returns `aws.PresignedRequest{Url, Method, Headers}` where `Headers` is the signed header map minus
  `Host`. `HeadObject` on a missing key returns `*types.NotFound`; the helper maps it to the sentinel
  `aws.ErrObjectNotFound`. `CopyObject` uses `CopySource = url.PathEscape(bucket + "/" + key)` with `/` kept.
- **Rationale**: standard SDK API; the sentinel keeps SDK error types out of the integration layer.

## R4 — The fake

- **Decision**: `test/integration/mock/s3.go`, type `S3`, implements `aws.S3Api` (HeadObject, CopyObject,
  DeleteObject) and `aws.S3PresignApi` (PresignPutObject, PresignGetObject) with the SDK's own input/output types.
  Objects live in a map keyed `bucket/key` (`ContentType`, `Body []byte`). It starts an `httptest.Server`; presigned
  URLs are `<server>/<bucket>/<key>?X-Fake-Expires=<unix>&X-Fake-Signature=<hex>[&response-content-disposition=…]`.
  The signature is HMAC-SHA256 with a fixed test key over method, path, expiry, the content type (PUT) and the
  disposition (GET). The server recomputes it from the request — PUT uses the request's `Content-Type` header — and
  answers 403 on mismatch, on any extra/modified query parameter or when the test clock is past the expiry; GET of a
  missing object answers 404. The expiry passed through `optFns` is read by applying them to an
  `s3.PresignOptions`. `Fail(message)` makes every call (client and presign) return an error; `FailDeletes(message)` makes only
  DeleteObject fail; `Reset()` clears objects and both failures. The clock is the harness `mock.Time` (`test.time.Now`).
- **Rationale**: the issue requires deterministic signing and uploads through an `httptest` server; checking the
  content type through the signature mirrors real S3 (SigV4 signs header names, values are verified by signature).

## R5 — Example flow and keys

- **Decision** (task owner): staging + confirm, one attachment per item. Keys come from domain functions:
  `uploads/{itemId}/{uploadId}` and `items/{itemId}/attachment`. The upload id is a random (v4) UUID (`uuid.NewString()`) generated in the integration
  adapter (`uuid` is allowed only in the integration layer, see `import-allowlist.txt`) and returned in the upload
  ticket. Policy (allowed content types, max size) is a domain value `entity.AttachmentPolicy` with the rules; the
  attachment validator (integration) builds it inline from properties and the storage adapter reads the bucket and the
  URL TTLs inline — properties are never injected (`properties.md` Rule 4) and the application layer never reads them.
- **Rationale**: Head, Copy and Delete are all exercised (deadcode); keys never contain user input; the item id in the
  staging key binds an upload to its item.

## R6 — Error codes

- **Decision**: `ITM-` is used up to `ITM-11500`. New prefixes: `ATT-` (attachment rules, payload/path validation)
  and `STO-` (storage failures). Table:

  | Code | Status | Raised by | When |
  |---|---|---|---|
  | `ATT-01400` | 400 | attachment validator | content type not in the allowed list (upload-url, confirm) |
  | `ATT-02404` | 404 | persistence (`FindStoredObject`) | staged object absent at confirm |
  | `ATT-03400` | 400 | attachment validator | staged object larger than the maximum |
  | `ATT-04404` | 404 | attachment validator | item has no attachment (download-url) |
  | `ATT-05400` | 400 | route path validator | item id not a UUID (upload-url) |
  | `ATT-06400` | 400 | route payload validator | upload-url payload invalid |
  | `ATT-07400` | 400 | route path validator | item id not a UUID (confirm) |
  | `ATT-08400` | 400 | route payload validator | confirm payload invalid (upload id not UUID, bad file name) |
  | `ATT-09400` | 400 | route path validator | item id not a UUID (download-url) |
  | `STO-01500` | 500 | persistence | upload presign failed |
  | `STO-02500` | 500 | persistence | head failed (other than not found) |
  | `STO-03500` | 500 | persistence | delete failed |
  | `STO-04500` | 500 | persistence | download presign failed |
  | `STO-05500` | 500 | persistence | copy failed |

  The services never create coded errors (`services.md` Rule 7): the rule checks go through `usecase.ValidateAttachment`,
  implemented by `internal/integration/validator/attachment.go`, which calls the `entity.AttachmentPolicy` rules and
  `Item.HasAttachment`.

  An unknown item keeps the existing item not-found code of `FindItem` (`ITM-07404` in memory, the SQL equivalent).
  When a rejected staged object cannot be deleted, the delete failure (`STO-03500`) is returned.

## R7 — File-name validation

- **Decision**: a custom validator tag `file_name` registered in
  `internal/integration/entrypoint/validator/custom.go` only with s3 (`[[- if has "s3"]]`): 1–255 runes, no `/`, `\`,
  `"`, no control characters (`unicode.IsControl`). DTO tag: `validate:"required,file_name"`.
- **Rationale**: go-playground's built-ins cannot express "no control characters" while allowing non-ASCII names.
  The registration is guarded, so the default output is unchanged.

## R8 — Content disposition

- **Decision**: domain method `Attachment.ContentDisposition()` →
  `attachment; filename="<ascii>"; filename*=UTF-8''<pct>` where `<ascii>` replaces every non-ASCII rune with `_`
  and `<pct>` is `url.PathEscape` of the UTF-8 name. Unit-tested in `test/unit/domain/attachment_test.go`.
- **Rationale**: RFC 6266/5987 pattern supported by browsers; domain logic qualifies for a unit test (constitution IV).

## R9 — Persistence of the metadata

- **Decision**: memory record gains `Attachment *attachmentRecord \`json:"attachment,omitempty"\``; the SQL model gains
  nullable pointer columns `attachment_file_name`, `attachment_content_type`, `attachment_size`,
  `attachment_uploaded_at`. The SQL update already writes every column (`Select("*").Omit("created_at").Updates`), the
  memory update re-encodes the record, and both paths evict the Redis entry, so no persistence method changes beyond
  the mapping. Owned schemas get migration `000002_add_item_attachment` (postgres `TIMESTAMPTZ`, mysql `DATETIME(6)`)
  from `templates/go/blocks/s3/__dbmigrations__/` guarded by `and .Db.Owned .Db.Primary` (the renderer expands
  `__dbmigrations__` for every source, `database_context.go:49`).

## R10 — Configuration and local emulator

- **Decision**: properties `Aws` struct renders with `has "sqs" "s3"`; `Region` shared; `EndpointUrl` and
  `ItemsQueueUrl` only with sqs; `S3EndpointUrl` (`S3_ENDPOINT_URL`, `http://localhost:9100`) and `S3UsePathStyle`
  (`S3_USE_PATH_STYLE`, `true`) only with s3. A new `Attachments` struct (s3): `Bucket`, `UploadUrlTtl`,
  `DownloadUrlTtl`, `MaxSize` (int64), `AllowedContentTypes` ([]string, split on `,`, trimmed); TTLs ≤ 0 or > 7 days and a max size ≤ 0 fall back to the defaults (spec FR-014). `GetS3` sets
  `BaseEndpoint` only when `S3EndpointUrl` is non-empty (also requested by INIT-027 so a Lambda deployment reaches real
  AWS with an empty value).
- **Local emulator** (task owner): MinIO is no longer published (Docker Hub `minio/minio` → "object not found",
  quay.io lists no tags, checked 2026-12-06). Lyrebird (`ghcr.io/brienze1/lyrebird`, tags up to `0.2.9`, MIT) is used
  instead: compose service `lyrebird` with ports `9100:8080` (data plane) and `9101:9090` (control plane), volume
  `./local/lyrebird:/config:ro`. Its seed format (`specs/001-lyrebird/contracts/seed-config.md` in that repo) supports
  method + path glob/`~regex` + header matchers and canned responses, which covers: `PUT /<bucket>/uploads/*/*` → 200;
  `HEAD /<bucket>/uploads/*/*` → 200 with `Content-Type: application/pdf`, `Content-Length: 1024`;
  `PUT /<bucket>/items/*/attachment` with header `x-amz-copy-source` → 200 `CopyObjectResult` XML;
  `DELETE` with path `~^/<bucket>/.+$` → 204; `GET /<bucket>/items/*/attachment` → 200 `application/pdf` canned body. Higher
  priority on the copy mock than the plain PUT. Lyrebird is stateless by design (its DESIGN.md: "state emulation is
  LocalStack's"), so local runs exercise wiring, not storage; `.env.example` holds dummy signing keys `local`/`local`.
  `9000` is taken by `JWKS_URL`'s default and `9324` by the queue emulator, hence `9100`/`9101`.

## R11 — Tracing

- **Decision** (task owner): with otel, `otelaws.AppendMiddlewares(&awsConfig.APIOptions)` in `GetS3`, module
  `go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws`, version settled by
  `make templates-gomod`; locked by the automatically generated pair atom `<base>+otel+s3` (otel already declares
  `"pairs": true`, `scripts/lockfiles` adds pair atoms for every other add-on, no script change).

## R12 — Skills

- **Decision**: `templates/go/claude/skills/blocks/s3/` ships `storage.md`, `mock-s3.md`, `pkg-aws-s3.md`.
  `pkg-aws.md` stays in `blocks/sqs/` untouched: a block has a single `family` (`sqs` is in `messaging`), so a shared
  directory is not available, and two blocks shipping the same destination file would collide.
- **Rationale**: keeps sqs-only output byte-identical; the Packages row of the generated `CLAUDE.md` lists both
  `pkg-aws.md` (sqs) and `pkg-aws-s3.md` (s3) for `pkg/aws`.

## R13 — Gate coverage

- **Decision**: `@gate` gains `--with s3`; `@gate_full` gains `--server gin --auth none --with s3`,
  `--with postgres,redis,s3 --db-schema owned`, `--server gin --with mysql,sqs,s3 --db-schema owned`,
  `--entrypoint api,worker --with otel,s3,rabbitmq,redis`, `--auth none --with otel,s3,http-client`.
  `make templates-gomod` tidies every combination including s3.
