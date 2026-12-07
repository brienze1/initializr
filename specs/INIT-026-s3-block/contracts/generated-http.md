# Contract — generated HTTP API additions (`--with s3`)

All routes are in the authenticated `/v1` group (`route/item_attachment.go`), wired after `route.Item` in the router.
Error bodies use the existing error shape (`error.code`, `error.message`, …). Times use the existing
`2006-01-02T15:04:05.000Z` format.

## `POST /v1/items/{id}/attachment/upload-url`

- Scope: `items:write`. Middlewares: scope, path (`ATT-05400`, UUID `id`), payload (`ATT-06400`,
  `dto.CreateAttachmentUpload`).
- Request: `{"content_type": "application/pdf"}` — required, max 255.
- 200:

```json
{
  "upload_id": "6f1c…",
  "url": "http://…/<bucket>/uploads/<id>/<upload_id>?…",
  "method": "PUT",
  "headers": {"Content-Type": "application/pdf"},
  "expires_at": "2026-12-06T10:05:00.000Z"
}
```

- Errors: 400 `ATT-05400` / `ATT-06400` (validation), 400 `ATT-01400` (content type not allowed), 404 item not found
  (existing code), 500 `STO-01500`.

## `POST /v1/items/{id}/attachment`

- Scope: `items:write`. Middlewares: scope, path (`ATT-07400`), payload (`ATT-08400`, `dto.ConfirmAttachment`).
- Request: `{"upload_id": "<uuid>", "file_name": "report.pdf"}`.
- 200: the item (`dto.Item`) with

```json
"attachment": {"file_name": "report.pdf", "content_type": "application/pdf", "size": 12, "uploaded_at": "…"}
```

- Errors: 400 `ATT-07400` / `ATT-08400`, 404 item not found, 404 `ATT-02404` (nothing staged), 400 `ATT-01400`
  (staged type not allowed; staged object deleted), 400 `ATT-03400` (too large; staged object deleted), 500
  `STO-02500` (head), 500 `STO-05500` (copy), 500 `STO-03500` (delete).
- Events (sqs/rabbitmq): publishes `item.updated` whose payload carries `attachment`.

## `GET /v1/items/{id}/attachment/download-url`

- Scope: `items:read`. Middlewares: scope, path (`ATT-09400`).
- 200: `{"url": "http://…/<bucket>/items/<id>/attachment?…", "expires_at": "…"}`.
- Errors: 400 `ATT-09400`, 404 item not found, 404 `ATT-04404` (no attachment), 500 `STO-04500`.

## Changed existing responses

- `GET /v1/items`, `GET /v1/items/{id}`, `POST`/`PUT /v1/items…` and `GET /internal/v1/items/{id}`: the item gains
  `attachment` only when present (omitted otherwise, so items without attachments serialize exactly as today).
- `DELETE /v1/items/{id}`: deletes the object first when the item has an attachment; 500 `STO-03500` keeps the item.

## Storage-side behaviour the client sees

- Presigned PUT: must send exactly the returned `headers`; a different `Content-Type`, a modified URL or a call after
  `expires_at` is refused by storage (403).
- Presigned GET: returns the bytes with the stored `Content-Type` and
  `Content-Disposition: attachment; filename="<ascii>"; filename*=UTF-8''<pct>`.
