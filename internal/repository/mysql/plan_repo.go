package mysql

import (
	"tenderin-api/internal/domain/entities"

	"gorm.io/gorm"
)

type PlanRepo struct{ db *gorm.DB }

func NewPlanRepo(db *gorm.DB) *PlanRepo { return &PlanRepo{db: db} }

func (r *PlanRepo) List() ([]entities.Plan, error) {
	var items []entities.Plan
	err := r.db.Order("id asc").Find(&items).Error
	return items, err
}

func (r *PlanRepo) FindByCode(code string) (*entities.Plan, error) {
	var p entities.Plan
	if err := r.db.First(&p, "code = ?", code).Error; err != nil {
		return nil, err
	}
	return &p, nil
}
