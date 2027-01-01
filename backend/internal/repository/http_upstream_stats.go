package repository

import (
	"net/http"
	"sync"
	"time"
)

// 每个池只保留三个累计量，生命周期随客户端淘汰；直连请求不计数。
type proxySamples struct {
	requests, successes int64
	latency             time.Duration
}

type proxyCounters struct {
	mu      sync.Mutex
	samples proxySamples
}

// 统计一次实际 HTTP 尝试到收到响应头或出错的时间，长连接的正文消费时间不算代理延迟。
func (e *upstreamClientEntry) doRequest(client *http.Client, req *http.Request, drainTimeout time.Duration) (*http.Response, error) {
	if e.proxyKey == directProxyKey {
		return doUpstreamRequest(client, req, drainTimeout)
	}
	start := time.Now()
	resp, err := doUpstreamRequest(client, req, drainTimeout)
	elapsed := time.Since(start)
	e.traffic.mu.Lock()
	e.traffic.samples.requests++
	e.traffic.samples.latency += elapsed
	if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 400 {
		e.traffic.samples.successes++
	}
	e.traffic.mu.Unlock()
	return resp, err
}

// 隔离模式可能为同一出口保留多个池。按请求数加权，且不另建含凭证的索引或日志。
func (s *httpUpstreamService) proxySamples(rawURL string) (proxySamples, error) {
	key, _, err := normalizeProxyURL(rawURL)
	if err != nil || key == directProxyKey {
		return proxySamples{}, err
	}
	var total proxySamples
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, entry := range s.clients {
		if entry.proxyKey != key {
			continue
		}
		entry.traffic.mu.Lock()
		sample := entry.traffic.samples
		entry.traffic.mu.Unlock()
		total.requests += sample.requests
		total.successes += sample.successes
		total.latency += sample.latency
	}
	return total, nil
}
