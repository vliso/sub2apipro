<template>
  <VsveLayerCard
    :title="t('admin.dashboard.business.title')"
    :description="t('admin.dashboard.business.subtitle')"
    body-class="p-0"
  >
    <template #header-extra>
      <span class="badge badge-gray">
        {{ t('admin.dashboard.business.costBasisBadge') }}
      </span>
      <button
        type="button"
        class="btn btn-secondary btn-sm h-8"
        @click="router.push('/admin/orders/dashboard')"
      >
        {{ t('admin.dashboard.business.paymentDashboardLink') }}
      </button>
      <button
        type="button"
        class="btn btn-secondary btn-sm h-8"
        @click="router.push('/admin/ops')"
      >
        {{ t('admin.dashboard.business.opsAnomaliesLink') }}
      </button>
    </template>

    <!-- Skeleton -->
    <div
      v-if="loading && !overview"
      class="grid grid-cols-2 gap-px bg-[var(--vsve-kumo-hairline)] lg:grid-cols-4"
    >
      <div v-for="idx in 8" :key="idx" class="h-[104px] animate-pulse bg-[var(--vsve-kumo-base)] px-5 py-4" />
    </div>

    <!-- Error + Retry -->
    <div v-else-if="loadError && !overview" class="p-4 sm:px-5">
      <InlineErrorRetry
        :message="loadError"
        :retry-label="t('admin.dashboard.business.retry')"
        @retry="loadOverview"
      />
    </div>

    <!-- 8-Metric 4x2 Kumo Strip Aligned with VsveMetricStrip -->
    <div
      v-else-if="overview"
      class="grid grid-cols-2 gap-px bg-[var(--vsve-kumo-hairline)] lg:grid-cols-4"
    >
      <component
        :is="item.route ? 'button' : 'div'"
        v-for="item in metricCells"
        :key="item.key"
        :type="item.route ? 'button' : undefined"
        class="group flex flex-col justify-between bg-[var(--vsve-kumo-base)] px-5 py-4 text-left transition-colors"
        :class="
          item.route
            ? 'cursor-pointer hover:bg-[var(--vsve-kumo-elevated)]/65'
            : 'hover:bg-[var(--vsve-kumo-elevated)]/40'
        "
        :data-testid="`business-metric-${item.key}`"
        @click="item.route && router.push(item.route)"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="truncate text-xs font-medium text-gray-500 dark:text-dark-400">
            {{ item.label }}
          </span>
          <span
            v-if="item.badge"
            class="inline-flex shrink-0 items-center rounded-md bg-[var(--vsve-kumo-recessed)] px-1.5 py-0.5 font-mono text-[11px] font-medium"
            :class="item.badgeClass || 'text-gray-600 dark:text-dark-300'"
          >
            {{ item.badge }}
          </span>
          <Icon
            v-else-if="item.route"
            name="chevronRight"
            size="xs"
            class="shrink-0 text-gray-400 opacity-60 transition-transform group-hover:translate-x-0.5 group-hover:text-gray-900 dark:group-hover:text-white"
          />
        </div>
        <div
          class="vsve-mono-num mt-2 font-mono text-2xl font-semibold tracking-tight"
          :class="item.valueClass"
        >
          {{ item.value }}
        </div>
        <div
          class="mt-1.5 flex items-center gap-1.5 text-xs text-gray-500 dark:text-dark-400"
          :title="item.subtext"
        >
          <span
            v-if="item.dot"
            class="inline-block h-1.5 w-1.5 shrink-0 rounded-full"
            :class="item.dot"
          />
          <span class="truncate">{{ item.subtext }}</span>
        </div>
      </component>
    </div>
  </VsveLayerCard>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { adminAPI } from '@/api/admin'
import type { DashboardBusinessOverview } from '@/api/admin/dashboard'
import { formatSiteCost } from '@/composables/useSiteCurrency'
import { extractApiErrorMessage } from '@/utils/apiError'
import VsveLayerCard from '@/components/console/VsveLayerCard.vue'
import InlineErrorRetry from '@/components/common/InlineErrorRetry.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const router = useRouter()

const loading = ref(false)
const loadError = ref('')
const overview = ref<DashboardBusinessOverview | null>(null)
let loadSeq = 0

function formatMoney(amount: number, decimals = 2): string {
  const num = Number.isFinite(amount) ? amount : 0
  if (num < 0) {
    return `-${formatSiteCost(Math.abs(num), decimals)}`
  }
  return formatSiteCost(num, decimals, { indicateSubPrecision: decimals >= 4 })
}

interface BusinessMetricCell {
  key: string
  label: string
  value: string
  subtext: string
  valueClass: string
  badge?: string
  badgeClass?: string
  dot?: string
  route?: string
}

