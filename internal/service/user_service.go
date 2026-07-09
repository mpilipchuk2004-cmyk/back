package service

import "practice/internal/domain"

type UserRepo interface {
	FindById(id int) (*domain.User, error)
	CreateUser(user domain.User) (*domain.User, error)
	List() map[int]*domain.User
}

type UserService struct {
	repo UserRepo
}

func NewUserService(repo UserRepo) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (u *UserService) Register(username string, fullname string) (*domain.User, error) {

	user, err := domain.NewUser(username, fullname)
	if err != nil {
		return nil, err
	}

	return u.repo.CreateUser(*user)
}

func (u *UserService) FindUser(id int) (*domain.User, error) {
	return u.repo.FindById(id)
}

func (u *UserService) ListUser() map[int]*domain.User {
	return u.repo.List()
}
