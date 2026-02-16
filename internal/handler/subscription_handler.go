package handler

import (
	"strconv"

	"tenderin-api/internal/core/middleware"
	"tenderin-api/internal/core/response"
	"tenderin-api/internal/service"

	"github.com/gin-gonic/gin"
)

type SubscriptionHandler struct{ svc *service.SubscriptionService }

func NewSubscriptionHandler(s *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{svc: s}
}

type createSubReq struct {
	LPSEID uint64 `json:"lpse_id" binding:"required"`
}

func (h *SubscriptionHandler) Create(c *gin.Context) {
	u := middleware.MustUser(c)
	var req createSubReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"message": "invalid body", "error": err.Error()})
		return
	}
	if err := h.svc.Create(u, req.LPSEID); err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, gin.H{"message": "subscribed"})
}

func (h *SubscriptionHandler) List(c *gin.Context) {
	u := middleware.MustUser(c)
	items, err := h.svc.List(u.ID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

func (h *SubscriptionHandler) Delete(c *gin.Context) {
	u := middleware.MustUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.Delete(u.ID, id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"message": "deleted"})
}
