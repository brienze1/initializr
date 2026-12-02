# Contract: messaging and worker in a generated repository

Consumers of this contract: teams editing generated repos, and #10 (otel), which reuses the attribute hooks.

## Envelope — `internal/integration/message/message.go`

```go
type Message[T any] struct {
    Attributes map[string]string
    Payload    T
    Type       string
}
```

## Publisher port — `internal/integration/adapter/message_publisher.go`

```go
type MessagePublisher[T any] interface {
    Publish(ctx context.Context, msg message.Message[T]) error
    PublishBatch(ctx context.Context, msgs []message.Message[T]) error
}
```

Implementations: `publisher.NewSqsPublisher[T]`, `publisher.NewRabbitmqPublisher[T]`, BDD `mock.NewBrokerPublisher[T]`.
All of them merge `ContextToAttributes(ctx)` under the message's own `Attributes` (message wins on a key clash) and
JSON-encode `Payload` as the body.

- SQS: `MessageBody` = payload JSON; message attributes `type` = `Type` and one string attribute per `Attributes` key;
  batch in chunks of 10; any failed entry → error.
- RabbitMQ: exchange = resolved name, routing key = `Type`, AMQP `Type` = `Type`, headers = attributes,
  `ContentType: application/json`, persistent, confirm mode; returns after the confirm.

## Consumer port — `internal/integration/adapter/message_consumer.go` (worker + rabbitmq)

```go
type MessageConsumer[T any] interface {
    Start(ctx context.Context, handler func(ctx context.Context, msg message.Message[T]) error) error
    Stop(ctx context.Context) error
    Status() string // running | reconnecting | stopped
}
```

Result contract (every implementation):

| Handler outcome | Effect |
|---|---|
| `nil` | ack |
| `errs.IsNonRetryable(err)` | dead letter now (`<queue>.dlq`) |
| payload not decodable into `T` | dead letter now |
| other error or panic, retries < max | retry after `RETRY_DELAY` with `x-retry-count + 1` |
| other error or panic, retries = max | dead letter |

Before calling the handler, the implementation applies `AttributesToContext(ctx, msg.Attributes)`.

## Non-retryable error — `pkg/errs/non_retryable_error.go`

```go
func NonRetryableError(err error) error   // wraps; errors.Is/As still see err
func IsNonRetryable(err error) bool
```

## Consumer controller — `internal/integration/entrypoint/consumer/item.go`

```go
type ItemConsumer interface { // internal/integration/adapter/item_consumer.go
    Create(ctx context.Context, msg message.Message[dto.CreateItem]) error
}
```

- `msg.Type != "item.create"` → `NonRetryableError(BadRequestError("unsupported message type \"<type>\"", "CON-01400"))`.
- Payload validation (`validator.CustomValidator().Struct("CON-02400", &payload)`) failure → non-retryable.
- Service 4xx `errs.BaseError` → non-retryable; anything else returned as is (retry). Panics recovered into
  `errs.PanicError` (retry).

## Job controller — `internal/integration/entrypoint/job/count_items.go`

```go
type CountItemsJob interface { Run(ctx context.Context) error } // adapter
```

Calls `ListItemsService.List` and logs the count at Info.

## Hooks — `internal/infra/dependency/messaging/hooks.go`

```go
func NameResolver(name string) string                                    // identity
func ContextToAttributes(ctx context.Context) map[string]string           // empty map
func AttributesToContext(ctx context.Context, attributes map[string]string) context.Context // ctx (worker+rabbitmq)
```

`NameResolver` wraps every exchange, queue and queue-URL property where a getter passes it to a constructor.

## Library boundary

`github.com/rabbitmq/amqp091-go` is imported only under `pkg/rabbitmq/**`; integration and infra code use
`pkg/rabbitmq` types (`Connection`, `Publishing`, `Delivery`, `Outcome`).

## Getters (the replacement seams)

| Getter | Returns | Setter (BDD) |
|---|---|---|
| `database.GetRabbitmq()` | `rabbitmq.Connection` (registers `"rabbitmq"` closer) | — |
| `messaging.GetRabbitmqItemEventsPublisher()` | `adapter.MessagePublisher[dto.ItemEvent]` | `SetRabbitmqItemEventsPublisher` |
| `messaging.GetSqsItemEventsPublisher()` | `adapter.MessagePublisher[dto.ItemEvent]` | — (BDD fakes the SQS client) |
| `messaging.GetItemCommandsConsumer()` | `adapter.MessageConsumer[dto.CreateItem]` | `SetItemCommandsConsumer` |
| `integration.GetJobLock()` (redis) | `adapter.JobLock` | — (BDD uses miniredis) |
| `server.GetWorker()` | `*worker.Worker` | — |

## Worker runtime — `internal/infra/server/worker`

- `Start(ctx) error`: starts consumers (each with its controller method), parses each job schedule (error names job
  and expression), starts the cron; registers `"consumers"` (Stop all, wait) and `"jobs"` (cron Stop, wait for its
  context or the shutdown deadline) into `lifecycle.GetRegistry()`.
- `RunJob(ctx, name) error`: same path as a scheduled tick (lock → policy → run → outcome).
- Implements `adapter.WorkerStatus { Mode() string; Consumers() map[string]string; Jobs() map[string]string }`.

## Run modes

| RUN_MODE | HTTP | Consumers | Jobs |
|---|---|---|---|
| api | all routes | no | no |
| worker | `/health` only | yes | yes |
| all (default) | all routes | yes | yes |

## Names

| Thing | Name |
|---|---|
| events exchange | `items.events` (topic) |
| commands exchange / queue | `items.commands` / `items.commands` (binding `#`) |
| retry queue | `items.commands.retry` |
| dead-letter queue | `items.commands.dlq` |
| retry header | `x-retry-count` |
| job lock key | `jobs:lock:count-items` (helper-prefixed with the service name) |
