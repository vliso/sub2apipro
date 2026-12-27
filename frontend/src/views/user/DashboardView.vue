<template>
  <AppLayout hide-page-header>
    <div class="space-y-6">
      <!-- Page Header + 24H / 7D / 30D Range Tabs -->
      <VsvePageHeader
        :title="isZh ? '数据看板' : 'Overview'"
        :subtitle="`${startDate} – ${endDate} · ${isZh ? '时间粒度' : 'Granularity'} ${granularityLabel}`"
      >
        <template #actions>
          <VsveSegmentedTabs
            v-model="rangePreset"
            :options="rangeOptions"
            size="sm"
          />
          <button
            type="button"
            class="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-300 dark:hover:text-white"
            :disabled="loading || loadingCharts"
            :title="t('common.refresh')"
            @click="refreshAll"
          >
            <Icon name="refresh" size="sm" :class="loading || loadingCharts ? 'animate-spin' : ''" />
          </button>
        </template>
      </VsvePageHeader>

      <!-- Loading Skeleton -->
      <div v-if="loading && !stats" class="space-y-6">
        <div class="grid grid-cols-2 gap-px overflow-hidden rounded-xl bg-[var(--vsve-kumo-hairline)] ring-1 ring-[var(--vsve-kumo-hairline)] xl:grid-cols-4">
          <div v-for="i in 4" :key="i" class="h-28 animate-pulse bg-[var(--vsve-kumo-base)] p-5" />
        </div>
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
          <div class="h-80 animate-pulse rounded-xl bg-[var(--vsve-kumo-base)] ring-1 ring-[var(--vsve-kumo-hairline)] lg:col-span-2" />
          <div class="h-80 animate-pulse rounded-xl bg-[var(--vsve-kumo-base)] ring-1 ring-[var(--vsve-kumo-hairline)]" />
        </div>
      </div>

      <!-- Initial Stats Load Error -->
      <div
        v-else-if="statsError && !stats"
        data-testid="dashboard-stats-error"
        class="flex flex-col items-center justify-center gap-3 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-6 py-12 text-center"
      >
        <p class="text-sm text-gray-600 dark:text-dark-300">
          {{ isZh ? '数据看板加载失败，请稍后重试。' : 'Failed to load dashboard overview. Please retry.' }}
        </p>
        <button
          type="button"
          data-testid="dashboard-stats-retry"
          class="btn btn-secondary btn-sm h-8"
          @click="loadStats"
        >
          {{ isZh ? '重试' : 'Retry' }}
        </button>
      </div>

      <template v-else-if="stats">
        <!-- 1. 4-Column Hairline KPI Strip -->
        <VsveMetricStrip :items="kpiMetrics" :cols="4" />

        <!-- 2. Middle 2:1 Grid: Token Usage Trend + Account Summary (stacks cleanly below xl when sidebar is docked) -->
        <div class="grid grid-cols-1 gap-6 xl:grid-cols-3">
          <div class="xl:col-span-2">
            <VsveLayerCard
              :title="isZh ? '请求与消耗趋势' : 'Usage & Cost Trend'"
              :description="isZh ? '当前时间范围内按时间粒度聚合的 Token 消耗走势' : 'Aggregated token usage across the selected range'"
            >
              <div
                v-if="trendError && !loadingTrend"
                data-testid="dashboard-trend-error"
                class="flex flex-col items-center justify-center gap-2.5 px-5 py-12 text-center"
              >
                <p class="text-sm text-gray-500 dark:text-dark-400">
                  {{ isZh ? '趋势数据加载失败' : 'Failed to load trend data' }}
                </p>
                <button
                  type="button"
                  data-testid="dashboard-trend-retry"
                  class="btn btn-secondary btn-sm h-8"
                  @click="loadTrend"
                >
                  {{ isZh ? '重试' : 'Retry' }}
                </button>
              </div>
              <div v-else class="vsve-flat-embed p-1">
                <TokenUsageTrend :trend-data="trendData" :loading="loadingTrend" />
              </div>
            </VsveLayerCard>
          </div>

          <div class="xl:col-span-1">
            <VsveLayerCard
              :title="isZh ? '账户' : 'Account'"
              :description="isZh ? '实时余额、密钥状态与快捷入口' : 'Live balance, API keys, and quick actions'"
            >
              <div class="divide-y divide-[var(--vsve-kumo-hairline)]">
                <!-- Primary Balance -->
                <div class="px-5 py-4">
                  <span class="text-xs font-medium text-gray-500 dark:text-dark-400">
                    {{ isZh ? '当前可用余额' : 'Available Balance' }}
                  </span>
                  <div class="vsve-mono-num mt-1.5 font-mono text-3xl font-semibold tracking-tight text-gray-950 dark:text-white">
                    {{ formatSiteMoney(user?.balance || 0, 2) }}
                  </div>
                  <div
                    v-if="Number(user?.frozen_balance || 0) > 0"
                    class="mt-1 font-mono text-xs text-amber-600 dark:text-amber-400"
                  >
                    {{ isZh ? '冻结余额' : 'Held' }}: {{ formatSiteMoney(user?.frozen_balance || 0, 2) }}
                  </div>
                </div>

                <!-- Summary Rows -->
                <div class="space-y-2.5 px-5 py-3.5 text-xs">
                  <div class="flex items-center justify-between">
                    <span class="text-gray-500 dark:text-dark-400">{{ isZh ? '历史总消耗' : 'Total Spend' }}</span>
                    <span class="vsve-mono-num font-mono font-medium text-gray-900 dark:text-white">
                      {{ formatSiteCost(stats.total_actual_cost || 0, 4) }}
                    </span>
                  </div>
                  <div class="flex items-center justify-between">
                    <span class="text-gray-500 dark:text-dark-400">{{ isZh ? '累计请求次数' : 'Total Requests' }}</span>
                    <span class="vsve-mono-num font-mono font-medium text-gray-900 dark:text-white">
                      {{ formatNum(stats.total_requests || 0) }}
                    </span>
                  </div>
                  <div class="flex items-center justify-between">
                    <span class="text-gray-500 dark:text-dark-400">{{ isZh ? '活跃 API 密钥' : 'Active API Keys' }}</span>
                    <span class="vsve-mono-num font-mono font-medium text-gray-900 dark:text-white">
                      {{ stats.active_api_keys || 0 }} / {{ stats.total_api_keys || 0 }}
                    </span>
                  </div>
                  <div class="flex items-center justify-between">
                    <span class="text-gray-500 dark:text-dark-400">{{ isZh ? '并发上限' : 'Concurrency' }}</span>
                    <span class="vsve-mono-num font-mono font-medium text-gray-900 dark:text-white">
                      {{ user?.concurrency || 0 }}
                    </span>
                  </div>
                </div>

                <!-- Platform Quotas (if configured) -->
                <div v-if="platformQuotas && platformQuotas.length > 0" class="px-5 py-3.5">
                  <div class="mb-2 text-[11px] font-medium uppercase tracking-wider text-gray-400 dark:text-dark-500">
                    {{ isZh ? '平台配额' : 'Platform Quotas' }}
                  </div>
                  <div class="space-y-2">
                    <div
                      v-for="pq in platformQuotas.slice(0, 4)"
                      :key="pq.platform"
                      class="flex items-center justify-between text-xs"
                    >
                      <span class="font-medium capitalize text-gray-700 dark:text-gray-300">{{ pq.platform }}</span>
                      <span class="vsve-mono-num font-mono text-gray-500 dark:text-dark-400">
                        {{ formatSiteMoney(pq.daily_usage_usd ?? pq.monthly_usage_usd ?? 0, 2) }}<template v-if="pq.daily_limit_usd != null"> / {{ formatSiteMoney(pq.daily_limit_usd, 2) }}</template>
                      </span>
                    </div>
                  </div>
                </div>
              </div>

              <template #footer>
                <div class="flex w-full items-center gap-2">
                  <router-link
                    v-if="!authStore.isSimpleMode"
                    to="/wallet?tab=recharge"
                    class="inline-flex h-8 flex-1 items-center justify-center rounded-md bg-gray-950 px-3 text-xs font-medium text-white transition-colors hover:bg-gray-800 dark:bg-white dark:text-gray-950 dark:hover:bg-gray-200"
                  >
                    {{ t('nav.recharge') }}
                  </router-link>
                  <router-link
                    to="/playground"
                    class="inline-flex h-8 flex-1 items-center justify-center gap-1 rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3 text-xs font-medium text-gray-800 transition-colors hover:bg-[var(--vsve-kumo-recessed)] dark:text-gray-200"
                  >
                    <Icon name="beaker" size="xs" />
                    <span>{{ t('nav.playground') }}</span>
                  </router-link>
                </div>
              </template>
            </VsveLayerCard>
          </div>
        </div>

        <!-- 3. Model Ranking Table -->
        <VsveLayerCard
          :title="isZh ? '模型排行' : 'Model Ranking'"
          :description="isZh ? '按请求数或实付消耗汇总的模型使用占比' : 'Per-model request volume, billed spend, and share'"
        >
          <template #header-extra>
            <div class="flex items-center gap-2">
              <VsveSegmentedTabs
                v-model="rankingMetric"
                :options="rankingMetricOptions"
                size="sm"
              />
              <router-link
                to="/usage"
                class="hidden h-7 items-center gap-1 rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2.5 text-xs font-medium text-gray-700 transition-colors hover:bg-[var(--vsve-kumo-recessed)] dark:text-gray-200 sm:inline-flex"
              >
                <span>{{ isZh ? '使用日志' : 'Logs' }}</span>
                <span aria-hidden="true">&rarr;</span>
              </router-link>
            </div>
          </template>

          <div v-if="loadingModels" class="flex items-center justify-center py-12">
            <LoadingSpinner size="md" />
          </div>
          <div
            v-else-if="modelsError"
            data-testid="dashboard-models-error"
            class="flex flex-col items-center justify-center gap-2.5 px-5 py-10 text-center"
          >
            <p class="text-sm text-gray-500 dark:text-dark-400">
              {{ isZh ? '模型排行加载失败' : 'Failed to load model ranking' }}
            </p>
            <button
              type="button"
              data-testid="dashboard-models-retry"
              class="btn btn-secondary btn-sm h-8"
              @click="loadModels"
            >
              {{ isZh ? '重试' : 'Retry' }}
            </button>
          </div>
          <div
            v-else-if="rankedModels.length === 0"
            class="px-5 py-10 text-center text-sm text-gray-500 dark:text-dark-400"
          >
            {{ t('dashboard.noUsageRecords') }}
          </div>
          <div v-else class="overflow-x-auto">
            <table class="min-w-full divide-y divide-[var(--vsve-kumo-hairline)] text-left text-xs">
              <thead class="bg-[var(--vsve-kumo-elevated)] text-[11px] font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                <tr>
                  <th class="px-5 py-2.5">{{ isZh ? '模型' : 'Model' }}</th>
                  <th class="px-4 py-2.5 text-right">{{ isZh ? '请求数' : 'Requests' }}</th>
                  <th class="px-4 py-2.5 text-right">Tokens</th>
                  <th class="px-4 py-2.5 text-right">{{ isZh ? '消耗' : 'Spend' }}</th>
                  <th class="w-44 px-5 py-2.5 text-right">%</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[var(--vsve-kumo-hairline)]">
                <tr
                  v-for="row in rankedModels"
                  :key="row.model"
                  class="transition-colors hover:bg-[var(--vsve-kumo-elevated)]"
                >
                  <td class="whitespace-nowrap px-5 py-3">
                    <div class="flex items-center gap-2.5">
                      <span
                        class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md border"
                        :class="getVendorWellClass(detectVendor(row.model, ''))"
                      >
                        <ModelVendorIcon :vendor="detectVendor(row.model, '')" size="xs" />
                      </span>
                      <span class="font-mono text-xs font-semibold text-gray-950 dark:text-white">
                        {{ row.model }}
                      </span>
                    </div>
                  </td>
                  <td class="vsve-mono-num whitespace-nowrap px-4 py-3 text-right font-mono text-gray-700 dark:text-dark-200">
                    {{ row.requests.toLocaleString() }}
                  </td>
                  <td class="vsve-mono-num whitespace-nowrap px-4 py-3 text-right font-mono text-gray-500 dark:text-dark-400">
                    {{ formatNum(row.total_tokens) }}
                  </td>
                  <td class="vsve-mono-num whitespace-nowrap px-4 py-3 text-right font-mono font-semibold text-gray-950 dark:text-white">
                    {{ formatSiteCost(row.actual_cost || 0, 4) }}
                  </td>
                  <td class="whitespace-nowrap px-5 py-3">
                    <div class="flex items-center justify-end gap-2.5">
                      <div class="h-1.5 w-20 overflow-hidden rounded-full bg-[var(--vsve-kumo-recessed)]">
                        <div
                          class="h-full rounded-full bg-gray-900 dark:bg-white"
                          :style="{ width: `${Math.max(2, Math.min(100, row.share))}%` }"
                        />
                      </div>
                      <span class="vsve-mono-num w-11 text-right font-mono text-[11px] text-gray-500 dark:text-dark-400">
                        {{ row.share.toFixed(1) }}%
                      </span>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </VsveLayerCard>

        <!-- 4. 7x24 Weekday x Hour Traffic Heatmap -->
        <VsveLayerCard
          :title="isZh ? '流量与活跃时段' : 'Traffic Heatmap'"
          :description="isZh ? '按星期 × 小时分布的近期请求热力图' : 'Request distribution across weekday × hour slots'"
        >
          <template #header-extra>
            <div class="flex items-center gap-1.5 text-[11px] text-gray-500 dark:text-dark-400">
              <span>{{ isZh ? '低' : 'Low' }}</span>
              <span
                v-for="(levelClass, idx) in HEATMAP_LEVEL_CLASSES"
                :key="idx"
                class="h-2.5 w-2.5 rounded-[3px]"
                :class="levelClass"
              />
              <span>{{ isZh ? '高' : 'High' }}</span>
            </div>
          </template>
          <div class="overflow-x-auto px-5 py-4">
            <div class="min-w-[600px] space-y-1.5">
              <!-- Hour Axis -->
              <div class="grid grid-cols-[32px_repeat(24,minmax(0,1fr))] gap-1 text-[10px] font-mono text-gray-400 dark:text-dark-500">
                <span />
                <span v-for="h in 24" :key="h" class="text-center">
                  {{ (h - 1) % 3 === 0 ? h - 1 : '' }}
                </span>
              </div>
              <!-- 7 Weekday Rows -->
              <div
                v-for="(row, dayIdx) in heatmapGrid"
                :key="dayIdx"
                class="grid grid-cols-[32px_repeat(24,minmax(0,1fr))] items-center gap-1"
              >
                <span class="text-[11px] font-medium text-gray-500 dark:text-dark-400">
                  {{ weekdayLabels[dayIdx] }}
                </span>
                <div
                  v-for="(count, hourIdx) in row"
                  :key="hourIdx"
                  class="h-4 rounded-[3px] transition-colors"
                  :class="heatmapCellClass(count)"
                  :title="`${weekdayLabels[dayIdx]} ${String(hourIdx).padStart(2, '0')}:00 · ${count} ${isZh ? '次请求' : 'requests'}`"
                />
              </div>
            </div>
          </div>
        </VsveLayerCard>

        <!-- 5. Recent Usage Table (Clean Kumo Hairline Rows — Zero Duplicate Headers) -->
        <VsveLayerCard
          :title="isZh ? '最近调用记录' : 'Recent Requests'"
          :description="isZh ? '当前时间窗口内最近的模型请求摘要' : 'Most recent gateway requests in the active window'"
        >
          <template #header-extra>
            <router-link
              to="/usage"
              class="inline-flex h-7 items-center gap-1 rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2.5 text-xs font-medium text-gray-700 transition-colors hover:bg-[var(--vsve-kumo-recessed)] dark:text-gray-200"
            >
              <span>{{ isZh ? '全部使用日志' : 'All Logs' }}</span>
              <span aria-hidden="true">&rarr;</span>
            </router-link>
          </template>

          <div v-if="loadingUsage" class="flex items-center justify-center py-12">
            <LoadingSpinner size="md" />
          </div>
          <div
            v-else-if="recentError"
            data-testid="dashboard-recent-error"
            class="flex flex-col items-center justify-center gap-2.5 px-5 py-10 text-center"
          >
            <p class="text-sm text-gray-500 dark:text-dark-400">
              {{ isZh ? '最近调用记录加载失败' : 'Failed to load recent requests' }}
            </p>
            <button
              type="button"
              data-testid="dashboard-recent-retry"
              class="btn btn-secondary btn-sm h-8"
              @click="loadRecent"
            >
              {{ isZh ? '重试' : 'Retry' }}
            </button>
          </div>
          <div
            v-else-if="recentUsage.length === 0"
            class="px-5 py-10 text-center text-sm text-gray-500 dark:text-dark-400"
          >
            {{ t('dashboard.noUsageRecords') }}
          </div>
          <div v-else class="divide-y divide-[var(--vsve-kumo-hairline)]">
            <div
              v-for="log in recentUsage.slice(0, 8)"
              :key="log.id"
              class="flex flex-wrap items-center justify-between gap-3 px-5 py-3 text-xs transition-colors hover:bg-[var(--vsve-kumo-elevated)]"
            >
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                  <ModelVendorIcon :vendor="detectVendor(log.model, '')" size="xs" />
                  <span class="truncate font-mono text-[13px] font-medium text-gray-950 dark:text-white">
                    {{ log.model }}
                  </span>
                  <span
                    class="rounded bg-[var(--vsve-kumo-recessed)] px-1.5 py-0.5 font-mono text-[10px] text-gray-600 ring-1 ring-[var(--vsve-kumo-hairline)] dark:text-dark-300"
                  >
                    {{ log.stream ? t('usage.stream') : t('usage.sync') }}
                  </span>
                </div>
                <p class="vsve-mono-num mt-0.5 font-mono text-[11px] text-gray-400 dark:text-dark-500">
                  {{ formatDateTime(log.created_at) }}
                  <span v-if="log.duration_ms"> · {{ log.duration_ms }}ms</span>
                </p>
              </div>

              <div class="flex items-center gap-5 text-right">
                <div>
                  <div class="vsve-mono-num font-mono text-[13px] font-medium text-gray-900 dark:text-white">
                    {{ (log.input_tokens + log.output_tokens).toLocaleString() }}
                  </div>
                  <div class="text-[11px] text-gray-400 dark:text-dark-500">
                    {{ t('dashboard.tokens') }}
                  </div>
                </div>
                <div class="min-w-[84px]">
                  <div class="vsve-mono-num font-mono text-[13px] font-semibold text-gray-950 dark:text-white">
                    {{ formatSiteCost(log.actual_cost || 0, 4) }}
                  </div>
                  <div class="vsve-mono-num font-mono text-[11px] text-gray-400 dark:text-dark-500">
                    {{ formatSiteCost(log.total_cost || 0, 4) }}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </VsveLayerCard>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { usageAPI, type UserDashboardStats as UserStatsType } from '@/api/usage'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import VsvePageHeader from '@/components/console/VsvePageHeader.vue'
