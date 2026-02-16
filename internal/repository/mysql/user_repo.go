package mysql

import (
	"tenderin-api/internal/domain/entities"

	"gorm.io/gorm"
)

type UserRepo struct{ db *gorm.DB }

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(u *entities.User) error {
	return r.db.Create(u).Error
}

func (r *UserRepo) FindByEmailActive(email string) (*entities.User, error) {
	var u entities.User
	if err := r.db.Preload("Plan").First(&u, "email = ? AND active = 1", email).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) FindByIDActive(id uint64) (*entities.User, error) {
	var u entities.User
	if err := r.db.Preload("Plan").First(&u, "id = ? AND active = 1", id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}
