#language: en
#utf-8

@all @messaging
Feature: Messaging ports, the rabbitmq block and sqs on the same port

  @messaging_ports
  Scenario Outline: --with <with> generates the envelope, the publisher port and the hooks once
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with <with> --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/message/message.go" should contain "type Message[T any] struct"
    And the file "out/internal/integration/message/message.go" should contain "Attributes map[string]string"
    And the file "out/internal/integration/adapter/message_publisher.go" should contain "type MessagePublisher[T any] interface"
    And the file "out/internal/integration/adapter/message_publisher.go" should contain "Publish(ctx context.Context, msg message.Message[T]) error"
    And the file "out/internal/integration/adapter/message_publisher.go" should contain "PublishBatch(ctx context.Context, msgs []message.Message[T]) error"
    And the file "out/internal/infra/dependency/messaging/hooks.go" should contain "func NameResolver(name string) string"
    And the file "out/internal/infra/dependency/messaging/hooks.go" should contain "func ContextToAttributes(ctx context.Context) map[string]string"
    And the file "out/internal/infra/dependency/messaging/hooks.go" should not contain "AttributesToContext"
    And the file "out/internal/integration/publisher/item_event.go" should contain "adapter.MessagePublisher[dto.ItemEvent]"
    And the file "out/.claude/skills/publishers.md" should exist
    And the file "out/.claude/skills/publishers.md" should contain "MessagePublisher"

    Examples:
      | with         |
      | sqs          |
      | rabbitmq     |
      | sqs,rabbitmq |

  @messaging_rabbitmq
  Scenario: --with rabbitmq publishes item events through the rabbitmq implementation of the port
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with rabbitmq --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.integrations.0" should be "rabbitmq"
    And the file "out/pkg/rabbitmq/connection.go" should exist
    And the path "out/pkg/rabbitmq/topology.go" should not exist
    And the file "out/pkg/rabbitmq/publisher.go" should contain "channel.ExchangeDeclare(exchange, amqp.ExchangeTopic, true, false, false, false, nil)"
    And the path "out/pkg/rabbitmq/consumer.go" should not exist
    And the file "out/internal/integration/publisher/rabbitmq.go" should contain "func NewRabbitmqPublisher[T any]"
    And the file "out/internal/infra/dependency/database/rabbitmq.go" should contain "func GetRabbitmq() rabbitmq.Connection"
    And the file "out/internal/infra/dependency/database/rabbitmq.go" should contain "lifecycle.GetRegistry().Register("
    And the file "out/internal/infra/dependency/messaging/rabbitmq_item_events.go" should contain "func GetRabbitmqItemEventsPublisher() adapter.MessagePublisher[dto.ItemEvent]"
    And the file "out/internal/infra/dependency/messaging/rabbitmq_item_events.go" should contain "func SetRabbitmqItemEventsPublisher(publisher adapter.MessagePublisher[dto.ItemEvent])"
    And the file "out/internal/infra/dependency/messaging/rabbitmq_item_events.go" should contain "NameResolver(properties.Properties().Messaging.ItemsEventsExchange)"
    And the file "out/internal/infra/dependency/integration/item_publisher.go" should contain "messaging.GetRabbitmqItemEventsPublisher()"
    And the file "out/internal/infra/dependency/integration/item_publisher.go" should not contain "GetSqsItemEventsPublisher"
    And the file "out/test/integration/mock/broker.go" should exist
    And the file "out/test/integration/features/items/items_messaging.feature" should contain "items.events"
    And the file "out/.env.example" should contain "RABBITMQ_URL=amqp://guest:guest@localhost:5672/"
    And the file "out/.env.example" should contain "ITEMS_EVENTS_EXCHANGE=items.events"
    And the file "out/.env.example" should not contain "ITEMS_COMMANDS_QUEUE"
    And the file "out/docker-compose.yml" should contain "rabbitmq:"
    And the file "out/go.mod" should contain "github.com/rabbitmq/amqp091-go"
    And the file "out/.claude/skills/pkg-rabbitmq.md" should exist
    And the file "out/.claude/skills/mock-broker.md" should exist
    And the path "out/internal/integration/entrypoint/consumer" should not exist
    And the path "out/internal/integration/adapter/message_consumer.go" should not exist

  @messaging_library_boundary
  Scenario: The broker library is imported only by pkg/rabbitmq
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --with rabbitmq --dir out -o json"
    Then the exit code should be 0
    And the file "out/pkg/rabbitmq/connection.go" should contain "github.com/rabbitmq/amqp091-go"
    And no file under "out/internal" should match "rabbitmq/amqp091-go"
    And no file under "out/cmd" should match "rabbitmq/amqp091-go"
    And no file under "out/test" should match "rabbitmq/amqp091-go"

  @messaging_consumer
  Scenario: --entrypoint api,worker --with rabbitmq generates the consumer port, controller and contract
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --with rabbitmq --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/adapter/message_consumer.go" should contain "type MessageConsumer[T any] interface"
    And the file "out/internal/integration/adapter/message_consumer.go" should contain "Start(ctx context.Context, handler func(ctx context.Context, msg message.Message[T]) error) error"
    And the file "out/internal/integration/adapter/message_consumer.go" should contain "Stop(ctx context.Context) error"
    And the file "out/internal/integration/adapter/message_consumer.go" should contain "Status() string"
    And the file "out/internal/integration/adapter/item_consumer.go" should contain "Create(ctx context.Context, msg message.Message[dto.CreateItem]) error"
    And the file "out/internal/integration/entrypoint/consumer/item.go" should contain "func NewItem(createItem appAdapter.CreateItemService) adapter.ItemConsumer"
    And the file "out/internal/integration/entrypoint/consumer/rabbitmq.go" should contain "func NewRabbitmqConsumer[T any]"
    And the file "out/pkg/rabbitmq/consumer.go" should exist
    And the file "out/internal/infra/dependency/messaging/item_commands.go" should contain "func GetItemCommandsConsumer() adapter.MessageConsumer[dto.CreateItem]"
    And the file "out/internal/infra/dependency/messaging/item_commands.go" should contain "func SetItemCommandsConsumer(consumer adapter.MessageConsumer[dto.CreateItem])"
    And the file "out/internal/infra/dependency/messaging/item_commands.go" should contain "NameResolver(properties.Properties().Messaging.ItemsCommandsQueue)"
    And the file "out/internal/infra/dependency/messaging/hooks.go" should contain "func AttributesToContext(ctx context.Context, attributes map[string]string) context.Context"
    And the file "out/pkg/errs/non_retryable_error.go" should contain "func NonRetryableError(err error) error"
    And the file "out/pkg/errs/non_retryable_error.go" should contain "func IsNonRetryable(err error) bool"
    And the file "out/test/unit/pkg/non_retryable_error_test.go" should exist
    And the file "out/test/integration/features/items/items_consumer.feature" should contain "items.commands.dlq"
    And the file "out/.env.example" should contain "ITEMS_COMMANDS_QUEUE=items.commands"
    And the file "out/.env.example" should contain "ITEMS_COMMANDS_PREFETCH=10"
    And the file "out/.env.example" should contain "ITEMS_COMMANDS_CONCURRENCY=1"
    And the file "out/.env.example" should contain "ITEMS_COMMANDS_MAX_RETRIES=3"
    And the file "out/.env.example" should contain "ITEMS_COMMANDS_RETRY_DELAY=5s"

  @messaging_worker_without_broker
  Scenario: The worker without a broker has jobs but no consumer
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --dir out -o json"
    Then the exit code should be 0
    And the path "out/internal/integration/entrypoint/consumer" should not exist
    And the path "out/internal/integration/message" should not exist
    And the path "out/internal/infra/dependency/messaging" should not exist
    And the path "out/test/integration/features/items/items_consumer.feature" should not exist
    And the file "out/go.mod" should not contain "github.com/rabbitmq/amqp091-go"

  @messaging_sqs_on_port
  Scenario: The sqs block publishes through the port and keeps its scenarios
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with sqs --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/publisher/sqs.go" should contain "func NewSqsPublisher[T any]"
    And the file "out/internal/infra/dependency/messaging/sqs_item_events.go" should contain "func GetSqsItemEventsPublisher() adapter.MessagePublisher[dto.ItemEvent]"
    And the file "out/internal/infra/dependency/messaging/sqs_item_events.go" should not contain "func SetSqsItemEventsPublisher"
    And the file "out/internal/infra/dependency/messaging/sqs_item_events.go" should contain "NameResolver(properties.Properties().Aws.ItemsQueueUrl)"
    And the file "out/internal/infra/dependency/integration/item_publisher.go" should contain "messaging.GetSqsItemEventsPublisher()"
    And the file "out/pkg/aws/sqs.go" should contain "SendMessageBatch"
    And the file "out/test/integration/features/items/items_events.feature" should contain "should have 1 messages published"
    And the path "out/pkg/rabbitmq" should not exist
    And the path "out/test/integration/mock/broker.go" should not exist
    And the file "out/go.mod" should not contain "github.com/rabbitmq/amqp091-go"

  @messaging_fan_out
  Scenario: With sqs and rabbitmq item events go to both brokers
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with sqs,rabbitmq --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/integration/item_publisher.go" should contain "messaging.GetSqsItemEventsPublisher()"
    And the file "out/internal/infra/dependency/integration/item_publisher.go" should contain "messaging.GetRabbitmqItemEventsPublisher()"
    And the file "out/test/integration/features/items/items_messaging.feature" should contain "sqs queue"

  @messaging_health_reports_worker
  Scenario: /health reports the run mode, consumers and jobs only with the worker
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --with rabbitmq --dir with -o json"
    And I run initializr with args "new go --name orders --module github.com/acme/orders --with rabbitmq --dir without -o json"
    Then the exit code should be 0
    And the file "with/internal/integration/entrypoint/dto/health.go" should contain "Mode"
    And the file "with/internal/integration/entrypoint/dto/health.go" should contain "Consumers"
    And the file "with/internal/integration/entrypoint/dto/health.go" should contain "Jobs"
    And the file "with/internal/integration/adapter/worker_status.go" should exist
    And the file "without/internal/integration/entrypoint/dto/health.go" should not contain "Consumers"
    And the path "without/internal/integration/adapter/worker_status.go" should not exist

  @messaging_scope_guard
  Scenario: Without a broker nothing of messaging is generated
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,redis,http-client --dir out -o json"
    Then the exit code should be 0
    And the path "out/internal/integration/message" should not exist
    And the path "out/internal/integration/publisher" should not exist
    And the path "out/internal/infra/dependency/messaging" should not exist
    And the path "out/.claude/skills/publishers.md" should not exist
    And the path "out/.claude/skills/mock-broker.md" should not exist
    And the file "out/.env.example" should not contain "RABBITMQ_URL"
    And the file "out/docker-compose.yml" should not contain "rabbitmq:"
