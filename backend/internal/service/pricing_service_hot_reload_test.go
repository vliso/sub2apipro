package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

const hotReloadCatalogJSON = `{
	"remote-model": {"litellm_provider": "test", "mode": "chat",
		"input_cost_per_token": 1e-06, "output_cost_per_token": 2e-06}
}`

func hotReloadModelJSON(name string, input, output float64) string {
	return `"` + name + `": {"litellm_provider": "test", "mode": "chat",
		"input_cost_per_token": ` + formatFloat(input) + `, "output_cost_per_token": ` + formatFloat(output) + `}`
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

// newHotReloadPricingService 在数据目录里放好目录缓存与 fallback/override 文件并完成首次加载。
// 传空串表示不配置对应文件。
func newHotReloadPricingService(t *testing.T, fallbackJSON, overrideJSON string) *PricingService {
	t.Helper()
	dir := t.TempDir()
	svc := &PricingService{cfg: &config.Config{}}
	svc.cfg.Pricing.DataDir = dir
	require.NoError(t, os.WriteFile(svc.getPricingFilePath(), []byte(hotReloadCatalogJSON), 0644))
	if fallbackJSON != "" {
		svc.cfg.Pricing.FallbackFile = filepath.Join(dir, "fallback.json")
		require.NoError(t, os.WriteFile(svc.cfg.Pricing.FallbackFile, []byte(fallbackJSON), 0644))
	}
	if overrideJSON != "" {
		svc.cfg.Pricing.OverrideFile = filepath.Join(dir, "overrides.json")
		require.NoError(t, os.WriteFile(svc.cfg.Pricing.OverrideFile, []byte(overrideJSON), 0644))
	}
	require.NoError(t, svc.loadPricingData(svc.getPricingFilePath()))
	return svc
}

func TestPricingCustomFilesFingerprint(t *testing.T) {
	svc := &PricingService{cfg: &config.Config{}}
	require.Empty(t, svc.customPricingFilesFingerprint(), "未配置文件返回空串")

	dir := t.TempDir()
	svc.cfg.Pricing.FallbackFile = filepath.Join(dir, "fallback.json")
	missing := svc.customPricingFilesFingerprint()
	require.NotEmpty(t, missing)
	require.Equal(t, missing, svc.customPricingFilesFingerprint(), "同一状态下指纹稳定")

	require.NoError(t, os.WriteFile(svc.cfg.Pricing.FallbackFile, []byte(`{}`), 0644))
	present := svc.customPricingFilesFingerprint()
	require.NotEqual(t, missing, present, "文件出现即视为变化")

	svc.cfg.Pricing.OverrideFile = filepath.Join(dir, "overrides.json")
	require.NoError(t, os.WriteFile(svc.cfg.Pricing.OverrideFile, []byte(`{}`), 0644))
	require.NotEqual(t, present, svc.customPricingFilesFingerprint(), "override 内容参与指纹")
}

func TestPricingHotReload_FallbackChangeRebuildsWithoutTouchingSyncAnchor(t *testing.T) {
	svc := newHotReloadPricingService(t, `{`+hotReloadModelJSON("custom-a", 4e-6, 8e-6)+`}`, "")
	require.InDelta(t, 4e-6, svc.pricingData["custom-a"].InputCostPerToken, 1e-12)
	require.Nil(t, svc.pricingData["custom-b"])
	require.NotEmpty(t, svc.customFilesHash)
	anchor, updated := svc.localHash, svc.lastUpdated

	require.NoError(t, os.WriteFile(svc.cfg.Pricing.FallbackFile, []byte(`{`+
		hotReloadModelJSON("custom-a", 5e-6, 8e-6)+`,`+
		hotReloadModelJSON("custom-b", 1e-6, 3e-6)+`}`), 0644))
	svc.reloadIfCustomFilesChanged()

	require.InDelta(t, 5e-6, svc.pricingData["custom-a"].InputCostPerToken, 1e-12, "改价即时生效")
	require.NotNil(t, svc.pricingData["custom-b"], "新模型即时并入")
	require.InDelta(t, 1e-6, svc.pricingData["remote-model"].InputCostPerToken, 1e-12, "目录条目不受影响")
	require.Equal(t, anchor, svc.localHash, "热重载不得改动远程同步锚点")
	require.Equal(t, updated, svc.lastUpdated)
	require.Equal(t, svc.customPricingFilesFingerprint(), svc.customFilesHash)
}

func TestPricingHotReload_UnchangedFilesSkipRebuild(t *testing.T) {
	svc := newHotReloadPricingService(t,
		`{`+hotReloadModelJSON("custom-a", 4e-6, 8e-6)+`}`,
		`{"remote-model": {"input_cost_per_token": 7e-06}}`)
	svc.pricingData["sentinel"] = &LiteLLMModelPricing{}

	svc.reloadIfCustomFilesChanged()

	require.Contains(t, svc.pricingData, "sentinel", "指纹未变时不得重建")
}

func TestPricingHotReload_OverrideChangePatchesCatalogAndAddsModels(t *testing.T) {
	svc := newHotReloadPricingService(t, "", `{"remote-model": {"input_cost_per_token": 7e-06}}`)
	require.InDelta(t, 7e-6, svc.pricingData["remote-model"].InputCostPerToken, 1e-12)

	require.NoError(t, os.WriteFile(svc.cfg.Pricing.OverrideFile, []byte(`{
		"remote-model": {"input_cost_per_token": 9e-06},
		`+hotReloadModelJSON("override-new-model", 5e-6, 1e-5)+`}`), 0644))
	svc.reloadIfCustomFilesChanged()

	require.InDelta(t, 9e-6, svc.pricingData["remote-model"].InputCostPerToken, 1e-12)
	require.InDelta(t, 2e-6, svc.pricingData["remote-model"].OutputCostPerToken, 1e-12, "未覆盖字段保持目录值")
	require.NotNil(t, svc.pricingData["override-new-model"])

	// 清空补丁：目录条目回到原价，补丁新增的模型随之消失。
	require.NoError(t, os.WriteFile(svc.cfg.Pricing.OverrideFile, []byte(`{}`), 0644))
	svc.reloadIfCustomFilesChanged()

	require.InDelta(t, 1e-6, svc.pricingData["remote-model"].InputCostPerToken, 1e-12)
	require.Nil(t, svc.pricingData["override-new-model"])
}

func TestPricingHotReload_InvalidFileKeepsCurrentDataUntilFixed(t *testing.T) {
	svc := newHotReloadPricingService(t, `{`+hotReloadModelJSON("custom-a", 4e-6, 8e-6)+`}`, "")
	before := svc.customFilesHash

	require.NoError(t, os.WriteFile(svc.cfg.Pricing.FallbackFile, []byte(`{"custom-a": {"input_cost_per_token": `), 0644))
	svc.reloadIfCustomFilesChanged()
	require.InDelta(t, 4e-6, svc.pricingData["custom-a"].InputCostPerToken, 1e-12, "半写文件不得替换数据")
	require.Equal(t, before, svc.customFilesHash, "指纹不更新，下一轮继续尝试")

	require.NoError(t, os.WriteFile(svc.cfg.Pricing.FallbackFile, []byte(`{`+hotReloadModelJSON("custom-a", 6e-6, 8e-6)+`}`), 0644))
	svc.reloadIfCustomFilesChanged()
	require.InDelta(t, 6e-6, svc.pricingData["custom-a"].InputCostPerToken, 1e-12, "文件修好后正常重建")
	require.NotEqual(t, before, svc.customFilesHash)
}

// 删除文件等于清空该层：override 补丁撤销、fallback 独有模型消失，都在下一轮比对时生效，
// 且缺失状态被记录，之后不会每轮重建。
func TestPricingHotReload_DeletedFileDropsItsLayer(t *testing.T) {
	svc := newHotReloadPricingService(t,
		`{`+hotReloadModelJSON("custom-a", 4e-6, 8e-6)+`}`,
		`{"remote-model": {"input_cost_per_token": 7e-06}}`)
	require.NotNil(t, svc.pricingData["custom-a"])
	require.InDelta(t, 7e-6, svc.pricingData["remote-model"].InputCostPerToken, 1e-12)

	require.NoError(t, os.Remove(svc.cfg.Pricing.OverrideFile))
	svc.reloadIfCustomFilesChanged()
	require.InDelta(t, 1e-6, svc.pricingData["remote-model"].InputCostPerToken, 1e-12, "删除 override 后目录条目回到原价")
	require.NotNil(t, svc.pricingData["custom-a"], "fallback 层不受影响")

	require.NoError(t, os.Remove(svc.cfg.Pricing.FallbackFile))
	svc.reloadIfCustomFilesChanged()
	require.Nil(t, svc.pricingData["custom-a"], "删除 fallback 后其独有模型消失")
	require.InDelta(t, 1e-6, svc.pricingData["remote-model"].InputCostPerToken, 1e-12, "目录条目不受影响")

	svc.pricingData["sentinel"] = &LiteLLMModelPricing{}
	svc.reloadIfCustomFilesChanged()
	require.Contains(t, svc.pricingData, "sentinel", "缺失状态已记录，不得每轮重建")

	require.NoError(t, os.WriteFile(svc.cfg.Pricing.FallbackFile, []byte(`{`+hotReloadModelJSON("custom-a", 4e-6, 8e-6)+`}`), 0644))
	svc.reloadIfCustomFilesChanged()
	require.NotNil(t, svc.pricingData["custom-a"], "文件重新出现即恢复")
}

type stubPricingRemoteClient struct {
	body      string
	hash      string
	downloads int
	hashCalls int
}

func (c *stubPricingRemoteClient) FetchPricingJSON(context.Context, string) ([]byte, error) {
	c.downloads++
	return []byte(c.body), nil
}

func (c *stubPricingRemoteClient) FetchHashText(context.Context, string) (string, error) {
	c.hashCalls++
	return c.hash, nil
}

func TestPricingSyncRetriesMismatchedCatalogUntilDataCatchesUp(t *testing.T) {
	oldBody := hotReloadCatalogJSON
	newBody := `{` + hotReloadModelJSON("remote-model", 3e-6, 6e-6) + `}`
	oldHash := fmt.Sprintf("%x", sha256.Sum256([]byte(oldBody)))
	newHash := fmt.Sprintf("%x", sha256.Sum256([]byte(newBody)))
	remote := &stubPricingRemoteClient{body: oldBody, hash: newHash}
	svc := NewPricingService(&config.Config{Pricing: config.PricingConfig{
		DataDir:   t.TempDir(),
		RemoteURL: "https://example.com/pricing.json",
		HashURL:   "https://example.com/pricing.sha256",
	}}, remote)

	// The hash endpoint has advanced, but the catalog endpoint still serves old prices.
	require.NoError(t, svc.ForceUpdate())
	require.InDelta(t, 1e-6, svc.GetModelPricing("remote-model").InputCostPerToken, 1e-12)
	require.Equal(t, oldHash, svc.localHash)
	savedHash, err := os.ReadFile(svc.getHashFilePath())
	require.NoError(t, err)
	require.Equal(t, oldHash+"\n", string(savedHash))

	// An unchanged remote hash must not suppress the later catalog download.
	remote.body = newBody
	require.NoError(t, svc.syncWithRemote())
	require.Equal(t, 2, remote.hashCalls)
	require.Equal(t, 2, remote.downloads)
	require.InDelta(t, 3e-6, svc.GetModelPricing("remote-model").InputCostPerToken, 1e-12)
	require.Equal(t, newHash, svc.localHash)
	savedBody, err := os.ReadFile(svc.getPricingFilePath())
	require.NoError(t, err)
	require.Equal(t, newBody, string(savedBody))
	savedHash, err = os.ReadFile(svc.getHashFilePath())
	require.NoError(t, err)
	require.Equal(t, newHash+"\n", string(savedHash))

	// Once both endpoints agree, normal polling skips redundant downloads.
	require.NoError(t, svc.syncWithRemote())
	require.Equal(t, 2, remote.downloads)
}

// 远程下载重建后指纹必须同步到当前文件内容，否则下一轮定时比对会多做一次无意义重载。
func TestPricingHotReload_DownloadRefreshesFingerprint(t *testing.T) {
	svc := newHotReloadPricingService(t, `{`+hotReloadModelJSON("custom-a", 4e-6, 8e-6)+`}`, "")
	svc.cfg.Pricing.RemoteURL = "https://example.com/pricing.json"
	svc.remoteClient = &stubPricingRemoteClient{body: hotReloadCatalogJSON}
	require.NoError(t, os.WriteFile(svc.cfg.Pricing.FallbackFile, []byte(`{`+hotReloadModelJSON("custom-b", 1e-6, 3e-6)+`}`), 0644))

	require.NoError(t, svc.downloadPricingData())

	require.NotNil(t, svc.pricingData["custom-b"])
	require.Nil(t, svc.pricingData["custom-a"])
	require.Equal(t, svc.customPricingFilesFingerprint(), svc.customFilesHash)

	svc.pricingData["sentinel"] = &LiteLLMModelPricing{}
	svc.reloadIfCustomFilesChanged()
	require.Contains(t, svc.pricingData, "sentinel", "下载已消化文件变化，不得再次重建")
}

// 只配置了 fallback/override 而没有 remote_url 时调度器也要运行，否则文件改动无人比对。
func TestPricingSchedulerStartsForCustomFilesWithoutRemoteURL(t *testing.T) {
	svc := NewPricingService(&config.Config{Pricing: config.PricingConfig{
		RemoteURL:    "",
		FallbackFile: filepath.Join(t.TempDir(), "fallback.json"),
	}}, nil)

	svc.startUpdateScheduler()
	done := make(chan struct{})
	go func() {
		svc.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		t.Fatal("custom file watch must keep the scheduler running")
	case <-time.After(50 * time.Millisecond):
	}

	svc.Stop()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("scheduler must exit after Stop")
	}
}

