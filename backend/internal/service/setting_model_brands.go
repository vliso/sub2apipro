package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	SettingKeyModelBrands = "model_brands"
	MaxModelBrandBytes    = 2 << 20
	maxModelBrandPNGBytes = 128 << 10
	modelBrandPNGPrefix   = "data:image/png;base64,"
)

type ModelBrandSettings struct {
	Items []ModelBrand `json:"items"`
}

// All fields here are public. Never include channel or account metadata.
type ModelBrand struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Name     string   `json:"name"`
	Vendor   string   `json:"vendor"`
	LightPNG string   `json:"light_png"`
	DarkPNG  string   `json:"dark_png"`
	Aliases  []string `json:"aliases"`
	Prefixes []string `json:"prefixes"`
}

// Keep in sync with frontend/src/components/icons/brandIcons.ts.
var builtinModelBrands = func() map[string]bool {
	ids := strings.Fields(`
		wan openai deepseek qwen kimi zhipu minimax meta mistral doubao hunyuan wenxin spark
		cohere perplexity yi stepfun baichuan midjourney flux stability kling suno runway
		luma ideogram amazon nvidia microsoft ollama openrouter jina cloudflare ai360 dify
		coze cline antigravity opencode_go command_code claude gemini grok google anthropic
		xai bytedance moonshot tencent baidu mimo hailuo sora veo gemma alibaba seedance seedream imagen
	`)
	result := make(map[string]bool, len(ids))
	for _, id := range ids {
		result[id] = true
	}
	return result
}()

var customModelBrandID = regexp.MustCompile(`^custom-[a-z0-9_-]{1,57}$`)

func validModelBrandPNG(value string) bool {
	if value == "" {
		return true
	}
	payload, ok := strings.CutPrefix(value, modelBrandPNGPrefix)
	if !ok || len(payload) > base64.StdEncoding.EncodedLen(maxModelBrandPNGBytes) || strings.ContainsAny(payload, "\r\n") {
		return false
	}
	data, err := base64.StdEncoding.Strict().DecodeString(payload)
	if err != nil || len(data) > maxModelBrandPNGBytes {
		return false
	}
	// Check dimensions before allocating pixel buffers, then reject truncated images.
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 32 || cfg.Height < 32 || cfg.Width > 512 || cfg.Height > 512 {
		return false
	}
	reader := bytes.NewReader(data)
	_, err = png.Decode(reader)
	return err == nil && reader.Len() == 0
}

func normalizeBrandRules(rules []string, seen map[string]bool) ([]string, error) {
	if len(rules) > 64 {
		return nil, errors.New("at most 64 rules are allowed")
	}
	out := make([]string, 0, len(rules))
	for _, rule := range rules {
		key := strings.ToLower(strings.TrimSpace(rule))
		// These are literal IDs, not regular expressions. Match the browser's
		// validation while allowing punctuation used by provider namespaces.
		if key == "" || utf8.RuneCountInString(key) > 128 || strings.ContainsAny(key, "*?\uFEFF") ||
			strings.IndexFunc(key, unicode.IsSpace) >= 0 || strings.IndexFunc(rule, unicode.IsControl) >= 0 {
			return nil, errors.New("invalid model ID or prefix (1–128 characters)")
		}
		if seen[key] {
			return nil, errors.New("duplicate rule")
		}
		seen[key] = true
		out = append(out, key)
	}
	return out, nil
}

