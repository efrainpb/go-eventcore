package contract

import (
	"github.com/efrainpb/go-eventcore/internal/user/domain"
	"github.com/google/uuid"
)

type UserContract interface {
	Find(id uuid.UUID) (domain.User, error)
	FindByEmail(email string) (domain.User, error)
	Save(user domain.User) error
	Update(user domain.User) error
	Delete(id uuid.UUID) error
}