func TestPricingSyncPreservesLastGoodCatalog(t *testing.T) {
	remote := &stubPricingRemoteClient{body: hotReloadCatalogJSON}
	svc := newStartupPricingService(t, remote)
	require.NoError(t, svc.ForceUpdate())
	oldHash := svc.localHash
	for _, body := range []string{`{`, `{}`, `{"sample_spec":{}}`} {
		remote.body = body
		require.Error(t, svc.ForceUpdate())
		require.Equal(t, oldHash, svc.localHash)
		contents, err := os.ReadFile(svc.getPricingFilePath())
		require.NoError(t, err)
		require.Equal(t, hotReloadCatalogJSON, string(contents))
	}
	remote.body = "{" + hotReloadModelJSON("remote-model", 3e-6, 6e-6) + "}"
	// A directory at the destination forces rename to fail even as root.
	oldFile := svc.getPricingFilePath() + ".old"
	require.NoError(t, os.Rename(svc.getPricingFilePath(), oldFile))
	require.NoError(t, os.Mkdir(svc.getPricingFilePath(), 0700))
	require.ErrorContains(t, svc.ForceUpdate(), "save pricing catalog")
	require.Equal(t, oldHash, svc.localHash)
	require.InDelta(t, 1e-6, svc.GetModelPricing("remote-model").InputCostPerToken, 1e-12)
	hash, err := os.ReadFile(svc.getHashFilePath())
	require.NoError(t, err)
	require.Equal(t, oldHash+"\n", string(hash))
	leftovers, err := filepath.Glob(filepath.Join(svc.cfg.Pricing.DataDir, ".pricing-*"))
	require.NoError(t, err)
	require.Empty(t, leftovers)
	require.NoError(t, os.Remove(svc.getPricingFilePath()))
	require.NoError(t, os.Rename(oldFile, svc.getPricingFilePath()))
	remote.hash = fmt.Sprintf("%X", sha256.Sum256([]byte(remote.body)))
	require.NoError(t, svc.syncWithRemote())
	require.InDelta(t, 3e-6, svc.GetModelPricing("remote-model").InputCostPerToken, 1e-12)
	n := remote.downloads
	require.NoError(t, svc.syncWithRemote())
	require.Equal(t, n, remote.downloads)
}

