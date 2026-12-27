package repository

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

const accountQualityRecentErrorLimit = 5
const accountQualityMaxMessageLen = 180

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes]) + "..."
}

// GetAccountQualityDiagnostics 汇总账号近期质量诊断指标（成功率、首字延迟、计费口径缓存读取占比、限流频次与最近异常原因）。
func (r *usageLogRepository) GetAccountQualityDiagnostics(
	ctx context.Context,
	accountID int64,
	startTime, endTime time.Time,
) (*usagestats.AccountQualityDiagnostics, error) {
	if r == nil || r.sql == nil {
		return nil, fmt.Errorf("nil usage log repository")
	}

	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	windowDays := int(math.Round(endTime.Sub(startTime).Hours() / 24))
	if windowDays <= 0 {
		windowDays = 7
	}

	diag := &usagestats.AccountQualityDiagnostics{
		WindowDays:     windowDays,
		CacheReadBasis: "billing_cache_read_ratio",
		RecentErrors:   make([]usagestats.AccountRecentError, 0),
	}

	// 1. 近期成功请求、TTFT (avg / P95)、缓存读取占比
	usageQuery := `
		SELECT
			COUNT(*) AS success_cnt,
			AVG(first_token_ms) FILTER (WHERE first_token_ms IS NOT NULL AND first_token_ms > 0) AS avg_ttft,
			PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY first_token_ms) FILTER (WHERE first_token_ms IS NOT NULL AND first_token_ms > 0) AS p95_ttft,
			COALESCE(SUM(cache_read_tokens), 0) AS cache_read,
			COALESCE(SUM(input_tokens + cache_creation_tokens + cache_read_tokens), 0) AS total_input
		FROM usage_logs
		WHERE account_id = $1 AND created_at >= $2 AND created_at < $3
	`
	var avgTTFT, p95TTFT sql.NullFloat64
	var cacheRead, totalInput int64
	if err := scanSingleRow(
		qCtx,
		r.sql,
		usageQuery,
		[]any{accountID, startTime, endTime},
		&diag.SuccessRequests,
		&avgTTFT,
		&p95TTFT,
		&cacheRead,
		&totalInput,
	); err != nil {
		return nil, fmt.Errorf("query account quality usage metrics: %w", err)
	}
	if avgTTFT.Valid && !math.IsNaN(avgTTFT.Float64) && !math.IsInf(avgTTFT.Float64, 0) {
		v := math.Round(avgTTFT.Float64*10) / 10
		diag.AvgTTFTMs = &v
	}
	if p95TTFT.Valid && !math.IsNaN(p95TTFT.Float64) && !math.IsInf(p95TTFT.Float64, 0) {
		v := math.Round(p95TTFT.Float64*10) / 10
		diag.P95TTFTMs = &v
	}
	if totalInput > 0 {
		ratio := math.Round((float64(cacheRead)/float64(totalInput))*1000) / 10
		diag.CacheReadRatioPct = &ratio
	}

	// 2. 近期错误数与 429 限流次数（来自 ops_error_logs）
	errStatsQuery := `
		SELECT
			COUNT(*) AS error_cnt,
			COALESCE(SUM(CASE WHEN status_code = 429 OR COALESCE(upstream_status_code, 0) = 429 THEN 1 ELSE 0 END), 0) AS rl_cnt
		FROM ops_error_logs
		WHERE account_id = $1 AND created_at >= $2 AND created_at < $3
	`
	if err := scanSingleRow(
		qCtx,
		r.sql,
		errStatsQuery,
		[]any{accountID, startTime, endTime},
		&diag.ErrorRequests,
		&diag.RateLimitCount,
	); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("query account quality error counts: %w", err)
	}

	totalReqs := diag.SuccessRequests + diag.ErrorRequests
	if totalReqs > 0 {
		rate := math.Round((float64(diag.SuccessRequests)/float64(totalReqs))*1000) / 10
		diag.SuccessRatePct = &rate
	}

	// 3. 最近 5 条异常原因摘要
	recentErrQuery := `
		SELECT
			created_at,
			COALESCE(upstream_status_code, status_code, 0) AS status_code,
			COALESCE(NULLIF(requested_model, ''), model, '') AS model,
			COALESCE(error_type, error_phase, '') AS error_type,
			COALESCE(NULLIF(upstream_error_message, ''), error_message, '') AS message
		FROM ops_error_logs
		WHERE account_id = $1 AND created_at >= $2 AND created_at < $3
		ORDER BY created_at DESC
		LIMIT $4
	`
	rows, err := r.sql.QueryContext(qCtx, recentErrQuery, accountID, startTime, endTime, accountQualityRecentErrorLimit)
	if err != nil {
		logger.LegacyPrintf("repo.usage_log", "[AccountQuality] query recent errors failed (account_id=%d): %v", accountID, err)
		return diag, nil
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var createdAt time.Time
		var statusCode int
		var model, errorType, msg string
		if scanErr := rows.Scan(&createdAt, &statusCode, &model, &errorType, &msg); scanErr != nil {
			continue
		}
		msg = truncateRunes(strings.TrimSpace(msg), accountQualityMaxMessageLen)
		diag.RecentErrors = append(diag.RecentErrors, usagestats.AccountRecentError{
			CreatedAt:  createdAt.UTC().Format(time.RFC3339),
			StatusCode: statusCode,
			Model:      strings.TrimSpace(model),
			ErrorType:  strings.TrimSpace(errorType),
			Message:    msg,
		})
	}
	if err := rows.Err(); err != nil {
		logger.LegacyPrintf("repo.usage_log", "[AccountQuality] iterate recent errors failed (account_id=%d): %v", accountID, err)
	}

	return diag, nil
}
