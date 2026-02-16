package entities

import "time"

type SubscriptionFilter struct {
	ID             uint64 `gorm:"primaryKey" json:"id"`
	SubscriptionID uint64 `gorm:"uniqueIndex;not null" json:"subscription_id"`

	JenisPengadaan  *string `gorm:"column:jenis_pengadaan" json:"jenis_pengadaan,omitempty"`
	MetodePengadaan *string `gorm:"column:metode_pengadaan" json:"metode_pengadaan,omitempty"`
	Tahapan         *string `gorm:"column:tahapan" json:"tahapan,omitempty"`

	MinHPS  *float64 `gorm:"column:min_hps" json:"min_hps,omitempty"`
	MaxHPS  *float64 `gorm:"column:max_hps" json:"max_hps,omitempty"`
	MinPagu *float64 `gorm:"column:min_pagu" json:"min_pagu,omitempty"`
	MaxPagu *float64 `gorm:"column:max_pagu" json:"max_pagu,omitempty"`

	TahunAnggaran *int `gorm:"column:tahun_anggaran" json:"tahun_anggaran,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