func TestPricingSyncRejectsInvalidCustomLayerAndKeepsLastGoodCatalog(t *testing.T) {
	remote := &stubPricingRemoteClient{body: hotReloadCatalogJSON}
	svc := newStartupPricingService(t, remote)
	require.NoError(t, svc.ForceUpdate())
	oldHash := svc.localHash
	oldBody, err := os.ReadFile(svc.getPricingFilePath())
	require.NoError(t, err)

	svc.cfg.Pricing.OverrideFile = filepath.Join(svc.cfg.Pricing.DataDir, "override.json")
	require.NoError(t, os.WriteFile(svc.cfg.Pricing.OverrideFile, []byte(`{"remote-model":"invalid-patch"}`), 0600))
	remote.body = `{` + hotReloadModelJSON("remote-model", 9e-6, 18e-6) + `}`

	require.ErrorContains(t, svc.ForceUpdate(), "validate custom pricing files")
	require.Equal(t, oldHash, svc.localHash)
	currentBody, err := os.ReadFile(svc.getPricingFilePath())
	require.NoError(t, err)
	require.Equal(t, oldBody, currentBody)
	require.InDelta(t, 1e-6, svc.GetModelPricing("remote-model").InputCostPerToken, 1e-12)

	require.NoError(t, os.WriteFile(svc.cfg.Pricing.OverrideFile, []byte(`{"remote-model":{"input_cost_per_token":0.000003}}`), 0600))
	require.NoError(t, svc.ForceUpdate())
	require.InDelta(t, 3e-6, svc.GetModelPricing("remote-model").InputCostPerToken, 1e-12)
}

