---
name: Package - rabbitmq (RabbitMQ Client Mechanics)
description: This skill should be used when the user asks to "change the RabbitMQ connection", "add a RabbitMQ queue", "change retries or dead-lettering", "tune prefetch or concurrency", or mentions anything about the pkg/rabbitmq/ package.
version: 1.0.0
---

# Package: rabbitmq — Broker Mechanics

`pkg/rabbitmq` owns everything that needs the broker library (`github.com/rabbitmq/amqp091-go`): the connection and
its reconnect loop, topology declaration, confirm-mode publishing and the consumer loop with retries and a dead-letter
queue. **It is the only place that imports the library** — integration and infra code use the types below.

**Location:** `pkg/rabbitmq/` — `connection.go`, `topology.go`, `publisher.go`, `consumer.go` (consumer with the worker).

---

## Types

> **Note:** Comments in code examples are for teaching purposes only. In actual code, follow the comments skill.

```go
type Connection interface {
    Close(ctx context.Context) error // lifecycle closer
}
func NewConnection(url string, logger loggerAdapter) Connection

type Publishing struct {
    Headers    map[string]string
    Body       []byte
    RoutingKey string
    Type       string
}
type Publisher interface {
    Publish(ctx context.Context, exchange string, publishings ...Publishing) error
}
func NewPublisher(connection Connection) Publisher

type Outcome int // Ack | Retry | DeadLetter
type Delivery struct {
    Headers    map[string]string
    Body       []byte
    Type       string
    RetryCount int
}
type ConsumerConfig struct {
    Queue       string
    Prefetch    int
    Concurrency int
    MaxRetries  int
    RetryDelay  time.Duration
}
type Handler func(ctx context.Context, delivery Delivery) Outcome
type Consumer interface {
    Start(ctx context.Context, handler Handler) error // non-blocking
    Stop(ctx context.Context) error                   // stop intake, wait for in-flight handlers
    Status() string                                   // running | reconnecting | stopped
}
func NewConsumer(connection Connection, config ConsumerConfig, logger loggerAdapter) Consumer
```

---

## Behaviour

### Connection and reconnect

- `NewConnection` dials in the background; it never blocks the start and never panics.
- On a dial failure or a closed connection it redials with exponential backoff from **1s to 30s** until `Close`.
- While disconnected, `Publish` fails at once with `ErrNotConnected` — callers decide (the item publisher answers 500
  with `PUB-01500`).
- `Close` is registered once in the lifecycle registry by `database.GetRabbitmq()`.

### Topology (per consumer queue `Q`)

| Object | Declaration |
|---|---|
| exchange `Q` | topic, durable; `Q` is bound to it with `#` |
| queue `Q` | durable, `x-dead-letter-exchange: ""`, `x-dead-letter-routing-key: Q.dlq` |
| queue `Q.retry` | durable, `x-message-ttl: RetryDelay`, dead-letters back to `Q` |
| queue `Q.dlq` | durable, no TTL |

Publishers declare their exchange (topic, durable) before publishing. Everything is idempotent and re-declared after
every reconnect.

### Publishing

One channel per `Publish` call in confirm mode; every publishing is persistent, `application/json`, with the routing
key and AMQP `Type` set to the message type and the attributes as headers. `Publish` returns after every confirm.

### Consuming — the result contract

| Handler outcome | Effect |
|---|---|
| `Ack` | acknowledged |
| `DeadLetter` | rejected without requeue → `Q.dlq` |
| `Retry`, `x-retry-count < MaxRetries` | copy published to `Q.retry` with `x-retry-count + 1`, original acknowledged |
| `Retry`, `x-retry-count = MaxRetries` | dead-lettered |
| panic | `Retry` |

`Prefetch` bounds unacknowledged deliveries, `Concurrency` sets parallel handlers. After a lost connection the consumer
reports `reconnecting`, re-declares the topology and resumes.

---

## Rules

- Follow `pkg-generic.md`: no imports from `internal/` or other `pkg/` packages; dependencies (the logger) arrive as
  local interfaces.
- Decoding payloads into typed envelopes is **not** done here — `pkg` cannot see `message.Message[T]`; the integration
  port implementations (`publisher.NewRabbitmqPublisher[T]`, `consumer.NewRabbitmqConsumer[T]`) do it.
- No unit tests: the mechanics need a live broker, so `pkg/rabbitmq` stays outside the coverage packages. BDD replaces
  the ports with the in-memory broker (`mock-broker.md`).
- Run a local broker for manual checks with `make compose-up`.
