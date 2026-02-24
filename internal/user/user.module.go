package user

import (
	services "github.com/efrainpb/go-eventcore/internal/user/application"
	"github.com/efrainpb/go-eventcore/internal/user/infrastructure/controllers"
	"github.com/efrainpb/go-eventcore/internal/user/infrastructure/events"
	"github.com/efrainpb/go-eventcore/internal/user/infrastructure/persistence/postgres"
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
	userRepository := postgres.NewPostgresRepository(m.Log, m.Db)
	userService := services.NewService(m.Log, userRepository)

	// HTTP routes
	userEndpoints := controllers.MakeEndpoints(userService)
	r := m.App.Group("/user")
	r.HandleFunc("/find/{id}", userEndpoints.Find).Methods("GET")

	// Event routes — routing key acts as the controller entry point
	if m.EventBus != nil {
		userEventHandlers := events.MakeEventHandlers(userService)
		m.EventBus.Subscribe("user.created", userEventHandlers.UserCreated)
	}
}
