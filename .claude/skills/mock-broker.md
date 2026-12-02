---
name: Mock - Broker (In-Memory Messaging)
description: Use when creating or referencing the in-memory broker for BDD tests, publishing messages in a scenario, asserting on published or dead-lettered messages, or simulating broker and consumer failures.
version: 1.0.0
---

# Mock: Broker (In-Memory)

Replaces the broker **ports** — `adapter.MessagePublisher[T]` and `adapter.MessageConsumer[T]` — with an in-memory
broker that honours the same result contract as the real implementation. No container, no network.

**Location:** `test/integration/mock/broker.go`

---

## API

```go
func NewBroker() *Broker                                        // singleton
func NewBrokerPublisher[T any](broker *Broker, name string, contextToAttributes func(ctx context.Context) map[string]string) adapter.MessagePublisher[T]
func NewBrokerConsumer[T any](broker *Broker, name string, maxRetries int, attributesToContext func(ctx context.Context, attributes map[string]string) context.Context) adapter.MessageConsumer[T] // with the worker

func (b *Broker) Publish(name string, messages ...BrokerMessage) error // raw publish (bypasses the port)
func (b *Broker) Received(name string) []BrokerMessage                // waits until deliveries settle
func (b *Broker) Fail()                                               // broker unavailable
func (b *Broker) FailConsumer(name string, times int)                 // next N deliveries fail (retry)
func (b *Broker) Disconnect(name string)                              // consumer reports reconnecting
func (b *Broker) Reset()
```

- Destinations are plain names (`items.events`, `items.commands`); dead letters go to `<name>.dlq`.
- A publish to a destination with a consumer delivers on a goroutine; retries happen immediately (no `RETRY_DELAY`).
  `Received` waits for pending deliveries, so steps can assert right after publishing.
- `BrokerMessage.Deliveries` counts deliveries of a consumed message (1 + retries).

## Wiring (bootstrap)

```go
messaging.SetRabbitmqItemEventsPublisher(mock.NewBrokerPublisher[dto.ItemEvent](test.broker,
    messaging.NameResolver(properties.Properties().Messaging.ItemsEventsExchange), messaging.ContextToAttributes))
messaging.SetItemCommandsConsumer(mock.NewBrokerConsumer[entrypointDto.CreateItem](test.broker,
    messaging.NameResolver(properties.Properties().Messaging.ItemsCommandsQueue),
    properties.Properties().Messaging.ItemsCommands.MaxRetries, messaging.AttributesToContext))
```

The fakes receive the same hooks as the real ports. `before()` calls `test.broker.Reset()`.

## Steps

| Step | Purpose |
|---|---|
| `the broker is unavailable` | every publish fails |
| `a message of type "T" is published to "D" with the following payload` | raw publish (docstring body, may be invalid JSON) |
| `the following messages are published to "D"` | table `type \| payload`, published with `PublishBatch` through the port |
| `the consumer of "D" fails N times` | the next N deliveries fail before the handler runs |
| `the consumer of "D" loses its connection` | consumer status `reconnecting` until reset |
| `the broker destination "D" should have received N messages` | count |
| `the broker destination "D" should have received the N message of type "T"` | type of the Nth message |
| `the broker destination "D" should have received the N message with "path" field equal to "V"` | JSON body field |
| `the broker destination "D" should have delivered the N message K times` | deliveries (1 + retries) |

Follow `mock-generic.md`: one instance, reset state not instances, thread-safe.
