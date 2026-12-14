<template>
  <div
    class="flex flex-col gap-3 rounded-xl border border-gray-200 bg-gray-50/80 px-4 py-3 dark:border-dark-800 dark:bg-dark-900/90 sm:flex-row sm:items-center sm:justify-between"
  >
    <div class="min-w-0 space-y-1">
      <div class="flex flex-wrap items-center gap-2">
        <span class="text-sm font-semibold text-gray-900 dark:text-white">
          {{ group.name }}
        </span>
        <span
          class="vsve-mono-num inline-flex items-center rounded-md border border-gray-300 bg-white px-2 py-0.5 font-mono text-[11px] font-semibold text-gray-900 dark:border-dark-600 dark:bg-dark-800 dark:text-white"
        >
          {{ formatRateMultiplier(effectiveRate) }}
        </span>
        <span
          v-if="group.user_rate_multiplier != null"
          class="inline-flex items-center rounded-md bg-gray-900 px-1.5 py-0.5 text-[10px] font-medium text-white dark:bg-white dark:text-gray-950"
        >
          {{ t('portal.pricingPage.userRateBadge') }}
        </span>
        <span
          v-if="group.is_exclusive"
          class="inline-flex items-center rounded-md border border-gray-300 px-1.5 py-0.5 text-[10px] font-medium text-gray-700 dark:border-dark-600 dark:text-dark-200"
        >
          {{ t('modelPlaza.badges.exclusive') }}
        </span>
        <span
          v-if="group.subscription_type === 'subscription'"
          class="inline-flex items-center rounded-md border border-gray-300 px-1.5 py-0.5 text-[10px] font-medium text-gray-700 dark:border-dark-600 dark:text-dark-200"
        >
          {{ t('modelPlaza.badges.subscription') }}
        </span>
        <span
          v-if="group.peak_rate_enabled && group.peak_rate_multiplier !== 1"
          class="inline-flex items-center gap-1 rounded-md border border-amber-300/70 bg-amber-50 px-1.5 py-0.5 text-[10px] font-medium text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-300"
        >
          {{
            t('portal.pricingPage.peakWindowBadge', {
              start: group.peak_start,
              end: group.peak_end,
              rate: formatRateMultiplier(group.peak_rate_multiplier),
            })
          }}
        </span>
      </div>
      <p v-if="cleanDesc" class="text-xs text-gray-500 dark:text-dark-400">
        {{ cleanDesc }}
      </p>
    </div>

    <button
      type="button"
      class="shrink-0 self-start rounded-lg border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 transition-colors hover:border-gray-300 hover:text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-300 dark:hover:text-white sm:self-center"
      @click="$emit('clear')"
    >
      {{ t('portal.pricingPage.showAllGroups') }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import { formatRateMultiplier } from './catalogUtils'

const props = defineProps<{
  group: ModelPlazaGroup
}>()

defineEmits<{
  clear: []
}>()

const { t } = useI18n()

const effectiveRate = computed(() => props.group.user_rate_multiplier ?? props.group.rate_multiplier ?? 1)
const cleanDesc = computed(() => (props.group.description || '').replace(/^\[DEMO\]\s*/i, '').trim())
</script>
