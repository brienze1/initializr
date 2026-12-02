package database

import (
	"os"
	"sync"

	"github.com/acme/orders/internal/infra/dependency/lifecycle"
	"github.com/acme/orders/internal/infra/properties"
	"github.com/acme/orders/pkg/logger"
	"github.com/acme/orders/pkg/rabbitmq"
)

var rabbitmqOnce sync.Once
var rabbitmqInstance rabbitmq.Connection

func GetRabbitmq() rabbitmq.Connection {
	if rabbitmqInstance == nil {
		rabbitmqOnce.Do(func() {
			rabbitmqInstance = rabbitmq.NewConnection(platformBrokerUrl(), logger.LoggerWrapper())
			lifecycle.GetRegistry().Register("rabbitmq", rabbitmqInstance.Close)
		})
	}
	return rabbitmqInstance
}

func platformBrokerUrl() string {
	if url := os.Getenv("PLATFORM_BROKER_URL"); url != "" {
		return url
	}
	return properties.Properties().Rabbitmq.Url
}