import VsveLayerCard from '@/components/console/VsveLayerCard.vue'
import VsveMetricStrip, { type VsveMetricItem } from '@/components/console/VsveMetricStrip.vue'
import VsveSegmentedTabs from '@/components/console/VsveSegmentedTabs.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import ModelVendorIcon from '@/components/icons/ModelVendorIcon.vue'
import { detectVendor, getVendorWellClass } from '@/components/modelPlaza/catalogUtils'
import type { UsageLog, TrendDataPoint, ModelStat, PlatformQuotaItem } from '@/types'
import { getMyPlatformQuotas } from '@/api/user'
import { formatDateLocalInput, formatDateTime } from '@/utils/format'
import { formatSiteCost, formatSiteMoney } from '@/composables/useSiteCurrency'

type RangePreset = '24h' | '7d' | '30d'

const { t, locale } = useI18n()
const authStore = useAuthStore()
const user = computed(() => authStore.user)
const isZh = computed(() => locale.value.toLowerCase().startsWith('zh'))

const stats = ref<UserStatsType | null>(null)
const loading = ref(false)
const loadingUsage = ref(false)
const loadingTrend = ref(false)
const loadingModels = ref(false)
const loadingCharts = computed(() => loadingTrend.value || loadingModels.value)
const statsError = ref(false)
const trendError = ref(false)
const modelsError = ref(false)
const recentError = ref(false)
const trendData = ref<TrendDataPoint[]>([])
const modelStats = ref<ModelStat[]>([])
const recentUsage = ref<UsageLog[]>([])
const platformQuotas = ref<PlatformQuotaItem[] | null>(null)

