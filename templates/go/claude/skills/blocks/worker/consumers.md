---
name: Consumers (Clean Architecture)
description: This skill should be used when the user asks to "consume a queue", "add a message consumer", "handle a command message", "add a consumer controller", "change retries or dead-lettering", or mentions anything about internal/integration/entrypoint/consumer/ or the MessageConsumer port.
version: 1.0.0
---

# Consumers — Golang Clean Architecture

A consumer is an **entrypoint**: it receives a message, validates it and calls an application service, exactly like a
REST controller receives a request. The broker is reached through the **consumer port**
(`adapter.MessageConsumer[T]`); the worker runtime starts every consumer and drains it on shutdown.

---

## Core Rules

### Rule 1: Location

```
internal/
├── integration/
│   ├── adapter/
│   │   ├── message_consumer.go        ← MessageConsumer[T] port
│   │   └── item_consumer.go           ← consumer controller adapter
│   └── entrypoint/
│       └── consumer/
│           ├── item.go                ← consumer controller (one method per message type)
│           └── <broker>.go            ← generic port implementation (decode, hooks, outcome mapping)
└── infra/
    ├── dependency/messaging/item_commands.go   ← GetItemCommandsConsumer() — the port
    ├── dependency/entrypoint/item_consumer.go  ← GetItemConsumer() — the controller
    └── server/worker/                          ← starts consumers, registers the "consumers" closer
```

### Rule 2: The Port and the Result Contract

```go
type MessageConsumer[T any] interface {
    Start(ctx context.Context, handler func(ctx context.Context, msg message.Message[T]) error) error
    Stop(ctx context.Context) error
    Status() string // running | reconnecting | stopped
}
```

Every implementation (the broker one and the BDD fake) applies the same contract:

| Handler result | Effect |
|---|---|
| `nil` | acknowledged |
| `errs.IsNonRetryable(err)` | dead-lettered now (`<queue>.dlq`) |
| payload not decodable into `T` | dead-lettered now |
| any other error, or a panic | retried after the retry delay, up to `MAX_RETRIES`; then dead-lettered |

Before calling the handler the implementation applies `AttributesToContext(ctx, msg.Attributes)`.

### Rule 3: Controllers Decide Retryable vs Not

The controller is the only place that knows whether a failure can succeed on a retry. Wrap with
`errs.NonRetryableError(err)` when it cannot:

- unsupported `msg.Type` → `errs.NonRetryableError(errs.BadRequestError("unsupported message type \"x\"", "CON-01400"))`;
- payload validation (`validator.CustomValidator().Struct("CON-02400", &msg.Payload)`) failure;
- a 4xx `errs.BaseError` from the service (validation, not found).

Everything else (5xx, infrastructure errors) is returned as is → retried. Recover panics into `errs.PanicError`.
Handlers must be **idempotent**: a message can be delivered more than once.

### Rule 4: Naming

| Element | Pattern | Example |
|---|---|---|
| Controller struct | unexported `{subject}` | `item` |
| Controller constructor | `New{Subject}(services...)` returning the adapter | `NewItem(createItem) adapter.ItemConsumer` |
| Controller method | the action of the message | `Create(ctx, msg message.Message[dto.CreateItem]) error` |
| Port getter | `messaging.Get{Subject}{Kind}Consumer()` | `GetItemCommandsConsumer()` |
| Error codes | `CON-<seq><http>` | `CON-01400`, `CON-02400` |

### Rule 5: Logging

`Started`/`Finished` at **Info** level with the message type and payload, like REST controllers.

### Rule 6: Wiring

The port getter resolves the queue name through `NameResolver` and passes `AttributesToContext`; the worker getter
(`server.GetWorker()`) pairs the port with the controller method:

```go
worker.NewConsumer(messaging.NameResolver(properties.Properties().Messaging.ItemsCommandsQueue),
    messaging.GetItemCommandsConsumer(), entrypoint.GetItemConsumer().Create)
```

The worker starts consumers only when `RUN_MODE` is `worker` or `all`, reports each consumer's status on `/health`
(503 while one is not `running`) and registers a `"consumers"` closer **after** the broker connection, so on shutdown
consumers stop taking messages and finish in-flight ones before the connection closes.

## Adding a Consumer — Checklist

1. Payload DTO with validation tags in `internal/integration/entrypoint/dto/`.
2. Controller adapter + controller method in `internal/integration/entrypoint/consumer/`.
3. Properties for the queue (`<NAME>_QUEUE`, `_PREFETCH`, `_CONCURRENCY`, `_MAX_RETRIES`, `_RETRY_DELAY`).
4. Port getter in `internal/infra/dependency/messaging/` with a `Set…` for BDD; controller getter in
   `internal/infra/dependency/entrypoint/`.
5. Add it to the consumer list in `server.GetWorker()`.
6. BDD: wire the broker fake consumer in the bootstrap; cover ack, retry, exhausted, invalid payload, not JSON and
   unsupported type (see `mock-broker.md`).
