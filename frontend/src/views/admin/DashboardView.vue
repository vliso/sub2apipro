<template>
  <AppLayout hide-page-header>
    <div class="space-y-6">
      <!-- Page Header + Quick Timeframe + Refresh -->
      <VsvePageHeader
        :title="t('nav.dashboard')"
        :subtitle="`${startDate} – ${endDate}`"
      >
        <template #actions>
          <VsveSegmentedTabs
            v-model="quickRange"
            :options="quickRangeOptions"
            size="sm"
            @update:model-value="applyQuickRange"
          />
          <DateRangePicker
            v-model:start-date="startDate"
            v-model:end-date="endDate"
            @change="onDateRangeChange"
          />
          <div class="w-28">
            <Select
              v-model="granularity"
              :options="granularityOptions"
              @change="loadChartData"
            />
          </div>
          <button
            type="button"
            class="btn btn-secondary btn-sm h-8"
            :disabled="chartsLoading"
            @click="loadDashboardStats"
          >
            <Icon name="refresh" size="xs" :class="{ 'animate-spin': chartsLoading }" />
            {{ t('common.refresh') }}
          </button>
        </template>
      </VsvePageHeader>

      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-16">
        <LoadingSpinner />
      </div>

      <template v-else-if="stats">
        <!-- Row 1: Core Assets & Traffic (4-Col Hairline Kumo Strip) -->
        <VsveMetricStrip :items="coreMetricItems" :cols="4" />

        <!-- Row 2: Tokens, Revenue & Performance (4-Col Hairline Kumo Strip) -->
        <VsveMetricStrip :items="tokenPerfMetricItems" :cols="4" />

        <!-- Row 3: Today's Business Analysis (Cashflow vs Consumption vs Est. Margin) -->
        <BusinessOverviewPanel ref="businessOverviewRef" />

        <!-- Quick Actions Strip (Monochrome Kumo LayerCard) -->
        <VsveLayerCard :title="t('admin.dashboard.quickActions')" no-padding>
          <div
            class="grid grid-cols-1 divide-y divide-[var(--vsve-kumo-hairline)] sm:grid-cols-2 sm:divide-x sm:divide-y-0 lg:grid-cols-4"
          >
            <button
              type="button"
              class="group flex items-center justify-between gap-3 px-5 py-3.5 text-left transition-colors hover:bg-[var(--vsve-kumo-elevated)]"
              @click="router.push('/admin/groups')"
            >
              <div class="min-w-0">
                <div class="text-[13px] font-medium text-gray-950 dark:text-white">
                  {{ t('admin.dashboard.groupPricing') }}
                </div>
                <div class="mt-0.5 truncate text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.dashboard.groupPricingDesc') }}
                </div>
              </div>
              <Icon
                name="chevronRight"
                size="sm"
                class="shrink-0 text-gray-400 transition-transform group-hover:translate-x-0.5 group-hover:text-gray-900 dark:group-hover:text-white"
              />
            </button>

            <button
              type="button"
              class="group flex items-center justify-between gap-3 px-5 py-3.5 text-left transition-colors hover:bg-[var(--vsve-kumo-elevated)]"
              @click="router.push('/admin/accounts')"
            >
              <div class="min-w-0">
                <div class="text-[13px] font-medium text-gray-950 dark:text-white">
                  {{ t('nav.accounts') }}
                </div>
                <div class="mt-0.5 truncate font-mono text-xs text-gray-500 dark:text-dark-400">
                  {{ stats.normal_accounts }} / {{ stats.total_accounts }} {{ t('common.active') }}
                </div>
              </div>
              <Icon
                name="chevronRight"
                size="sm"
                class="shrink-0 text-gray-400 transition-transform group-hover:translate-x-0.5 group-hover:text-gray-900 dark:group-hover:text-white"
              />
            </button>

            <button
              type="button"
              class="group flex items-center justify-between gap-3 px-5 py-3.5 text-left transition-colors hover:bg-[var(--vsve-kumo-elevated)]"
              @click="router.push('/admin/users')"
            >
              <div class="min-w-0">
                <div class="text-[13px] font-medium text-gray-950 dark:text-white">
                  {{ t('nav.users') }}
                </div>
                <div class="mt-0.5 truncate font-mono text-xs text-gray-500 dark:text-dark-400">
                  {{ formatNumber(stats.total_users) }} · +{{ stats.today_new_users }}
                </div>
              </div>
              <Icon
                name="chevronRight"
                size="sm"
                class="shrink-0 text-gray-400 transition-transform group-hover:translate-x-0.5 group-hover:text-gray-900 dark:group-hover:text-white"
              />
            </button>

            <button
              v-if="canUseBatchImage"
              type="button"
              class="group flex items-center justify-between gap-3 px-5 py-3.5 text-left transition-colors hover:bg-[var(--vsve-kumo-elevated)]"
              @click="router.push('/batch-image')"
            >
              <div class="min-w-0">
                <div class="text-[13px] font-medium text-gray-950 dark:text-white">
                  {{ t('admin.dashboard.batchImage') }}
                </div>
                <div class="mt-0.5 truncate text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.dashboard.batchImageDesc') }}
                </div>
              </div>
              <Icon
                name="chevronRight"
                size="sm"
                class="shrink-0 text-gray-400 transition-transform group-hover:translate-x-0.5 group-hover:text-gray-900 dark:group-hover:text-white"
              />
            </button>
            <button
              v-else
              type="button"
              class="group flex items-center justify-between gap-3 px-5 py-3.5 text-left transition-colors hover:bg-[var(--vsve-kumo-elevated)]"
              @click="router.push('/admin/settings')"
            >
              <div class="min-w-0">
                <div class="text-[13px] font-medium text-gray-950 dark:text-white">
                  {{ t('nav.settings') }}
                </div>
                <div class="mt-0.5 truncate text-xs text-gray-500 dark:text-dark-400">
                  {{ t('admin.settings.description') }}
                </div>
              </div>
              <Icon
                name="chevronRight"
                size="sm"
                class="shrink-0 text-gray-400 transition-transform group-hover:translate-x-0.5 group-hover:text-gray-900 dark:group-hover:text-white"
              />
            </button>
          </div>
        </VsveLayerCard>

        <!-- Charts Grid -->
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
          <ModelDistributionChart
            :model-stats="modelStats"
            :enable-ranking-view="true"
            :ranking-items="rankingItems"
            :ranking-total-actual-cost="rankingTotalActualCost"
            :ranking-total-requests="rankingTotalRequests"
            :ranking-total-tokens="rankingTotalTokens"
            :loading="chartsLoading"
            :ranking-loading="rankingLoading"
            :ranking-error="rankingError"
            :start-date="startDate"
            :end-date="endDate"
            @ranking-click="goToUserUsage"
          />
          <TokenUsageTrend :trend-data="trendData" :loading="chartsLoading" />
        </div>

        <!-- User Usage Trend (Full Width Kumo LayerCard) -->
        <VsveLayerCard :title="`${t('admin.dashboard.recentUsage')} (Top 12)`">
          <template #header-extra>
            <VsveSegmentedTabs
              :model-value="userTrendMetric"
              :options="userTrendMetricOptions"
              size="sm"
              @update:model-value="(val) => setUserTrendMetric(val as 'tokens' | 'actual_cost')"
            />
          </template>
          <div class="h-64">
            <div v-if="userTrendLoading" class="flex h-full items-center justify-center">
              <LoadingSpinner size="md" />
            </div>
            <Line v-else-if="userTrendChartData" :data="userTrendChartData" :options="lineOptions" />
            <div
              v-else
              class="flex h-full items-center justify-center text-sm text-gray-500 dark:text-dark-400"
            >
              {{ t('admin.dashboard.noDataAvailable') }}
            </div>
          </div>
        </VsveLayerCard>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import type {
  DashboardStats,
  TrendDataPoint,
  ModelStat,
  UserUsageTrendPoint,
  UserSpendingRankingItem
} from '@/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import VsvePageHeader from '@/components/console/VsvePageHeader.vue'
import VsveMetricStrip, { type VsveMetricItem } from '@/components/console/VsveMetricStrip.vue'
import VsveLayerCard from '@/components/console/VsveLayerCard.vue'
import VsveSegmentedTabs from '@/components/console/VsveSegmentedTabs.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Icon from '@/components/icons/Icon.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import Select from '@/components/common/Select.vue'
import ModelDistributionChart from '@/components/charts/ModelDistributionChart.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import BusinessOverviewPanel from '@/components/admin/dashboard/BusinessOverviewPanel.vue'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
import { useThemeMode } from '@/composables/useThemeMode'
import { formatSiteCost } from '@/composables/useSiteCurrency'

