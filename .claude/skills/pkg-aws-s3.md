---
name: pkg/aws — S3 helper
description: Use when creating or changing pkg/aws/s3.go, the S3 client interfaces, presigning, or the GetS3/SetS3 client factory.
version: 1.0.0
---

# pkg/aws — S3 Helper

`pkg/aws/s3.go` wraps the AWS SDK for Go v2 S3 client behind small interfaces so the storage adapter never imports
the SDK. It follows `pkg-generic.md`: no `internal/` imports, dependencies (clients, logger) received as interfaces.

## Interfaces

```go
type S3Api interface {          // HeadObject, CopyObject, DeleteObject — the SDK client's own signatures
}

type S3PresignApi interface {   // PresignPutObject, PresignGetObject — the presign client's own signatures
}

type S3Clients struct {
	Client  S3Api
	Presign S3PresignApi
}

type S3HelperAdapter interface {
	PresignPut(ctx context.Context, bucket, key, contentType string, expires time.Duration) (PresignedRequest, error)
	PresignGet(ctx context.Context, bucket, key, contentDisposition string, expires time.Duration) (PresignedRequest, error)
	Head(ctx context.Context, bucket, key string) (S3Object, error)
	Copy(ctx context.Context, bucket, sourceKey, destinationKey string) error
	Delete(ctx context.Context, bucket, key string) error
}

var ErrObjectNotFound = errors.New("object not found")

func S3(clients S3Clients, logger loggerAdapter) S3HelperAdapter
```

## Key rules

- `PresignPut` passes `ContentType` so the content type is signed; `PresignGet` passes
  `ResponseContentDisposition`. Both use `s3.WithPresignExpires`.
- `PresignedRequest.Headers` is the signed header map without `Host` — what the client must send.
- `Head` maps `*types.NotFound` to `ErrObjectNotFound`: SDK error types never leave `pkg/aws`.
- `Copy` sends `CopySource` as `bucket/key`, path-escaped with `/` kept.
- Logs bucket and keys at Debug; never urls or bodies.

## Client factory — `GetS3()` / `SetS3()`

`internal/infra/dependency/database/s3.go` builds the client once:

```go
awsConfig, err := config.LoadDefaultConfig(ctx, config.WithRegion(region), config.WithHTTPClient(&http.Client{Transport: transport}))
client := s3.NewFromConfig(awsConfig, func(options *s3.Options) {
	options.UsePathStyle = usePathStyle
	if endpoint != "" {
		options.BaseEndpoint = &endpoint
	}
})
s3Instance = aws.S3Clients{Client: client, Presign: s3.NewPresignClient(client)}
```

When tracing is selected, its AWS middleware is appended to `awsConfig.APIOptions` so every call is traced. `SetS3` replaces both clients (BDD
injects the in-memory fake, see `mock-s3.md`). Credentials come from the default chain — never from code.
