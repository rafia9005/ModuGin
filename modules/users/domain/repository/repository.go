package repository

import "ModuGin/modules/users/domain/entity"

type UserRepository interface {
	FindByID(id uint) (*entity.User, error)
}

type InMemoryUserRepo struct {
	users map[uint]*entity.User
}

func NewInMemoryUserRepo() *InMemoryUserRepo {
	return &InMemoryUserRepo{users: make(map[uint]*entity.User)}
}

func (r *InMemoryUserRepo) FindByID(id uint) (*entity.User, error) {
	user, ok := r.users[id]
	if !ok {
		return nil, nil
	}
	return user, nil
}
