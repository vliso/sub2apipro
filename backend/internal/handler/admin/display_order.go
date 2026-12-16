package admin

import (
	"errors"
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type DisplayOrderHandler struct {
	repo service.DisplayOrderRepository
}

func NewDisplayOrderHandler(repo service.DisplayOrderRepository) *DisplayOrderHandler {
	return &DisplayOrderHandler{repo}
}

func (h *DisplayOrderHandler) Reorder(resource string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Before []int64 `json:"before" binding:"min=2,max=1000,dive,gt=0"`
			After  []int64 `json:"after" binding:"min=2,max=1000,dive,gt=0"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "invalid order")
			return
		}
		err := h.repo.Reorder(c.Request.Context(), resource, req.Before, req.After)
		if errors.Is(err, service.ErrStaleOrder) {
			response.Error(c, http.StatusConflict, err.Error())
			return
		}
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Success(c, gin.H{"updated": true})
	}
}
