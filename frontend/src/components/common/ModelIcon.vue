<template>
  <span
    v-if="brandIconId"
    class="model-icon inline-flex shrink-0 items-center justify-center"
    :class="brandColorClass"
    :style="{ width: size, height: size }"
    aria-hidden="true"
  >
    <BrandSvg :icon-id="brandIconId" :branded="true" class="h-full w-full" />
  </span>
  <span
    v-else
    class="model-icon-fallback"
    :style="{ width: size, height: size, fontSize: `calc(${size} * 0.52)` }"
    aria-hidden="true"
  >
    {{ fallbackText }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import BrandSvg from '@/components/icons/BrandSvg'
import { BRAND_ICONS, BRAND_MONO_COLORS, type BrandIconId } from '@/components/icons/brandIcons'
import { detectVendor } from '@/components/modelPlaza/catalogUtils'

const props = withDefaults(
  defineProps<{
    model: string
    size?: string
  }>(),
  {
    size: '18px',
  },
)

const fallbackText = computed(() => (props.model || '?').charAt(0).toUpperCase())

const brandIconId = computed<BrandIconId | null>(() => {
  const lower = (props.model || '').trim().toLowerCase()
  if (!lower) return null

  // Direct platform/ecosystem model prefixes outside standard ModelVendorId
  if (lower.includes('@cf/') || lower.includes('cloudflare')) return 'cloudflare'
  if (lower.includes('openrouter')) return 'openrouter'
  if (lower.includes('360gpt') || lower.includes('ai360') || lower.startsWith('360')) return 'ai360'
  if (lower.includes('dify')) return 'dify'
  if (lower.includes('coze')) return 'coze'

  const vendor = detectVendor(props.model, '')
  if (vendor !== 'other' && vendor in BRAND_ICONS) {
    return vendor as BrandIconId
  }
  return null
})

const brandColorClass = computed(() => {
  if (!brandIconId.value) return 'text-gray-700 dark:text-dark-200'
  return BRAND_MONO_COLORS[brandIconId.value] ?? 'text-gray-900 dark:text-white'
})
</script>

<style scoped>
.model-icon {
  flex-shrink: 0;
}
.model-icon-fallback {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 5px;
  border: 1px solid var(--vsve-kumo-hairline, rgba(0, 0, 0, 0.1));
  background: var(--vsve-kumo-elevated, #f4f4f5);
  color: var(--vsve-kumo-ink, #18181b);
  font-weight: 600;
  flex-shrink: 0;
}
</style>
