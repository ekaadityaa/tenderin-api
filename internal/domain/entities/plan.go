package entities

import "time"

type Plan struct {
	ID                       uint64    `gorm:"primaryKey"`
	Code                     string    `gorm:"uniqueIndex;size:20"`
	Name                     string    `gorm:"size:100"`
	MaxLPSE                  int
	AllowFilterJenisPengadaan bool     `gorm:"column:allow_filter_jenis_pengadaan"`
	CreatedAt                time.Time
	UpdatedAt                time.Time
}
