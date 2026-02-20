package usecase

import (
	"practice-3/internal/repository"
	usersusecase "practice-3/internal/usecase/users"
	"practice-3/pkg/modules"
)

type UserUsecase interface {
	GetUsers() ([]modules.User, error)
	GetUserByID(id int) (*modules.User, error)
	CreateUser(payload modules.CreateUserRequest) (int, error)
	UpdateUser(id int, payload modules.UpdateUserRequest) error
	DeleteUser(id int) (int64, error)
}

type Usecases struct {
	Users UserUsecase
}

func NewUsecases(repos *repository.Repositories) *Usecases {
	return &Usecases{
		Users: usersusecase.NewUserUsecase(repos.UserRepository),
	}
}
