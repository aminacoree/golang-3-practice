package users

import (
	"practice-3/internal/repository"
	"practice-3/pkg/modules"
)

type Usecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(repo repository.UserRepository) *Usecase {
	return &Usecase{repo: repo}
}

func (u *Usecase) GetUsers() ([]modules.User, error) {
	return u.repo.GetUsers()
}

func (u *Usecase) GetUserByID(id int) (*modules.User, error) {
	return u.repo.GetUserByID(id)
}

func (u *Usecase) CreateUser(payload modules.CreateUserRequest) (int, error) {
	return u.repo.CreateUser(payload)
}

func (u *Usecase) UpdateUser(id int, payload modules.UpdateUserRequest) error {
	return u.repo.UpdateUser(id, payload)
}

func (u *Usecase) DeleteUser(id int) (int64, error) {
	return u.repo.DeleteUser(id)
}
