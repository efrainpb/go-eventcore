package product

import domain "github.com/efrainpb/go-eventcore/internal/product/domain"

type RepositoryContract interface {
	Find(Id string) (domain.Product, error)
	FindByChatId(chatId string) (domain.Product, error)
	Save(product domain.Product) error
	Update(product domain.Product) error
	Delete(chatId string) error
}
