package entities

import "time"

type UserFilter struct {
	UserID          uint64 `gorm:"primaryKey;column:user_id"`
	Keyword         *string `gorm:"size:255"`
	MinHPS          *float64 `gorm:"column:min_hps"`
	MaxHPS          *float64 `gorm:"column:max_hps"`
	MinPagu         *float64 `gorm:"column:min_pagu"`
	MaxPagu         *float64 `gorm:"column:max_pagu"`
	JenisPengadaan  *string `gorm:"column:jenis_pengadaan;size:120"`
	MetodePengadaan *string `gorm:"column:metode_pengadaan;size:120"`
	Tahapan         *string `gorm:"column:tahapan;size:120"`
	Daerah          *string `gorm:"column:daerah;size:120"`
	TahunAnggaran   *int `gorm:"column:tahun_anggaran"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}
