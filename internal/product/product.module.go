package product

import (
	services "github.com/efrainpb/go-eventcore/internal/product/application"
	"github.com/efrainpb/go-eventcore/internal/product/infrastructure/controllers"
	"github.com/efrainpb/go-eventcore/internal/product/infrastructure/persistence/postgres"
	"github.com/efrainpb/go-eventcore/packages/api"
	"github.com/efrainpb/go-eventcore/packages/database"
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
)

type Module struct {
	App api.Routes
	Log logcontract.Logger
	Db  database.Database
}

func (m Module) Init() {

	productRepository := postgres.NewPostgresRepository(m.Log, m.Db)
	productService := services.NewService(m.Log, productRepository)
	productEndpoints := controllers.MakeEndpoints(productService)

	r := m.App.Group("/product")
	r.HandleFunc("/find/{id}", productEndpoints.Find).Methods("GET")
}