let statsReqSeq = 0
let trendReqSeq = 0
let modelsReqSeq = 0
let recentReqSeq = 0
let quotasReqSeq = 0

const rangePreset = ref<RangePreset>('7d')
const rankingMetric = ref<'requests' | 'cost'>('requests')
const rankingMetricOptions = computed(() => [
  { value: 'requests' as const, label: isZh.value ? '请求数' : 'Requests' },
  { value: 'cost' as const, label: isZh.value ? '消耗' : 'Spend' },
])
const rankedModels = computed(() => {
  const list = modelStats.value || []
  const total = list.reduce(
    (acc, item) =>
      acc + (rankingMetric.value === 'cost' ? Number(item.actual_cost || 0) : Number(item.requests || 0)),
    0
  )
  return [...list]
    .sort((a, b) =>
      rankingMetric.value === 'cost'
        ? Number(b.actual_cost || 0) - Number(a.actual_cost || 0)
        : Number(b.requests || 0) - Number(a.requests || 0)
    )
    .slice(0, 8)
    .map((item) => {
      const value =
        rankingMetric.value === 'cost' ? Number(item.actual_cost || 0) : Number(item.requests || 0)
      return {
        ...item,
        share: total > 0 ? (value / total) * 100 : 0,
      }
    })
})
const startDate = ref(formatDateLocalInput(new Date(Date.now() - 6 * 86400000)))
const endDate = ref(formatDateLocalInput(new Date()))
const granularity = ref<'day' | 'hour'>('day')

