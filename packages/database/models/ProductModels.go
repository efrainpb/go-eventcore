package database

import (
	enums "github.com/efrainpb/go-eventcore/internal/product/domain/enums"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"gorm.io/gorm"
)

type ProductModel struct {
	Id          uuid.UUID         `json:"id" gorm:"primaryKey;type:uuid"`
	Status      enums.StatusEnum  `json:"status" gorm:"type:product_status;default:DRAFT"`
	IsPublished bool              `json:"is_published"`
	CreatedAt   *pgtype.Timestamp `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   *pgtype.Timestamp `json:"updated_at" gorm:"autoUpdateTime"`
}

func (c ProductModel) TableName() string {
	return "products"
}

type UserModel struct {
	Id        uuid.UUID         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name      string            `json:"name" gorm:"not null"`
	Email     string            `json:"email" gorm:"uniqueIndex;not null"`
	CreatedAt pgtype.Timestamp  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt *pgtype.Timestamp `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt    `json:"deleted_at"`
}

func (u UserModel) TableName() string {
	return "users"
}
