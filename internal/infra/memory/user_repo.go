package memory

import (
	"practice/internal/domain"
	"sync"
)

type UserRepo struct {
	mtx    sync.RWMutex
	nextID int
	users  map[int]*domain.User
}

func NewUserRepo() *UserRepo {
	return &UserRepo{
		nextID: 1,
		users:  make(map[int]*domain.User),
	}
}

func (u *UserRepo) CreateUser(user domain.User) (*domain.User, error) {
	u.mtx.Lock()
	defer u.mtx.Unlock()

	for _, v := range u.users {
		if v.Username == user.Username {
			return nil, domain.ErrUserIsAlreadyExist
		}
	}

	u.users[u.nextID] = &user
	u.nextID++

	return &user, nil
}

func (u *UserRepo) FindById(id int) (*domain.User, error) {
	u.mtx.RLock()
	defer u.mtx.RUnlock()

	user, ok := u.users[id]
	if !ok {
		return nil, domain.ErrUserNotFound
	}

	return user, nil
}

func (u *UserRepo) List() map[int]*domain.User {
	u.mtx.RLock()
	defer u.mtx.RUnlock()

	tmp := make(map[int]*domain.User, len(u.users))

	for k, v := range u.users {
		tmp[k] = v
	}

	return tmp
}
