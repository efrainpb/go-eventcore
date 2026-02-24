package app

import (
	"github.com/efrainpb/go-eventcore/bootstrap"
	"github.com/efrainpb/go-eventcore/constants"
	"github.com/efrainpb/go-eventcore/internal/product"
	"github.com/efrainpb/go-eventcore/internal/user"
	"github.com/efrainpb/go-eventcore/packages/api"
	"github.com/efrainpb/go-eventcore/packages/database"
	"github.com/efrainpb/go-eventcore/packages/rabbitmq"
	"os"
)

func Init() {

	logger := bootstrap.InitLogger()

	env := constants.Environment{
		Log: logger,
	}
	env.Load()

	app := api.NewRoutes(logger)

	db := database.Database{
		Log: logger,
	}
	db.InitGorm()

	// RabbitMQ — one client per consumer queue; routing keys must match all
	// subscriptions registered by the modules below.
	rabbitClient := rabbitmq.New(
		os.Getenv("RABBITMQ_URL"),
		os.Getenv("RABBITMQ_EXCHANGE"),
		logger,
	)
	eventBus := rabbitmq.NewEventBus(rabbitClient, rabbitmq.ConsumerConfig{
		QueueName:     "user.queue",
		RoutingKeys:   []string{"user.created"},
		MaxWorkers:    5,
		PrefetchCount: 10,
	})

	productModule := product.Module{
		App: app,
		Log: logger,
		Db:  db,
	}
	productModule.Init()

	userModule := user.Module{
		App:      app,
		Log:      logger,
		Db:       db,
		EventBus: eventBus,
	}
	userModule.Init()

	// Start consuming after all routing keys are subscribed.
	if err := eventBus.Start(); err != nil {
		logger.Error("Error starting event bus", "error", err)
	}

	err := app.Run()
	if err != nil {
		logger.Error("Error running server", "error", err)
	}
}
