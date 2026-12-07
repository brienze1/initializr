---
name: Mock - S3 (object storage)
description: Use when creating or referencing the in-memory object storage fake for BDD tests, or writing scenarios that upload to or download from presigned urls.
version: 1.0.0
---

# Mock: S3 (object storage)

In-memory object store implementing `aws.S3Api` and `aws.S3PresignApi` with the SDK's own input and output types. It
signs urls deterministically and serves them from an `httptest` server, so scenarios upload and download through the
urls the API returns — no container.

**Location:** `test/integration/mock/s3.go`

## API

```go
func NewS3(now func() time.Time) *S3                    // starts the httptest server; clock = the harness mock.Time
func (s *S3) Put(bucket, key, contentType string, body []byte)
func (s *S3) Object(bucket, key string) (contentType string, body []byte, found bool)
func (s *S3) Fail(message string)                        // every client and presign call fails
func (s *S3) FailDeletes(message string)                 // only DeleteObject fails
func (s *S3) Reset()                                     // clears objects and failures, keeps the server
```

## Presigned urls

`<server>/<bucket>/<key>?X-Fake-Expires=<unix>[&response-content-disposition=<v>]&X-Fake-Signature=<hex>`, signed
with HMAC-SHA256 over method, path, expiry, content type (PUT) and disposition (GET). The server answers:

| Request | Answer |
|---|---|
| PUT with the signed `Content-Type` before expiry | 200, object stored |
| GET of a stored object before expiry | 200, stored `Content-Type`, `Content-Disposition` from the url, body |
| other content type, modified or extra parameter, past expiry (`now() > expires`) | 403 |
| GET of a missing object | 404 |

`HeadObject` on a missing object returns `*types.NotFound`, like real S3.

## Harness wiring

```go
test.s3 = mock.NewS3(test.time.Now)
database.SetS3(aws.S3Clients{Client: test.s3, Presign: test.s3})
```

`before()` calls `t.s3.Reset()`; `resetEnv` sets `ATTACHMENTS_BUCKET=attachments` (`storageBucket`).

## Steps

| Step |
|---|
| `the storage is unavailable` |
| `the storage fails to delete objects` |
| `the storage contains the object "<key>" with content type "<ct>" and the content "<body>"` |
| `the storage contains the object "<key>" with content type "<ct>" and a size of <n> bytes` |
| `I upload "<body>" with content type "<ct>" to the url "<url>"` |
| `I download the url "<url>"` |
| `the storage should contain the object "<key>"` / `should not contain the object "<key>"` |
| `the storage object "<key>" should have the content "<body>"` |
| `the response body should be "<body>"` |
| `the response field "<path>" should not exist` |
| `the response header "<name>" should contain "<value>"` |

Keys and urls interpolate saved values (`{{upload_url}}`). Upload and download responses land in `t.response`, so
`the status returned should be N` applies; use `the clock is advanced by "6m"` to expire a url.
