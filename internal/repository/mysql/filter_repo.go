package mysql

import (
	"tenderin-api/internal/domain/entities"

	"gorm.io/gorm"
)

type FilterRepo struct{ db *gorm.DB }

func NewFilterRepo(db *gorm.DB) *FilterRepo { return &FilterRepo{db: db} }

func (r *FilterRepo) GetByUser(userID uint64) (*entities.UserFilter, error) {
	var f entities.UserFilter
	if err := r.db.First(&f, "user_id = ?", userID).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FilterRepo) Upsert(f *entities.UserFilter) error {
	return r.db.Save(f).Error
}
