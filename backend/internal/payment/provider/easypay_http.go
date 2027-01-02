package provider

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/util/urlvalidator"
)

// easyPayBlockPrivateHosts controls SSRF blocking for EasyPay / EasyPay V2
// outbound HTTP calls. Production always defaults to true (fail-closed); tests
// targeting local httptest servers can temporarily override via
// SetEasyPayAllowPrivateHostsForTest.
var easyPayBlockPrivateHosts atomic.Bool

func init() {
	easyPayBlockPrivateHosts.Store(true)
}

// SetEasyPayAllowPrivateHostsForTest toggles private-host SSRF blocking for
// tests that run against local httptest.Server endpoints and returns a restore
// function. Never call this in production code.
func SetEasyPayAllowPrivateHostsForTest(allow bool) func() {
	prev := easyPayBlockPrivateHosts.Swap(!allow)
	return func() {
		easyPayBlockPrivateHosts.Store(prev)
	}
}

// validateEasyPayAPIBase validates and normalizes an EasyPay gateway apiBase URL,
// rejecting malformed URLs, embedded credentials, CSP/control characters, and
// private/loopback/link-local hosts (including cloud metadata IPs) when SSRF
// protection is active.
func validateEasyPayAPIBase(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fmt.Errorf("easypay apiBase is required")
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("easypay apiBase is invalid")
	}
	if u.User != nil {
		return fmt.Errorf("easypay apiBase must not include credentials")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("easypay apiBase must use http or https")
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" || strings.ContainsAny(host, "*;, \t\r\n'\"<>\\") {
		return fmt.Errorf("easypay apiBase host is invalid")
	}
	if port := u.Port(); port != "" {
		p, pErr := strconv.Atoi(port)
		if pErr != nil || p < 1 || p > 65535 {
			return fmt.Errorf("easypay apiBase port is invalid")
		}
	}
	if easyPayBlockPrivateHosts.Load() {
		if _, err := urlvalidator.ValidateHTTPURL(trimmed, true, urlvalidator.ValidationOptions{
			AllowPrivate: false,
		}); err != nil {
			return fmt.Errorf("easypay apiBase blocked by SSRF policy: %w", err)
		}
	}
	return nil
}

// newSafeEasyPayHTTPClient constructs an HTTP client for EasyPay / EasyPay V2
// that never follows HTTP redirects (preventing 302-to-internal SSRF) and
// checks resolved destination IPs at dial time against blocked private/IMDS ranges.
func newSafeEasyPayHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	return &http.Client{
		Timeout: easypayHTTPTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: &http.Transport{
			Proxy: nil,
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				host, port, err := net.SplitHostPort(addr)
				if err != nil {
					return nil, err
				}
				if !easyPayBlockPrivateHosts.Load() {
					return dialer.DialContext(ctx, network, addr)
				}
				ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
				if err != nil || len(ips) == 0 {
					return nil, fmt.Errorf("resolve payment gateway host %s: %w", host, err)
				}
				for _, ipAddr := range ips {
					if urlvalidator.IsBlockedIP(ipAddr.IP) {
						return nil, fmt.Errorf("payment gateway resolved to blocked private IP")
					}
				}
				return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
			},
		},
	}
}
