package rabbitmq

import (
	"github.com/efrainpb/go-eventcore/packages/rabbitmq/contracts"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ConsumerConfig holds all configuration required to consume from a queue.
// Pass it to NewEventBus so all setup is done in one place.
type ConsumerConfig struct {
	QueueName     string
	RoutingKeys   []string
	MaxWorkers    int
	PrefetchCount int
}

type RabbitMQEventBus struct {
	client     *Client
	dispatcher *RoutingKeyDispatcher
}

// NewEventBus creates an EventBus and applies cfg to the client so callers
// only need to call Subscribe + Start; no separate setter calls required.
func NewEventBus(client *Client, cfg ConsumerConfig) *RabbitMQEventBus {
	client.SetQueueName(cfg.QueueName)
	client.SetRoutingKeys(cfg.RoutingKeys)
	if cfg.MaxWorkers > 0 {
		client.SetMaxWorkers(cfg.MaxWorkers)
	}
	if cfg.PrefetchCount > 0 {
		client.SetPrefetchCount(cfg.PrefetchCount)
	}
	bus := &RabbitMQEventBus{
		client:     client,
		dispatcher: NewDispatcher(),
	}
	client.SetEventBus(bus)
	return bus
}

// Publish publishes a message to the configured exchange with the given routing key.
func (bus *RabbitMQEventBus) Publish(routingKey string, body []byte) error {
	ch := bus.client.getChannel()
	if ch == nil {
		return amqp.ErrClosed
	}
	return ch.Publish(
		bus.client.exchangeName,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

// Subscribe registers a handler for a given routing key.
func (bus *RabbitMQEventBus) Subscribe(routingKey string, handler contracts.EventHandler) error {
	bus.dispatcher.Register(routingKey, handler)
	return nil
}

// Start begins consuming messages from the broker.
// Call once after all Subscribe registrations are complete.
func (bus *RabbitMQEventBus) Start() error {
	return bus.client.StartConsuming()
}

// OnMessage is called by the message consumer when a message is received.
func (bus *RabbitMQEventBus) OnMessage(delivery amqp.Delivery) error {
	return bus.dispatcher.Dispatch(delivery.RoutingKey, delivery.Body)
}
