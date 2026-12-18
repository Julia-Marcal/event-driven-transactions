package rabbitmq

import "github.com/Julia-Marcal/event-driven-transactions/internal/events"

const (
	QueueName = "balance-service.transaction-created"
)

func DefaultConsumerConfig(amqpURL string) ConsumerConfig {
	return ConsumerConfig{
		AmqpURL:    amqpURL,
		Exchange:   events.Exchange,
		Kind:       events.ExchangeKind,
		QueueName:  QueueName,
		RoutingKey: events.TransactionCreatedRoutingKey,
	}
}
