# Adding a Module — go-eventcore

This guide walks through creating a new domain module from scratch.
We'll use `order` as the example domain.

---

## 1. Create the directory structure

```
internal/order/
├── order.module.go
├── application/
│   └── OrderService.go
├── domain/
│   ├── OrderModel.go
│   ├── contracts/
│   │   └── OrderRepositoryContract.go
│   └── enums/
│       └── OrderStatusEnum.go
└── infrastructure/
    ├── controllers/
    │   └── OrderEndpoint.go
    ├── events/
    │   └── OrderEventHandler.go        ← only if the domain consumes events
    └── persistence/
        └── postgres/
            └── OrderRepository.go
```

---

## 2. Define the domain

**`internal/order/domain/OrderModel.go`**
```go
package domain

import "github.com/google/uuid"

type Order struct {
    Id     uuid.UUID
    UserId uuid.UUID
    Total  float64
    Status string
}
```

**`internal/order/domain/contracts/OrderRepositoryContract.go`**
```go
package contracts

import (
    domain "github.com/efrainpb/go-eventcore/internal/order/domain"
    "github.com/google/uuid"
)

type OrderRepository interface {
    Find(id uuid.UUID) (*domain.Order, error)
    Save(order *domain.Order) error
}
```

---

## 3. Define the application (use cases)

**`internal/order/application/OrderService.go`**
```go
package application

import (
    "encoding/json"
    domain "github.com/efrainpb/go-eventcore/internal/order/domain"
    contracts "github.com/efrainpb/go-eventcore/internal/order/domain/contracts"
    logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
    "github.com/google/uuid"
)

type Service interface {
    Find(id uuid.UUID) (*domain.Order, error)
    OrderCreated(payload []byte) error
}

type service struct {
    log        logcontract.Logger
    repository contracts.OrderRepository
}

func NewService(log logcontract.Logger, repo contracts.OrderRepository) Service {
    return &service{log: log, repository: repo}
}

func (s *service) Find(id uuid.UUID) (*domain.Order, error) {
    return s.repository.Find(id)
}

// OrderCreated handles the "order.created" event.
type OrderCreatedPayload struct {
    Id     uuid.UUID `json:"id"`
    UserId uuid.UUID `json:"user_id"`
    Total  float64   `json:"total"`
}

func (s *service) OrderCreated(payload []byte) error {
    var p OrderCreatedPayload
    if err := json.Unmarshal(payload, &p); err != nil {
        s.log.Error("OrderCreated: failed to unmarshal", err)
        return err
    }
    return s.repository.Save(&domain.Order{
        Id:     p.Id,
        UserId: p.UserId,
        Total:  p.Total,
    })
}
```

---

## 4. Implement the repository

**`internal/order/infrastructure/persistence/postgres/OrderRepository.go`**
```go
package postgres

import (
    domain "github.com/efrainpb/go-eventcore/internal/order/domain"
    contracts "github.com/efrainpb/go-eventcore/internal/order/domain/contracts"
    "github.com/efrainpb/go-eventcore/packages/database"
    logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
    "github.com/google/uuid"
)

type postgresRepository struct {
    log logcontract.Logger
    db  database.Database
}

func NewPostgresRepository(log logcontract.Logger, db database.Database) contracts.OrderRepository {
    return &postgresRepository{log: log, db: db}
}

func (r *postgresRepository) Find(id uuid.UUID) (*domain.Order, error) {
    var order domain.Order
    result := r.db.Db.First(&order, "id = ?", id)
    return &order, result.Error
}

func (r *postgresRepository) Save(order *domain.Order) error {
    return r.db.Db.Save(order).Error
}
```

---

## 5. Add the HTTP controller

