package handler

import (
	"encoding/json"
	"strconv"
	"strings"

	"tenderin-api/internal/core/middleware"
	"tenderin-api/internal/core/response"
	"tenderin-api/internal/domain/entities"
	"tenderin-api/internal/domain/ports"
	"tenderin-api/internal/service"

	"github.com/gin-gonic/gin"
)

type TenderHandler struct{ svc *service.TenderService }

func NewTenderHandler(s *service.TenderService) *TenderHandler { return &TenderHandler{svc: s} }

// jadwal item (sesuai contoh json kamu)
type JadwalItem struct {
	Tahap  string `json:"tahap"`
	Mulai  string `json:"mulai"`
	Sampai string `json:"sampai"`
}

// DTO response supaya field JSON-string bisa jadi JSON beneran
type TenderDTO struct {
	IDTender          string   `json:"id_tender"`
	Daerah            string   `json:"daerah"`
	NamaPaket         string   `json:"nama_paket"`
	Instansi          *string  `json:"instansi,omitempty"`
	SatuanKerja       *string  `json:"satuan_kerja,omitempty"`
	JenisPengadaan    *string  `json:"jenis_pengadaan,omitempty"`
	JmlPeserta        *int     `json:"jml_peserta,omitempty"`
	Pagu              *float64 `json:"pagu,omitempty"`
	HPS               *float64 `json:"hps,omitempty"`
	Tahapan           *string  `json:"tahapan,omitempty"`
	MetodePengadaan   *string  `json:"metode_pengadaan,omitempty"`
	TahunAnggaran     *int     `json:"tahun_anggaran,omitempty"`
	LokasiPekerjaan   *string  `json:"lokasi_pekerjaan,omitempty"`
	LastUpdate        *string  `json:"last_update,omitempty"` // optional (kalau kamu simpan time.Time, boleh ubah)
	Jadwal            any      `json:"jadwal,omitempty"`      // []JadwalItem atau fallback string
	SyaratKualifikasi any      `json:"syarat_kualifikasi,omitempty"`
}

func (h *TenderHandler) List(c *gin.Context) {
	u := middleware.MustUser(c)

	q := ports.TenderQuery{
		Q:               strings.TrimSpace(c.Query("q")),
		Daerah:          strings.TrimSpace(c.Query("daerah")),
		JenisPengadaan:  strings.TrimSpace(c.Query("jenis_pengadaan")),
		MetodePengadaan: strings.TrimSpace(c.Query("metode_pengadaan")),
		Tahapan:         strings.TrimSpace(c.Query("tahapan")),
		Limit:           50,
	}

	if v := c.Query("min_hps"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			q.MinHPS = &f
		}
	}
	if v := c.Query("max_hps"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			q.MaxHPS = &f
		}
	}
	if v := c.Query("min_pagu"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			q.MinPagu = &f
		}
	}
	if v := c.Query("max_pagu"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			q.MaxPagu = &f
		}
	}
	if v := c.Query("tahun_anggaran"); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			q.TahunAnggaran = &i
		}
	}
	if v := c.Query("limit"); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			q.Limit = i
		}
	}

	items, err := h.svc.List(u, q)
	if err != nil {
		response.Fail(c, err)
		return
	}

	out := make([]TenderDTO, 0, len(items))
	for _, t := range items {
		dto := mapTenderToDTO(t)
		out = append(out, dto)
	}

	response.OK(c, gin.H{"items": out})
}

func mapTenderToDTO(t entities.Tender) TenderDTO {
	dto := TenderDTO{
		IDTender:        t.IDTender,
		Daerah:          t.Daerah,
		NamaPaket:       t.NamaPaket,
		Instansi:        t.Instansi,
		SatuanKerja:     t.SatuanKerja,
		JenisPengadaan:  t.JenisPengadaan,
		JmlPeserta:      t.JmlPeserta,
		Pagu:            t.Pagu,
		HPS:             t.HPS,
		Tahapan:         t.Tahapan,
		MetodePengadaan: t.MetodePengadaan,
		TahunAnggaran:   t.TahunAnggaran,
		LokasiPekerjaan: t.LokasiPekerjaan,
	}

	// jadwal: string json -> array json
	dto.Jadwal = parseJSONOrString[JadwalItem](t.Jadwal)

	// syarat_kualifikasi: kalau ternyata JSON, decode; kalau bukan, tetap string
	dto.SyaratKualifikasi = parseJSONOrString[map[string]any](t.SyaratKualifikasi)

	return dto
}

// helper generic: kalau value valid JSON -> decode (array/object), kalau tidak -> return string as-is
func parseJSONOrString[T any](s *string) any {
	if s == nil {
		return nil
	}
	raw := strings.TrimSpace(*s)
	if raw == "" {
		return nil
	}

	// coba decode array
	var arr []T
	if err := json.Unmarshal([]byte(raw), &arr); err == nil {
		return arr
	}

	// coba decode object
	var obj T
	if err := json.Unmarshal([]byte(raw), &obj); err == nil {
		return obj
	}

	// fallback: string
	return raw
}