import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Tooltip,
  Legend,
  Filler
} from 'chart.js'
import { Line } from 'vue-chartjs'

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Tooltip,
  Legend,
  Filler
)

const { t } = useI18n()
const appStore = useAppStore()
const router = useRouter()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()
const businessOverviewRef = ref<InstanceType<typeof BusinessOverviewPanel> | null>(null)
const stats = ref<DashboardStats | null>(null)
const loading = ref(false)
const chartsLoading = ref(false)
const userTrendLoading = ref(false)
const rankingLoading = ref(false)
const rankingError = ref(false)

// Chart data
const trendData = ref<TrendDataPoint[]>([])
const modelStats = ref<ModelStat[]>([])
const userTrend = ref<UserUsageTrendPoint[]>([])
const userTrendMetric = ref<'tokens' | 'actual_cost'>('tokens')
const rankingItems = ref<UserSpendingRankingItem[]>([])
const rankingTotalActualCost = ref(0)
const rankingTotalRequests = ref(0)
const rankingTotalTokens = ref(0)
let chartLoadSeq = 0
let usersTrendLoadSeq = 0
let rankingLoadSeq = 0
const rankingLimit = 12

const formatLocalDate = (date: Date): string => {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

const getLast24HoursRangeDates = (): { start: string; end: string } => {
  const end = new Date()
  const start = new Date(end.getTime() - 24 * 60 * 60 * 1000)
  return {
    start: formatLocalDate(start),
    end: formatLocalDate(end)
  }
}

const granularity = ref<'day' | 'hour'>('hour')
const defaultRange = getLast24HoursRangeDates()
const startDate = ref(defaultRange.start)
const endDate = ref(defaultRange.end)
const quickRange = ref<string>('24h')

const quickRangeOptions = [
  { value: '24h', label: '24H' },
  { value: '7d', label: '7D' },
  { value: '30d', label: '30D' }
]

const applyQuickRange = (preset: string) => {
  const end = new Date()
  if (preset === '24h') {
    const start = new Date(end.getTime() - 24 * 60 * 60 * 1000)
    startDate.value = formatLocalDate(start)
    endDate.value = formatLocalDate(end)
    granularity.value = 'hour'
  } else if (preset === '7d') {
    const start = new Date(end.getTime() - 6 * 24 * 60 * 60 * 1000)
    startDate.value = formatLocalDate(start)
    endDate.value = formatLocalDate(end)
    granularity.value = 'day'
  } else {
    const start = new Date(end.getTime() - 29 * 24 * 60 * 60 * 1000)
    startDate.value = formatLocalDate(start)
    endDate.value = formatLocalDate(end)
    granularity.value = 'day'
  }
  loadChartData()
}

const granularityOptions = computed(() => [
  { value: 'day', label: t('admin.dashboard.day') },
  { value: 'hour', label: t('admin.dashboard.hour') }
])

const userTrendMetricOptions = computed(() => [
  { value: 'tokens', label: t('admin.dashboard.tokens') },
  { value: 'actual_cost', label: t('admin.dashboard.actualSpending') }
])

// KPI Strip 1: Core Assets & Traffic
const coreMetricItems = computed<VsveMetricItem[]>(() => {
  if (!stats.value) return []
  const s = stats.value
  const errorSuffix = s.error_accounts > 0 ? ` · ${s.error_accounts} ${t('common.error')}` : ''
  return [
    {
      label: t('admin.dashboard.apiKeys'),
      value: formatNumber(s.total_api_keys),
      subtext: `${s.active_api_keys} ${t('common.active')}`,
      dot: 'success',
      tone: 'default'
    },
    {
      label: t('admin.dashboard.accounts'),
      value: formatNumber(s.total_accounts),
      subtext: `${s.normal_accounts} ${t('common.active')}${errorSuffix}`,
      dot: s.error_accounts > 0 ? 'danger' : 'success',
      tone: s.error_accounts > 0 ? 'danger' : 'default'
    },
    {
      label: t('admin.dashboard.todayRequests'),
      value: formatNumber(s.today_requests),
      subtext: `${t('common.total')} ${formatNumber(s.total_requests)}`,
      tone: 'default'
    },
    {
      label: t('admin.dashboard.users'),
      value: `+${formatNumber(s.today_new_users)}`,
      subtext: `${t('common.total')} ${formatNumber(s.total_users)}`,
      dot: s.today_new_users > 0 ? 'success' : 'neutral',
      tone: s.today_new_users > 0 ? 'success' : 'default'
    }
  ]
})

// KPI Strip 2: Tokens, Revenue & Performance
const tokenPerfMetricItems = computed<VsveMetricItem[]>(() => {
  if (!stats.value) return []
  const s = stats.value
  return [
    {
      label: t('admin.dashboard.todayTokens'),
      value: formatTokens(s.today_tokens),
      subtext: `${formatSiteCost(s.today_actual_cost, 4)} / ${formatSiteCost(s.today_account_cost, 4)} / ${formatSiteCost(s.today_cost, 4)}`,
      tone: 'default'
    },
    {
      label: t('admin.dashboard.totalTokens'),
      value: formatTokens(s.total_tokens),
      subtext: `${formatSiteCost(s.total_actual_cost, 4)} / ${formatSiteCost(s.total_account_cost, 4)} / ${formatSiteCost(s.total_cost, 4)}`,
      tone: 'default'
    },
    {
      label: t('admin.dashboard.performance'),
      value: `${formatTokens(s.rpm)} RPM`,
      subtext: `${formatTokens(s.tpm)} TPM`,
      tone: 'default'
    },
    {
      label: t('admin.dashboard.avgResponse'),
      value: formatDuration(s.average_duration_ms),
      subtext: `${s.active_users} ${t('admin.dashboard.activeUsers')}`,
      tone: 'default'
    }
  ]
})

const { isDark: isDarkMode } = useThemeMode()

const chartColors = computed(() => ({
  text: isDarkMode.value ? '#a1a1aa' : '#52525b',
  grid: isDarkMode.value ? 'rgba(255,255,255,0.07)' : 'rgba(9,9,11,0.07)'
}))

const lineOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  interaction: {
    intersect: false,
    mode: 'index' as const
  },
  plugins: {
    legend: {
      position: 'top' as const,
      labels: {
        color: chartColors.value.text,
        usePointStyle: true,
        pointStyle: 'circle',
        padding: 15,
        font: {
          size: 11
        }
      }
    },
    tooltip: {
      itemSort: (a: any, b: any) => {
        const aValue = typeof a?.raw === 'number' ? a.raw : Number(a?.parsed?.y ?? 0)
        const bValue = typeof b?.raw === 'number' ? b.raw : Number(b?.parsed?.y ?? 0)
        return bValue - aValue
      },
      callbacks: {
        label: (context: any) => {
          return `${context.dataset.label}: ${formatUserTrendValue(Number(context.raw))}`
        }
      }
    }
  },
  scales: {
    x: {
      grid: {
        color: chartColors.value.grid
      },
      ticks: {
        color: chartColors.value.text,
        font: {
          size: 10
        }
      }
    },
    y: {
      grid: {
        color: chartColors.value.grid
      },
      ticks: {
        color: chartColors.value.text,
        font: {
          size: 10
        },
        callback: (value: string | number) => formatUserTrendValue(Number(value))
      }
    }
  }
}))

