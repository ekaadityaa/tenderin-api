package mysql

import (
	"tenderin-api/internal/domain/entities"

	"gorm.io/gorm"
)

type LPSERepo struct{ db *gorm.DB }

func NewLPSERepo(db *gorm.DB) *LPSERepo { return &LPSERepo{db: db} }

func (r *LPSERepo) ListActive() ([]entities.LPSESource, error) {
	var items []entities.LPSESource
	err := r.db.Where("active = 1").Order("daerah asc, name asc").Find(&items).Error
	return items, err
}

func (r *LPSERepo) FindActiveByID(id uint64) (*entities.LPSESource, error) {
	var it entities.LPSESource
	if err := r.db.First(&it, "id = ? AND active = 1", id).Error; err != nil {
		return nil, err
	}
	return &it, nil
}
