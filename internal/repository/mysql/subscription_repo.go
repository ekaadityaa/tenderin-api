package mysql

import (
	"tenderin-api/internal/domain/entities"

	"gorm.io/gorm"
)

type SubscriptionRepo struct{ db *gorm.DB }

func NewSubscriptionRepo(db *gorm.DB) *SubscriptionRepo { return &SubscriptionRepo{db: db} }

func (r *SubscriptionRepo) CountActiveByUser(userID uint64) (int64, error) {
	var c int64
	err := r.db.Model(&entities.Subscription{}).Where("user_id = ? AND active = 1", userID).Count(&c).Error
	return c, err
}

func (r *SubscriptionRepo) Create(sub *entities.Subscription) error {
	return r.db.Create(sub).Error
}

func (r *SubscriptionRepo) ListActiveByUser(userID uint64) ([]entities.Subscription, error) {
	var items []entities.Subscription
	err := r.db.Preload("LPSE").Where("user_id = ? AND active = 1", userID).Order("id desc").Find(&items).Error
	return items, err
}

func (r *SubscriptionRepo) DeactivateByID(userID, id uint64) (bool, error) {
	res := r.db.Model(&entities.Subscription{}).Where("id = ? AND user_id = ?", id, userID).Update("active", 0)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *SubscriptionRepo) GetByID(id uint64) (*entities.Subscription, error) {
	var s entities.Subscription
	err := r.db.Preload("LPSE").Where("id = ?", id).First(&s).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &s, err
}
