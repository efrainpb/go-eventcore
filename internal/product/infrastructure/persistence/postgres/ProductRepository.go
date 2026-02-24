package postgres

import (
	domains "github.com/efrainpb/go-eventcore/internal/product/domain"
	contracts "github.com/efrainpb/go-eventcore/internal/product/domain/contracts"
	"github.com/efrainpb/go-eventcore/packages/database"
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
)

type ProductPostgresRepository struct {
	log logcontract.Logger
	db  database.Database
}

func NewPostgresRepository(log logcontract.Logger, db database.Database) contracts.RepositoryContract {
	return &ProductPostgresRepository{
		log: log,
		db:  db,
	}
}

func (c *ProductPostgresRepository) Find(Id string) (domains.Product, error) {
	c.log.Info("Find product", "id", Id)
	return domains.Product{}, nil
}

func (c *ProductPostgresRepository) FindByChatId(chatId string) (domains.Product, error) {
	//TODO implement me
	panic("implement me")
}

func (c *ProductPostgresRepository) Save(product domains.Product) error {
	//TODO implement me
	panic("implement me")
}

func (c *ProductPostgresRepository) Update(product domains.Product) error {
	//TODO implement me
	panic("implement me")
}

func (c *ProductPostgresRepository) Delete(chatId string) error {
	//TODO implement me
	panic("implement me")
}
