package admin

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// GetBusinessOverview 返回管理后台首页「经营分析」面板今日聚合数据。
// GET /api/v1/admin/dashboard/business-overview
func (h *DashboardHandler) GetBusinessOverview(c *gin.Context) {
	if h.dashboardService == nil {
		response.Error(c, 503, "Dashboard service not available")
		return
	}
	overview, err := h.dashboardService.GetBusinessOverview(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, overview)
}
