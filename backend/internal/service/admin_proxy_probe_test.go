//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// 在内存中记录探测结果，避免单元测试依赖外部代理和 Redis。
type adminProbeCache map[int64]*ProxyLatencyInfo

func (c adminProbeCache) GetProxyLatencies(context.Context, []int64) (map[int64]*ProxyLatencyInfo, error) {
	return c, nil
}

func (c adminProbeCache) SetProxyLatency(_ context.Context, id int64, info *ProxyLatencyInfo) error {
	c[id] = info
	return nil
}

type adminProbeStub struct{ err error }

func (p adminProbeStub) ProbeProxy(context.Context, string) (*ProxyExitInfo, int64, error) {
	if p.err != nil {
		return nil, 0, p.err
	}
	return &ProxyExitInfo{IP: "203.0.113.7", CountryCode: "SG"}, 24, nil
}

// 未安装探测器时无法判断连通性，应明确失败并保留既有缓存。
func TestAdminProxyProbeMissingProber(t *testing.T) {
	svc := &adminServiceImpl{
		proxyRepo:         &updatingProxyRepoStub{proxy: &Proxy{ID: 9}},
		proxyLatencyCache: adminProbeCache{},
	}
	result, err := svc.TestProxy(t.Context(), 9)
	require.NoError(t, err)
	require.False(t, result.Success)
	require.NotEmpty(t, result.Message)
	require.Empty(t, svc.proxyLatencyCache)
}

// 手动测试成功后若后台复测失败，应清除旧出口和延迟，但保留独立的质量评分。
func TestAdminProxyProbeSharesLatencyCache(t *testing.T) {
	proxy := &Proxy{ID: 9, Protocol: "http", Host: "proxy.example", Port: 8080}
	cache := adminProbeCache{proxy.ID: {QualityGrade: "B"}}
	svc := &adminServiceImpl{
		proxyRepo:         &updatingProxyRepoStub{proxy: proxy},
		proxyLatencyCache: cache,
		proxyProber:       adminProbeStub{},
	}
	result, err := svc.TestProxy(t.Context(), proxy.ID)
	require.NoError(t, err)
	require.True(t, result.Success)
	require.Equal(t, "203.0.113.7", result.IPAddress)
	require.Equal(t, result.IPAddress, cache[proxy.ID].IPAddress)
	require.Equal(t, result.CountryCode, cache[proxy.ID].CountryCode)
	require.Equal(t, &result.LatencyMs, cache[proxy.ID].LatencyMs)
	require.Equal(t, "B", cache[proxy.ID].QualityGrade)

	svc.proxyProber = adminProbeStub{err: context.DeadlineExceeded}
	svc.probeProxyLatency(t.Context(), proxy)
	require.False(t, cache[proxy.ID].Success)
	require.Empty(t, cache[proxy.ID].IPAddress)
	require.Nil(t, cache[proxy.ID].LatencyMs)
	require.Equal(t, context.DeadlineExceeded.Error(), cache[proxy.ID].Message)
	require.Equal(t, "B", cache[proxy.ID].QualityGrade)
}
