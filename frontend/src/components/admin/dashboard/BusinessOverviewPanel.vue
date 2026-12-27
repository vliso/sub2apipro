<template>
  <VsveLayerCard
    :title="t('admin.dashboard.business.title')"
    :description="t('admin.dashboard.business.subtitle')"
    body-class="p-0"
  >
    <template #header-extra>
      <span
        class="inline-flex items-center rounded-md bg-[var(--vsve-kumo-recessed)] px-2 py-0.5 text-[11px] font-medium text-gray-600 dark:text-dark-300"
      >
        {{ t('admin.dashboard.business.costBasisBadge') }}
      </span>
      <button
        type="button"
        class="btn btn-secondary btn-xs"
        @click="router.push('/admin/orders/dashboard')"
      >
        {{ t('admin.dashboard.business.paymentDashboardLink') }}
      </button>
      <button
        type="button"
        class="btn btn-secondary btn-xs"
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
      <div v-for="idx in 8" :key="idx" class="h-24 animate-pulse bg-[var(--vsve-kumo-base)] px-5 py-4" />
    </div>

    <!-- Error + Retry -->
    <div
      v-else-if="loadError && !overview"
      class="flex flex-wrap items-center justify-between gap-3 px-5 py-4 text-xs text-red-600 dark:text-red-400"
    >
      <span>{{ loadError }}</span>
      <button type="button" class="btn btn-secondary btn-xs" @click="loadOverview">
        {{ t('admin.dashboard.business.retry') }}
      </button>
    </div>

    <!-- 8-Metric 4x2 Kumo Grid -->
    <div
      v-else-if="overview"
      class="grid grid-cols-2 gap-px bg-[var(--vsve-kumo-hairline)] lg:grid-cols-4"
    >
      <div
        v-for="item in metricCells"
        :key="item.key"
        class="flex flex-col justify-between bg-[var(--vsve-kumo-base)] px-5 py-4 transition-colors"
        :class="item.route ? 'cursor-pointer hover:bg-[var(--vsve-kumo-elevated)]/60' : 'hover:bg-[var(--vsve-kumo-elevated)]/40'"
        :data-testid="`business-metric-${item.key}`"
        @click="item.route && router.push(item.route)"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-medium text-gray-500 dark:text-dark-400">
            {{ item.label }}
          </span>
          <span
            v-if="item.badge"
            class="inline-flex items-center rounded-md bg-[var(--vsve-kumo-recessed)] px-1.5 py-0.5 font-mono text-[11px] font-medium"
            :class="item.badgeClass || 'text-gray-600 dark:text-dark-300'"
          >
            {{ item.badge }}
          </span>
        </div>
        <div class="vsve-mono-num mt-2 font-mono text-xl font-semibold tracking-tight sm:text-2xl" :class="item.valueClass">
          {{ item.value }}
        </div>
        <div class="mt-1.5 truncate text-xs text-gray-500 dark:text-dark-400" :title="item.subtext">
          {{ item.subtext }}
        </div>
      </div>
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

const metricCells = computed(() => {
  const o = overview.value
  if (!o) return []

  const marginBadge =
    o.estimated_gross_margin_pct === null || o.estimated_gross_margin_pct === undefined
      ? `${t('admin.dashboard.business.grossMarginLabel')} --`
      : `${t('admin.dashboard.business.grossMarginLabel')} ${o.estimated_gross_margin_pct.toFixed(1)}%`

  const profitPositive = o.estimated_gross_profit_usd >= 0
  const hasLeakage = o.today_zero_billed_anomaly_count > 0 || o.today_cost_inverted_loss_usd > 0
  const hasPending = o.pending_fulfillment_order_count > 0

  return [
    {
      key: 'recharge',
      label: t('admin.dashboard.business.todayRecharge'),
      value: formatMoney(o.today_recharge_usd, 2),
      subtext: t('admin.dashboard.business.todayRechargeSub', { count: o.today_recharge_orders }),
      valueClass: 'text-gray-950 dark:text-white',
      route: '/admin/orders'
    },
    {
      key: 'consumption',
      label: t('admin.dashboard.business.todayConsumption'),
      value: formatMoney(o.today_actual_consumption_usd, 4),
      subtext: t('admin.dashboard.business.todayConsumptionSub'),
      valueClass: 'text-emerald-600 dark:text-emerald-400',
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
          : profitPositive
            ? 'text-emerald-700 dark:text-emerald-300'
            : 'text-red-700 dark:text-red-300',
      subtext:
        o.estimated_gross_margin_pct === null
          ? t('admin.dashboard.business.grossMarginUnavailable')
          : `${t('admin.dashboard.business.todayConsumption')} - ${t('admin.dashboard.business.todayCost')}`,
      valueClass: profitPositive
        ? 'text-emerald-600 dark:text-emerald-400'
        : 'text-red-600 dark:text-red-400'
    },
    {
      key: 'free_subsidy',
      label: t('admin.dashboard.business.freeSubsidy'),
      value: formatMoney(o.today_free_subsidy_cost_usd, 4),
      subtext: t('admin.dashboard.business.freeSubsidySub', {
        usage: formatMoney(o.today_free_usage_subsidy_usd, 4),
        bonus: formatMoney(o.today_recharge_bonus_usd, 2)
      }),
      valueClass: o.today_free_subsidy_cost_usd > 0 ? 'text-amber-600 dark:text-amber-400' : 'text-gray-950 dark:text-white'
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
      valueClass: hasLeakage ? 'text-red-600 dark:text-red-400' : 'text-emerald-600 dark:text-emerald-400',
      route: '/admin/ops'
    },
    {
      key: 'pending_settlement',
      label: t('admin.dashboard.business.pendingSettlement'),
      value: formatMoney(o.pending_fulfillment_amount_usd, 2),
      subtext: t('admin.dashboard.business.pendingSettlementSub', {
        count: o.pending_fulfillment_order_count
      }),
      valueClass: hasPending ? 'text-amber-600 dark:text-amber-400' : 'text-gray-950 dark:text-white',
      route: '/admin/orders'
    },
    {
      key: 'new_paying_users',
      label: t('admin.dashboard.business.newPayingUsers'),
      value: o.today_new_paying_users.toLocaleString(),
      subtext: t('admin.dashboard.business.newPayingUsersSub'),
      valueClass: o.today_new_paying_users > 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-gray-950 dark:text-white',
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
