<template>
  <div class="overflow-hidden rounded-xl bg-[var(--vsve-kumo-hairline)] ring-1 ring-[var(--vsve-kumo-hairline)]">
    <div class="grid grid-cols-1 gap-px sm:grid-cols-2 lg:grid-cols-4">
      <!-- Total Requests -->
      <div class="bg-[var(--vsve-kumo-base)] px-5 py-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">
          {{ t('usage.totalRequests') }}
        </p>
        <p class="vsve-mono-num mt-1.5 font-mono text-2xl font-semibold tracking-tight text-gray-950 dark:text-white">
          {{ stats?.total_requests?.toLocaleString() || '0' }}
        </p>
        <p class="mt-1 text-[11px] text-gray-400 dark:text-dark-500">
          {{ t('usage.inSelectedRange') }}
        </p>
      </div>

      <!-- Total Tokens + Cache Breakdown -->
      <div class="bg-[var(--vsve-kumo-base)] px-5 py-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">
          {{ t('usage.totalTokens') }}
        </p>
        <p class="vsve-mono-num mt-1.5 font-mono text-2xl font-semibold tracking-tight text-gray-950 dark:text-white">
          {{ formatTokens(stats?.total_tokens || 0) }}
        </p>
        <p class="vsve-mono-num mt-1 flex flex-wrap items-center gap-x-1 text-[11px] text-gray-500 dark:text-dark-400">
          <span>{{ t('usage.in') }} {{ formatTokens(stats?.total_input_tokens || 0) }}</span>
          <span>/</span>
          <span>{{ t('usage.out') }} {{ formatTokens(stats?.total_output_tokens || 0) }}</span>
          <span>/</span>
          <HelpTooltip width-class="w-56">
            <template #trigger>
              <span class="inline-flex cursor-help items-center gap-0.5 underline decoration-dotted underline-offset-2">
                <span>{{ cacheLabel() }}: {{ formatTokens(stats?.total_cache_tokens || 0) }}</span>
              </span>
            </template>
            <span class="mb-2 block font-medium">{{ cacheDetailLabel() }}</span>
            <span class="flex items-center justify-between gap-3 text-gray-300">
              <span>{{ t('usage.cacheCreationTokensLabel') }}</span>
              <span class="tabular-nums">
                {{ formatTokens(stats?.total_cache_creation_tokens || 0) }}
              </span>
            </span>
            <span class="mt-1 flex items-center justify-between gap-3 text-gray-300">
              <span>{{ t('usage.cacheReadTokensLabel') }}</span>
              <span class="tabular-nums">
                {{ formatTokens(stats?.total_cache_read_tokens || 0) }}
              </span>
            </span>
          </HelpTooltip>
        </p>
      </div>

      <!-- Total Cost -->
      <div class="bg-[var(--vsve-kumo-base)] px-5 py-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">
          {{ t('usage.totalCost') }}
        </p>
        <p class="vsve-mono-num mt-1.5 font-mono text-2xl font-semibold tracking-tight text-gray-950 dark:text-white">
          {{ formatSiteCost(stats?.total_actual_cost || 0, 4) }}
        </p>
        <p class="vsve-mono-num mt-1 text-[11px] text-gray-500 dark:text-dark-400">
          <template v-if="showAccountCost && totalAccountCost != null">
            <span class="text-gray-700 dark:text-dark-200">{{ t('usage.accountCost') }} {{ formatSiteCost(totalAccountCost, 4) }}</span>
            <span> · </span>
          </template>
          <span>
            {{ t('usage.standardCost') }}
            <span :class="{ 'line-through': strikeStandardCost }">{{ formatSiteCost(stats?.total_cost || 0, 4) }}</span>
          </span>
        </p>
      </div>

      <!-- Avg Duration -->
      <div class="bg-[var(--vsve-kumo-base)] px-5 py-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">
          {{ t('usage.avgDuration') }}
        </p>
        <p class="vsve-mono-num mt-1.5 font-mono text-2xl font-semibold tracking-tight text-gray-950 dark:text-white">
          {{ formatDuration(stats?.average_duration_ms || 0) }}
        </p>
        <p class="mt-1 text-[11px] text-gray-400 dark:text-dark-500">
          {{ t('usage.avgDurationHint') }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AdminUsageStatsResponse } from '@/api/admin/usage'
import type { UsageStatsResponse } from '@/types'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import { formatSiteCost } from '@/composables/useSiteCurrency'

const props = withDefaults(defineProps<{
  stats: (AdminUsageStatsResponse | UsageStatsResponse) | null
  showAccountCost?: boolean
  strikeStandardCost?: boolean
}>(), {
  showAccountCost: true,
  strikeStandardCost: false,
})

const { t } = useI18n()

const totalAccountCost = computed(() => {
  const stats = props.stats as (AdminUsageStatsResponse & { total_account_cost?: number }) | null
  return stats?.total_account_cost ?? null
})
const showAccountCost = computed(() => props.showAccountCost)
const strikeStandardCost = computed(() => props.strikeStandardCost)

const formatDuration = (ms: number) =>
  ms < 1000 ? `${ms.toFixed(0)}ms` : `${(ms / 1000).toFixed(2)}s`

const formatTokens = (value: number) => {
  if (value >= 1e9) return (value / 1e9).toFixed(2) + 'B'
  if (value >= 1e6) return (value / 1e6).toFixed(2) + 'M'
  if (value >= 1e3) return (value / 1e3).toFixed(2) + 'K'
  return value.toLocaleString()
}

const cacheLabel = () => t('usage.cacheTotal')
const cacheDetailLabel = () => t('usage.cacheBreakdown')
</script>
