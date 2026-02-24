# Event-Driven Architecture — go-eventcore

Events are treated exactly like HTTP controllers: a **routing key** maps to a **use case** inside a module.
No framework magic — just a dispatcher that resolves routing keys to handler functions.

---

## Broker-Agnostic Design

The event bus is defined as an interface in `packages/rabbitmq/contracts/eventBus.go`:

```go
type EventHandler func(event []byte) error

type EventBus interface {
    Publish(routingKey string, body []byte) error
    Subscribe(routingKey string, handler EventHandler) error
    Start() error
}
```

All domain and application code depends only on this interface. The RabbitMQ implementation
(`packages/rabbitmq/rabbitmqEventBus.go`) is injected at the composition root (`internal/app.go`).

To replace RabbitMQ with another broker (Kafka, NATS, SQS, etc.):
1. Create a new struct that implements `EventBus`.
2. Update `internal/app.go` to instantiate your new broker.
3. No domain, application, or infrastructure event handler code changes required.

---

## Infrastructure (RabbitMQ defaults)

| Setting         | Value                                                          |
|-----------------|----------------------------------------------------------------|
| Exchange type   | `topic`                                                        |
| Exchange name   | env: `RABBITMQ_EXCHANGE`                                       |
| Broker URL      | env: `RABBITMQ_URL`                                            |
| Queue           | configured per app in `ConsumerConfig.QueueName`               |
| Protocol        | AMQP 0-9-1                                                     |
| Workers         | configurable via `ConsumerConfig.MaxWorkers` (default: 5)      |
| Prefetch count  | configurable via `ConsumerConfig.PrefetchCount` (default: 10)  |
| Acknowledgement | manual — Ack on success, Nack + requeue on error               |

Routing key convention: **`{domain}.{action_past_tense}`**
Examples: `user.created`, `order.shipped`, `payment.failed`

---

## Architecture Overview

```
RabbitMQ broker
      │
      │  amqp.Delivery (RoutingKey + Body)
      ▼
  Client (rabbitConnection.go)        ← reconnect loop / worker pool / prefetch
      │
      ▼
  RabbitMQEventBus.OnMessage()        ← receives every delivery
      │
      ▼
  RoutingKeyDispatcher.Dispatch()     ← resolves routing key → handler function
      │
      ├── "user.created"   ──▶  UserEventHandler.UserCreated()
      │                               │
      │                               ▼
      │                       UserService.UserCreated()
      │                               │
      │                               ▼
      │                       UserRepository.Save()
      │
      └── "order.shipped"  ──▶  (your handler here)
```

Publishing is symmetric:

```
Service (any domain)
      │
      ▼
  EventBus.Publish("routing.key", payload)
      │
      ▼
  RabbitMQ broker  ──▶  other services / queues
```

---

## Consumed Events

All listeners bind to `RABBITMQ_EXCHANGE` via the queue defined in `ConsumerConfig.QueueName`.

| Routing Key    | Handler                        | Use Case                  | Action                        |
|----------------|--------------------------------|---------------------------|-------------------------------|
| `user.created` | `UserEventHandler.UserCreated` | `UserService.UserCreated` | Persists a new user to the DB |

---

## Emitted Events

