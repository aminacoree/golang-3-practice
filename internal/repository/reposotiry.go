package repository

import (
	"practice-3/internal/repository/_postgres"
	userpostgres "practice-3/internal/repository/_postgres/users"
	"practice-3/pkg/modules"
)

type UserRepository interface {
	GetUsers() ([]modules.User, error)
	GetUserByID(id int) (*modules.User, error)
	CreateUser(user modules.CreateUserRequest) (int, error)
	UpdateUser(id int, user modules.UpdateUserRequest) error
	DeleteUser(id int) (int64, error)
}

type Repositories struct {
	UserRepository
}

func NewRepositories(db *_postgres.Dialect) *Repositories {
	return &Repositories{
		UserRepository: userpostgres.NewUserRepository(db),
	}
}