func TestPricingStartupKeepsValidCacheWithMalformedOptionalLayer(t *testing.T) {
	remote := &stubPricingRemoteClient{}
	svc := newStartupPricingService(t, remote)
	svc.cfg.Pricing.HashURL = ""
	svc.cfg.Pricing.UpdateIntervalHours = 24
	svc.cfg.Pricing.OverrideFile = filepath.Join(svc.cfg.Pricing.DataDir, "override.json")
	require.NoError(t, os.WriteFile(svc.cfg.Pricing.OverrideFile, []byte("{"), 0600))
	require.NoError(t, svc.Initialize())
	defer svc.Stop()
	require.Zero(t, remote.downloads)
	require.NotNil(t, svc.GetModelPricing("remote-model"))
}

func TestPricingInvalidFallbackPreservesCachedCatalog(t *testing.T) {
	svc := newStartupPricingService(t, &stubPricingRemoteClient{})
	svc.cfg.Pricing.FallbackFile = filepath.Join(svc.cfg.Pricing.DataDir, "fallback.json")
	for _, malformed := range []string{"{", "null", "{}", "[]"} {
		require.NoError(t, os.WriteFile(svc.cfg.Pricing.FallbackFile, []byte(malformed), 0600))
		require.Error(t, svc.useFallbackPricing())
		cached, err := os.ReadFile(svc.getPricingFilePath())
		require.NoError(t, err)
		require.Equal(t, hotReloadCatalogJSON, string(cached))
	}
	require.NoError(t, os.WriteFile(svc.cfg.Pricing.FallbackFile, []byte(hotReloadCatalogJSON), 0600))
	require.NoError(t, svc.useFallbackPricing())
	require.NotNil(t, svc.GetModelPricing("remote-model"))
}

