<template>
  <BrandSvg
    v-if="brandIconId"
    :icon-id="brandIconId"
    :branded="false"
    :width="size"
    :height="size"
    class="shrink-0"
  />
  <span
    v-else
    class="inline-flex items-center justify-center font-bold text-gray-500"
    :style="{ width: `${size}px`, height: `${size}px`, fontSize: `${Math.round(size * 0.5)}px` }"
  >
    {{ fallbackText }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Provider } from '@/api/admin/channelMonitor'
import BrandSvg from '@/components/icons/BrandSvg'
import { BRAND_ICONS, type BrandIconId } from '@/components/icons/brandIcons'

const PROVIDER_BRAND_MAP: Record<string, BrandIconId> = {
  openai: 'openai',
  anthropic: 'anthropic',
  gemini: 'google',
  google: 'google',
  grok: 'xai',
  xai: 'xai',
  antigravity: 'antigravity',
  kimi: 'kimi',
  zhipu: 'zhipu',
  deepseek: 'deepseek',
  minimax: 'minimax',
  opencode_go: 'opencode_go',
  ollama_cloud: 'ollama',
  qwen: 'qwen',
  meta: 'meta',
  mistral: 'mistral',
  doubao: 'doubao',
  hunyuan: 'hunyuan',
  wenxin: 'wenxin',
  spark: 'spark',
  cohere: 'cohere',
  perplexity: 'perplexity',
  cline: 'cline',
  command_code: 'command_code',
}

const props = withDefaults(
  defineProps<{
    provider: Provider | string
    size?: number
  }>(),
  {
    size: 20,
  },
)

const brandIconId = computed<BrandIconId | null>(() => {
  const key = (props.provider || '').trim().toLowerCase()
  if (PROVIDER_BRAND_MAP[key]) return PROVIDER_BRAND_MAP[key]
  if (key in BRAND_ICONS) return key as BrandIconId
  return null
})

const fallbackText = computed(() =>
  (props.provider || '?').charAt(0).toUpperCase(),
)
</script>