const rangeOptions = [
  { value: '24h' as RangePreset, label: '24H' },
  { value: '7d' as RangePreset, label: '7D' },
  { value: '30d' as RangePreset, label: '30D' },
]

const granularityLabel = computed(() =>
  granularity.value === 'hour' ? (isZh.value ? '小时' : 'Hour') : isZh.value ? '天' : 'Day'
)

watch(rangePreset, (preset) => {
  const now = Date.now()
  endDate.value = formatDateLocalInput(new Date(now))
  if (preset === '24h') {
    startDate.value = formatDateLocalInput(new Date(now - 86400000))
    granularity.value = 'hour'
  } else if (preset === '30d') {
    startDate.value = formatDateLocalInput(new Date(now - 29 * 86400000))
    granularity.value = 'day'
  } else {
    startDate.value = formatDateLocalInput(new Date(now - 6 * 86400000))
    granularity.value = 'day'
  }
  void loadCharts()
  void loadRecent()
})

function formatNum(n: number): string {
  if (!Number.isFinite(n)) return '0'
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(2)}M`
  if (n >= 10_000) return `${(n / 1_000).toFixed(1)}K`
  return Math.round(n).toLocaleString()
}

const kpiMetrics = computed<VsveMetricItem[]>(() => {
  const s = stats.value
  if (!s) return []
  const avgTokens = s.total_requests > 0 ? Math.round((s.total_tokens || 0) / s.total_requests) : 0
  return [
    {
      key: 'cost',
      label: isZh.value ? '累计消耗' : 'Total Spend',
      value: formatSiteMoney(s.total_actual_cost || 0, 2),
      subtext: `${isZh.value ? '今日消耗' : 'Today'} ${formatSiteCost(s.today_actual_cost || 0, 4)}`,
    },
    {
      key: 'requests',
      label: isZh.value ? '请求数' : 'Requests',
      value: formatNum(s.total_requests || 0),
      subtext: `${isZh.value ? '今日' : 'Today'} ${formatNum(s.today_requests || 0)} · RPM ${Number(s.rpm || 0).toFixed(2)}`,
    },
    {
      key: 'tokens',
      label: isZh.value ? '统计 Tokens' : 'Total Tokens',
      value: formatNum(s.total_tokens || 0),
      subtext: `${formatNum(avgTokens)} Tokens / ${isZh.value ? '请求' : 'req'}`,
    },
    {
      key: 'latency',
      label: isZh.value ? '平均延迟' : 'Avg Latency',
      value: s.average_duration_ms > 0 ? `${Math.round(s.average_duration_ms)}ms` : '—',
      subtext: `${isZh.value ? '活跃密钥' : 'Active keys'} ${s.active_api_keys || 0} / ${s.total_api_keys || 0}`,
      dot: (s.active_api_keys || 0) > 0 ? 'success' : 'neutral',
    },
  ]
})

// 7x24 Weekday x Hour Heatmap derived from recent usage logs
const weekdayLabels = computed(() =>
  isZh.value ? ['一', '二', '三', '四', '五', '六', '日'] : ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun']
)

const heatmapGrid = computed(() => {
  const grid = Array.from({ length: 7 }, () => Array<number>(24).fill(0))
  for (const log of recentUsage.value) {
    if (!log.created_at) continue
    const d = new Date(log.created_at)
    if (Number.isNaN(d.getTime())) continue
    const dayIdx = (d.getDay() + 6) % 7 // Mon=0 .. Sun=6
    const hourIdx = d.getHours()
    grid[dayIdx][hourIdx] += 1
  }
  return grid
})

const heatmapMax = computed(() => {
  let max = 0
  for (const row of heatmapGrid.value) {
    for (const c of row) {
      if (c > max) max = c
    }
  }
  return max
})

// GitHub contribution graph 5-step green palette (light & dark)
const HEATMAP_LEVEL_CLASSES = [
  'bg-[#ebedf0] ring-1 ring-inset ring-black/[0.04] dark:bg-[#161b22] dark:ring-white/[0.05]',
  'bg-[#9be9a8] ring-1 ring-inset ring-black/[0.05] dark:bg-[#0e4429] dark:ring-white/[0.06]',
  'bg-[#40c463] ring-1 ring-inset ring-black/[0.05] dark:bg-[#006d32] dark:ring-white/[0.06]',
  'bg-[#30a14e] ring-1 ring-inset ring-black/[0.05] dark:bg-[#26a641] dark:ring-white/[0.06]',
  'bg-[#216e39] ring-1 ring-inset ring-black/[0.06] dark:bg-[#39d353] dark:ring-white/[0.08]',
] as const

function heatmapCellClass(count: number): string {
  if (count <= 0 || heatmapMax.value <= 0) {
    return HEATMAP_LEVEL_CLASSES[0]
  }
  const ratio = count / heatmapMax.value
  if (ratio <= 0.25) return HEATMAP_LEVEL_CLASSES[1]
  if (ratio <= 0.5) return HEATMAP_LEVEL_CLASSES[2]
  if (ratio <= 0.75) return HEATMAP_LEVEL_CLASSES[3]
  return HEATMAP_LEVEL_CLASSES[4]
}

const loadStats = async () => {
  const seq = ++statsReqSeq
  loading.value = true
  statsError.value = false
  try {
    await authStore.refreshUser().catch((err) => {
      console.warn('Failed to refresh user profile:', err)
    })
    const res = await usageAPI.getDashboardStats()
    if (seq !== statsReqSeq) return
    stats.value = res
  } catch (error) {
    if (seq !== statsReqSeq) return
    console.error('Failed to load dashboard stats:', error)
    statsError.value = true
  } finally {
    if (seq === statsReqSeq) loading.value = false
  }
}

const loadTrend = async () => {
  const seq = ++trendReqSeq
  loadingTrend.value = true
  trendError.value = false
  try {
    const res = await usageAPI.getDashboardTrend({
      start_date: startDate.value,
      end_date: endDate.value,
      granularity: granularity.value,
    })
    if (seq !== trendReqSeq) return
    trendData.value = res.trend || []
  } catch (error) {
    if (seq !== trendReqSeq) return
    console.error('Failed to load trend data:', error)
    trendError.value = true
  } finally {
    if (seq === trendReqSeq) loadingTrend.value = false
  }
}

const loadModels = async () => {
  const seq = ++modelsReqSeq
  loadingModels.value = true
  modelsError.value = false
  try {
    const res = await usageAPI.getDashboardModels({
      start_date: startDate.value,
      end_date: endDate.value,
    })
    if (seq !== modelsReqSeq) return
    modelStats.value = res.models || []
  } catch (error) {
    if (seq !== modelsReqSeq) return
    console.error('Failed to load model stats:', error)
    modelsError.value = true
  } finally {
    if (seq === modelsReqSeq) loadingModels.value = false
  }
}

const loadCharts = () => {
  void loadTrend()
  void loadModels()
}

const loadRecent = async () => {
  const seq = ++recentReqSeq
  loadingUsage.value = true
  recentError.value = false
  try {
    const res = await usageAPI.getByDateRange(startDate.value, endDate.value)
    if (seq !== recentReqSeq) return
    recentUsage.value = res.items || []
  } catch (error) {
    if (seq !== recentReqSeq) return
    console.error('Failed to load recent usage:', error)
    recentError.value = true
  } finally {
    if (seq === recentReqSeq) loadingUsage.value = false
  }
}

const loadPlatformQuotas = async () => {
  const seq = ++quotasReqSeq
  try {
    const data = await getMyPlatformQuotas()
    if (seq !== quotasReqSeq) return
    platformQuotas.value = data.platform_quotas ?? []
  } catch (error) {
    if (seq !== quotasReqSeq) return
    console.warn('Failed to load platform quotas:', error)
    platformQuotas.value = []
  }
}

const resetDashboardState = () => {
  statsReqSeq += 1
  trendReqSeq += 1
  modelsReqSeq += 1
  recentReqSeq += 1
  quotasReqSeq += 1
  stats.value = null
  trendData.value = []
  modelStats.value = []
  recentUsage.value = []
  platformQuotas.value = null
  statsError.value = false
  trendError.value = false
  modelsError.value = false
  recentError.value = false
  loading.value = false
  loadingTrend.value = false
  loadingModels.value = false
  loadingUsage.value = false
}

const refreshAll = () => {
  void loadStats()
  loadCharts()
  void loadRecent()
  void loadPlatformQuotas()
}

watch(
  () => authStore.user?.id,
  (nextUserId, prevUserId) => {
    if (nextUserId === prevUserId) return
    resetDashboardState()
    if (nextUserId) {
      refreshAll()
    }
  }
)

onMounted(() => {
  refreshAll()
})
</script>

<style scoped>
.vsve-flat-embed :deep(> .card),
.vsve-flat-embed :deep(> div > .card) {
  border: 0 !important;
  border-radius: 0 !important;
  box-shadow: none !important;
  background: transparent !important;
}
</style>
