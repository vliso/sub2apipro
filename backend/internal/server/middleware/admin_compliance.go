package middleware

import (
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// AdminComplianceGuard is a no-op in this customized VSVE build so the upstream
// open-source compliance modal is skipped.
func AdminComplianceGuard(_ *service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
