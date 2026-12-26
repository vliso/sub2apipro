//go:build unit

package handler

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type chatLogRepo struct {
	*grokCredentialHandlerRepo
	t *testing.T
}

func (r *chatLogRepo) SetModelRateLimit(_ context.Context, id int64, model string, until time.Time, _ ...string) error {
	require.EqualValues(r.t, 1, id)
	require.NotEmpty(r.t, model)
	require.False(r.t, until.IsZero())
	return nil
}

func chatLogHandler(t *testing.T, accounts []service.Account, upstream service.HTTPUpstream) (*OpenAIGatewayHandler, chan *service.UsageLog) {
	t.Helper()
	cfg := &config.Config{RunMode: config.RunModeSimple}
	repo := &chatLogRepo{&grokCredentialHandlerRepo{accounts: accounts}, t}
	usage := &openAIWSUsageHandlerUsageLogRepoStub{created: make(chan *service.UsageLog, 3)}
	billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	gw := service.NewOpenAIGatewayService(
		repo, usage, nil, nil, nil, nil, nil, cfg,
		nil, nil, service.NewBillingService(cfg, nil), service.NewRateLimitService(repo, usage, cfg, nil, nil), billing, upstream,
		&service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil,
	)
	h := NewOpenAIGatewayHandler(gw, service.NewConcurrencyService(nil), billing,
		service.NewAPIKeyService(nil, nil, nil, nil, nil, nil, cfg), nil, nil, nil, nil, cfg)
	h.maxAccountSwitches = 2
	return h, usage.created
}

func TestChatSelectionLogExhaustion(t *testing.T) {
	for _, statusCode := range []int{http.StatusNotFound, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(statusCode), func(t *testing.T) {
			sink, restore := captureHandlerStructuredLog(t)
			defer restore()
			upstream := newAstraProCapturedUpstream(&http.Response{
				StatusCode: statusCode,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"error":{"message":"temporarily unavailable"}}`)),
			})
			accounts := solToolsTestAccounts(false)
			// A 404 is eligible for switching only when the local policy matches.
			if statusCode == http.StatusNotFound {
				accounts[0].Credentials["temp_unschedulable_enabled"] = true
				accounts[0].Credentials["temp_unschedulable_rules"] = []any{map[string]any{
					"error_code": float64(404), "keywords": []any{"temporarily unavailable"}, "duration_minutes": float64(1),
				}}
			}
			h, usage := chatLogHandler(t, accounts, upstream)
			c, rec := newAstraProFailoverContext(t, `{"model":"public-alias","messages":[{"role":"user","content":"hello"}],"stream":false}`)
			c.Request.URL.Path = "/v1/chat/completions"
			h.ChatCompletions(c)
			_, ids, _ := upstream.snapshot()
			require.Equal(t, []int64{1}, ids)
			require.GreaterOrEqual(t, rec.Code, 400)
			require.False(t, sink.ContainsMessageAtLevel("panic_recovered", "error"))
			require.Empty(t, usage)
			const terminal = "openai_chat_completions.account_select_failed"
			require.True(t, sink.ContainsMessageAtLevel(terminal, "warn"))
			require.False(t, sink.ContainsMessageAtLevel("openai_chat_completions.upstream_failover_switching", "warn"))
			status, ok := sink.FieldValueForMessage(terminal, "upstream_status")
			require.True(t, ok)
			require.EqualValues(t, statusCode, status)
			for _, field := range []string{"account_id", "switch_count", "excluded_account_count"} {
				v, present := sink.FieldValueForMessage(terminal, field)
				require.True(t, present, field)
				require.EqualValues(t, 1, v, field)
			}
		})
	}
}

func TestChatSelectionLogSuccessfulSwitch(t *testing.T) {
	sink, restore := captureHandlerStructuredLog(t)
	defer restore()
	response := func(status int, body string) *http.Response {
		return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}
	}
	upstream := newAstraProCapturedUpstream(
		response(503, `{"error":{"message":"temporarily unavailable"}}`),
		response(200, `{"id":"chatcmpl-test","object":"chat.completion","model":"gpt-6.1-sol","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`),
	)
	h, usage := chatLogHandler(t, solToolsTestAccounts(false, false), upstream)
	c, rec := newAstraProFailoverContext(t, `{"model":"public-alias","messages":[{"role":"user","content":"hello"}],"stream":false}`)
	c.Request.URL.Path = "/v1/chat/completions"
	h.ChatCompletions(c)
	_, ids, _ := upstream.snapshot()
	require.Equal(t, []int64{1, 2}, ids)
	require.Equal(t, http.StatusOK, rec.Code)
	require.False(t, sink.ContainsMessageAtLevel("usage_record_task_panic_recovered", "error"))
	require.Len(t, usage, 1)
	require.EqualValues(t, 2, (<-usage).AccountID)
	require.True(t, sink.ContainsMessageAtLevel("openai_chat_completions.upstream_failover_switching", "warn"))
	require.False(t, sink.ContainsMessageAtLevel("openai_chat_completions.account_select_failed", "warn"))
}

func TestChatSelectionLogNonRetryable404(t *testing.T) {
	sink, restore := captureHandlerStructuredLog(t)
	defer restore()
	upstream := newAstraProCapturedUpstream(&http.Response{
		StatusCode: 404, Header: http.Header{"Content-Type": []string{"application/json"}},
		Body: io.NopCloser(strings.NewReader(`{"error":{"message":"temporarily unavailable"}}`)),
	})
	h, usage := chatLogHandler(t, solToolsTestAccounts(false, false), upstream)
	c, rec := newAstraProFailoverContext(t, `{"model":"public-alias","messages":[{"role":"user","content":"hello"}],"stream":false}`)
	c.Request.URL.Path = "/v1/chat/completions"
	h.ChatCompletions(c)
	_, ids, _ := upstream.snapshot()
	require.Equal(t, []int64{1}, ids)
	require.GreaterOrEqual(t, rec.Code, 400)
	require.Empty(t, usage)
	require.True(t, sink.ContainsMessageAtLevel("openai_chat_completions.forward_failed", "warn"))
	require.False(t, sink.ContainsMessageAtLevel("openai_chat_completions.account_select_failed", "warn"))
}
