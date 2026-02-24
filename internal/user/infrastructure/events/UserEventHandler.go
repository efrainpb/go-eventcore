package events

import (
	services "github.com/efrainpb/go-eventcore/internal/user/application"
	rabbitmqcontracts "github.com/efrainpb/go-eventcore/packages/rabbitmq/contracts"
)

type EventHandlers struct {
	UserCreated rabbitmqcontracts.EventHandler
}

func MakeEventHandlers(s services.Service) EventHandlers {
	return EventHandlers{
		UserCreated: makeUserCreatedHandler(s),
	}
}

func makeUserCreatedHandler(s services.Service) rabbitmqcontracts.EventHandler {
	return func(payload []byte) error {
		return s.UserCreated(payload)
	}
}