func TestPricingBundledGeminiPreviewTTSBilling(t *testing.T) {
	cfg := &config.Config{}
	cfg.Pricing.DataDir = t.TempDir()
	cfg.Pricing.FallbackFile = filepath.Join("..", "..", "resources", "model-pricing", "model_prices_and_context_window.json")
	svc := NewPricingService(cfg, nil)
	require.NoError(t, svc.useFallbackPricing())
	billing := NewBillingService(cfg, svc)
	for _, tc := range []struct {
		model         string
		input, output float64
	}{
		{"gemini-2.5-pro-preview-tts", 0.001, 0.04},
		{"gemini-2.5-flash-preview-tts", 0.0005, 0.02},
	} {
		t.Run(tc.model, func(t *testing.T) {
			p := svc.GetIdentifiedModelPricing(tc.model)
			require.NotNil(t, p)
			require.Zero(t, p.LongContextInputTokenThreshold)
			cost, err := billing.CalculateCost(tc.model, UsageTokens{InputTokens: 1000, OutputTokens: 2000}, 1)
			require.NoError(t, err)
			require.InDelta(t, tc.input, cost.InputCost, 1e-12)
			require.InDelta(t, tc.output, cost.OutputCost, 1e-12)
			require.InDelta(t, tc.input+tc.output, cost.TotalCost, 1e-12)
		})
	}
}
