package admin

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGatewayRealtimeWindow(t *testing.T) {
	// 固定秒数验证窗口边界、按请求加权和同槽覆盖，不用等待一分钟。
	var m gatewayRealtimeMetrics
	require.Zero(t, m.snapshot(0))
	m.record(0, 6*time.Millisecond, true)
	m.record(59, 500*time.Microsecond, false)
	m.record(59, 2500*time.Microsecond, false)
	stats := m.snapshot(59)
	require.Equal(t, int64(3), stats.RequestsPerMinute)
	require.Equal(t, 3.0, stats.AverageResponseTime)
	require.InDelta(t, 100.0/3, stats.ErrorRate, 1e-9)
	require.Equal(t, gatewayRealtimeSnapshot{RequestsPerMinute: 2, AverageResponseTime: 1.5}, m.snapshot(60))
	m.record(60, 3*time.Millisecond, false)
	require.Equal(t, gatewayRealtimeSnapshot{RequestsPerMinute: 3, AverageResponseTime: 2}, m.snapshot(60))
	require.Zero(t, m.snapshot(120))
}

func TestGatewayRealtimeRequestCleanup(t *testing.T) {
	// 外层仍负责处理 panic。提前拒绝、正常返回与异常路径均只结算一次。
	h := NewDashboardHandler(nil, nil)
	router := gin.New()
	router.Use(h.TrackGatewayRequest)
	router.GET("/panic", func(*gin.Context) { panic("test panic") })
	router.GET("/abort", func(c *gin.Context) { c.AbortWithStatus(http.StatusForbidden) })
	router.GET("/error", func(c *gin.Context) { c.Status(http.StatusBadGateway) })
	router.GET("/ok", func(c *gin.Context) { c.Status(http.StatusOK) })
	request := func(path string) {
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}
	require.PanicsWithValue(t, "test panic", func() { request("/panic") })
	request("/abort")
	request("/error")
	request("/ok")
	stats := h.realtime.snapshot(h.realtimeSecond())
	require.Zero(t, stats.ActiveRequests)
	require.Equal(t, int64(4), stats.RequestsPerMinute)
	require.Equal(t, 75.0, stats.ErrorRate)
}

func TestGatewayRealtimeConcurrentRequests(t *testing.T) {
	// 同时阻塞多条请求，核对执行中和完成后的两份快照，并验证实例之间无共享计数。
	const count = 16
	h := NewDashboardHandler(nil, nil)
	router := gin.New()
	var started, done sync.WaitGroup
	started.Add(count)
	done.Add(count)
	release := make(chan struct{})
	router.GET("/", h.TrackGatewayRequest, func(c *gin.Context) {
		started.Done()
		<-release
		c.Status(http.StatusOK)
	})
	for range count {
		go func() {
			defer done.Done()
			router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
		}()
	}
	started.Wait()
	during := h.realtime.snapshot(h.realtimeSecond())
	close(release)
	done.Wait()
	require.Equal(t, gatewayRealtimeSnapshot{ActiveRequests: count}, during)
	after := h.realtime.snapshot(h.realtimeSecond())
	require.Zero(t, after.ActiveRequests)
	require.Equal(t, int64(count), after.RequestsPerMinute)
	require.Zero(t, NewDashboardHandler(nil, nil).realtime.snapshot(0))
}
