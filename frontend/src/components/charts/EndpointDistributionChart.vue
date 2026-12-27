<template>
  <div class="card flex flex-col p-4">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-2.5">
      <h3 class="text-sm font-semibold tracking-tight text-gray-950 dark:text-white">
        {{ title || t('usage.endpointDistribution') }}
      </h3>
      <div class="flex flex-wrap items-center justify-end gap-2">
        <div
          v-if="showSourceToggle"
          class="inline-flex rounded-lg bg-[var(--vsve-kumo-recessed)] p-0.5 ring-1 ring-[var(--vsve-kumo-hairline)]"
        >
          <button
            type="button"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
            :class="source === 'inbound'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs ring-1 ring-black/[0.06] dark:text-white dark:ring-white/[0.08]'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'"
            @click="emit('update:source', 'inbound')"
          >
            {{ t('usage.inbound') }}
          </button>
          <button
            type="button"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
            :class="source === 'upstream'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs ring-1 ring-black/[0.06] dark:text-white dark:ring-white/[0.08]'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'"
            @click="emit('update:source', 'upstream')"
          >
            {{ t('usage.upstream') }}
          </button>
          <button
            type="button"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
            :class="source === 'path'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs ring-1 ring-black/[0.06] dark:text-white dark:ring-white/[0.08]'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'"
            @click="emit('update:source', 'path')"
          >
            {{ t('usage.path') }}
          </button>
        </div>

        <div
          v-if="showMetricToggle"
          class="inline-flex rounded-lg bg-[var(--vsve-kumo-recessed)] p-0.5 ring-1 ring-[var(--vsve-kumo-hairline)]"
        >
          <button
            type="button"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
            :class="metric === 'tokens'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs ring-1 ring-black/[0.06] dark:text-white dark:ring-white/[0.08]'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'"
            @click="emit('update:metric', 'tokens')"
          >
            {{ t('admin.dashboard.metricTokens') }}
          </button>
          <button
            type="button"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
            :class="metric === 'actual_cost'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs ring-1 ring-black/[0.06] dark:text-white dark:ring-white/[0.08]'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'"
            @click="emit('update:metric', 'actual_cost')"
          >
            {{ t('admin.dashboard.metricActualCost') }}
          </button>
        </div>
      </div>
    </div>
    <div v-if="loading" class="flex h-48 items-center justify-center">
      <LoadingSpinner />
    </div>
    <div v-else-if="displayEndpointStats.length > 0 && chartData" class="flex flex-col gap-4">
      <!-- Top Visual Summary: Doughnut + Top-5 Share Legend -->
      <div class="flex flex-col items-center gap-4 sm:flex-row sm:items-center sm:gap-5">
        <div class="h-36 w-36 shrink-0">
          <Doughnut :data="chartData" :options="doughnutOptions" />
        </div>
        <div class="w-full min-w-0 flex-1 space-y-2">
          <div
            v-for="item in topEndpointLegend"
            :key="item.label"
            class="flex items-center gap-2 text-xs"
          >
            <span
              class="h-2 w-2 shrink-0 rounded-full"
              :style="{ backgroundColor: item.color }"
              aria-hidden="true"
            />
            <span
              class="min-w-0 flex-1 truncate font-mono text-gray-800 dark:text-gray-200"
              :title="item.label"
            >
              {{ item.label }}
            </span>
            <span class="vsve-mono-num shrink-0 text-[11px] text-gray-500 dark:text-dark-400">
              {{ item.formattedValue }}
            </span>
            <span class="vsve-mono-num w-11 shrink-0 text-right font-medium text-gray-900 dark:text-white">
              {{ item.percentage }}%
            </span>
          </div>
        </div>
      </div>

      <!-- Full-Width Breakdown Table (Zero Horizontal Clipping) -->
      <div class="max-h-52 w-full overflow-auto rounded-lg border border-[var(--vsve-kumo-hairline)]">
        <table class="w-full text-xs">
          <thead class="sticky top-0 z-10 bg-[var(--vsve-kumo-elevated)]">
            <tr class="text-gray-500 dark:text-dark-400">
              <th class="whitespace-nowrap px-2.5 py-2 text-left font-medium">{{ t('usage.endpoint') }}</th>
              <th class="whitespace-nowrap px-2 py-2 text-right font-medium">{{ t('admin.dashboard.requests') }}</th>
              <th class="whitespace-nowrap px-2 py-2 text-right font-medium">{{ t('admin.dashboard.tokens') }}</th>
              <th class="whitespace-nowrap px-2 py-2 text-right font-medium">{{ t('admin.dashboard.actual') }}</th>
              <th v-if="showAccountCost" class="whitespace-nowrap px-2 py-2 text-right font-medium">{{ t('admin.dashboard.accountCost') }}</th>
              <th class="whitespace-nowrap px-2.5 py-2 text-right font-medium">{{ t('admin.dashboard.standard') }}</th>
            </tr>
          </thead>
          <tbody>
            <template v-for="(item, idx) in displayEndpointStats" :key="item.endpoint">
              <tr
                class="border-t border-[var(--vsve-kumo-hairline)] transition-colors"
                :class="enableBreakdown ? 'cursor-pointer hover:bg-[var(--vsve-kumo-elevated)]' : ''"
                @click="enableBreakdown && toggleBreakdown(item.endpoint)"
              >
                <td
                  class="max-w-[180px] truncate px-2.5 py-1.5 font-mono font-medium"
                  :class="enableBreakdown ? 'text-gray-950 hover:underline dark:text-white' : 'text-gray-900 dark:text-white'"
                  :title="item.endpoint"
                >
                  <span class="inline-flex max-w-full items-center gap-1.5">
                    <span
                      class="h-1.5 w-1.5 shrink-0 rounded-full"
                      :style="{ backgroundColor: getSliceColor(idx) }"
                      aria-hidden="true"
                    />
                    <svg v-if="enableBreakdown && expandedKey === item.endpoint" class="h-3 w-3 shrink-0 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>
                    <svg v-else-if="enableBreakdown" class="h-3 w-3 shrink-0 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/></svg>
                    <span class="truncate">{{ item.endpoint }}</span>
                  </span>
                </td>
                <td class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right text-gray-600 dark:text-dark-300">
                  {{ formatNumber(item.requests) }}
                </td>
                <td class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right text-gray-600 dark:text-dark-300">
                  {{ formatTokens(item.total_tokens) }}
                </td>
                <td class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right font-medium text-emerald-600 dark:text-emerald-400">
                  {{ formatSiteCost(item.actual_cost, 4) }}
                </td>
                <td v-if="showAccountCost" class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right text-amber-600 dark:text-amber-400">
                  {{ formatSiteCost(item.account_cost ?? 0, 4) }}
                </td>
                <td class="vsve-mono-num whitespace-nowrap px-2.5 py-1.5 text-right text-gray-400 dark:text-dark-500">
                  {{ formatSiteCost(item.cost, 4) }}
                </td>
              </tr>
              <tr v-if="expandedKey === item.endpoint">
                <td :colspan="showAccountCost ? 6 : 5" class="p-0">
                  <UserBreakdownSubTable
                    :items="breakdownItems"
                    :loading="breakdownLoading"
                    :show-account-cost="showAccountCost"
                  />
                </td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>
    </div>
    <div v-else class="flex h-48 items-center justify-center text-sm text-gray-500 dark:text-gray-400">
      {{ t('admin.dashboard.noDataAvailable') }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { Chart as ChartJS, ArcElement, Tooltip, Legend } from 'chart.js'
import { Doughnut } from 'vue-chartjs'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import UserBreakdownSubTable from './UserBreakdownSubTable.vue'
import type { EndpointStat, UserBreakdownItem } from '@/types'
import { getUserBreakdown } from '@/api/admin/dashboard'
import { formatSiteCost } from '@/composables/useSiteCurrency'

ChartJS.register(ArcElement, Tooltip, Legend)

const { t } = useI18n()

type DistributionMetric = 'tokens' | 'actual_cost'
type EndpointSource = 'inbound' | 'upstream' | 'path'

const props = withDefaults(
  defineProps<{
    endpointStats: EndpointStat[]
    upstreamEndpointStats?: EndpointStat[]
    endpointPathStats?: EndpointStat[]
    loading?: boolean
    title?: string
    metric?: DistributionMetric
    source?: EndpointSource
    showMetricToggle?: boolean
    showSourceToggle?: boolean
    enableBreakdown?: boolean
    showAccountCost?: boolean
    startDate?: string
    endDate?: string
    filters?: Record<string, any>
  }>(),
  {
    upstreamEndpointStats: () => [],
    endpointPathStats: () => [],
    loading: false,
    title: '',
    metric: 'tokens',
    source: 'inbound',
    showMetricToggle: false,
    showSourceToggle: false,
    enableBreakdown: true,
    showAccountCost: true
  }
)

const emit = defineEmits<{
  'update:metric': [value: DistributionMetric]
  'update:source': [value: EndpointSource]
}>()

const expandedKey = shallowRef<string | null>(null)
const breakdownItems = ref<UserBreakdownItem[]>([])
const breakdownLoading = shallowRef(false)

const toggleBreakdown = async (endpoint: string) => {
  if (expandedKey.value === endpoint) {
    expandedKey.value = null
    return
  }
  expandedKey.value = endpoint
  breakdownLoading.value = true
  breakdownItems.value = []
  try {
    const res = await getUserBreakdown({
      ...props.filters,
      start_date: props.startDate,
      end_date: props.endDate,
      endpoint,
      endpoint_type: props.source,
    })
    breakdownItems.value = res.users || []
  } catch {
    breakdownItems.value = []
  } finally {
    breakdownLoading.value = false
  }
}

const chartColors = [
  '#3b82f6',
  '#10b981',
  '#f59e0b',
  '#ef4444',
  '#6366f1',
  '#8b5cf6',
  '#0284c7',
  '#d97706',
  '#65a30d',
  '#a1a1aa',
  '#f43f5e',
  '#71717a'
]

const getSliceColor = (index: number): string => chartColors[index % chartColors.length]

const displayEndpointStats = computed(() => {
  const sourceStats = props.source === 'upstream'
    ? props.upstreamEndpointStats
    : props.source === 'path'
      ? props.endpointPathStats
      : props.endpointStats
  if (!sourceStats?.length) return []

  const metricKey = props.metric === 'actual_cost' ? 'actual_cost' : 'total_tokens'
  return [...sourceStats].sort((a, b) => b[metricKey] - a[metricKey])
})

const chartData = computed(() => {
  if (!displayEndpointStats.value?.length) return null

  return {
    labels: displayEndpointStats.value.map((item) => item.endpoint),
    datasets: [
      {
        data: displayEndpointStats.value.map((item) =>
          props.metric === 'actual_cost' ? item.actual_cost : item.total_tokens
        ),
        backgroundColor: displayEndpointStats.value.map((_, idx) => getSliceColor(idx)),
        borderWidth: 0
      }
    ]
  }
})

const topEndpointLegend = computed(() => {
  const stats = displayEndpointStats.value
  if (!stats.length) return []
  const values = stats.map((item) =>
    Number(props.metric === 'actual_cost' ? item.actual_cost : item.total_tokens) || 0
  )
  const total = values.reduce((sum, v) => sum + v, 0)
  return stats.slice(0, 5).map((item, idx) => {
    const val = values[idx]
    const percentage = total > 0 ? ((val / total) * 100).toFixed(1) : '0.0'
    return {
      label: item.endpoint,
      color: getSliceColor(idx),
      formattedValue: props.metric === 'actual_cost' ? formatSiteCost(val, 4) : formatTokens(val),
      percentage
    }
  })
})

const doughnutOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  cutout: '62%',
  plugins: {
    legend: {
      display: false
    },
    tooltip: {
      backgroundColor: 'rgba(9, 9, 11, 0.92)',
      padding: 8,
      cornerRadius: 8,
      callbacks: {
        label: (context: any) => {
          const value = context.raw as number
          const total = context.dataset.data.reduce((a: number, b: number) => a + b, 0)
          const percentage = total > 0 ? ((value / total) * 100).toFixed(1) : '0.0'
          const formattedValue = props.metric === 'actual_cost'
            ? formatSiteCost(value, 4)
            : formatTokens(value)
          return `${context.label}: ${formattedValue} (${percentage}%)`
        }
      }
    }
  }
}))

const formatTokens = (value: number): string => {
  if (value >= 1_000_000_000) {
    return `${(value / 1_000_000_000).toFixed(2)}B`
  } else if (value >= 1_000_000) {
    return `${(value / 1_000_000).toFixed(2)}M`
  } else if (value >= 1_000) {
    return `${(value / 1_000).toFixed(2)}K`
  }
  return value.toLocaleString()
}

const formatNumber = (value: number): string => {
  return value.toLocaleString()
}
</script>
