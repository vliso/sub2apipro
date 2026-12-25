<template>
  <span
    class="inline-flex shrink-0 items-center justify-center"
    :class="[sizeClass, iconColorClass]"
    aria-hidden="true"
  >
    <BrandSvg
      v-if="brandIconId"
      :icon-id="brandIconId"
      :branded="branded"
      class="h-full w-full"
    />

    <!-- Fallback Generic AI Node -->
    <svg
      v-else
      class="h-full w-full"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="1.8"
      stroke-linecap="round"
      stroke-linejoin="round"
    >
      <path d="M12 3 20 7.5v9L12 21 4 16.5v-9L12 3Z" />
      <path d="M12 12 20 7.5M12 12v9M12 12 4 7.5" />
    </svg>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { ModelVendorId } from '@/components/modelPlaza/catalogUtils'
import BrandSvg from '@/components/icons/BrandSvg'
import { BRAND_ICONS, BRAND_MONO_COLORS, type BrandIconId } from '@/components/icons/brandIcons'

const props = withDefaults(
  defineProps<{
    vendor: ModelVendorId
    size?: 'xs' | 'sm' | 'md' | 'lg'
    /** Use authentic 1:1 brand colors/gradients (set false inside solid inverted active pills) */
    branded?: boolean
  }>(),
  {
    size: 'md',
    branded: true,
  },
)

const brandIconId = computed<BrandIconId | null>(() => {
  if (props.vendor === 'other') return null
  return props.vendor in BRAND_ICONS ? (props.vendor as BrandIconId) : null
})

const iconColorClass = computed(() => {
  if (!props.branded) return 'text-current'
  if (brandIconId.value && BRAND_MONO_COLORS[brandIconId.value]) {
    return BRAND_MONO_COLORS[brandIconId.value]
  }
  return 'text-gray-700 dark:text-dark-200'
})

const sizeClass = computed(() => {
  switch (props.size) {
    case 'xs':
      return 'h-3.5 w-3.5'
    case 'sm':
      return 'h-4 w-4'
    case 'lg':
      return 'h-6 w-6'
    default:
      return 'h-5 w-5'
  }
})
</script>
