package rabbitmq

import (
	"github.com/efrainpb/go-eventcore/packages/rabbitmq/contracts"
	"sync"
)

type RoutingKeyDispatcher struct {
	handlers map[string]contracts.EventHandler
	mu       sync.RWMutex
}

func NewDispatcher() *RoutingKeyDispatcher {
	return &RoutingKeyDispatcher{
		handlers: make(map[string]contracts.EventHandler),
	}
}

func (d *RoutingKeyDispatcher) Register(routingKey string, handler contracts.EventHandler) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.handlers[routingKey] = handler
}

func (d *RoutingKeyDispatcher) Dispatch(routingKey string, event []byte) error {
	d.mu.RLock()
	handler, ok := d.handlers[routingKey]
	d.mu.RUnlock()
	if !ok {
		return nil // O puedes retornar un error si prefieres
	}
	return handler(event)
}
