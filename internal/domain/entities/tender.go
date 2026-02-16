package entities

import "time"

type Tender struct {
	IDTender string `gorm:"primaryKey;column:id_tender;size:120" json:"id_tender"`
	Daerah   string `gorm:"column:daerah;size:120;index" json:"daerah"`

	NamaPaket      string  `gorm:"column:nama_paket;type:text" json:"nama_paket"`
	Instansi       *string `gorm:"column:instansi;size:255" json:"instansi"`
	SatuanKerja    *string `gorm:"column:satuan_kerja;size:255" json:"satuan_kerja"`
	JenisPengadaan *string `gorm:"column:jenis_pengadaan;size:120" json:"jenis_pengadaan"`

	JmlPeserta *int     `gorm:"column:jml_peserta" json:"jml_peserta"`
	Pagu       *float64 `gorm:"column:pagu" json:"pagu"`
	HPS        *float64 `gorm:"column:hps" json:"hps"`

	Tahapan         *string `gorm:"column:tahapan;size:120" json:"tahapan"`
	MetodePengadaan *string `gorm:"column:metode_pengadaan;size:120" json:"metode_pengadaan"`
	TahunAnggaran   *int    `gorm:"column:tahun_anggaran" json:"tahun_anggaran"`

	LokasiPekerjaan   *string `gorm:"column:lokasi_pekerjaan;type:text" json:"lokasi_pekerjaan"`
	SyaratKualifikasi *string `gorm:"column:syarat_kualifikasi;type:mediumtext" json:"syarat_kualifikasi"`
	Jadwal            *string `gorm:"column:jadwal;type:mediumtext" json:"jadwal"`

	LastUpdate *time.Time `gorm:"column:last_update;index" json:"last_update"`
}
type TenderDTO struct {
	IDTender  string `json:"id_tender"`
	Daerah    string `json:"daerah"`
	NamaPaket string `json:"nama_paket"`
	Jadwal    any    `json:"jadwal"` // bisa []JadwalItem atau string fallback
}
