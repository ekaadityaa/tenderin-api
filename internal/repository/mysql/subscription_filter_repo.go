package mysql

import (
	"tenderin-api/internal/domain/entities"

	"gorm.io/gorm"
)

type SubscriptionFilterRepo struct{ db *gorm.DB }

func NewSubscriptionFilterRepo(db *gorm.DB) *SubscriptionFilterRepo {
	return &SubscriptionFilterRepo{db: db}
}

func (r *SubscriptionFilterRepo) GetBySubscriptionID(subID uint64) (*entities.SubscriptionFilter, error) {
	var f entities.SubscriptionFilter
	err := r.db.Where("subscription_id = ?", subID).First(&f).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &f, err
}

func (r *SubscriptionFilterRepo) UpsertBySubscriptionID(f *entities.SubscriptionFilter) error {
	var existing entities.SubscriptionFilter
	err := r.db.Where("subscription_id = ?", f.SubscriptionID).First(&existing).Error
	if err == nil {
		f.ID = existing.ID
		return r.db.Save(f).Error
	}
	if err == gorm.ErrRecordNotFound {
		return r.db.Create(f).Error
	}
	return err
}

func (r *SubscriptionFilterRepo) DeleteBySubscriptionID(subID uint64) error {
	return r.db.Where("subscription_id = ?", subID).Delete(&entities.SubscriptionFilter{}).Error
}