**`internal/order/infrastructure/controllers/OrderEndpoint.go`**
```go
package controllers

import (
    services "github.com/efrainpb/go-eventcore/internal/order/application"
    "github.com/efrainpb/go-eventcore/packages/api/models"
    "encoding/json"
    "net/http"

    "github.com/google/uuid"
    "github.com/gorilla/mux"
)

type endpoints struct{ service services.Service }

type Endpoints struct {
    Find http.HandlerFunc
}

func MakeEndpoints(s services.Service) Endpoints {
    e := &endpoints{service: s}
    return Endpoints{Find: e.find}
}

func (e *endpoints) find(w http.ResponseWriter, r *http.Request) {
    id, err := uuid.Parse(mux.Vars(r)["id"])
    if err != nil {
        json.NewEncoder(w).Encode(models.ErrorResponse("invalid id"))
        return
    }
    order, err := e.service.Find(id)
    if err != nil {
        json.NewEncoder(w).Encode(models.ErrorResponse(err.Error()))
        return
    }
    json.NewEncoder(w).Encode(models.SuccessResponse(order))
}
```

---

## 6. Add the event handler (optional)

Only needed if this domain consumes events from the broker.

**`internal/order/infrastructure/events/OrderEventHandler.go`**
```go
package events

import (
    services "github.com/efrainpb/go-eventcore/internal/order/application"
    rabbitmqcontracts "github.com/efrainpb/go-eventcore/packages/rabbitmq/contracts"
)

type EventHandlers struct {
    OrderCreated rabbitmqcontracts.EventHandler
}

func MakeEventHandlers(s services.Service) EventHandlers {
    return EventHandlers{
        OrderCreated: func(payload []byte) error {
            return s.OrderCreated(payload)
        },
    }
}
```

---

## 7. Wire everything in the module

**`internal/order/order.module.go`**
```go
package order

import (
    services "github.com/efrainpb/go-eventcore/internal/order/application"
    "github.com/efrainpb/go-eventcore/internal/order/infrastructure/controllers"
    "github.com/efrainpb/go-eventcore/internal/order/infrastructure/events"
    "github.com/efrainpb/go-eventcore/internal/order/infrastructure/persistence/postgres"
    "github.com/efrainpb/go-eventcore/packages/api"
    "github.com/efrainpb/go-eventcore/packages/database"
    logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
    rabbitmqcontracts "github.com/efrainpb/go-eventcore/packages/rabbitmq/contracts"
)

type Module struct {
    App      api.Routes
    Log      logcontract.Logger
    Db       database.Database
    EventBus rabbitmqcontracts.EventBus
}

func (m Module) Init() {
    repo    := postgres.NewPostgresRepository(m.Log, m.Db)
    service := services.NewService(m.Log, repo)

    // HTTP routes
    endpoint := controllers.MakeEndpoints(service)
    r := m.App.Group("/order")
    r.HandleFunc("/find/{id}", endpoint.Find).Methods("GET")

    // Event subscriptions
    if m.EventBus != nil {
        handlers := events.MakeEventHandlers(service)
        m.EventBus.Subscribe("order.created", handlers.OrderCreated)
    }
}
```

---

## 8. Register in the composition root

**`internal/app.go`** — two changes:

**a) Add the routing key to `ConsumerConfig.RoutingKeys`:**
```go
eventBus := rabbitmq.NewEventBus(rabbitClient, rabbitmq.ConsumerConfig{
    QueueName:     "user.queue",
    RoutingKeys:   []string{
        "user.created",
        "order.created",  // add this
    },
    MaxWorkers:    5,
    PrefetchCount: 10,
})
```

**b) Instantiate and init the module:**
```go
order.Module{
    App:      app,
    Log:      logger,
    Db:       db,
    EventBus: eventBus,
}.Init()
```

---

## 9. Add a migration

Create SQL files in `packages/database/migrations/sql/`:

```sql
-- 000003_create_orders.up.sql
CREATE TABLE orders (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    total NUMERIC(10, 2) NOT NULL DEFAULT 0,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT NOW()
);

-- 000003_create_orders.down.sql
DROP TABLE IF EXISTS orders;
```

Run:
```bash
go run cmd/migrate/main.go up
```

---

## Checklist

- [ ] `domain/` — model + repository contract
- [ ] `application/` — service interface + implementation
- [ ] `infrastructure/persistence/` — repository implementation
- [ ] `infrastructure/controllers/` — HTTP handlers
- [ ] `infrastructure/events/` — event handlers (if needed)
- [ ] `{domain}.module.go` — wires everything, registers routes + subscriptions
- [ ] `internal/app.go` — add module init + routing keys to `ConsumerConfig`
- [ ] `packages/database/migrations/sql/` — migration files
