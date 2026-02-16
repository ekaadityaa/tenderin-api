package entities

import "time"

type User struct {
	ID           uint64 `gorm:"primaryKey"`
	Name         string `gorm:"size:120"`
	Email        string `gorm:"uniqueIndex;size:190"`
	PasswordHash string `gorm:"column:password_hash"`
	PlanID       uint64 `gorm:"column:plan_id"`
	Plan         Plan   `gorm:"foreignKey:PlanID"`
	Active       bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
