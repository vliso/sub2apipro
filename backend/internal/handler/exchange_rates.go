package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

const usdFeed = "https://cdn.jsdelivr.net/npm/@fawazahmed0/currency-api@latest/v1/currencies/usd.json"

type displayRates struct {
	Date  string             `json:"date"`
	Rates map[string]float64 `json:"rates"`
}

type rateCache struct {
	mu       sync.Mutex
	next     time.Time
	last     displayRates
	inFlight chan struct{}
}

// Only public reference rates are cached. No account or payment data is sent.
func (h *SettingHandler) ExchangeRates(c *gin.Context) {
	data := h.exchangeRates.get(time.Now(), fetchRates)
	if data.Rates == nil {
		response.Error(c, http.StatusServiceUnavailable, "Exchange rates unavailable")
		return
	}
	c.Header("Cache-Control", "public, max-age=900")
	response.Success(c, data)
}

func (r *rateCache) get(now time.Time, fetch func(time.Time) (displayRates, error)) displayRates {
	nowUTC := now.UTC()
	cutoff := nowUTC.AddDate(0, 0, -7).Format(time.DateOnly)

	for {
		r.mu.Lock()
		if nowUTC.Before(r.next) {
			last := r.last
			r.mu.Unlock()
			if last.Date < cutoff {
				return displayRates{}
			}
			return last
		}
		if r.inFlight != nil {
			// If we already have a non-expired snapshot, return it immediately without blocking on network I/O.
			if r.last.Rates != nil && r.last.Date >= cutoff {
				last := r.last
				r.mu.Unlock()
				return last
			}
			waitCh := r.inFlight
			r.mu.Unlock()
			<-waitCh
			continue
		}
		done := make(chan struct{})
		r.inFlight = done
		r.mu.Unlock()

		data, err := fetch(nowUTC)

		r.mu.Lock()
		if err == nil && data.Date >= r.last.Date {
			r.last = data
			r.next = nowUTC.Add(6 * time.Hour)
		} else if r.last.Rates == nil {
			// Short backoff on cold-start failure so a transient glitch does not lock out for 10 minutes.
			r.next = nowUTC.Add(30 * time.Second)
		} else {
			r.next = nowUTC.Add(10 * time.Minute)
		}
		last := r.last
		r.inFlight = nil
		close(done)
		r.mu.Unlock()

		if last.Date < cutoff {
			return displayRates{}
		}
		return last
	}
}

func fetchRates(now time.Time) (displayRates, error) {
	client := http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Get(usdFeed)
	if err != nil {
		return displayRates{}, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return displayRates{}, errors.New("rate feed unavailable")
	}
	return parseRates(res.Body, now)
}

func parseRates(body io.Reader, now time.Time) (displayRates, error) {
	var payload struct {
		Date string             `json:"date"`
		USD  map[string]float64 `json:"usd"`
	}
	if err := json.NewDecoder(io.LimitReader(body, 128<<10)).Decode(&payload); err != nil {
		return displayRates{}, err
	}
	nowUTC := now.UTC()
	date, err := time.Parse(time.DateOnly, payload.Date)
	if err != nil || date.After(nowUTC.Add(24*time.Hour)) || date.Before(nowUTC.Add(-7*24*time.Hour)) || payload.USD["usd"] != 1 {
		return displayRates{}, errors.New("invalid USD reference date or base")
	}
	rates := make(map[string]float64)
	for _, code := range []string{"EUR", "GBP", "JPY", "KRW", "HKD", "TWD", "SGD", "RUB", "VND"} {
		rate := payload.USD[strings.ToLower(code)]
		if rate <= 0 || rate > 1e6 {
			return displayRates{}, errors.New("invalid reference rate")
		}
		rates[code] = rate
	}
	return displayRates{Date: payload.Date, Rates: rates}, nil
}
