package service

import (
	"cmp"
	"slices"
)

// 仅持久化核价使用的数值，不缓存完整上游目录或模型策略。
// 省略零值，比较时缺省为 0，与解析后的目录字段一致。
type pricingAuditBaseline map[string]map[string]float64

func snapshotAuditRates(data map[string]*LiteLLMModelPricing) pricingAuditBaseline {
	out := make(pricingAuditBaseline, len(data))
	for model, p := range data {
		if p == nil {
			continue
		}
		card := make(map[string]float64)
		add := func(field string, value float64) {
			if value != 0 {
				card[field] = value
			}
		}
		add("input", p.InputCostPerToken)
		add("output", p.OutputCostPerToken)
		add("input_priority", p.InputCostPerTokenPriority)
		add("output_priority", p.OutputCostPerTokenPriority)
		add("cache_read", p.CacheReadInputTokenCost)
		add("cache_write", p.CacheCreationInputTokenCost)
		add("cache_read_priority", p.CacheReadInputTokenCostPriority)
		add("cache_write_priority", p.CacheCreationInputTokenCostPriority)
		add("cache_write_above_1h", p.CacheCreationInputTokenCostAbove1hr)
		add("cache_storage_hour", p.CacheStorageCostPerTokenPerHour)
		add("image_input", p.InputCostPerImageToken)
		add("image_output", p.OutputCostPerImageToken)
		add("image_cache_read", p.CacheReadInputImageTokenCost)
		add("per_image", p.OutputCostPerImage)
		add("long_input_multiplier", p.LongContextInputCostMultiplier)
		add("long_output_multiplier", p.LongContextOutputCostMultiplier)
		add("long_threshold", float64(p.LongContextInputTokenThreshold))
		out[model] = card
	}
	return out
}

// 仅比较两次均存在的价卡。一个模型只占一行，混合涨跌保留逐字段明细。
func diffAuditRates(before, after pricingAuditBaseline) ([]PricingPriceChange, int) {
	var changes []PricingPriceChange
	increases := 0
	for model, next := range after {
		prev, exists := before[model]
		if !exists {
			continue
		}
		var fields []PricingRateChange
		increased := false
		compare := func(field string) {
			old, current := prev[field], next[field]
			if old == current {
				return
			}
			up := current > old
			// 长上下文加价起点越低，覆盖范围越大。0 表示原来没有阶梯。
			if field == "long_threshold" {
				up = current > 0 && (old == 0 || current < old)
			}
			direction := "decreased"
			if up {
				direction = "increased"
				increased = true
			}
			fields = append(fields, PricingRateChange{Field: field, Old: old, New: current, Direction: direction})
		}
		for field := range next {
			compare(field)
		}
		for field := range prev {
			if _, ok := next[field]; !ok {
				compare(field)
			}
		}
		if len(fields) == 0 {
			continue
		}
		slices.SortFunc(fields, func(a, b PricingRateChange) int { return cmp.Compare(a.Field, b.Field) })
		direction := "decreased"
		if increased {
			direction = "increased"
			increases++
		}
		changes = append(changes, PricingPriceChange{
			Model: model, Direction: direction,
			OldInputPrice: prev["input"], NewInputPrice: next["input"],
			OldOutputPrice: prev["output"], NewOutputPrice: next["output"],
			RateChanges: fields,
		})
	}
	slices.SortFunc(changes, func(a, b PricingPriceChange) int {
		if a.Direction != b.Direction {
			if a.Direction == "increased" {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Model, b.Model)
	})
	// 涨价模型全量保留，只有降价项受 50 条展示限制。
	return changes[:min(len(changes), max(50, increases))], increases
}
