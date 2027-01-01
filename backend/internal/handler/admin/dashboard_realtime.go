package admin

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// 每秒只保留完成数、错误数和耗时总和。固定容量，无需定时器、数据库或请求明细。
type gatewayRealtimeMetrics struct {
	mu      sync.Mutex
	active  int64
	buckets [60]gatewaySecondBucket
}

type gatewaySecondBucket struct {
	second, completed, failed int64
	duration                  time.Duration
}

type gatewayRealtimeSnapshot struct {
	ActiveRequests      int64   `json:"active_requests"`
	RequestsPerMinute   int64   `json:"requests_per_minute"`
	AverageResponseTime float64 `json:"average_response_time"`
	ErrorRate           float64 `json:"error_rate"`
}

// 使用进程启动后的单调时间，系统校时不会把旧桶重新计入窗口。
func (h *DashboardHandler) realtimeSecond() int64 {
	return int64(time.Since(h.startTime) / time.Second)
}

// TrackGatewayRequest 将长连接视为一次 HTTP 请求，结束时才计入吞吐和耗时。
func (h *DashboardHandler) TrackGatewayRequest(c *gin.Context) {
	start := time.Now()
	m := &h.realtime
	m.mu.Lock()
	m.active++
	m.mu.Unlock()

	// 默认按失败收尾，panic 时外层 Recovery 尚未写入 500，仍须释放并发数并让异常继续向外传播。
	failed := true
	defer func() {
		duration := time.Since(start)
		m.mu.Lock()
		defer m.mu.Unlock()
		m.active--
		m.record(h.realtimeSecond(), duration, failed)
	}()
	c.Next()
	failed = c.Writer.Status() >= http.StatusBadRequest
}

// 调用方持锁。复用槽位前按秒标记重置，避免空闲一分钟后读到上一轮的请求。
func (m *gatewayRealtimeMetrics) record(second int64, duration time.Duration, failed bool) {
	b := &m.buckets[second%int64(len(m.buckets))]
	if b.second != second {
		*b = gatewaySecondBucket{second: second}
	}
	b.completed++
	b.duration += duration
	if failed {
		b.failed++
	}
}

func (m *gatewayRealtimeMetrics) snapshot(second int64) gatewayRealtimeSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := gatewayRealtimeSnapshot{ActiveRequests: m.active}
	var duration time.Duration
	var failed int64
	for _, b := range m.buckets {
		if age := second - b.second; age < 0 || age >= int64(len(m.buckets)) {
			continue
		}
		result.RequestsPerMinute += b.completed
		duration += b.duration
		failed += b.failed
	}
	// 按请求数加权，避免把低流量秒和高流量秒的平均值等权处理。
	if n := float64(result.RequestsPerMinute); n > 0 {
		result.AverageResponseTime = float64(duration) / float64(time.Millisecond) / n
		result.ErrorRate = float64(failed) * 100 / n
	}
	return result
}
