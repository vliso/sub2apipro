<template>
  <span
    class="inline-flex shrink-0 items-center justify-center"
    :class="sizeClass"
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
import type { BrandIconId } from '@/components/icons/brandIcons'
import { customVendorMark, resolveModelBrand } from '@/utils/modelBrand'

const props = withDefaults(
  defineProps<{
    vendor?: ModelVendorId
    model?: string
    size?: 'xs' | 'sm' | 'list' | 'md' | 'lg' | 'detail'
    /** Use the color variant where available. */
    branded?: boolean
  }>(),
  {
    vendor: 'other',
    size: 'md',
    branded: true,
  },
)

// Vendor labels in the catalog refer to the parent, not the flagship product.
const vendorMarks: Partial<Record<ModelVendorId, BrandIconId>> = {
  doubao: 'bytedance', kimi: 'moonshot', hunyuan: 'tencent', wenxin: 'baidu', qwen: 'alibaba',
}

const brandIconId = computed<string | null>(() => {
  if (props.model !== undefined) return resolveModelBrand(props.model)
  if (props.vendor.startsWith('brand:')) return customVendorMark(props.vendor.slice(6))
  return props.vendor === 'other' ? null : vendorMarks[props.vendor] ?? props.vendor
})

const sizeClass = computed(() => {
  switch (props.size) {
    case 'xs':
      return 'h-3.5 w-3.5'
    case 'sm':
      return 'h-4 w-4'
    case 'list':
      return 'h-[18px] w-[18px]'
    case 'detail':
      return 'h-[26px] w-[26px] sm:h-8 sm:w-8'
    case 'lg':
      return 'h-6 w-6'
    default:
      return 'h-5 w-5'
  }
})
</script>
