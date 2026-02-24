# go-eventcore

A production-ready Go template for building microservices with **hexagonal architecture** and **event-driven design**.

- Modular structure — each domain is self-contained
- Broker-agnostic event bus — ships with RabbitMQ, swappable via interface
- PostgreSQL + GORM for persistence
- Gorilla Mux for HTTP routing
- Zap for structured logging
- Hot reload via Air

---

## Architecture

```
                        ┌─────────────────────────────┐
                        │          Domain              │
                        │   Models · Contracts · Enums │
                        └────────────┬────────────────┘
                                     │
              ┌──────────────────────┼──────────────────────┐
              │                      │                      │
   ┌──────────▼────────┐  ┌──────────▼────────┐  ┌─────────▼──────────┐
   │   Application     │  │  Infrastructure   │  │  Infrastructure    │
   │  (Use Cases /     │  │   HTTP Controllers│  │  Event Handlers    │
   │   Services)       │  │   Persistence     │  │  (RabbitMQ, etc.)  │
   └───────────────────┘  └───────────────────┘  └────────────────────┘
```

Each module (`internal/{domain}/`) wires its own HTTP routes and event subscriptions inside `Init()`.
The composition root (`internal/app.go`) creates all dependencies and starts the server.

See [docs/architecture/hexagonal.md](docs/architecture/hexagonal.md) for a full walkthrough.

---

## Quick Start

**1. Clone**

```bash
git clone git@github.com:efrainpb/go-eventcore.git
cd go-eventcore
```

**2. Install dev dependencies**

```bash
go install github.com/cosmtrek/air@latest
```

**3. Configure environment**

```bash
cp .env.example .env
# Fill in DB_HOST, DB_USER, DB_PASSWORD, DB_NAME, RABBITMQ_URL, RABBITMQ_EXCHANGE
```

**4. Run migrations**

```bash
go run cmd/migrate/main.go up
```

Other migration commands:

```bash
go run cmd/migrate/main.go down     # roll back all
go run cmd/migrate/main.go version  # current version
```

**5. Start**

```bash
air          # with hot reload
# or
go run main.go
```

---

## Project Structure

```
go-eventcore/
├── main.go                        # entry point
├── internal/
│   ├── app.go                     # composition root
│   └── {domain}/
│       ├── {domain}.module.go     # wires routes + event subscriptions
│       ├── application/           # use cases / service interfaces
│       ├── domain/                # models, contracts, enums
│       └── infrastructure/
│           ├── controllers/       # HTTP handlers
│           ├── events/            # message broker handlers
│           └── persistence/       # repositories (postgres, etc.)
├── packages/
│   ├── api/                       # HTTP router (gorilla/mux)
│   ├── database/                  # GORM setup + migrations
│   ├── logger/                    # Zap logger + Logger interface
│   └── rabbitmq/                  # EventBus, Client, Dispatcher, Emitter
├── bootstrap/                     # logger + env initialization
├── constants/                     # environment variable loader
├── cmd/
│   └── migrate/                   # migration CLI
└── docs/
    └── architecture/
        ├── hexagonal.md
        └── event-driven.md
```

---

## Event-Driven Design

Events are treated like HTTP controllers: a **routing key** maps directly to a **use case**.

```
RabbitMQ broker
      │  routing key + payload
      ▼
  EventBus.OnMessage()
      │
      ▼
  Dispatcher.Dispatch()      ← resolves routing key → handler function
      │
      ▼
  {Domain}EventHandler       ← delegates to service / use case
```

Routing key convention: **`{domain}.{action_past_tense}`**
Examples: `user.created`, `order.completed`, `payment.failed`

The `EventBus` is defined as an interface (`packages/rabbitmq/contracts/eventBus.go`), making it easy to swap RabbitMQ for another broker (Kafka, NATS, SQS, etc.) without touching any domain or application code.

See [docs/architecture/event-driven.md](docs/architecture/event-driven.md) for full details.

---

## Adding a Module

See [docs/adding-a-module.md](docs/adding-a-module.md) for a step-by-step guide.

---

## Environment Variables

| Variable            | Description                                      | Example                              |
|---------------------|--------------------------------------------------|--------------------------------------|
| `ENV`               | Runtime environment                              | `development`                        |
| `PORT`              | HTTP server port                                 | `8080`                               |
| `DB_HOST`           | PostgreSQL host                                  | `localhost`                          |
| `DB_PORT`           | PostgreSQL port                                  | `5432`                               |
| `DB_USER`           | PostgreSQL user                                  | `postgres`                           |
| `DB_PASSWORD`       | PostgreSQL password                              | `secret`                             |
| `DB_NAME`           | PostgreSQL database name                         | `myapp`                              |
| `DB_SSL`            | SSL mode                                         | `disable`                            |
| `RABBITMQ_URL`      | AMQP connection string                           | `amqp://guest:guest@localhost:5672/` |
| `RABBITMQ_EXCHANGE` | Exchange name for all routing keys               | `go-eventcore`                       |

---

## Packages

| Package              | Responsibility                                                  |
|----------------------|-----------------------------------------------------------------|
| `packages/rabbitmq`  | AMQP client, EventBus, Dispatcher, Emitter — broker-agnostic via interface |
| `packages/api`       | HTTP router wrapper (gorilla/mux)                               |
| `packages/database`  | GORM setup, migration runner                                    |
| `packages/logger`    | Zap logger behind a `Logger` interface                          |

---

## Docs

- [Hexagonal Architecture](docs/architecture/hexagonal.md)
- [Event-Driven Architecture](docs/architecture/event-driven.md)
- [Adding a Module](docs/adding-a-module.md)
