package product

import (
	domain "github.com/efrainpb/go-eventcore/internal/product/domain"
	contracts "github.com/efrainpb/go-eventcore/internal/product/domain/contracts"
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
)

type (
	Service interface {
		Find(Id string) (domain.Product, error)
	}

	service struct {
		log        logcontract.Logger
		repository contracts.RepositoryContract
	}
)

func NewService(log logcontract.Logger, repository contracts.RepositoryContract) Service {
	return &service{
		log:        log,
		repository: repository,
	}
}

func (s *service) Find(Id string) (domain.Product, error) {
	ProductModel, err := s.repository.Find(Id)
	if err != nil {
		return domain.Product{}, err
	}
	return ProductModel, nil
}
