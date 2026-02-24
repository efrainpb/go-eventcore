package postgres

import (
	domain "github.com/efrainpb/go-eventcore/internal/user/domain"
	contract "github.com/efrainpb/go-eventcore/internal/user/domain/contract"
	"github.com/efrainpb/go-eventcore/packages/database"
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"

	"github.com/google/uuid"
)

type UserPostgresRepository struct {
	log logcontract.Logger
	db  database.Database
}

func NewPostgresRepository(log logcontract.Logger, db database.Database) contract.UserContract {
	return &UserPostgresRepository{
		log: log,
		db:  db,
	}
}

func (r *UserPostgresRepository) Find(id uuid.UUID) (domain.User, error) {
	r.log.Info("Find user", "id", id)
	return domain.User{}, nil
}

func (r *UserPostgresRepository) FindByEmail(email string) (domain.User, error) {
	//TODO implement me
	panic("implement me")
}

func (r *UserPostgresRepository) Save(user domain.User) error {
	//TODO implement me
	panic("implement me")
}

func (r *UserPostgresRepository) Update(user domain.User) error {
	//TODO implement me
	panic("implement me")
}

func (r *UserPostgresRepository) Delete(id uuid.UUID) error {
	//TODO implement me
	panic("implement me")
}
