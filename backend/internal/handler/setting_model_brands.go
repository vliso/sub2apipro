package handler

import (
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// GetModelBrands is public and separate from settings injected into every HTML page.
func (h *SettingHandler) GetModelBrands(c *gin.Context) {
	body, etag, err := h.settingService.GetModelBrands(c.Request.Context())
	if err != nil {
		c.Header("Cache-Control", "no-store")
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "public, no-cache")
	c.Header("ETag", etag)
	for _, candidate := range strings.Split(c.GetHeader("If-None-Match"), ",") {
		tag := strings.TrimSpace(candidate)
		if tag == "*" || strings.TrimPrefix(tag, "W/") == etag {
			c.Status(http.StatusNotModified)
			return
		}
	}
	response.Success(c, body)
}
