package entities

import "time"

type Subscription struct {
	ID     uint64 `gorm:"primaryKey"`
	UserID uint64 `gorm:"index;column:user_id"`
	LPSEID uint64 `gorm:"index;column:lpse_id"`
	Active bool
	LPSE   LPSESource `gorm:"foreignKey:LPSEID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