func (cfg *ModelBrandSettings) normalize() error {
	if cfg == nil || cfg.Items == nil || len(cfg.Items) > 100 {
		return errors.New("items must be an array with at most 100 entries")
	}
	ids, aliases, prefixes := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for i := range cfg.Items {
		item := &cfg.Items[i]
		custom := customModelBrandID.MatchString(item.ID)
		if (!custom && !builtinModelBrands[item.ID]) || ids[item.ID] {
			return fmt.Errorf("items[%d]: invalid or duplicate id", i)
		}
		ids[item.ID] = true
		if item.Kind != "product" && item.Kind != "vendor" {
			return fmt.Errorf("items[%d]: kind must be product or vendor", i)
		}
		item.Name = strings.TrimSpace(item.Name)
		item.Vendor = strings.TrimSpace(item.Vendor)
		if item.Name == "" || utf8.RuneCountInString(item.Name) > 64 || strings.IndexFunc(item.Name, unicode.IsControl) >= 0 {
			return fmt.Errorf("items[%d]: invalid name", i)
		}
		if (item.Kind == "product" && item.Vendor == "") || utf8.RuneCountInString(item.Vendor) > 64 || strings.IndexFunc(item.Vendor, unicode.IsControl) >= 0 {
			return fmt.Errorf("items[%d]: invalid vendor", i)
		}
		var err error
		if item.Aliases, err = normalizeBrandRules(item.Aliases, aliases); err != nil {
			return fmt.Errorf("items[%d].aliases: %w", i, err)
		}
		if item.Prefixes, err = normalizeBrandRules(item.Prefixes, prefixes); err != nil {
			return fmt.Errorf("items[%d].prefixes: %w", i, err)
		}
		if (custom && item.LightPNG == "") || !validModelBrandPNG(item.LightPNG) || !validModelBrandPNG(item.DarkPNG) {
			return fmt.Errorf("items[%d]: expected PNG data URL, 32–512 px per side and at most 128 KiB, with light_png required for custom brands", i)
		}
	}
	return nil
}

// Always consult the shared setting for cross-instance updates. Cache only its last
// validated representation so repeated public requests don't decompress every image.
type modelBrandSnapshot struct {
	digest [sha256.Size]byte
	body   json.RawMessage
	etag   string
}

func (s *SettingService) GetModelBrands(ctx context.Context) (json.RawMessage, string, error) {
	// Coalesce concurrent reads with a detached timeout context so a disconnecting
	// client cannot fail concurrent callers, and return the immutable cached slice
	// without copying up to 2 MiB on every request.
	res, err, _ := s.modelBrandSF.Do("model_brands", func() (any, error) {
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		value, err := s.settingRepo.GetValue(loadCtx, SettingKeyModelBrands)
		if errors.Is(err, ErrSettingNotFound) {
			value = `{"items":[]}`
		} else if err != nil {
			return nil, err
		}
		if len(value) > MaxModelBrandBytes {
			return nil, errors.New("stored model brands exceed size limit")
		}
		digest := sha256.Sum256([]byte(value))
		if cached := s.modelBrandCache.Load(); cached != nil && cached.digest == digest {
			return cached, nil
		}
		var cfg ModelBrandSettings
		if json.Unmarshal([]byte(value), &cfg) != nil || cfg.normalize() != nil {
			return nil, errors.New("invalid stored model brands")
		}
		body, err := json.Marshal(cfg)
		if err != nil {
			return nil, err
		}
		etag := fmt.Sprintf(`"%x"`, sha256.Sum256(body))
		snap := &modelBrandSnapshot{digest: digest, body: body, etag: etag}
		s.modelBrandCache.Store(snap)
		return snap, nil
	})
	if err != nil {
		return nil, "", err
	}
	snap, ok := res.(*modelBrandSnapshot)
	if !ok || snap == nil {
		return nil, "", fmt.Errorf("invalid model brand snapshot %T", res)
	}
	return snap.body, snap.etag, nil
}

func (s *SettingService) UpdateModelBrands(ctx context.Context, cfg *ModelBrandSettings) error {
	if err := cfg.normalize(); err != nil {
		return infraerrors.BadRequest("INVALID_MODEL_BRANDS", err.Error())
	}
	body, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	if len(body) > MaxModelBrandBytes {
		return infraerrors.BadRequest("INVALID_MODEL_BRANDS", "model brands exceed 2 MiB")
	}
	return s.settingRepo.Set(ctx, SettingKeyModelBrands, string(body))
}
