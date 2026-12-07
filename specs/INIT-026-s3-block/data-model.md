# Data Model: s3 block (generated repo, `--with s3` only)

initializr's own domain is unchanged: `s3` is a new catalog entry (data in `templates/go/catalog.json`).
Everything below is generated-repo code.

## Domain — `internal/domain/entity/`

### `Attachment` (`attachment.go`)

| Field | Type | Rule |
|---|---|---|
| `UploadedAt` | `time.Time` | set to `timeutils.Now()` at confirm |
| `FileName` | `string` | display only, never part of a key; validated at the entrypoint (1–255 runes, no `/` `\` `"` or control) |
| `ContentType` | `string` | from the staged object's Head |
| `Size` | `int64` | bytes, from the staged object's Head |

Methods / functions:

- `NewAttachment(fileName string, object StoredObject) Attachment` — copies content type and size, sets `UploadedAt`.
- `(a Attachment) ContentDisposition() string` — `attachment; filename="<ascii>"; filename*=UTF-8''<pct>` (R8).
- `AttachmentStagingKey(itemId, uploadId string) string` → `uploads/<itemId>/<uploadId>`.
- `AttachmentKey(itemId string) string` → `items/<itemId>/attachment`.

### `AttachmentPolicy` (`attachment_policy.go`)

| Field | Type | Default (from properties) |
|---|---|---|
| `AllowedContentTypes` | `[]string` | `application/pdf,image/png,image/jpeg,text/plain` |
| `MaxSize` | `int64` | `10485760` |

Built inline by the attachment validator from `properties.Properties().Attachments` (properties are never injected,
`properties.md` Rule 4). The URL TTLs are read inline by the storage adapter, not carried by the policy.

Methods: `AllowsContentType(contentType string) bool` (exact, case-sensitive match of the whole value), `AllowsSize(size int64) bool` (`size <= MaxSize`).

### `AttachmentUpload` (`attachment_upload.go`) — returned by presign upload, never stored

`ExpiresAt time.Time`, `Headers map[string]string`, `UploadId`, `Url`, `Method string`.

### `AttachmentDownload` (`attachment_download.go`)

`ExpiresAt time.Time`, `Url string`.

### `StoredObject` (`stored_object.go`)

`ContentType string`, `Size int64` — what an inspect returns.

### `Item` (existing, `item.go`) — s3 only additions

- Field `Attachment *Attachment` (nil = no attachment).
- `(i *Item) Attach(attachment Attachment)` — sets `Attachment` and `UpdatedAt = timeutils.Now()`.
- `(i *Item) HasAttachment() bool`.

`ApplyChanges` keeps the attachment untouched.

## Application — `internal/application/`

### Use cases (`usecase/`, implemented by integration)

| File | Interface | Method |
|---|---|---|
| `presign_attachment_upload.go` | `PresignAttachmentUpload` | `PresignUpload(ctx, itemId, contentType string) (entity.AttachmentUpload, error)` |
| `find_stored_object.go` | `FindStoredObject` | `FindStoredObject(ctx, key string) (entity.StoredObject, error)` — not found → `errs.NotFoundError(…, "ATT-02404")` |
| `copy_stored_object.go` | `CopyStoredObject` | `CopyStoredObject(ctx, sourceKey, destinationKey string) error` |
| `delete_stored_object.go` | `DeleteStoredObject` | `DeleteStoredObject(ctx, key string) error` |
| `presign_attachment_download.go` | `PresignAttachmentDownload` | `PresignDownload(ctx, key, contentDisposition string) (entity.AttachmentDownload, error)` |
| `validate_attachment.go` | `ValidateAttachment` | `ValidateContentType(ctx, contentType)`, `ValidateStoredObject(ctx, object)`, `ValidateAttached(ctx, item)` — implemented by `internal/integration/validator/attachment.go` (adapter `AttachmentValidator`), raising `ATT-01400` / `ATT-03400` / `ATT-04404` |

`PresignUpload` generates the upload id (UUID) and the staging key through `entity.AttachmentStagingKey`, sets
`Method`, `Headers` and `ExpiresAt` (`timeutils.Now().Add(expires)`).

### Services (`service/`) and their adapters (`adapter/`)

| Service adapter | Method | Steps |
|---|---|---|
| `RequestAttachmentUploadService` | `Request(ctx, itemId, contentType string) (entity.AttachmentUpload, error)` | FindById → ValidateContentType (`ATT-01400`) → PresignUpload |
| `ConfirmAttachmentService` | `Confirm(ctx, itemId, uploadId, fileName string) (entity.Item, error)` | FindById → FindStoredObject(staging) → ValidateStoredObject rejects type (`ATT-01400`) / size (`ATT-03400`) after DeleteStoredObject(staging) → CopyStoredObject(staging, final) → item.Attach → UpdateItem → (events) publish `item.updated` → DeleteStoredObject(staging), whose failure is logged with `logger.Error` and not returned (spec FR-010) |
| `GetAttachmentDownloadService` | `Get(ctx, itemId string) (entity.AttachmentDownload, error)` | FindById → ValidateAttached (`ATT-04404`) → PresignDownload(final key, ContentDisposition) |
| `DeleteItemService` (existing) | `Delete` | s3 only: after FindById, when `HasAttachment` → DeleteStoredObject(final) before the item delete |

`DeleteItemService` always loads the item with s3 (as it already does with events).

## Integration — `internal/integration/`

- `adapter/attachment_persistence.go`: `AttachmentPersistence` embeds the five use-case interfaces.
- `persistence/attachment.go`: `NewAttachmentPersistence(s3 aws.S3HelperAdapter) adapter.AttachmentPersistence`; reads the bucket and
  the URL TTLs inline from `properties.Properties().Attachments`;
  maps `aws.ErrObjectNotFound` → `ATT-02404`, other failures → `STO-01500` (upload presign), `STO-02500` (head), `STO-03500` (delete), `STO-04500` (download presign), `STO-05500` (copy) (R6).
- `persistence/memory/item_record.go`: `Attachment *attachmentRecord \`json:"attachment,omitempty"\``
  (`file_name`, `content_type`, `size`, `uploaded_at`).
- `persistence/model/item.go` (SQL): `AttachmentFileName *string`, `AttachmentContentType *string`,
  `AttachmentSize *int64`, `AttachmentUploadedAt *time.Time`, columns `attachment_*`, all nil when no attachment.
- `entrypoint/dto/attachment.go` (`Attachment` response: `file_name`, `content_type`, `size`, `uploaded_at`),
  `item.go` gains `Attachment *Attachment \`json:"attachment,omitempty"\``.
- `entrypoint/dto/create_attachment_upload.go`: `{content_type string validate:"required,max=255"}`.
- `entrypoint/dto/attachment_upload.go`: `{upload_id, url, method, headers, expires_at}`.
- `entrypoint/dto/confirm_attachment.go`: `{upload_id validate:"required,uuid", file_name validate:"required,file_name"}`.
- `entrypoint/dto/attachment_download.go`: `{url, expires_at}`.
- `publisher/dto/item_payload.go` (events): `Attachment *ItemAttachmentPayload \`json:"attachment,omitempty"\``.

## SQL schema (owned primary database only)

`000002_add_item_attachment.up.sql`:

| Column | postgres | mysql |
|---|---|---|
| `attachment_file_name` | `VARCHAR(255) NULL` | `VARCHAR(255) NULL` |
| `attachment_content_type` | `VARCHAR(255) NULL` | `VARCHAR(255) NULL` |
| `attachment_size` | `BIGINT NULL` | `BIGINT NULL` |
| `attachment_uploaded_at` | `TIMESTAMPTZ NULL` | `DATETIME(6) NULL` |

`.down.sql` drops the four columns.

## State transitions

```
item (no attachment) --upload-url--> (ticket issued, nothing stored)
  --client PUT--> staged object at uploads/<item>/<upload>
  --confirm ok--> object at items/<item>/attachment, staged object deleted, item.Attachment set
  --confirm rejected (type/size)--> staged object deleted, item unchanged
item (attachment) --confirm again--> object and metadata replaced
item (attachment) --DELETE item--> object deleted, then item deleted
```
