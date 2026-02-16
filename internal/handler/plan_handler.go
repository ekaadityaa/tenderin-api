package handler

import (
	"tenderin-api/internal/core/response"
	"tenderin-api/internal/service"

	"github.com/gin-gonic/gin"
)

type PlanHandler struct{ svc *service.PlanService }

func NewPlanHandler(s *service.PlanService) *PlanHandler { return &PlanHandler{svc: s} }

func (h *PlanHandler) List(c *gin.Context) {
	items, err := h.svc.List()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}
