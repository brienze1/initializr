---
name: Storage (object storage adapters)
description: Use when writing or changing an object storage adapter in internal/integration/persistence/ — presigned upload and download urls, object keys, inspecting, copying or deleting stored files, or file metadata on an entity.
version: 1.0.0
---

# Storage Adapters — Object Storage Behind a Port

Files live in object storage; everything you query about them lives in the database. The storage adapter is a
persistence adapter (`persistence.md` applies) whose backing store is a bucket instead of a table.

**Location:** `internal/integration/persistence/<subject>.go` — e.g. `attachment.go`. The SDK stays in `pkg/aws`
(`pkg-aws-s3.md`); the adapter only sees `aws.S3HelperAdapter`.

---

## Core Rules

### Rule 1: Clients never send files through the service

Uploads and downloads go straight between the client and storage through **presigned urls**. The service only issues
urls and inspects, copies or deletes objects. Never stream a file body through a controller.

### Rule 2: Short expiries, exact headers

- Upload urls: a few minutes (`ATTACHMENTS_UPLOAD_URL_TTL`, default `5m`); download urls: shorter (`1m`). Never more
  than 7 days (the SigV4 limit).
- Presign the upload with the **exact** content type: storage then refuses a different `Content-Type`. Return the
  signed headers with the url so the client sends exactly those.
- The bucket is private. Every read and write goes through a presigned url or the service's credentials.

### Rule 3: Keys never come from the user

Keys are built by domain functions from ids the service generated (`entity.AttachmentStagingKey(itemId, uploadId)`,
`entity.AttachmentKey(itemId)`). A file name the user sent is display metadata only: it goes into the database and
into the download's `Content-Disposition`, never into a key. The upload id is a random UUID made by the adapter.

### Rule 4: Stage, inspect, then commit

An upload lands on a staging key. Confirming it:

1. finds the owning entity (404 when unknown);
2. inspects the staged object (`FindStoredObject`, 404 `ATT-02404` when nothing was uploaded);
3. checks its **real** content type and size against the policy through the attachment validator
   (`usecase.ValidateAttachment`, implemented in `internal/integration/validator/`, which raises the `ATT-` codes —
   services never create coded errors); on rejection deletes the staged object and returns 400;
4. copies it to the final key, saves the metadata on the entity, publishes the event;
5. deletes the staged object — a failure here is logged, not returned (the attachment is already committed).

Deleting the entity deletes its object **first**; a storage failure keeps the entity (500).

### Rule 5: Metadata in the database

File name, content type, size and upload time are columns (or record fields) on the owning entity. Never list or
head the bucket to answer a query.

### Rule 6: Never log urls

Presigned urls are bearer credentials until they expire. Log bucket, keys, ids and expiry — never the url. Controllers
returning a url log a summary (`id`, `upload_id`, `expires_at`) instead of the response DTO.

### Rule 7: Map storage errors to codes

| Failure | Error |
|---|---|
| object not found (`aws.ErrObjectNotFound`) | `errs.NotFoundError(…, "ATT-02404")` |
| upload presign failed | `errs.InternalServerError(err, "STO-01500", …)` |
| head failed | `errs.InternalServerError(err, "STO-02500", …)` |
| delete failed | `errs.InternalServerError(err, "STO-03500", …)` |
| download presign failed | `errs.InternalServerError(err, "STO-04500", …)` |
| copy failed | `errs.InternalServerError(err, "STO-05500", …)` |

Every code is raised in exactly one place.

---

## Example

```go
func (a *attachmentPersistence) FindStoredObject(ctx context.Context, key string) (entity.StoredObject, error) {
	logger.Debug(ctx, "Started", map[string]any{"key": key})

	object, err := a.s3.Head(ctx, properties.Properties().Attachments.Bucket, key)
	if errors.Is(err, aws.ErrObjectNotFound) {
		return entity.StoredObject{}, errs.NotFoundError("no uploaded attachment found", "ATT-02404")
	}
	if err != nil {
		return entity.StoredObject{}, errs.InternalServerError(err, "STO-02500", "failed to read the stored attachment")
	}

	logger.Debug(ctx, "Finished", map[string]any{"key": key})
	return entity.StoredObject{ContentType: object.ContentType, Size: object.Size}, nil
}
```

## Checklist

- [ ] Uploads and downloads use presigned urls with short expiries
- [ ] Keys come from domain functions and generated ids, never from user input
- [ ] Content type and size are checked on the stored object, not on what the client claimed
- [ ] Metadata is stored on the entity; the bucket is never listed to answer a query
- [ ] No url reaches a log call
- [ ] Storage errors map to `ATT-`/`STO-` codes
