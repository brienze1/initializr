---
name: Package - aws (AWS Services)
description: This skill should be used when the user asks to "create AWS integration", "add S3 operations", "add document store operations", "add SQS/SNS publishing", "read secrets", "add image recognition", "send templated email", or mentions anything about the pkg/aws/ package.
version: 1.0.0
---

# Package: aws — AWS Services Integration

The `aws` package provides high-level wrappers for AWS services (S3, a document store, SQS, SNS, templated email, image recognition, secrets). Each service exposes an interface, and accepts AWS config via a shared factory. Trace context travels in message attributes, added by the caller's hooks, never by the package.

**Location:** `pkg/aws/`

---

## Architecture

```
pkg/aws/
├── aws.go              ← Core AWS config factory with region caching
├── s3.go               ← S3 operations (Put, Get, Delete, Presign)
├── document_store.go   ← Document store operations (CRUD, Query, BatchGet)
├── sqs.go              ← SQS message sending
├── sns.go              ← SNS message publishing
├── email.go            ← Templated email sending
├── image_recognition.go ← Face collection operations
├── secrets.go          ← Secret reads with a cache layer
└── utils.go            ← Utility functions for parsing messages/streams
```

---

## Core AWS Config

The `aws.go` file provides a region-based config factory with caching:

> **Note:** Comments in code examples throughout this skill are for teaching purposes only. In actual code, follow the comments skill — no inline comments inside function bodies (see `comments.md`).

```go
// Each region's config is cached (different services may use different regions)
func GetAwsConfig(region string) aws.Config { ... }

// Tracing is not configured here: with the telemetry block, trace context is injected into message attributes by the
// ContextToAttributes hook (internal/infra/dependency/messaging/hooks.go) through the global propagator
```

---

## Service Interfaces

Each service exposes an interface with an unexported struct and factory function:

### S3
```go
type S3HelperAdapter interface {
    PutObject(ctx context.Context, bucket, key, contentType string, body io.Reader) error
    GetObject(ctx context.Context, bucket, key string) ([]byte, error)
    DeleteObjectsByPrefix(ctx context.Context, bucket, prefix string) error
    PresignGetObject(ctx context.Context, bucket, key string, expiresIn time.Duration) (string, error)
}
```

### Document store
```go
type DocumentStoreHelperAdapter interface {
    BatchGetItem(ctx, tableName string, keys []map[string]types.AttributeValue, dest any) error
    GetItem(ctx, tableName, partitionKey, partitionValue string, dest any) error
    GetItemWithRange(ctx, tableName, pk, pkVal, sk, skVal string, dest any) error
    GetItems(ctx, tableName, pk, pkVal string, dest any) error
    PutItem(ctx, tableName string, item any) error
    DeleteItem(ctx, tableName, pk, pkVal string) error
    Query(ctx, tableName, indexName, condition string, values map[string]types.AttributeValue, dest any) error
}
```

### SQS
```go
type SqsMessage struct {
    Body       any               // JSON-encoded as the message body
    Attributes map[string]string // sent as String message attributes
}

type SqsHelperAdapter interface {
    SendMessage(ctx context.Context, queueUrl string, message SqsMessage) error
    SendMessageBatch(ctx context.Context, queueUrl string, messages []SqsMessage) error // chunks of 10; any failed entry → error
}
```

The publisher port implementation (`publisher.NewSqsPublisher[T]`, see `publishers.md`) builds `SqsMessage`s from the
envelope: body = payload, attribute `type` = message type, plus the merged attributes.

### SNS
```go
type SnsHelperAdapter interface {
    Publish(ctx context.Context, topicArn string, message any) error
}
```

### Templated email
```go
type EmailHelperAdapter interface {
    SendTemplatedEmail(ctx context.Context, from, to, template string, data any) error
}
```

### Image recognition
```go
type ImageRecognitionHelperAdapter interface {
    CreateCollection(ctx context.Context, collectionId string) error
    CreateUser(ctx context.Context, collectionId, userId string) error
    AssociateFace(ctx context.Context, collectionId, userId string, image []byte) error
    SearchUsersByImage(ctx context.Context, collectionId string, image []byte, threshold float32) ([]types.UserMatch, error)
    DisassociateFace(ctx context.Context, collectionId, faceId string) error
}
```

### Secrets
```go
type SecretsHelperAdapter interface {
    GetSecret(ctx context.Context, secretName string, dest any) error
}
// Includes a cache layer for secrets
```

---

## Key Rules

- **No internal imports** — standalone package
- **Logger via local interface** — each service accepts a `loggerAdapter`
- **Region-based config caching** — AWS configs cached per region
- **Tracing-neutral** — no tracing library is imported; with the telemetry block, trace context travels as message attributes set by the messaging hooks
- **Exported interfaces, unexported structs**
- **Copy-ready** — can be dropped into any Go project with AWS SDK v2

---

## Client Factory — `GetSqs()` / `SetSqs()`

The SQS client is built in `internal/infra/dependency/database/sqs.go` and follows `dependency-injection.md` (the
"queue" closer named there is this one):

- **Returns `aws.SqsApi`** — the subset of the SDK client the helper uses (`SendMessage`, `SendMessageBatch`), so BDD
  injects an in-memory queue through `database.SetSqs(...)` once in `InitializeScenario` (see `mock-sqs.md`).
- **Construction** — `config.LoadDefaultConfig` with the region from `properties.Properties().Aws.Region` and a cloned
  HTTP transport; `properties.Properties().Aws.EndpointUrl` overrides the base endpoint (`AWS_ENDPOINT_URL`, the local queue emulator in development).
- **Closer** — registered inside the `sync.Once` as `lifecycle.GetRegistry().Register("sqs", ...)`, closing the
  transport's idle connections. `SetSqs` never registers.

---

- [ ] Follows the comments skill — no inline comments, no unnecessary Go doc comments (see comments.md)