const metricCells = computed<BusinessMetricCell[]>(() => {
  const o = overview.value
  if (!o) return []

  const marginBadge =
    o.estimated_gross_margin_pct === null || o.estimated_gross_margin_pct === undefined
      ? `${t('admin.dashboard.business.grossMarginLabel')} --`
      : `${t('admin.dashboard.business.grossMarginLabel')} ${o.estimated_gross_margin_pct.toFixed(1)}%`

  const profitNegative = o.estimated_gross_profit_usd < 0
  const hasLeakage = o.today_zero_billed_anomaly_count > 0 || o.today_cost_inverted_loss_usd > 0
  const hasPending = o.pending_fulfillment_order_count > 0

  return [
    {
      key: 'recharge',
      label: t('admin.dashboard.business.todayRecharge'),
      value: formatMoney(o.today_recharge_usd, 2),
      subtext: t('admin.dashboard.business.todayRechargeSub', { count: o.today_recharge_orders }),
      valueClass: 'text-gray-950 dark:text-white',
      dot: o.today_recharge_orders > 0 ? 'bg-emerald-500' : 'bg-gray-400 dark:bg-dark-500',
      route: '/admin/orders'
    },
    {
      key: 'consumption',
      label: t('admin.dashboard.business.todayConsumption'),
      value: formatMoney(o.today_actual_consumption_usd, 4),
      subtext: t('admin.dashboard.business.todayConsumptionSub'),
      valueClass: 'text-gray-950 dark:text-white',
      dot: o.today_actual_consumption_usd > 0 ? 'bg-emerald-500' : 'bg-gray-400 dark:bg-dark-500',
      route: '/admin/usage'
    },
    {
      key: 'cost',
      label: t('admin.dashboard.business.todayCost'),
      value: formatMoney(o.today_account_stats_cost_usd, 4),
      subtext: t('admin.dashboard.business.todayCostSub'),
      valueClass: 'text-gray-950 dark:text-white'
    },
    {
      key: 'gross_profit',
      label: t('admin.dashboard.business.todayGrossProfit'),
      value: formatMoney(o.estimated_gross_profit_usd, 4),
      badge: marginBadge,
      badgeClass:
        o.estimated_gross_margin_pct === null
          ? 'text-gray-500 dark:text-dark-400'
          : profitNegative
            ? 'text-red-700 dark:text-red-300'
            : 'text-emerald-700 dark:text-emerald-300',
      subtext:
        o.estimated_gross_margin_pct === null
          ? t('admin.dashboard.business.grossMarginUnavailable')
          : `${t('admin.dashboard.business.todayConsumption')} - ${t('admin.dashboard.business.todayCost')}`,
      valueClass: profitNegative
        ? 'text-red-600 dark:text-red-400'
        : 'text-gray-950 dark:text-white',
      dot:
        o.estimated_gross_margin_pct === null
          ? 'bg-gray-400 dark:bg-dark-500'
          : profitNegative
            ? 'bg-red-500'
            : 'bg-emerald-500'
    },
    {
      key: 'free_subsidy',
      label: t('admin.dashboard.business.freeSubsidy'),
      value: formatMoney(o.today_free_subsidy_cost_usd, 4),
      subtext: t('admin.dashboard.business.freeSubsidySub', {
        usage: formatMoney(o.today_free_usage_subsidy_usd, 4),
        bonus: formatMoney(o.today_recharge_bonus_usd, 2)
      }),
      valueClass: 'text-gray-950 dark:text-white',
      dot: o.today_free_subsidy_cost_usd > 0 ? 'bg-amber-500' : 'bg-gray-400 dark:bg-dark-500'
    },
    {
      key: 'leakage',
      label: t('admin.dashboard.business.leakageRisk'),
      value: hasLeakage
        ? `${o.today_zero_billed_anomaly_count} / ${formatMoney(o.today_cost_inverted_loss_usd, 4)}`
        : '0',
      subtext: t('admin.dashboard.business.leakageRiskSub', {
        count: o.today_zero_billed_anomaly_count,
        loss: formatMoney(o.today_cost_inverted_loss_usd, 4)
      }),
      valueClass: hasLeakage
        ? 'text-red-600 dark:text-red-400'
        : 'text-gray-950 dark:text-white',
      dot: hasLeakage ? 'bg-red-500' : 'bg-emerald-500',
      route: '/admin/ops'
    },
    {
      key: 'pending_settlement',
      label: t('admin.dashboard.business.pendingSettlement'),
      value: formatMoney(o.pending_fulfillment_amount_usd, 2),
      subtext: t('admin.dashboard.business.pendingSettlementSub', {
        count: o.pending_fulfillment_order_count
      }),
      valueClass: hasPending
        ? 'text-amber-600 dark:text-amber-400'
        : 'text-gray-950 dark:text-white',
      dot: hasPending ? 'bg-amber-500' : 'bg-gray-400 dark:bg-dark-500',
      route: '/admin/orders'
    },
    {
      key: 'new_paying_users',
      label: t('admin.dashboard.business.newPayingUsers'),
      value: o.today_new_paying_users.toLocaleString(),
      subtext: t('admin.dashboard.business.newPayingUsersSub'),
      valueClass: 'text-gray-950 dark:text-white',
      dot: o.today_new_paying_users > 0 ? 'bg-emerald-500' : 'bg-gray-400 dark:bg-dark-500',
      route: '/admin/orders'
    }
  ]
})

async function loadOverview() {
  if (typeof adminAPI.dashboard?.getBusinessOverview !== 'function') {
    return
  }
  const currentSeq = ++loadSeq
  loading.value = true
  loadError.value = ''
  try {
    const res = await adminAPI.dashboard.getBusinessOverview()
    if (currentSeq !== loadSeq) return
    overview.value = res
  } catch (error: unknown) {
    if (currentSeq !== loadSeq) return
    loadError.value = extractApiErrorMessage(error, t('admin.dashboard.business.loadError'))
  } finally {
    if (currentSeq === loadSeq) {
      loading.value = false
    }
  }
}

defineExpose({ loadOverview })

onMounted(() => {
  void loadOverview()
})
</script>
