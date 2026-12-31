<template>
  <span
    class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium"
    :class="statusClass"
  >
    {{ statusLabel }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { OrderStatus } from '@/types/payment'
import { getOrderStatusInfo } from './orderStatus'

const props = defineProps<{
  status: OrderStatus
}>()

const { t } = useI18n()

const statusLabel = computed(() => {
  const entry = getOrderStatusInfo(props.status)
  return entry ? t(entry.key) : props.status
})

const statusClass = computed(() => {
  const entry = getOrderStatusInfo(props.status)
  return entry?.class ?? 'bg-gray-100 text-gray-800 dark:bg-gray-900/30 dark:text-gray-400'
})
</script>
