package handler

import (
	"tenderin-api/internal/core/middleware"
	"tenderin-api/internal/core/response"
	"tenderin-api/internal/domain/entities"
	"tenderin-api/internal/service"

	"github.com/gin-gonic/gin"
)

type FilterHandler struct{ svc *service.FilterService }

func NewFilterHandler(s *service.FilterService) *FilterHandler { return &FilterHandler{svc: s} }

type upsertReq struct {
	Keyword         *string  `json:"keyword"`
	MinHPS          *float64 `json:"min_hps"`
	MaxHPS          *float64 `json:"max_hps"`
	MinPagu         *float64 `json:"min_pagu"`
	MaxPagu         *float64 `json:"max_pagu"`
	JenisPengadaan  *string  `json:"jenis_pengadaan"`
	MetodePengadaan *string  `json:"metode_pengadaan"`
	Tahapan         *string  `json:"tahapan"`
	Daerah          *string  `json:"daerah"`
	TahunAnggaran   *int     `json:"tahun_anggaran"`
}

func (h *FilterHandler) Upsert(c *gin.Context) {
	u := middleware.MustUser(c)
	var req upsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"message": "invalid body", "error": err.Error()})
		return
	}
	f := &entities.UserFilter{
		Keyword:         req.Keyword,
		MinHPS:          req.MinHPS,
		MaxHPS:          req.MaxHPS,
		MinPagu:         req.MinPagu,
		MaxPagu:         req.MaxPagu,
		JenisPengadaan:  req.JenisPengadaan,
		MetodePengadaan: req.MetodePengadaan,
		Tahapan:         req.Tahapan,
		Daerah:          req.Daerah,
		TahunAnggaran:   req.TahunAnggaran,
	}
	out, err := h.svc.Upsert(u, f)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, out)
}
