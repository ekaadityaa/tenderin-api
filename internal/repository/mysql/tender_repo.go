package mysql

import (
	"strings"
	"tenderin-api/internal/domain/entities"
	"tenderin-api/internal/domain/ports"

	"gorm.io/gorm"
)

type TenderRepo struct{ db *gorm.DB }

func NewTenderRepo(db *gorm.DB) *TenderRepo { return &TenderRepo{db: db} }

func (r *TenderRepo) ListByDaerahWithQuery(allowedDaerah []string, q ports.TenderQuery) ([]entities.Tender, error) {
	tx := r.db.Model(&entities.Tender{}).Order("last_update desc, id_tender desc")

	if len(allowedDaerah) == 0 {
		return []entities.Tender{}, nil
	}
	tx = tx.Where("daerah IN ?", allowedDaerah)

	if s := strings.TrimSpace(q.Q); s != "" {
		like := "%" + s + "%"
		tx = tx.Where("(nama_paket LIKE ? OR instansi LIKE ? OR satuan_kerja LIKE ? OR lokasi_pekerjaan LIKE ?)", like, like, like, like)
	}
	if s := strings.TrimSpace(q.Daerah); s != "" {
		tx = tx.Where("daerah = ?", s)
	}
	if s := strings.TrimSpace(q.JenisPengadaan); s != "" {
		tx = tx.Where("jenis_pengadaan = ?", s)
	}
	if s := strings.TrimSpace(q.MetodePengadaan); s != "" {
		tx = tx.Where("metode_pengadaan = ?", s)
	}
	if s := strings.TrimSpace(q.Tahapan); s != "" {
		tx = tx.Where("tahapan = ?", s)
	}
	if q.MinHPS != nil {
		tx = tx.Where("hps >= ?", *q.MinHPS)
	}
	if q.MaxHPS != nil {
		tx = tx.Where("hps <= ?", *q.MaxHPS)
	}
	if q.MinPagu != nil {
		tx = tx.Where("pagu >= ?", *q.MinPagu)
	}
	if q.MaxPagu != nil {
		tx = tx.Where("pagu <= ?", *q.MaxPagu)
	}
	if q.TahunAnggaran != nil {
		tx = tx.Where("tahun_anggaran = ?", *q.TahunAnggaran)
	}

	limit := q.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	var items []entities.Tender
	err := tx.Limit(limit).Find(&items).Error
	return items, err
}

var _ = gorm.ErrRecordNotFound
