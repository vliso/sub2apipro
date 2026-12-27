<template>
  <div class="card flex flex-col p-4">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-2.5">
      <h3 class="text-sm font-semibold tracking-tight text-gray-950 dark:text-white">
        {{ !enableRankingView || activeView === 'model_distribution'
          ? t('admin.dashboard.modelDistribution')
          : t('admin.dashboard.spendingRankingTitle') }}
      </h3>
      <div class="flex flex-wrap items-center justify-end gap-2">
        <div
          v-if="showSourceToggle"
          class="inline-flex rounded-lg bg-[var(--vsve-kumo-recessed)] p-0.5 ring-1 ring-[var(--vsve-kumo-hairline)]"
        >
          <button
            type="button"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
            :class="source === 'requested'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs ring-1 ring-black/[0.06] dark:text-white dark:ring-white/[0.08]'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'"
            @click="emit('update:source', 'requested')"
          >
            {{ t('usage.requestedModel') }}
          </button>
          <button
            type="button"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
            :class="source === 'upstream'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs ring-1 ring-black/[0.06] dark:text-white dark:ring-white/[0.08]'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'"
            @click="emit('update:source', 'upstream')"
          >
            {{ t('usage.upstreamModel') }}
          </button>
          <button
            type="button"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
            :class="source === 'mapping'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs ring-1 ring-black/[0.06] dark:text-white dark:ring-white/[0.08]'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'"
            @click="emit('update:source', 'mapping')"
          >
            {{ t('usage.mapping') }}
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
        <div
          v-if="enableRankingView"
          class="inline-flex rounded-lg bg-[var(--vsve-kumo-recessed)] p-0.5 ring-1 ring-[var(--vsve-kumo-hairline)]"
        >
          <button
            type="button"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
            :class="
              activeView === 'model_distribution'
                ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs ring-1 ring-black/[0.06] dark:text-white dark:ring-white/[0.08]'
                : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
            "
            @click="activeView = 'model_distribution'"
          >
            {{ t('admin.dashboard.viewModelDistribution') }}
          </button>
          <button
            type="button"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
            :class="
              activeView === 'spending_ranking'
                ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs ring-1 ring-black/[0.06] dark:text-white dark:ring-white/[0.08]'
                : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
            "
            @click="activeView = 'spending_ranking'"
          >
            {{ t('admin.dashboard.viewSpendingRanking') }}
          </button>
        </div>
      </div>
    </div>

    <div v-if="activeView === 'model_distribution' && loading" class="flex h-48 items-center justify-center">
      <LoadingSpinner />
    </div>
    <div
      v-else-if="activeView === 'model_distribution' && displayModelStats.length > 0 && chartData"
      class="flex flex-col gap-4"
    >
      <!-- Top Visual Summary: Doughnut + Top-5 Share Legend -->
      <div class="flex flex-col items-center gap-4 sm:flex-row sm:items-center sm:gap-5">
        <div class="h-36 w-36 shrink-0">
          <Doughnut :data="chartData" :options="doughnutOptions" />
        </div>
        <div class="w-full min-w-0 flex-1 space-y-2">
          <div
            v-for="item in topModelLegend"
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
              <th class="whitespace-nowrap px-2.5 py-2 text-left font-medium">{{ t('admin.dashboard.model') }}</th>
              <th class="whitespace-nowrap px-2 py-2 text-right font-medium">{{ t('admin.dashboard.requests') }}</th>
              <th class="whitespace-nowrap px-2 py-2 text-right font-medium">{{ t('admin.dashboard.tokens') }}</th>
              <th class="whitespace-nowrap px-2 py-2 text-right font-medium">{{ t('admin.dashboard.actual') }}</th>
              <th v-if="showAccountCost" class="whitespace-nowrap px-2 py-2 text-right font-medium">{{ t('admin.dashboard.accountCost') }}</th>
              <th class="whitespace-nowrap px-2.5 py-2 text-right font-medium">{{ t('admin.dashboard.standard') }}</th>
            </tr>
          </thead>
          <tbody>
            <template v-for="(model, idx) in displayModelStats" :key="model.model">
              <tr
                class="border-t border-[var(--vsve-kumo-hairline)] transition-colors"
                :class="enableBreakdown ? 'cursor-pointer hover:bg-[var(--vsve-kumo-elevated)]' : ''"
                @click="enableBreakdown && toggleBreakdown('model', model.model)"
              >
                <td
                  class="max-w-[180px] truncate px-2.5 py-1.5 font-mono font-medium"
                  :class="enableBreakdown ? 'text-gray-950 hover:underline dark:text-white' : 'text-gray-900 dark:text-white'"
                  :title="model.model"
                >
                  <span class="inline-flex max-w-full items-center gap-1.5">
                    <span
                      class="h-1.5 w-1.5 shrink-0 rounded-full"
                      :style="{ backgroundColor: getSliceColor(idx) }"
                      aria-hidden="true"
                    />
                    <svg v-if="enableBreakdown && expandedKey === `model-${model.model}`" class="h-3 w-3 shrink-0 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>
                    <svg v-else-if="enableBreakdown" class="h-3 w-3 shrink-0 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/></svg>
                    <span class="truncate">{{ model.model }}</span>
                  </span>
                </td>
                <td class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right text-gray-600 dark:text-dark-300">
                  {{ formatNumber(model.requests) }}
                </td>
                <td class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right text-gray-600 dark:text-dark-300">
                  {{ formatTokens(model.total_tokens) }}
                </td>
                <td class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right font-medium text-emerald-600 dark:text-emerald-400">
                  {{ formatSiteCost(model.actual_cost, 4) }}
                </td>
                <td v-if="showAccountCost" class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right text-amber-600 dark:text-amber-400">
                  {{ formatSiteCost(model.account_cost, 4) }}
                </td>
                <td class="vsve-mono-num whitespace-nowrap px-2.5 py-1.5 text-right text-gray-400 dark:text-dark-500">
                  {{ formatSiteCost(model.cost, 4) }}
                </td>
              </tr>
              <tr v-if="expandedKey === `model-${model.model}`">
                <td :colspan="distributionColspan" class="p-0">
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
    <div
      v-else-if="activeView === 'model_distribution'"
      class="flex h-48 items-center justify-center text-sm text-gray-500 dark:text-gray-400"
    >
      {{ t('admin.dashboard.noDataAvailable') }}
    </div>

    <div v-else-if="rankingLoading" class="flex h-48 items-center justify-center">
      <LoadingSpinner />
    </div>
    <div
      v-else-if="rankingError"
      class="flex h-48 items-center justify-center text-sm text-gray-500 dark:text-gray-400"
    >
      {{ t('admin.dashboard.failedToLoad') }}
    </div>
    <div v-else-if="rankingDisplayItems.length > 0 && rankingChartData" class="flex flex-col gap-4">
      <div class="flex flex-col items-center gap-4 sm:flex-row sm:items-center sm:gap-5">
        <div class="h-36 w-36 shrink-0">
          <Doughnut :data="rankingChartData" :options="rankingDoughnutOptions" />
        </div>
        <div class="w-full min-w-0 flex-1 space-y-2">
          <div
            v-for="item in topRankingLegend"
            :key="item.label"
            class="flex items-center gap-2 text-xs"
          >
            <span
              class="h-2 w-2 shrink-0 rounded-full"
              :style="{ backgroundColor: item.color }"
              aria-hidden="true"
            />
            <span
              class="min-w-0 flex-1 truncate font-medium text-gray-800 dark:text-gray-200"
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

      <div class="max-h-52 w-full overflow-auto rounded-lg border border-[var(--vsve-kumo-hairline)]">
        <table class="w-full text-xs">
          <thead class="sticky top-0 z-10 bg-[var(--vsve-kumo-elevated)]">
            <tr class="text-gray-500 dark:text-dark-400">
              <th class="whitespace-nowrap px-2.5 py-2 text-left font-medium">{{ t('admin.dashboard.spendingRankingUser') }}</th>
              <th class="whitespace-nowrap px-2 py-2 text-right font-medium">{{ t('admin.dashboard.spendingRankingRequests') }}</th>
              <th class="whitespace-nowrap px-2 py-2 text-right font-medium">{{ t('admin.dashboard.spendingRankingTokens') }}</th>
              <th class="whitespace-nowrap px-2.5 py-2 text-right font-medium">{{ t('admin.dashboard.spendingRankingSpend') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="(item, index) in rankingDisplayItems"
              :key="item.isOther ? 'others' : `${item.user_id}-${index}`"
              class="border-t border-[var(--vsve-kumo-hairline)] transition-colors"
              :class="item.isOther
                ? 'bg-[var(--vsve-kumo-elevated)]/70'
                : 'cursor-pointer hover:bg-[var(--vsve-kumo-elevated)]'"
              @click="item.isOther ? undefined : emit('ranking-click', item)"
            >
              <td class="px-2.5 py-1.5">
                <div class="flex min-w-0 items-center gap-2">
                  <span
                    class="h-1.5 w-1.5 shrink-0 rounded-full"
                    :style="{ backgroundColor: item.isOther ? '#94a3b8' : getSliceColor(index) }"
                    aria-hidden="true"
                  />
                  <span class="vsve-mono-num shrink-0 text-[11px] font-semibold text-gray-500 dark:text-dark-400">
                    {{ item.isOther ? 'Σ' : `#${index + 1}` }}
                  </span>
                  <span
                    class="block max-w-[180px] truncate font-medium text-gray-950 dark:text-white"
                    :title="getRankingRowLabel(item)"
                  >
                    {{ getRankingRowLabel(item) }}
                  </span>
                </div>
              </td>
              <td class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right text-gray-600 dark:text-dark-300">
                {{ formatNumber(item.requests) }}
              </td>
              <td class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right text-gray-600 dark:text-dark-300">
                {{ formatTokens(item.tokens) }}
              </td>
              <td class="vsve-mono-num whitespace-nowrap px-2.5 py-1.5 text-right font-medium text-emerald-600 dark:text-emerald-400">
                {{ formatSiteCost(item.actual_cost, 4) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
    <div
      v-else
      class="flex h-48 items-center justify-center text-sm text-gray-500 dark:text-gray-400"
    >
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
import type { ModelStat, UserSpendingRankingItem, UserBreakdownItem } from '@/types'
import { getUserBreakdown } from '@/api/admin/dashboard'
import { formatSiteCost } from '@/composables/useSiteCurrency'

ChartJS.register(ArcElement, Tooltip, Legend)

const { t } = useI18n()

type DistributionMetric = 'tokens' | 'actual_cost'
type ModelSource = 'requested' | 'upstream' | 'mapping'
type RankingDisplayItem = UserSpendingRankingItem & { isOther?: boolean }
const props = withDefaults(defineProps<{
  modelStats: ModelStat[]
  upstreamModelStats?: ModelStat[]
  mappingModelStats?: ModelStat[]
  source?: ModelSource
  enableRankingView?: boolean
  rankingItems?: UserSpendingRankingItem[]
  rankingTotalActualCost?: number
  rankingTotalRequests?: number
  rankingTotalTokens?: number
  loading?: boolean
  metric?: DistributionMetric
  showSourceToggle?: boolean
  showMetricToggle?: boolean
  enableBreakdown?: boolean
  showAccountCost?: boolean
  rankingLoading?: boolean
  rankingError?: boolean
  startDate?: string
  endDate?: string
  filters?: Record<string, any>
}>(), {
  upstreamModelStats: () => [],
  mappingModelStats: () => [],
  source: 'requested',
  enableRankingView: false,
  rankingItems: () => [],
  rankingTotalActualCost: 0,
  rankingTotalRequests: 0,
  rankingTotalTokens: 0,
  loading: false,
  metric: 'tokens',
  showSourceToggle: false,
  showMetricToggle: false,
  enableBreakdown: true,
  showAccountCost: true,
  rankingLoading: false,
  rankingError: false
})

const expandedKey = shallowRef<string | null>(null)
const breakdownItems = ref<UserBreakdownItem[]>([])
const breakdownLoading = shallowRef(false)

const toggleBreakdown = async (type: string, id: string) => {
  const key = `${type}-${id}`
  if (expandedKey.value === key) {
    expandedKey.value = null
    return
  }
  expandedKey.value = key
  breakdownLoading.value = true
  breakdownItems.value = []
  try {
    const res = await getUserBreakdown({
      ...props.filters,
      start_date: props.startDate,
      end_date: props.endDate,
      model: id,
      model_source: props.source,
    })
    breakdownItems.value = res.users || []
  } catch {
    breakdownItems.value = []
  } finally {
    breakdownLoading.value = false
  }
}

const emit = defineEmits<{
  'update:metric': [value: DistributionMetric]
  'update:source': [value: ModelSource]
  'ranking-click': [item: UserSpendingRankingItem]
}>()

const enableRankingView = computed(() => props.enableRankingView)
const showAccountCost = computed(() => props.showAccountCost)
const distributionColspan = computed(() => showAccountCost.value ? 6 : 5)
const activeView = shallowRef<'model_distribution' | 'spending_ranking'>('model_distribution')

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

const displayModelStats = computed(() => {
  const sourceStats = props.source === 'upstream'
    ? props.upstreamModelStats
    : props.source === 'mapping'
      ? props.mappingModelStats
      : props.modelStats
  if (!sourceStats?.length) return []

  const metricKey = props.metric === 'actual_cost' ? 'actual_cost' : 'total_tokens'
  return [...sourceStats].sort((a, b) => toFiniteNumber(b[metricKey]) - toFiniteNumber(a[metricKey]))
})

const chartData = computed(() => {
  if (!displayModelStats.value.length) return null

  return {
    labels: displayModelStats.value.map((m) => m.model),
    datasets: [
      {
        data: displayModelStats.value.map((m) => toFiniteNumber(props.metric === 'actual_cost' ? m.actual_cost : m.total_tokens)),
        backgroundColor: displayModelStats.value.map((_, idx) => getSliceColor(idx)),
        borderWidth: 0
      }
    ]
  }
})

const topModelLegend = computed(() => {
  const stats = displayModelStats.value
  if (!stats.length) return []
  const values = stats.map((m) => toFiniteNumber(props.metric === 'actual_cost' ? m.actual_cost : m.total_tokens))
  const total = values.reduce((sum, v) => sum + v, 0)
  return stats.slice(0, 5).map((m, idx) => {
    const val = values[idx]
    const percentage = total > 0 ? ((val / total) * 100).toFixed(1) : '0.0'
    return {
      label: m.model,
      color: getSliceColor(idx),
      formattedValue: props.metric === 'actual_cost' ? formatSiteCost(val, 4) : formatTokens(val),
      percentage
    }
  })
})

const rankingChartData = computed(() => {
  if (!props.rankingItems?.length) return null

  const labels = props.rankingItems.map((item, index) => `#${index + 1} ${getRankingUserLabel(item)}`)
  const data = props.rankingItems.map((item) => toFiniteNumber(item.actual_cost))
  const backgroundColor = props.rankingItems.map((_, idx) => getSliceColor(idx))

  if (otherRankingItem.value) {
    labels.push(t('admin.dashboard.spendingRankingOther'))
    data.push(otherRankingItem.value.actual_cost)
    backgroundColor.push('#94a3b8')
  }

  return {
    labels,
    datasets: [
      {
        data,
        backgroundColor,
        borderWidth: 0
      }
    ]
  }
})

const otherRankingItem = computed<RankingDisplayItem | null>(() => {
  if (!props.rankingItems?.length) return null

  const rankedActualCost = props.rankingItems.reduce((sum, item) => sum + toFiniteNumber(item.actual_cost), 0)
  const rankedRequests = props.rankingItems.reduce((sum, item) => sum + toFiniteNumber(item.requests), 0)
  const rankedTokens = props.rankingItems.reduce((sum, item) => sum + toFiniteNumber(item.tokens), 0)

  const otherActualCost = Math.max((props.rankingTotalActualCost || 0) - rankedActualCost, 0)
  const otherRequests = Math.max((props.rankingTotalRequests || 0) - rankedRequests, 0)
  const otherTokens = Math.max((props.rankingTotalTokens || 0) - rankedTokens, 0)

  if (otherActualCost <= 0.000001 && otherRequests <= 0 && otherTokens <= 0) return null

  return {
    user_id: 0,
    email: '',
    username: '',
    actual_cost: otherActualCost,
    requests: otherRequests,
    tokens: otherTokens,
    isOther: true
  }
})

const rankingDisplayItems = computed<RankingDisplayItem[]>(() => {
  if (!props.rankingItems?.length) return []
  return otherRankingItem.value
    ? [...props.rankingItems, otherRankingItem.value]
    : [...props.rankingItems]
})

const topRankingLegend = computed(() => {
  const items = rankingDisplayItems.value
  if (!items.length) return []
  const values = items.map((item) => toFiniteNumber(item.actual_cost))
  const total = values.reduce((sum, v) => sum + v, 0)
  return items.slice(0, 5).map((item, idx) => {
    const val = values[idx]
    const percentage = total > 0 ? ((val / total) * 100).toFixed(1) : '0.0'
    return {
      label: getRankingRowLabel(item),
      color: item.isOther ? '#94a3b8' : getSliceColor(idx),
      formattedValue: formatSiteCost(val, 4),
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

const rankingDoughnutOptions = computed(() => ({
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
          return `${context.label}: ${formatSiteCost(value, 4)} (${percentage}%)`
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
  return toFiniteNumber(value).toLocaleString()
}

const getRankingUserLabel = (item: UserSpendingRankingItem): string => {
  if (item.username?.trim()) return item.username.trim()
  if (item.email?.trim()) return item.email.trim()
  return t('admin.redeem.userPrefix', { id: item.user_id })
}

const getRankingRowLabel = (item: RankingDisplayItem): string => {
  if (item.isOther) return t('admin.dashboard.spendingRankingOther')
  return getRankingUserLabel(item)
}

const toFiniteNumber = (value: unknown): number => {
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : 0
}
</script>
