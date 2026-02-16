package mysql

import (
	"tenderin-api/internal/domain/entities"
	"time"

	"gorm.io/gorm"
)

type RefreshTokenRepo struct{ db *gorm.DB }

func NewRefreshTokenRepo(db *gorm.DB) *RefreshTokenRepo { return &RefreshTokenRepo{db: db} }

func (r *RefreshTokenRepo) Create(rt *entities.RefreshToken) error {
	return r.db.Create(rt).Error
}

func (r *RefreshTokenRepo) FindValidByHash(hash string) (*entities.RefreshToken, error) {
	var rt entities.RefreshToken
	if err := r.db.First(&rt, "token_hash = ? AND revoked_at IS NULL", hash).Error; err != nil {
		return nil, err
	}
	if time.Now().After(rt.ExpiresAt) {
		return nil, gorm.ErrRecordNotFound
	}
	return &rt, nil
}

func (r *RefreshTokenRepo) Revoke(id uint64) error {
	now := time.Now()
	return r.db.Model(&entities.RefreshToken{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("revoked_at", &now).Error
}
