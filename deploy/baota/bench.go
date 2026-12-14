// Loopback-only, closed-loop benchmark for a disposable Sub2API instance.
package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var endpoints = map[string]string{
	"health": "/health", "home": "/", "settings": "/api/v1/settings/public",
	"usage": "/api/v1/usage?page=1&page_size=20",
}

func valid(kind string, body []byte) bool {
	switch kind {
	case "health":
		return bytes.Contains(body, []byte("\"status\":\"ok\""))
	case "home":
		return bytes.Contains(body, []byte("</html>"))
	case "settings":
		return bytes.Contains(body, []byte("\"code\":0,")) && bytes.Contains(body, []byte("\"registration_enabled\":"))
	case "usage":
		return bytes.Contains(body, []byte("\"code\":0,")) && bytes.Contains(body, []byte("\"items\":[{"))
	}
	return false
}

func main() {
	port := flag.Int("port", 0, "isolated loopback port")
	ca := flag.String("ca", "", "local test CA PEM for HTTPS. Omit for plain HTTP")
	kind := flag.String("case", "health", "health, home, settings, usage")
	c := flag.Int("c", 4, "concurrent requests (1-128)")
	duration := flag.Duration("duration", 10*time.Second, "measurement duration (1s-5m)")
	flag.Parse()
	if endpoints[*kind] == "" || *port < 1 || *port > 65535 || *c < 1 || *c > 128 || *duration < time.Second || *duration > 5*time.Minute {
		log.Fatal("invalid case, port, concurrency or duration")
	}
	scheme := "http"
	tr := &http.Transport{MaxIdleConnsPerHost: *c, MaxConnsPerHost: *c, DisableCompression: true, ForceAttemptHTTP2: true}
	if *ca != "" {
		scheme = "https"
		roots := x509.NewCertPool()
		pem, err := os.ReadFile(*ca)
		if err != nil || !roots.AppendCertsFromPEM(pem) {
			log.Fatal("cannot load test CA")
		}
		tr.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	}
	client := http.Client{Transport: tr, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	url := fmt.Sprintf("%s://127.0.0.1:%d%s", scheme, *port, endpoints[*kind])
	token := strings.TrimSpace(os.Getenv("BENCH_TEST_TOKEN"))
	if *kind == "usage" && token == "" {
		log.Fatal("set BENCH_TEST_TOKEN for a disposable test account with usage rows")
	}
	run := func() (string, string) {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			log.Fatal(err)
		}
		if *kind == "usage" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := client.Do(req)
		if err != nil {
			return "transport", ""
		}
		defer res.Body.Close()
		body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
		if err != nil {
			return "read", res.Proto
		}
		if res.StatusCode != http.StatusOK {
			return res.Status, res.Proto
		}
		if !valid(*kind, body) {
			return "body", res.Proto
		}
		return "ok", res.Proto
	}
	status, proto := run()
	if status != "ok" {
		log.Fatal("initial check: ", status)
	}
	var wg sync.WaitGroup
	var failures atomic.Int64
	latency := make([][]time.Duration, *c)
	counts := make([]map[string]int, *c)
	start := time.Now().Add(2 * time.Second)
	end := start.Add(*duration)
	for i := range *c {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counts[i] = map[string]int{}
			for failures.Load() < 20 {
				t := time.Now()
				if !t.Before(end) {
					return
				}
				status, _ := run()
				elapsed := time.Since(t)
				if status != "ok" {
					failures.Add(1)
				}
				if t.Before(start) {
					continue
				}
				counts[i][status]++
				if status == "ok" {
					latency[i] = append(latency[i], elapsed)
				}
			}
		}()
	}
	wg.Wait()
	sec := time.Since(start).Seconds()
	var samples []time.Duration
	codes := map[string]int{}
	n := 0
	for i := range *c {
		samples = append(samples, latency[i]...)
		for k, v := range counts[i] {
			codes[k] += v
			n += v
		}
	}
	if len(samples) == 0 || sec <= 0 {
		log.Fatalf("no successful measured samples, outcomes %v, errors including warm-up %d", codes, failures.Load())
	}
	slices.Sort(samples)
	pct := func(p int) float64 { return float64(samples[(len(samples)*p+99)/100-1].Microseconds()) / 1000 }
	err := json.NewEncoder(os.Stdout).Encode(map[string]any{"case": *kind, "proto": proto, "c": *c, "seconds": sec, "requests": n, "outcomes": codes, "success_rps": float64(len(samples)) / sec, "p50_ms": pct(50), "p95_ms": pct(95), "p99_ms": pct(99), "errors_with_warmup": failures.Load()})
	if err != nil {
		log.Fatal(err)
	}
	if failures.Load() > 0 {
		os.Exit(1)
	}
}
