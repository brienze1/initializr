---
name: Publishers (Clean Architecture)
description: This skill should be used when the user asks to "create a publisher", "add a message publisher", "publish to a queue", "publish to a topic", "publish to an exchange", "send a message to a broker", "create an event publisher", "add a broker", or mentions anything about publishers in the internal/integration/publisher/ package or the MessagePublisher port.
version: 2.0.0
---

# Publishers — Golang Clean Architecture

Publishers send messages to queues, topics and exchanges. They are integration-layer implementations that convert
domain entities into payload DTOs, wrap them in the message envelope and hand them to a **publisher port**
(`adapter.MessagePublisher[T]`). Which broker is behind the port is a wiring decision made in the dependency getters —
the publisher never knows it.

---

## Core Rules

### Rule 1: Location

```
internal/
└── integration/
    ├── adapter/
    │   ├── message_publisher.go      ← MessagePublisher[T] port (library-neutral)
    │   └── item_publisher.go         ← adapter the application calls (embeds use cases)
    ├── message/
    │   └── message.go                ← Message[T] envelope
    └── publisher/
        ├── dto/                      ← payload DTOs
        │   └── item_event.go
        ├── item_event.go             ← publisher: entity → DTO → envelope → port(s)
        ├── <broker>.go               ← one generic port implementation per broker
        └── ...
```

Publishers declare `package publisher`. Port implementations for a broker (`New{Broker}Publisher[T]`,
one per queue or broker the service publishes to) also live in `internal/integration/publisher/`; the broker client mechanics
(connections, confirms, batching limits) live in `pkg/<broker>/`.

---

### Rule 2: The Envelope and the Port

```go
// internal/integration/message/message.go
type Message[T any] struct {
    Attributes map[string]string
    Payload    T
    Type       string
}

// internal/integration/adapter/message_publisher.go
type MessagePublisher[T any] interface {
    Publish(ctx context.Context, msg message.Message[T]) error
    PublishBatch(ctx context.Context, msgs []message.Message[T]) error
}
```

- `Type` is the event or command name (`item.created`); brokers that route by key use it as the routing key.
- `Attributes` travel as broker headers or message attributes, never inside the payload.
- Every port implementation merges the context attributes (`ContextToAttributes(ctx)`) **under** the message's own
  attributes — `msg.MergedAttributes(base)` — so the message wins on a key clash.
- The payload is JSON-encoded as the message body. The body is the payload only, never the envelope.

---

### Rule 3: Publishers Implement Integration Adapters

The application calls a use-case interface; the integration adapter embeds it; the publisher implements it.

```go
// internal/integration/adapter/item_publisher.go
type ItemPublisher interface {
    usecase.PublishItemEvent
}
```

---

### Rule 4: Ports Injected, Never Constructed

A publisher receives one or more `adapter.MessagePublisher[T]` in its constructor. It never dials a broker, reads a
property, or imports a broker library.

```go
// GOOD — ports injected; publishing to several brokers is a list of ports
func NewItemPublisher(publishers ...adapter.MessagePublisher[dto.ItemEvent]) adapter.ItemPublisher {
    return &itemPublisher{publishers: publishers}
}

// BAD — broker client inside the publisher
func NewItemPublisher() adapter.ItemPublisher {
    connection := brokerclient.NewConnection(os.Getenv("BROKER_URL"), ...) // WRONG — construction belongs to a getter
    ...
}
```

When several ports are injected they are published to **in order**, and the first failure is returned; messages
already accepted by earlier ports are not retracted.

---

### Rule 5: Naming Conventions

| Element | Pattern | Example |
|---|---|---|
| Publisher struct | unexported `{name}Publisher` | `itemPublisher` |
| Publisher constructor | `New{Name}Publisher(...)` returning the adapter | `NewItemPublisher(...) adapter.ItemPublisher` |
| Port implementation | unexported generic `{broker}Publisher[T]` | `brokerPublisher[T]` (named after the broker) |
| Port constructor | `New{Broker}Publisher[T any](...) adapter.MessagePublisher[T]` | `NewQueuePublisher[T any](...)` |
| Port getter | `messaging.Get{Broker}{Subject}Publisher()` | `GetBrokerItemEventsPublisher()` |

