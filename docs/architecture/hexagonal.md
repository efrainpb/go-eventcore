# Hexagonal Architecture — go-eventcore

Also known as **Ports & Adapters**, hexagonal architecture isolates business logic from external
concerns (HTTP, databases, message brokers). The domain only depends on abstractions (interfaces),
never on concrete implementations.

---

## Core Principle

```
         ┌──────────────────────────────────────────┐
         │                 Domain                    │
         │   Pure Go structs, interfaces, business   │
         │   rules. No imports from infrastructure.  │
         └──────────────────┬───────────────────────┘
                            │ depends on
         ┌──────────────────▼───────────────────────┐
         │              Application                  │
         │   Use cases / services. Orchestrates      │
         │   domain logic. Depends only on domain    │
         │   contracts (interfaces).                 │
         └──────────┬───────────────────┬────────────┘
                    │                   │
       ┌────────────▼──────┐  ┌─────────▼──────────┐
       │  Infrastructure   │  │   Infrastructure   │
       │  (HTTP Adapter)   │  │  (Event Adapter)   │
       │  Controllers      │  │  Event Handlers    │
       └───────────────────┘  └────────────────────┘
                    │                   │
       ┌────────────▼──────┐  ┌─────────▼──────────┐
       │  Infrastructure   │  │   Infrastructure   │
       │  (DB Adapter)     │  │  (Broker Adapter)  │
       │  Repositories     │  │  RabbitMQ / other  │
       └───────────────────┘  └────────────────────┘
```

The arrows point inward — infrastructure depends on application, application depends on domain.
The domain never depends on anything external.

---

## Layer Responsibilities

### Domain (`internal/{domain}/domain/`)

- **Models** — plain Go structs representing entities.
- **Contracts** — repository interfaces (e.g. `UserRepository`). The application layer calls these; the infrastructure layer implements them.
- **Enums** — domain-specific value types.

The domain has **zero external dependencies**. No GORM, no RabbitMQ, no HTTP.

### Application (`internal/{domain}/application/`)

- **Service interface** — defines use cases as methods.
- **Service implementation** — orchestrates domain logic, calls repository contracts.
- Depends only on domain contracts and the logger interface.

```go
type Service interface {
    Find(id uuid.UUID) (*domain.User, error)
    Create(name string, email string) (*domain.User, error)
}
```

### Infrastructure (`internal/{domain}/infrastructure/`)

Concrete adapters that implement the ports defined by the domain and application layers.

| Sub-package       | Adapter type       | Implements / uses                   |
|-------------------|--------------------|-------------------------------------|
| `controllers/`    | HTTP (driving)     | calls `Service` methods             |
| `events/`         | Broker (driving)   | calls `Service` methods             |
| `persistence/`    | Database (driven)  | implements domain `Repository` contract |

---

## Module

Each domain is packaged as a `Module` struct in `internal/{domain}/{domain}.module.go`.
`Init()` is the wiring function — it builds the dependency chain and registers routes/subscriptions.

```go
type Module struct {
    App      api.Routes
    Log      logcontract.Logger
    Db       database.Database
    EventBus rabbitmqcontracts.EventBus   // optional; nil if domain has no events
}

func (m Module) Init() {
    // Infrastructure (driven) → Application → Infrastructure (driving)
    repo     := postgres.NewPostgresRepository(m.Log, m.Db)
    service  := services.NewService(m.Log, repo)
    endpoint := controllers.MakeEndpoints(service)

    r := m.App.Group("/user")
    r.HandleFunc("/find/{id}", endpoint.Find).Methods("GET")

    if m.EventBus != nil {
        handlers := events.MakeEventHandlers(service)
        m.EventBus.Subscribe("user.created", handlers.UserCreated)
    }
}
```

---

## Composition Root

`internal/app.go` is the only place where concrete types are instantiated and wired together.
Everything else communicates through interfaces.

```go
func Init() {
    logger   := bootstrap.InitLogger()
    app      := api.NewRoutes(logger)
    db       := database.Database{Log: logger}
    rabbit   := rabbitmq.New(os.Getenv("RABBITMQ_URL"), ...)
    eventBus := rabbitmq.NewEventBus(rabbit, rabbitmq.ConsumerConfig{...})

    user.Module{App: app, Log: logger, Db: db, EventBus: eventBus}.Init()
    product.Module{App: app, Log: logger, Db: db}.Init()

    eventBus.Start()
    app.Run()
}
```

---

## Ports & Adapters in Practice

| Port (interface)               | Driving adapter          | Driven adapter              |
|--------------------------------|--------------------------|-----------------------------|
| `Service` (application)        | HTTP controller          | —                           |
| `Service` (application)        | Event handler            | —                           |
| `{Domain}Repository` (domain)  | —                        | Postgres repository         |
| `EventBus` (rabbitmq/contracts)| —                        | RabbitMQ implementation     |
| `Logger` (logger/contracts)    | —                        | Zap implementation          |

Swapping any adapter (e.g. replacing PostgreSQL with MongoDB, or RabbitMQ with Kafka)
requires only a new struct that satisfies the interface — no domain or application code changes.