const userTrendChartData = computed(() => {
  if (!userTrend.value?.length) return null

  const getDisplayName = (point: UserUsageTrendPoint): string => {
    const username = point.username?.trim()
    if (username) return username
    const email = point.email?.trim()
    if (email) return email
    return t('admin.redeem.userPrefix', { id: point.user_id })
  }

  const userGroups = new Map<number, { name: string; data: Map<string, number> }>()
  const allDates = new Set<string>()

  userTrend.value.forEach((point) => {
    allDates.add(point.date)
    const key = point.user_id
    if (!userGroups.has(key)) {
      userGroups.set(key, { name: getDisplayName(point), data: new Map() })
    }
    userGroups.get(key)!.data.set(point.date, userTrendMetric.value === 'tokens' ? point.tokens : point.actual_cost)
  })

  const sortedDates = Array.from(allDates).sort()
  const colors = [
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

  const datasets = Array.from(userGroups.values()).map((group, idx) => ({
    label: group.name,
    data: sortedDates.map((date) => group.data.get(date) || 0),
    borderColor: colors[idx % colors.length],
    backgroundColor: `${colors[idx % colors.length]}20`,
    fill: false,
    tension: 0.3
  }))

  return {
    labels: sortedDates,
    datasets
  }
})

const formatUserTrendValue = (value: number): string =>
  userTrendMetric.value === 'tokens' ? formatTokens(value) : formatSiteCost(value, 4)

const formatTokens = (value: number | undefined): string => {
  if (value === undefined || value === null) return '0'
  if (value >= 1_000_000_000) return `${(value / 1_000_000_000).toFixed(2)}B`
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(2)}M`
  if (value >= 1_000) return `${(value / 1_000).toFixed(2)}K`
  return value.toLocaleString()
}

const toFiniteNumber = (value: unknown): number => {
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : 0
}

const formatNumber = (value: number | null | undefined): string => toFiniteNumber(value).toLocaleString()

const formatDuration = (ms: number): string => {
  if (ms >= 1000) return `${(ms / 1000).toFixed(2)}s`
  return `${Math.round(ms)}ms`
}

const goToUserUsage = (item: UserSpendingRankingItem) => {
  void router.push({
    path: '/admin/usage',
    query: {
      user_id: String(item.user_id),
      start_date: startDate.value,
      end_date: endDate.value
    }
  })
}

const onDateRangeChange = (range: { startDate: string; endDate: string; preset: string | null }) => {
  const start = new Date(range.startDate)
  const end = new Date(range.endDate)
  const daysDiff = Math.ceil((end.getTime() - start.getTime()) / (1000 * 60 * 60 * 24))
  granularity.value = daysDiff <= 1 ? 'hour' : 'day'
  loadChartData()
}

const loadDashboardSnapshot = async (includeStats: boolean) => {
  const currentSeq = ++chartLoadSeq
  if (includeStats && !stats.value) loading.value = true
  chartsLoading.value = true
  try {
    const response = await adminAPI.dashboard.getSnapshotV2({
      start_date: startDate.value,
      end_date: endDate.value,
      granularity: granularity.value,
      include_stats: includeStats,
      include_trend: true,
      include_model_stats: true,
      include_group_stats: false,
      include_users_trend: false
    })
    if (currentSeq !== chartLoadSeq) return
    if (includeStats && response.stats) {
      stats.value = response.stats
    }
    trendData.value = response.trend || []
    modelStats.value = response.models || []
  } catch (error) {
    if (currentSeq !== chartLoadSeq) return
    appStore.showError(t('admin.dashboard.failedToLoad'))
    console.error('Error loading dashboard snapshot:', error)
  } finally {
    if (currentSeq === chartLoadSeq) {
      loading.value = false
      chartsLoading.value = false
    }
  }
}

const setUserTrendMetric = (metric: 'tokens' | 'actual_cost') => {
  if (userTrendMetric.value === metric) return
  userTrendMetric.value = metric
  userTrend.value = []
  loadUsersTrend()
}

const loadUsersTrend = async () => {
  const currentSeq = ++usersTrendLoadSeq
  userTrendLoading.value = true
  try {
    const response = await adminAPI.dashboard.getUserUsageTrend({
      start_date: startDate.value,
      end_date: endDate.value,
      granularity: granularity.value,
      limit: 12,
      metric: userTrendMetric.value
    })
    if (currentSeq !== usersTrendLoadSeq) return
    userTrend.value = response.trend || []
  } catch (error) {
    if (currentSeq !== usersTrendLoadSeq) return
    console.error('Error loading users trend:', error)
    userTrend.value = []
  } finally {
    if (currentSeq === usersTrendLoadSeq) {
      userTrendLoading.value = false
    }
  }
}

const loadUserSpendingRanking = async () => {
  const currentSeq = ++rankingLoadSeq
  rankingLoading.value = true
  rankingError.value = false
  try {
    const response = await adminAPI.dashboard.getUserSpendingRanking({
      start_date: startDate.value,
      end_date: endDate.value,
      limit: rankingLimit
    })
    if (currentSeq !== rankingLoadSeq) return
    rankingItems.value = response.ranking || []
    rankingTotalActualCost.value = response.total_actual_cost || 0
    rankingTotalRequests.value = response.total_requests || 0
    rankingTotalTokens.value = response.total_tokens || 0
  } catch (error) {
    if (currentSeq !== rankingLoadSeq) return
    console.error('Error loading user spending ranking:', error)
    rankingItems.value = []
    rankingTotalActualCost.value = 0
    rankingTotalRequests.value = 0
    rankingTotalTokens.value = 0
    rankingError.value = true
  } finally {
    if (currentSeq === rankingLoadSeq) {
      rankingLoading.value = false
    }
  }
}

const loadDashboardStats = async () => {
  await Promise.all([
    loadDashboardSnapshot(true),
    loadUsersTrend(),
    loadUserSpendingRanking(),
    businessOverviewRef.value?.loadOverview()
  ])
}

const loadChartData = async () => {
  await Promise.all([
    loadDashboardSnapshot(false),
    loadUsersTrend(),
    loadUserSpendingRanking()
  ])
}

onMounted(() => {
  void refreshBatchImageAccess()
  loadDashboardStats()
})
</script>
