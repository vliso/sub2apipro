package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/png"
	"strings"
	"testing"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func testBrandPNG(t *testing.T, width, height int) string {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, png.Encode(&out, image.NewNRGBA(image.Rect(0, 0, width, height))))
	return modelBrandPNGPrefix + base64.StdEncoding.EncodeToString(out.Bytes())
}

func TestModelBrandValidation(t *testing.T) {
	ctx := context.Background()
	repo := &panelRateLimitSettingRepo{}
	svc := NewSettingService(repo, nil)
	brand := ModelBrand{
		ID: "custom-team_1", Kind: "product", Name: strings.Repeat("名", 64), Vendor: "厂商",
		LightPNG: testBrandPNG(t, 32, 512), DarkPNG: testBrandPNG(t, 512, 32),
		Aliases: []string{"  Vendor/模型-V2.0:XL_1+2@3 ", strings.Repeat("a", 128)}, Prefixes: []string{"foo-"},
	}
	other := ModelBrand{ID: "anthropic", Kind: "vendor", Name: "Anthropic", Aliases: []string{"foo-"}, Prefixes: []string{"foo-v2-"}}
	cfg := ModelBrandSettings{Items: []ModelBrand{brand, other}}
	require.NoError(t, svc.UpdateModelBrands(ctx, &cfg))
	require.Equal(t, "vendor/模型-v2.0:xl_1+2@3", cfg.Items[0].Aliases[0])
	saved := repo.values[SettingKeyModelBrands]
	require.NotEmpty(t, saved)
	require.Len(t, builtinModelBrands, 59)
	for _, tc := range []struct {
		name   string
		change func(*ModelBrand)
	}{
		{"unknown ID", func(b *ModelBrand) { b.ID = "invented" }},
		{"empty suffix", func(b *ModelBrand) { b.ID = "custom-" }},
		{"uppercase suffix", func(b *ModelBrand) { b.ID = "custom-Brand" }},
		{"long suffix", func(b *ModelBrand) { b.ID = "custom-" + strings.Repeat("a", 58) }},
		{"duplicate ID", func(b *ModelBrand) { b.ID = other.ID }},
		{"invalid kind", func(b *ModelBrand) { b.Kind = "channel" }},
		{"empty name", func(b *ModelBrand) { b.Name = " " }},
		{"long name", func(b *ModelBrand) { b.Name = strings.Repeat("名", 65) }},
		{"empty vendor", func(b *ModelBrand) { b.Vendor = "" }},
		{"long vendor", func(b *ModelBrand) { b.Vendor = strings.Repeat("a", 65) }},
		{"duplicate alias", func(b *ModelBrand) { b.Aliases = []string{"FOO- "} }},
		{"duplicate prefix", func(b *ModelBrand) { b.Prefixes = []string{" FOO-v2-"} }},
		{"duplicate within item", func(b *ModelBrand) { b.Aliases = []string{"abc", "ABC"} }},
		{"empty rule", func(b *ModelBrand) { b.Aliases = []string{"  "} }},
		{"space", func(b *ModelBrand) { b.Prefixes = []string{"foo bar"} }},
		{"control", func(b *ModelBrand) { b.Aliases = []string{"foo\n"} }},
		{"wildcard", func(b *ModelBrand) { b.Prefixes = []string{"foo-*"} }},
		{"question wildcard", func(b *ModelBrand) { b.Prefixes = []string{"foo-?"} }},
		{"rule length", func(b *ModelBrand) { b.Prefixes = []string{strings.Repeat("a", 129)} }},
		{"rule count", func(b *ModelBrand) { b.Aliases = make([]string, 65) }},
		{"missing light", func(b *ModelBrand) { b.LightPNG = "" }},
		{"external URL", func(b *ModelBrand) { b.DarkPNG = "https://example.org/icon.png" }},
		{"other format", func(b *ModelBrand) { b.LightPNG = "data:image/svg+xml;base64,PHN2Zy8+" }},
		{"not PNG", func(b *ModelBrand) { b.LightPNG = modelBrandPNGPrefix + "PHN2Zy8+" }},
		{"malformed base64", func(b *ModelBrand) { b.LightPNG = modelBrandPNGPrefix + "!" }},
		{"truncated PNG", func(b *ModelBrand) { b.LightPNG = b.LightPNG[:len(b.LightPNG)-12] }},
		{"too narrow", func(b *ModelBrand) { b.DarkPNG = testBrandPNG(t, 31, 100) }},
		{"too tall", func(b *ModelBrand) { b.DarkPNG = testBrandPNG(t, 100, 513) }},
		{"oversize", func(b *ModelBrand) { b.DarkPNG = modelBrandPNGPrefix + strings.Repeat("A", 180000) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := brand
			tc.change(&candidate)
			err := svc.UpdateModelBrands(ctx, &ModelBrandSettings{Items: []ModelBrand{candidate, other}})
			require.True(t, infraerrors.IsBadRequest(err), "%v", err)
			require.Equal(t, saved, repo.values[SettingKeyModelBrands])
		})
	}
	for _, invalid := range []*ModelBrandSettings{nil, {}, {Items: make([]ModelBrand, 101)}} {
		require.True(t, infraerrors.IsBadRequest(svc.UpdateModelBrands(ctx, invalid)))
	}
}

func TestModelBrandPublicCacheTracksSharedSetting(t *testing.T) {
	ctx := context.Background()
	repo := &panelRateLimitSettingRepo{}
	reader, writer := NewSettingService(repo, nil), NewSettingService(repo, nil)
	body, emptyTag, err := reader.GetModelBrands(ctx)
	require.NoError(t, err)
	require.JSONEq(t, `{"items":[]}`, string(body))
	items := make([]ModelBrand, 100)
	icon := testBrandPNG(t, 32, 32)
	for i := range items {
		items[i] = ModelBrand{ID: fmt.Sprintf("custom-%d", i), Name: "vendor", Kind: "vendor", LightPNG: icon}
	}
	require.NoError(t, writer.UpdateModelBrands(ctx, &ModelBrandSettings{Items: items}))
	body, tag, err := reader.GetModelBrands(ctx)
	require.NoError(t, err)
	require.NotEqual(t, emptyTag, tag)
	require.JSONEq(t, repo.values[SettingKeyModelBrands], string(body))
	for i := range items {
		for j := 0; j < 64; j++ {
			items[i].Aliases = append(items[i].Aliases, fmt.Sprintf("%d-%d-%s", i, j, strings.Repeat("名", 120)))
		}
	}
	require.True(t, infraerrors.IsBadRequest(writer.UpdateModelBrands(ctx, &ModelBrandSettings{Items: items})))
	require.JSONEq(t, repo.values[SettingKeyModelBrands], string(body))
	require.NoError(t, repo.Set(ctx, SettingKeyModelBrands, `{"items":[],"private":"hidden"}`))
	body, tag, err = reader.GetModelBrands(ctx)
	require.NoError(t, err)
	require.Equal(t, emptyTag, tag)
	require.JSONEq(t, `{"items":[]}`, string(body))
	require.NoError(t, repo.Set(ctx, SettingKeyModelBrands, `{"items":null}`))
	_, _, err = reader.GetModelBrands(ctx)
	require.Error(t, err)
	repo.getValueErr = errors.New("unavailable")
	_, _, err = reader.GetModelBrands(ctx)
	require.ErrorIs(t, err, repo.getValueErr)
}
