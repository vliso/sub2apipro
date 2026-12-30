<template>
  <BrandSvg
    v-if="brandIconId"
    :icon-id="brandIconId"
    branded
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
import { resolvePlatformBrand } from '@/components/icons/brandIcons'

const props = withDefaults(
  defineProps<{
    provider: Provider | string
    size?: number
  }>(),
  {
    size: 20,
  },
)

const brandIconId = computed(() => resolvePlatformBrand(props.provider))

const fallbackText = computed(() =>
  (props.provider || '?').charAt(0).toUpperCase(),
)
</script>
