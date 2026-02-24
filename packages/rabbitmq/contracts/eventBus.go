package contracts

type EventHandler func(event []byte) error

type EventBus interface {
	Publish(routingKey string, body []byte) error
	Subscribe(routingKey string, handler EventHandler) error
	// Start begins consuming messages from the broker. Call after all
	// Subscribe registrations are complete.
	Start() error
}
