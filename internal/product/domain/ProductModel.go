package product

import (
	enums "github.com/efrainpb/go-eventcore/internal/product/domain/enums"
	"github.com/google/uuid"
)

type Product struct {
	Id          uuid.UUID        `json:"id"`
	Status      enums.StatusEnum `json:"status"`
	IsPublished bool             `json:"is_published"`
	CreatedAt   string           `json:"created_at"`
	UpdatedAt   string           `json:"updated_at"`
}
