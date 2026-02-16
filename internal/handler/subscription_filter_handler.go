package handler

import (
	"errors"
	"strconv"

	"tenderin-api/internal/core/middleware"
	"tenderin-api/internal/core/response"
	"tenderin-api/internal/service"

	"github.com/gin-gonic/gin"
)

type SubscriptionFilterHandler struct {
	svc *service.SubscriptionFilterService
}

func NewSubscriptionFilterHandler(s *service.SubscriptionFilterService) *SubscriptionFilterHandler {
	return &SubscriptionFilterHandler{svc: s}
}

func (h *SubscriptionFilterHandler) Get(c *gin.Context) {
	u := middleware.MustUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	f, err := h.svc.Get(u, uint64(id))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"filter": f})
}

func (h *SubscriptionFilterHandler) Upsert(c *gin.Context) {
	u := middleware.MustUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var req service.SubscriptionFilterUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errors.New("payload tidak valid"))
		return
	}

	f, err := h.svc.Upsert(u, uint64(id), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"filter": f})
}

func (h *SubscriptionFilterHandler) Delete(c *gin.Context) {
	u := middleware.MustUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	if err := h.svc.Delete(u, uint64(id)); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"message": "filter dihapus"})
}