No events are emitted by the built-in modules. The `Emitter` and `EventBus.Publish` are both
available — see [How to emit an event](#how-to-emit-an-event) below.

---

## Consumed Events — Payload Detail

### `user.created`

**Handler:** `internal/user/infrastructure/events/UserEventHandler.go`
**Use case:** `internal/user/application/UserService.go → UserCreated()`
**Action:** Unmarshals the payload and persists a new `User` record via `repository.Save`.

```json
{
  "id":    "uuid",
  "name":  "string",
  "email": "string"
}
```

---

## How to add a consumed event

### Step 1 — Add the use case to the service

In `internal/{domain}/application/{Domain}Service.go`:

```go
// Payload struct — defines the expected JSON body
type UserUpdatedPayload struct {
    Id    uuid.UUID `json:"id"`
    Email string    `json:"email"`
}

// Add to the Service interface
UserUpdated(payload []byte) error

// Implement it
func (s *service) UserUpdated(payload []byte) error {
    var p UserUpdatedPayload
    if err := json.Unmarshal(payload, &p); err != nil {
        s.log.Error("UserUpdated: failed to unmarshal", err)
        return err
    }
    return s.repository.Update(p.Id, p.Email)
}
```

### Step 2 — Add the event handler

In `internal/{domain}/infrastructure/events/{Domain}EventHandler.go`:

```go
type EventHandlers struct {
    UserCreated rabbitmqcontracts.EventHandler
    UserUpdated rabbitmqcontracts.EventHandler  // new
}

func MakeEventHandlers(s services.Service) EventHandlers {
    return EventHandlers{
        UserCreated: func(payload []byte) error { return s.UserCreated(payload) },
        UserUpdated: func(payload []byte) error { return s.UserUpdated(payload) },  // new
    }
}
```

### Step 3 — Subscribe in the module

In `internal/{domain}/{domain}.module.go`:

```go
m.EventBus.Subscribe("user.updated", userEventHandlers.UserUpdated)
```

### Step 4 — Add the routing key to ConsumerConfig

In `internal/app.go`:

```go
eventBus := rabbitmq.NewEventBus(rabbitClient, rabbitmq.ConsumerConfig{
    QueueName:   "user.queue",
    RoutingKeys: []string{
        "user.created",
        "user.updated",  // add this
    },
    MaxWorkers:    5,
    PrefetchCount: 10,
})
```

> Every routing key you `Subscribe` to must also appear in `RoutingKeys`.
> `RoutingKeys` controls which keys are bound to the queue at the broker level.

---

## How to emit an event

**Fire-and-forget** (does not wait for broker ACK):

```go
payload, _ := json.Marshal(UserCreatedPayload{
    Id:    user.Id,
    Email: user.Email,
})
if err := m.EventBus.Publish("user.created", payload); err != nil {
    s.log.Error("failed to publish user.created", err)
}
```

**Confirmed delivery** (blocks until broker ACKs):

```go
emitter := rabbitmq.NewEmitter(
    os.Getenv("RABBITMQ_URL"),
    os.Getenv("RABBITMQ_EXCHANGE"),
    logger,
)
emitter.Push(payload, "user.created")
```

---

## Key files reference

| File                                                          | Role                                                            |
|---------------------------------------------------------------|-----------------------------------------------------------------|
| `packages/rabbitmq/contracts/eventBus.go`                     | `EventBus` interface — broker-agnostic contract                 |
| `packages/rabbitmq/rabbitmqEventBus.go`                       | RabbitMQ implementation of `EventBus`                           |
| `packages/rabbitmq/dispatcher.go`                             | Maps routing keys → `EventHandler` functions                    |
| `packages/rabbitmq/rabbitConnection.go`                       | AMQP connection, reconnect loop, worker pool                    |
| `packages/rabbitmq/emitter.go`                                | Confirmed-publish (blocks until broker ACK)                     |
| `internal/user/infrastructure/events/UserEventHandler.go`     | Event handlers for the `user` domain                            |
| `internal/user/application/UserService.go`                    | Use cases including event-driven ones                           |
| `internal/user/user.module.go`                                | Wires HTTP routes and event subscriptions                       |
| `internal/app.go`                                             | Creates `Client` + `EventBus`, passes to modules, calls `Start()` |

---

## Environment variables

| Variable            | Description                              | Example                              |
|---------------------|------------------------------------------|--------------------------------------|
| `RABBITMQ_URL`      | Full AMQP connection string              | `amqp://guest:guest@localhost:5672/` |
| `RABBITMQ_EXCHANGE` | Exchange name used for all routing keys  | `go-eventcore`                       |
