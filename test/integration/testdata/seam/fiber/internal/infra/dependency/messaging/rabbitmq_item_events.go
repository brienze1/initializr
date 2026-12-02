package messaging

import (
	"sync"

	"github.com/acme/orders/internal/infra/dependency/database"
	"github.com/acme/orders/internal/infra/properties"
	"github.com/acme/orders/internal/integration/adapter"
	"github.com/acme/orders/internal/integration/publisher"
	"github.com/acme/orders/internal/integration/publisher/dto"
	"github.com/acme/orders/pkg/rabbitmq"
)

var rabbitmqItemEventsPublisherOnce sync.Once
var rabbitmqItemEventsPublisherInstance adapter.MessagePublisher[dto.ItemEvent]

func GetRabbitmqItemEventsPublisher() adapter.MessagePublisher[dto.ItemEvent] {
	if rabbitmqItemEventsPublisherInstance == nil {
		rabbitmqItemEventsPublisherOnce.Do(func() {
			destination := platformDestination(properties.Properties().Messaging.ItemsEventsExchange)
			rabbitmqItemEventsPublisherInstance = publisher.NewRabbitmqPublisher[dto.ItemEvent](rabbitmq.NewPublisher(database.GetRabbitmq()), destination, ContextToAttributes)
		})
	}
	return rabbitmqItemEventsPublisherInstance
}

func SetRabbitmqItemEventsPublisher(publisher adapter.MessagePublisher[dto.ItemEvent]) {
	rabbitmqItemEventsPublisherOnce.Do(func() {})
	rabbitmqItemEventsPublisherInstance = publisher
}

func platformDestination(name string) string {
	return "platform." + NameResolver(name)
}
