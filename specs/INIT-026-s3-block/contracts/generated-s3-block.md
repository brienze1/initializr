# Contract — the s3 block's generated files, getter, fake and steps

## Catalog entry (`templates/go/catalog.json`, after `otel`)

```json
{
  "id": "s3",
  "kind": "integration",
  "status": "available",
  "description": "Object storage for item attachments: presigned upload and download, confirm with head, copy and delete (in-process fake in BDD)",
  "options": [],
  "skills": ["storage.md", "mock-s3.md", "pkg-aws-s3.md"]
}
```

Catalog totals become 15 blocks, 10 available, 5 planned; `s3` is `blocks.9`.

## `pkg/aws/s3.go`

```go
type S3Api interface {
	HeadObject(ctx context.Context, params *s3.HeadObjectInput, optFns ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	CopyObject(ctx context.Context, params *s3.CopyObjectInput, optFns ...func(*s3.Options)) (*s3.CopyObjectOutput, error)
	DeleteObject(ctx context.Context, params *s3.DeleteObjectInput, optFns ...func(*s3.Options)) (*s3.DeleteObjectOutput, error)
}

type S3PresignApi interface {
	PresignPutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.PresignOptions)) (*v4.PresignedHTTPRequest, error)
	PresignGetObject(ctx context.Context, params *s3.GetObjectInput, optFns ...func(*s3.PresignOptions)) (*v4.PresignedHTTPRequest, error)
}

type S3Clients struct {
	Client  S3Api
	Presign S3PresignApi
}

type S3Object struct {
	ContentType string
	Size        int64
}

type PresignedRequest struct {
	Headers map[string]string
	Url     string
	Method  string
}

var ErrObjectNotFound = errors.New("object not found")

type S3HelperAdapter interface {
	PresignPut(ctx context.Context, bucket, key, contentType string, expires time.Duration) (PresignedRequest, error)
	PresignGet(ctx context.Context, bucket, key, contentDisposition string, expires time.Duration) (PresignedRequest, error)
	Head(ctx context.Context, bucket, key string) (S3Object, error)
	Copy(ctx context.Context, bucket, sourceKey, destinationKey string) error
	Delete(ctx context.Context, bucket, key string) error
}

func S3(clients S3Clients, logger loggerAdapter) S3HelperAdapter
```

Logs keys and bucket at Debug; never URLs or bodies. `Head` maps `*types.NotFound` to `ErrObjectNotFound`.

## Getter — `internal/infra/dependency/database/s3.go`

- `GetS3() aws.S3Clients` — inside `sync.Once`: `config.LoadDefaultConfig(ctx, config.WithRegion(Aws.Region),
  config.WithHTTPClient(&http.Client{Transport: transport}))`; with otel `otelaws.AppendMiddlewares(&awsConfig.APIOptions)`;
  `s3.NewFromConfig(awsConfig, func(o *s3.Options) { o.UsePathStyle = Aws.S3UsePathStyle; if endpoint != "" { o.BaseEndpoint = &endpoint } })`;
  `s3.NewPresignClient(client)`; `lifecycle.GetRegistry().Register("s3", …CloseIdleConnections…)`; panics with
  `"failed to load aws config: "+err.Error()` on error.
- `SetS3(clients aws.S3Clients)` — `s3Once.Do(func() {})`, assigns.

Integration getter `internal/infra/dependency/integration/attachment_persistence.go`:
`GetAttachmentPersistence() adapter.AttachmentPersistence` →
`persistence.NewAttachmentPersistence(aws.S3(database.GetS3(), logger.LoggerWrapper()))` (the adapter reads the bucket and TTLs
inline from properties); `attachment_validator.go`: `validator.NewAttachmentValidator()`.

Application getters (`internal/infra/dependency/application/`): `request_attachment_upload.go`,
`confirm_attachment.go`, `get_attachment_download.go` each pass `integration.GetItemPersistence()` /
`integration.GetAttachmentPersistence()` / `integration.GetAttachmentValidator()` / (events)
`integration.GetItemPublisher()`;
`delete_item.go` passes `integration.GetAttachmentPersistence()` with s3.

Entrypoint: `internal/infra/dependency/entrypoint/item_attachment_controller.go`
(`GetItemAttachmentController()`); route registration of `route.ItemAttachment(...)` in the server wiring next to
`route.Item(...)` for both servers.

## Fake — `test/integration/mock/s3.go`

```go
type S3 struct { /* objects map[string]s3Object; failure string; now func() time.Time; server *httptest.Server; mu sync.RWMutex */ }

func NewS3(now func() time.Time) *S3
// aws.S3Api + aws.S3PresignApi (SDK input/output types)
func (s *S3) Put(bucket, key, contentType string, body []byte)
func (s *S3) Object(bucket, key string) (contentType string, body []byte, found bool)
func (s *S3) Fail(message string)
func (s *S3) FailDeletes(message string) // only DeleteObject fails
func (s *S3) Reset()
```

Presigned URL: `<server>/<bucket>/<key>?X-Fake-Expires=<unix>[&response-content-disposition=<v>]&X-Fake-Signature=<hex>`;
signature = HMAC-SHA256(fixed key, `method\npath\nexpires\ncontentType\ndisposition`). Server: PUT → verify with
the request's `Content-Type`, store, 200; GET → verify, 200 with stored `Content-Type`, `Content-Disposition` from the
query, body; mismatch/extra parameter/expired (`now() > expires`) → 403; missing object → 404. HeadObject on a missing
object returns `&types.NotFound{}`.

