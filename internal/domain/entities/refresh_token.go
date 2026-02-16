package entities

import "time"

type RefreshToken struct {
	ID        uint64 `gorm:"primaryKey"`
	UserID    uint64 `gorm:"index;column:user_id"`
	TokenHash string `gorm:"uniqueIndex;size:64;column:token_hash"`
	ExpiresAt time.Time `gorm:"column:expires_at"`
	RevokedAt *time.Time `gorm:"column:revoked_at"`
	DeviceInfo *string `gorm:"column:device_info"`
	IP *string `gorm:"column:ip"`
	CreatedAt time.Time `gorm:"column:created_at"`
}