---

### Rule 6: Logger — Debug Level (Started/Finished)

Every publisher and port method logs `Started` and `Finished` at **Debug** level.

---

### Rule 7: DTOs Build the Payload (Always Via Constructor)

Payload DTOs live in `internal/integration/publisher/dto/` and are always created by their constructor
(`dto.NewItemEvent(eventType, item)`); field mapping and formatting live in the DTO.

---

### Rule 8: One-Way — Return Only Error, With an Error Code

Publishing returns `error`. The publisher wraps any port failure with its own code at origin:

```go
if err := publisher.Publish(ctx, event); err != nil {
    return errs.InternalServerError(err, "PUB-01500", "failed to publish "+eventType.String())
}
```

---

### Rule 9: Wiring Through Getters and Hooks

Getters in `internal/infra/dependency/messaging/` build each port and return it as the port type. Every destination
name goes through `NameResolver`, and every port receives the `ContextToAttributes` hook:

```go
publisher.NewBrokerPublisher[dto.ItemEvent](
    brokerclient.NewPublisher(database.GetBroker()),
    NameResolver(properties.Properties().Messaging.ItemsEventsExchange),
    ContextToAttributes,
)
```

`internal/infra/dependency/messaging/hooks.go` holds the hooks (`NameResolver`, `ContextToAttributes`, and with a
consumer `AttributesToContext`). Change them there — e.g. to prefix names per environment or to propagate a trace id —
never inside a publisher. A `Set…` setter exists only where BDD replaces the port with the in-memory broker.

These getters are the **replacement seams**: one construction point per client (the broker connection has its own
getter, which registers its `lifecycle` closer, and every port getter reuses it), every getter returns the port type,
and replacing a broker means replacing the body of these getters and their port implementation in integration — no
publisher, consumer controller or service changes.

---

## Example — Publisher Fanning Out to Every Selected Broker

```go
package publisher

type itemPublisher struct {
    publishers []adapter.MessagePublisher[dto.ItemEvent]
}

func NewItemPublisher(publishers ...adapter.MessagePublisher[dto.ItemEvent]) adapter.ItemPublisher {
    return &itemPublisher{publishers: publishers}
}

func (i *itemPublisher) Publish(ctx context.Context, eventType enums.ItemEventType, item entity.Item) error {
    logger.Debug(ctx, "Started", map[string]any{"type": eventType}, item)

    event := message.New(eventType.String(), dto.NewItemEvent(eventType, item))
    for _, publisher := range i.publishers {
        if err := publisher.Publish(ctx, event); err != nil {
            return errs.InternalServerError(err, "PUB-01500", "failed to publish "+eventType.String())
        }
    }

    logger.Debug(ctx, "Finished", map[string]any{"type": eventType}, item)
    return nil
}
```

## Adding a New Published Message — Checklist

1. Payload DTO + constructor in `internal/integration/publisher/dto/`.
2. Use case in `internal/application/usecase/`, adapter in `internal/integration/adapter/` embedding it.
3. Publisher in `internal/integration/publisher/` taking `adapter.MessagePublisher[YourDto]` ports.
4. A port getter per broker in `internal/infra/dependency/messaging/` (name through `NameResolver`, hooks passed).
5. The publisher getter in `internal/infra/dependency/integration/` passing the port getters.
6. BDD: replace the port with the in-memory fake in the bootstrap and assert on the destination (see the mock skill
   of your broker).

## Anti-Patterns

- Importing a broker library outside `pkg/<broker>/` (the broker client module, the cloud SDK types) — use the pkg types.
- Encoding the envelope (type, attributes) into the body — the body is the payload.
- Reading properties or building clients inside a publisher.
- One port interface per message type — the generic port is shared; only the payload type changes.