Harness (`step_definitions_test.go`, s3 only): field `s3 *mock.S3`; `mock.NewS3(test.time.Now)`;
`database.SetS3(aws.S3Clients{Client: test.s3, Presign: test.s3})`; `t.s3.Reset()` in `before()`; env
`ATTACHMENTS_BUCKET=attachments`; `registerGivenStorageSteps`, `registerWhenStorageSteps`, `registerThenStorageSteps`.

## Steps (s3 block, `test/integration/steps/`)

| File | Step |
|---|---|
| `given_storage_steps_test.go` | `the storage is unavailable` |
| | `the storage fails to delete objects` |
| | `the storage contains the object "<key>" with content type "<ct>" and the content "<body>"` |
| | `the storage contains the object "<key>" with content type "<ct>" and a size of <n> bytes` |
| `when_storage_steps_test.go` | `I upload "<body>" with content type "<ct>" to the url "<url>"` |
| | `I download the url "<url>"` |
| `then_storage_steps_test.go` | `the storage should contain the object "<key>"` |
| | `the storage should not contain the object "<key>"` |
| | `the storage object "<key>" should have the content "<body>"` |
| | `the response body should be "<body>"` |
| | `the response field "<path>" should not exist` |
| | `the response header "<name>" should contain "<value>"` |

All arguments interpolate saved values (`{{name}}`) with the existing helper. Upload/download store status, headers
and the raw body in `t.response`, so `the status returned should be N` and `the response header "H" should be "V"`
apply.

## Feature — `test/integration/features/items/items_attachments.feature`

Tags `@all @items_attachments`; Background as `items_events.feature` (jwt scopes `items:read items:write`,
http-client validation stub). Scenarios (one tag each): `@attachments_upload_confirm`, `@attachments_replace`,
`@attachments_download`, `@attachments_download_none`, `@attachments_content_type_rejected`,
`@attachments_upload_wrong_content_type`, `@attachments_upload_expired`, `@attachments_upload_tampered`,
`@attachments_download_expired`, `@attachments_confirm_wrong_type`, `@attachments_confirm_missing`, `@attachments_confirm_other_item`, `@attachments_confirm_too_large`,
`@attachments_invalid_file_name` (outline), `@attachments_invalid_ids` (outline), `@attachments_unknown_item`,
`@attachments_storage_unavailable`, `@attachments_confirm_cleanup_failure`, `@attachments_delete_item`, `@attachments_delete_item_storage_failure`,
`@attachments_delete_item_without_attachment`.

## Local development

- `docker-compose.yml` (s3): service `lyrebird`, image `ghcr.io/brienze1/lyrebird:0.2.9`, ports `"9100:8080"`,
  `"9101:9090"`, volume `./local/lyrebird:/config:ro`.
- `local/lyrebird/s3.yaml.tmpl`: `space: default`; mocks (priority in brackets) for bucket `[[.Name]]-attachments`:
  `s3-copy-object` [20] PUT `/<bucket>/items/*/attachment` with header `x-amz-copy-source` present → 200
  `<CopyObjectResult><ETag>"local"</ETag></CopyObjectResult>`; `s3-put-object` [10] PUT `/<bucket>/uploads/*/*` → 200
  `ETag: "local"`; `s3-head-object` HEAD `/<bucket>/uploads/*/*` → 200 `Content-Type: application/pdf`,
  `Content-Length: 1024`; `s3-delete-object` DELETE `~^/<bucket>/.+$` → 204; `s3-get-object` GET
  `/<bucket>/items/*/attachment` → 200 `Content-Type: application/pdf`, body `local attachment`.
- `.env.example` (s3): `S3_ENDPOINT_URL=http://localhost:9100`, `S3_USE_PATH_STYLE=true`,
  `ATTACHMENTS_BUCKET=<name>-attachments`, the TTL/size/content-type variables, `AWS_ACCESS_KEY_ID=local`,
  `AWS_SECRET_ACCESS_KEY=local`; `AWS_REGION=us-east-1` once (shared with sqs).
- `Makefile` `compose-up`/`compose-down` and the README Run section include s3.

## With `--runtime lambda --deploy lambda-cloudformation`

Added when rebasing onto INIT-024/INIT-027. The stack gets one s3 section, following the deploy skill's rules:

- `AttachmentsBucket` (`AWS::S3::Bucket`): named by the `AttachmentsBucketName` parameter, every public-access block on,
  `BucketOwnerEnforced`, SSE (`AES256`), `DeletionPolicy`/`UpdateReplacePolicy: Retain`, a lifecycle rule expiring
  `uploads/` (unconfirmed staged uploads) after 1 day, CORS (`PUT`, `GET`, header `Content-Type`) for the
  `AttachmentsCorsOrigin` parameter.
- `FunctionPolicy`: `s3:PutObject`, `s3:GetObject`, `s3:DeleteObject` on `<bucket arn>/*`; `s3:ListBucket` on the bucket
  (a missing object then reads as 404, mapped to `ATT-02404`).
- Function environment: `ATTACHMENTS_BUCKET`, `ATTACHMENTS_UPLOAD_URL_TTL`, `ATTACHMENTS_DOWNLOAD_URL_TTL`,
  `ATTACHMENTS_MAX_SIZE`, `ATTACHMENTS_ALLOWED_CONTENT_TYPES` from parameters; never `S3_ENDPOINT_URL` or
  `S3_USE_PATH_STYLE` (under the lambda runtime they default to the regional endpoint and virtual-hosted addressing).
- Output `AttachmentsBucketName`; both parameter files list the new parameters (`<name>-<env>-attachments`).
