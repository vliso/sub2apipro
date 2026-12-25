<template>
  <!-- Unified official 1:1 platform brand mark (inherits currentColor) -->
  <BrandSvg
    v-if="brandIconId"
    :icon-id="brandIconId"
    :branded="false"
    :class="sizeClass"
  />
  <!-- Composite group icon -->
  <svg
    v-else-if="platform === 'composite'"
    :class="sizeClass"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    aria-hidden="true"
  >
    <circle cx="6" cy="12" r="3" />
    <circle cx="18" cy="6" r="3" />
    <circle cx="18" cy="18" r="3" />
    <path stroke-linecap="round" stroke-linejoin="round" d="M8.7 10.7 15.3 7.3M8.7 13.3l6.6 3.4" />
  </svg>
  <!-- Fallback: generic platform icon -->
  <svg v-else :class="sizeClass" fill="currentColor" viewBox="0 0 24 24" aria-hidden="true">
    <path
      d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 17.93c-3.95-.49-7-3.85-7-7.93 0-.62.08-1.21.21-1.79L9 15v1c0 1.1.9 2 2 2v1.93zm6.9-2.54c-.26-.81-1-1.39-1.9-1.39h-1v-3c0-.55-.45-1-1-1H8v-2h2c.55 0 1-.45 1-1V7h2c1.1 0 2-.9 2-2v-.41c2.93 1.19 5 4.06 5 7.41 0 2.08-.8 3.97-2.1 5.39z"
    />
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { GroupPlatform } from '@/types'
import BrandSvg from '@/components/icons/BrandSvg'
import type { BrandIconId } from '@/components/icons/brandIcons'

interface Props {
  platform?: GroupPlatform
  size?: 'xs' | 'sm' | 'md' | 'lg'
}

const props = withDefaults(defineProps<Props>(), {
  size: 'sm',
})

const PLATFORM_BRAND_MAP: Record<string, BrandIconId> = {
  anthropic: 'anthropic',
  openai: 'openai',
  gemini: 'google',
  antigravity: 'antigravity',
  grok: 'xai',
  kimi: 'kimi',
  zhipu: 'zhipu',
  minimax: 'minimax',
  opencode_go: 'opencode_go',
  ollama_cloud: 'ollama',
  deepseek: 'deepseek',
  command_code: 'command_code',
  cline: 'cline',
}

const brandIconId = computed<BrandIconId | null>(() => {
  if (!props.platform) return null
  return PLATFORM_BRAND_MAP[props.platform] ?? null
})

const sizeClass = computed(() => {
  const sizes = {
    xs: 'w-3 h-3',
    sm: 'w-3.5 h-3.5',
    md: 'w-4 h-4',
    lg: 'w-5 h-5',
  }
  return sizes[props.size] + ' flex-shrink-0'
})
</script>
