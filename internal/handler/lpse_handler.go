package handler

import (
	"tenderin-api/internal/core/response"
	"tenderin-api/internal/service"

	"github.com/gin-gonic/gin"
)

type LPSEHandler struct{ svc *service.LPSEService }

func NewLPSEHandler(s *service.LPSEService) *LPSEHandler { return &LPSEHandler{svc: s} }

func (h *LPSEHandler) List(c *gin.Context) {
	items, err := h.svc.ListActive()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}
