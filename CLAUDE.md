# CLAUDE.md — go-eventcore

Public Go template for microservices with hexagonal architecture and event-driven design.
Broker-agnostic: ships with RabbitMQ, swappable via the `EventBus` interface.

## Project structure

```
internal/{domain}/
  application/        ← use cases / service interface
  domain/             ← models, contracts, enums
  infrastructure/
    controllers/      ← HTTP handlers
    events/           ← message broker event handlers
    persistence/      ← repositories (postgres)
  {domain}.module.go  ← wires HTTP routes + event subscriptions

packages/
  rabbitmq/           ← EventBus, Dispatcher, Client, Emitter (RabbitMQ impl)
  api/                ← HTTP router (gorilla/mux)
  database/           ← GORM setup + migration runner
  logger/             ← Zap logger behind a Logger interface

internal/app.go       ← composition root: creates all deps, starts HTTP + EventBus
```

## EventBus interface

The `EventBus` contract lives at `packages/rabbitmq/contracts/eventBus.go`:

```go
type EventBus interface {
    Publish(routingKey string, body []byte) error
    Subscribe(routingKey string, handler EventHandler) error
    Start() error
}
```

All domain code depends only on this interface — never on the RabbitMQ implementation directly.
To swap brokers, implement `EventBus` and update `internal/app.go`.

## Routing key convention

`{domain}.{action_past_tense}` — e.g. `user.created`, `order.shipped`, `payment.failed`

Each module registers its event handlers inside `Init()`, same pattern as HTTP routes.

## Adding a new module

1. Create `internal/{domain}/` with the sub-packages above.
2. Define the `Module` struct — fields: `App api.Routes`, `Log logcontract.Logger`, `Db database.Database`, optionally `EventBus rabbitmqcontracts.EventBus`.
3. In `Init()`:
   - Instantiate repository → service → endpoints
   - Register HTTP routes via `m.App.Group("/{domain}")`
   - If event-driven: `m.EventBus.Subscribe("routing.key", handler)`
4. In `internal/app.go`:
   - Instantiate the module and call `Init()`
   - Add routing keys to `ConsumerConfig.RoutingKeys`

See [docs/adding-a-module.md](docs/adding-a-module.md) for a full walkthrough.

## Migrations

SQL files live in `packages/database/migrations/sql/`.
Naming: `{version}_{description}.up.sql` / `{version}_{description}.down.sql`

Run: `go run cmd/migrate/main.go up`

## Environment variables

| Variable            | Description                             |
|---------------------|-----------------------------------------|
| `ENV`               | Runtime environment                     |
| `PORT`              | HTTP server port                        |
| `DB_HOST`           | PostgreSQL host                         |
| `DB_PORT`           | PostgreSQL port                         |
| `DB_USER`           | PostgreSQL user                         |
| `DB_PASSWORD`       | PostgreSQL password                     |
| `DB_NAME`           | Database name                           |
| `DB_SSL`            | SSL mode (`disable` / `require`)        |
| `RABBITMQ_URL`      | AMQP connection string                  |
| `RABBITMQ_EXCHANGE` | Exchange name for all routing keys      |
