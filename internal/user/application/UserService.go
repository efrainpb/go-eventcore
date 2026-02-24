package user

import (
	"encoding/json"

	domain "github.com/efrainpb/go-eventcore/internal/user/domain"
	contract "github.com/efrainpb/go-eventcore/internal/user/domain/contract"
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"

	"github.com/google/uuid"
)

// UserCreatedPayload is the expected JSON body for the "user.created" event.
type UserCreatedPayload struct {
	Id    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Email string    `json:"email"`
}

type (
	Service interface {
		Find(id uuid.UUID) (domain.User, error)
		// UserCreated handles the "user.created" routing-key event.
		UserCreated(payload []byte) error
	}

	service struct {
		log        logcontract.Logger
		repository contract.UserContract
	}
)

func NewService(log logcontract.Logger, repository contract.UserContract) Service {
	return &service{
		log:        log,
		repository: repository,
	}
}

func (s *service) Find(id uuid.UUID) (domain.User, error) {
	user, err := s.repository.Find(id)
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (s *service) UserCreated(payload []byte) error {
	var event UserCreatedPayload
	if err := json.Unmarshal(payload, &event); err != nil {
		s.log.Error("UserCreated: failed to unmarshal payload", err)
		return err
	}

	return s.repository.Save(domain.User{
		Id:    event.Id,
		Name:  event.Name,
		Email: event.Email,
	})
}
