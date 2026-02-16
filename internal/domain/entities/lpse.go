package entities

import "time"

type LPSESource struct {
	ID        uint64 `gorm:"primaryKey"`
	Name      string `gorm:"size:120"`
	BaseURL   *string `gorm:"column:base_url;size:255"`
	Daerah    string `gorm:"size:120;index"`
	Active    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
