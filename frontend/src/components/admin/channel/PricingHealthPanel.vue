<template>
  <VsveLayerCard
    :title="t('admin.channels.health.title')"
    :description="t('admin.channels.health.subtitle')"
    body-class="p-0"
  >
    <template #icon>
      <Icon name="shield" size="sm" />
    </template>

    <template #header-extra>
      <span
        v-if="health"
        class="badge"
        :class="statusBadgeClass"
      >
        <span class="h-1.5 w-1.5 shrink-0 rounded-full" :class="statusDotClass" />
        {{ statusBadgeText }}
      </span>
      <button
        type="button"
        class="btn btn-secondary btn-sm h-8"
        :disabled="auditing || loading"
        data-testid="pricing-health-audit-btn"
        @click="handleAuditNow"
      >
        <Icon name="refresh" size="xs" :class="auditing ? 'animate-spin' : ''" />
        <span>{{ auditing ? t('admin.channels.health.auditing') : t('admin.channels.health.auditNow') }}</span>
      </button>
      <button
        type="button"
        class="btn btn-secondary btn-sm h-8"
        :disabled="loading || !health"
        data-testid="pricing-health-diffs-btn"
        @click="showDiffDialog = true"
      >
        <span>{{ t('admin.channels.health.viewDiffs') }}</span>
        <span
          v-if="priceChangeCount > 0"
          class="rounded bg-amber-100 px-1.5 py-0.5 font-mono text-[10px] leading-none text-amber-800 dark:bg-amber-900/40 dark:text-amber-300"
        >
          {{ priceChangeCount }}
        </span>
      </button>
      <button
        type="button"
        class="btn btn-sm h-8"
        :class="actionableAnomalyCount > 0 ? 'btn-primary' : 'btn-secondary'"
        :disabled="loading || !health"
        data-testid="pricing-health-anomalies-btn"
        @click="showAnomalyDialog = true"
      >
        <span>{{ t('admin.channels.health.handleAnomalies') }}</span>
        <span
          v-if="actionableAnomalyCount > 0"
          class="rounded bg-white/20 px-1.5 py-0.5 font-mono text-[10px] leading-none dark:bg-black/20"
        >
          {{ actionableAnomalyCount }}
        </span>
      </button>
    </template>

    <!-- Skeleton Loading -->
    <div
      v-if="loading && !health"
      class="grid grid-cols-2 gap-px bg-[var(--vsve-kumo-hairline)] sm:grid-cols-4 lg:grid-cols-7"
    >
      <div
        v-for="idx in 7"
        :key="idx"
        class="h-[72px] animate-pulse bg-[var(--vsve-kumo-base)] px-4 py-3"
      />
    </div>

    <!-- Error + Retry -->
    <div v-else-if="loadError && !health" class="p-4 sm:px-5">
      <InlineErrorRetry
        :message="loadError"
        :retry-label="t('admin.channels.health.retry')"
        @retry="loadHealth"
      />
    </div>

    <!-- Seamless Single-Layer 7-Col Hairline Metric Grid -->
    <div
      v-else-if="health"
      class="grid grid-cols-2 gap-px bg-[var(--vsve-kumo-hairline)] sm:grid-cols-4 lg:grid-cols-7"
    >
      <component
        :is="item.onClick ? 'button' : 'div'"
        v-for="item in metricCells"
        :key="item.key"
        :type="item.onClick ? 'button' : undefined"
        class="group flex flex-col justify-between bg-[var(--vsve-kumo-base)] px-4 py-3 text-left transition-colors"
        :class="
          item.onClick
            ? 'cursor-pointer hover:bg-[var(--vsve-kumo-elevated)]/70'
            : 'hover:bg-[var(--vsve-kumo-elevated)]/40'
        "
        @click="item.onClick && item.onClick()"
      >
        <div class="flex items-center justify-between gap-1.5">
          <span class="truncate text-xs font-medium text-gray-500 dark:text-dark-400">
            {{ item.label }}
          </span>
          <span
            v-if="item.dot"
            class="inline-block h-1.5 w-1.5 shrink-0 rounded-full"
            :class="item.dot"
          />
        </div>
        <div class="vsve-mono-num mt-1.5 flex items-baseline justify-between gap-1">
          <span class="font-mono text-xl font-semibold tracking-tight tabular-nums" :class="item.toneClass">
            {{ item.value }}
          </span>
          <Icon
            v-if="item.onClick"
            name="chevronRight"
            size="xs"
            class="shrink-0 text-gray-400 opacity-70 transition-transform group-hover:translate-x-0.5 group-hover:text-gray-800 dark:group-hover:text-white"
          />
        </div>
      </component>
    </div>

    <!-- Kumo Native Footer Bar -->
    <template v-if="health" #footer>
      <div class="flex flex-wrap items-center gap-x-5 gap-y-1 text-xs text-gray-500 dark:text-dark-400">
        <span class="inline-flex items-center gap-1.5">
          <span>{{ t('admin.channels.health.lastAudit') }}</span>
          <strong class="vsve-mono-num font-mono font-medium text-gray-900 dark:text-gray-100">
            {{ formatDateShort(health.sync_health.last_weekly_audit_at || health.sync_health.last_sync_at) }}
          </strong>
        </span>
        <span class="hidden h-3 w-px bg-[var(--vsve-kumo-hairline)] sm:inline-block" />
        <span class="inline-flex items-center gap-1.5">
          <span>{{ t('admin.channels.health.nextAudit') }}</span>
          <strong
            class="vsve-mono-num font-mono font-medium"
            :class="health.sync_health.weekly_audit_overdue ? 'text-amber-600 dark:text-amber-400' : 'text-gray-900 dark:text-gray-100'"
          >
            {{ formatDateShort(health.sync_health.weekly_audit_due_at) }}
          </strong>
        </span>
      </div>
      <span
        v-if="health.sync_health.last_sync_error"
        class="max-w-md truncate text-xs text-red-600 dark:text-red-400"
        :title="health.sync_health.last_sync_error"
      >
        {{ health.sync_health.last_sync_error }}
      </span>
    </template>
  </VsveLayerCard>

  <!-- Price Diffs Dialog -->
  <BaseDialog
    :show="showDiffDialog"
    :title="t('admin.channels.health.diffModalTitle')"
    width="wide"
    @close="showDiffDialog = false"
  >
    <div v-if="!health || priceRows.length === 0" class="py-10 text-center text-sm text-gray-500 dark:text-dark-400">
      {{ t('admin.channels.health.noDiffs') }}
    </div>
    <div v-else class="max-h-[60vh] overflow-auto rounded-xl border border-[var(--vsve-kumo-hairline)]">
      <table class="table">
        <thead class="sticky top-0 z-10">
          <tr>
            <th>{{ t('admin.channels.health.colModel') }}</th>
            <th>{{ t('admin.channels.health.colOldRate') }}</th>
            <th>{{ t('admin.channels.health.colNewRate') }}</th>
            <th>{{ t('admin.channels.health.colDirection') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in priceRows" :key="item.key">
            <td class="font-mono text-xs font-medium text-gray-950 dark:text-white">{{ item.model }}</td>
            <td class="vsve-mono-num font-mono text-xs text-gray-500 dark:text-dark-400">
              {{ item.previous }}
            </td>
            <td class="vsve-mono-num font-mono text-xs text-gray-950 dark:text-white">
              {{ item.current }}
            </td>
            <td>
              <span
                class="badge"
                :class="item.direction === 'increased' ? 'badge-danger' : 'badge-success'"
              >
                {{ item.direction === 'increased' ? t('admin.channels.health.dirIncreased') : t('admin.channels.health.dirDecreased') }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </BaseDialog>

  <!-- Anomalies Dialog -->
  <BaseDialog
    :show="showAnomalyDialog"
    :title="t('admin.channels.health.anomalyModalTitle')"
    width="extra-wide"
    @close="showAnomalyDialog = false"
  >
    <div v-if="actionableAnomalies.length === 0" class="py-10 text-center text-sm text-gray-500 dark:text-dark-400">
      {{ t('admin.channels.health.noAnomalies') }}
    </div>
    <div v-else class="max-h-[60vh] overflow-auto rounded-xl border border-[var(--vsve-kumo-hairline)]">
      <table class="table">
        <thead class="sticky top-0 z-10">
          <tr>
            <th>{{ t('admin.channels.health.colModel') }}</th>
            <th>{{ t('admin.channels.health.colChannel') }}</th>
            <th>{{ t('admin.channels.health.colIssue') }}</th>
            <th>{{ t('admin.channels.health.colDetail') }}</th>
            <th class="text-right">{{ t('admin.channels.health.colAction') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(item, idx) in actionableAnomalies" :key="`${item.channel_id || 0}-${item.model}-${item.issue_type}-${idx}`">
            <td class="font-mono text-xs font-medium text-gray-950 dark:text-white">{{ item.model }}</td>
            <td class="text-xs text-gray-700 dark:text-gray-300">
              <span v-if="item.channel_name" class="font-medium">{{ item.channel_name }}</span>
              <span v-else class="text-gray-400">-</span>
              <span v-if="item.platform" class="ml-1.5 text-[11px] text-gray-400 dark:text-dark-400">({{ item.platform }})</span>
            </td>
            <td>
              <span class="badge" :class="issueBadgeClass(item)">
                <span class="font-mono">{{ item.severity }}</span>
                <span>{{ formatIssueType(item.issue_type) }}</span>
              </span>
            </td>
            <td class="max-w-xs text-xs text-gray-600 dark:text-dark-300">{{ item.detail }}</td>
            <td class="text-right">
              <button
                v-if="item.channel_id"
                type="button"
                class="btn btn-secondary btn-xs"
                @click="handleJumpToChannel(item.channel_id)"
              >
                {{ t('admin.channels.health.editChannel') }}
              </button>
              <span v-else class="text-gray-400">-</span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { PricingHealthAnomaly, PricingHealthResponse } from '@/api/admin/channels'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import VsveLayerCard from '@/components/console/VsveLayerCard.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import InlineErrorRetry from '@/components/common/InlineErrorRetry.vue'
import Icon from '@/components/icons/Icon.vue'

const emit = defineEmits<{
  (e: 'edit-channel', channelId: number): void
}>()

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const auditing = ref(false)
const loadError = ref('')
const health = ref<PricingHealthResponse | null>(null)
const showDiffDialog = ref(false)
const showAnomalyDialog = ref(false)

const actionableAnomalies = computed(() =>
  (health.value?.anomalies ?? []).filter(a => a.issue_type !== 'disabled_channel')
)

const actionableAnomalyCount = computed(() => actionableAnomalies.value.length)
const priceChangeCount = computed(() => health.value?.price_changes?.length ?? 0)

const statusBadgeText = computed(() => {
  const sh = health.value?.sync_health
  if (!sh) return ''
  if (sh.consecutive_sync_failures > 0) {
    return t('admin.channels.health.statusSyncError', { count: sh.consecutive_sync_failures })
  }
  if (sh.weekly_audit_overdue) {
    return t('admin.channels.health.statusOverdue')
  }
  return t('admin.channels.health.statusHealthy')
})

const statusBadgeClass = computed(() => {
  const sh = health.value?.sync_health
  if (!sh) return 'badge-gray'
  if (sh.consecutive_sync_failures > 0) return 'badge-danger'
  if (sh.weekly_audit_overdue) return 'badge-warning'
  return 'badge-gray'
})

const statusDotClass = computed(() => {
  const sh = health.value?.sync_health
  if (!sh) return 'bg-gray-400'
  if (sh.consecutive_sync_failures > 0) return 'bg-red-500'
  if (sh.weekly_audit_overdue) return 'bg-amber-500'
  return 'bg-emerald-500'
})

interface PricingMetricCell {
  key: string
  label: string
  value: number
  toneClass: string
  dot?: string
  onClick?: () => void
}

const metricCells = computed<PricingMetricCell[]>(() => {
  const s = health.value?.summary
  if (!s) return []
  const missingTotal = s.missing_pricing_models + s.invalid_pricing_models + (s.unverified_models ?? 0)
  const referenceWarnings = s.cost_inverted_models + (s.below_catalog_models ?? 0)
  return [
    {
      key: 'discovered',
      label: t('admin.channels.health.discovered'),
      value: s.discovered_models,
      toneClass: 'text-gray-950 dark:text-white'
    },
    {
      key: 'healthy',
      label: t('admin.channels.health.healthy'),
      value: s.healthy_models,
      toneClass: 'text-gray-950 dark:text-white',
      dot: s.healthy_models > 0 ? 'bg-emerald-500' : undefined
    },
    {
      key: 'missing',
      label: t('admin.channels.health.missing'),
      value: missingTotal,
      toneClass: missingTotal > 0 ? 'text-red-600 dark:text-red-400' : 'text-gray-950 dark:text-white',
      dot: missingTotal > 0 ? 'bg-red-500' : undefined,
      onClick: missingTotal > 0 ? () => { showAnomalyDialog.value = true } : undefined
    },
    {
      key: 'increased',
      label: t('admin.channels.health.priceIncreased'),
      value: s.price_increased_models,
      toneClass: s.price_increased_models > 0 ? 'text-amber-600 dark:text-amber-400' : 'text-gray-950 dark:text-white',
      dot: s.price_increased_models > 0 ? 'bg-amber-500' : undefined,
      onClick: s.price_increased_models > 0 ? () => { showDiffDialog.value = true } : undefined
    },
    {
      key: 'expired',
      label: t('admin.channels.health.expired'),
      value: s.expired_pricing_models,
      toneClass: s.expired_pricing_models > 0 ? 'text-amber-600 dark:text-amber-400' : 'text-gray-950 dark:text-white',
      dot: s.expired_pricing_models > 0 ? 'bg-amber-500' : undefined
    },
    {
      key: 'inverted',
      label: t('admin.channels.health.costInverted'),
      value: referenceWarnings,
      toneClass: referenceWarnings > 0 ? 'text-red-600 dark:text-red-400' : 'text-gray-950 dark:text-white',
      dot: referenceWarnings > 0 ? 'bg-red-500' : undefined,
      onClick: referenceWarnings > 0 ? () => { showAnomalyDialog.value = true } : undefined
    },
    {
      key: 'disabled',
      label: t('admin.channels.health.disabled'),
      value: s.disabled_models,
      toneClass: 'text-gray-500 dark:text-dark-400'
    }
  ]
})

function issueBadgeClass(item: PricingHealthAnomaly): string {
  if (item.severity === 'P0') return 'badge-danger'
  if (item.severity === 'P1') return 'badge-warning'
  return 'badge-gray'
}

function formatIssueType(issueType: string): string {
  const key = `admin.channels.health.issueTypes.${issueType}`
  const translated = t(key)
  return translated === key ? issueType : translated
}

function formatDateShort(iso?: string | null): string {
  if (!iso) return t('admin.channels.health.neverSynced')
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function formatPerMillion(perToken: number): string {
  const perM = perToken * 1_000_000
  if (perM === 0) return '$0'
  return `$${perM < 0.01 ? perM.toFixed(4) : perM.toFixed(2)}`
}

function formatRate(field: string, value: number): string {
  if (field === 'long_threshold') return value ? `${value} tokens` : '—'
  if (field.endsWith('_multiplier')) return value ? `×${value}` : '—'
  if (field === 'per_image') return `$${value}`
  const price = Number((value * 1_000_000).toPrecision(10))
  return `$${price}/1M${field === 'cache_storage_hour' ? '/h' : ''}`
}

// 每个字段显示自己的计价单位和方向。旧的核价记录只含输入和输出价。
const priceRows = computed(() => (health.value?.price_changes ?? []).flatMap(item => {
  if (!item.rate_changes?.length) {
    return [{
      key: JSON.stringify([item.model]),
      model: item.model,
      previous: `${formatPerMillion(item.old_input_price)} / ${formatPerMillion(item.old_output_price)} (/1M)`,
      current: `${formatPerMillion(item.new_input_price)} / ${formatPerMillion(item.new_output_price)} (/1M)`,
      direction: item.direction
    }]
  }
  return item.rate_changes.map(rate => ({
    key: JSON.stringify([item.model, rate.field]),
    model: `${item.model} · ${t('admin.channels.health.rates.' + rate.field)}`,
    previous: formatRate(rate.field, rate.old),
    current: formatRate(rate.field, rate.new),
    direction: rate.direction
  }))
}))

let healthSeq = 0

async function loadHealth() {
  const seq = ++healthSeq
  loading.value = true
  loadError.value = ''
  try {
    const res = await adminAPI.channels.getPricingHealth()
    if (!disposed && !auditing.value && seq === healthSeq) {
      health.value = res
    }
  } catch (error: unknown) {
    if (!disposed && !auditing.value && seq === healthSeq) {
      loadError.value = extractApiErrorMessage(error, t('admin.channels.health.loadError'))
    }
  } finally {
    if (seq === healthSeq) {
      loading.value = false
    }
  }
}

let disposed = false

async function handleAuditNow() {
  if (auditing.value) return
  healthSeq += 1
  auditing.value = true
  try {
    const res = await adminAPI.channels.triggerPricingAuditSync()
    if (disposed) return
    health.value = res.health
    loadError.value = ''
    if (res.audit_result.price_increase_count > 0) {
      appStore.showSuccess(
        t('admin.channels.health.auditSuccessWithIncrease', {
          count: res.audit_result.price_increase_count
        })
      )
    } else if (res.audit_result.remote_sync_skipped) {
      appStore.showSuccess(t('admin.channels.health.auditRemoteSkipped'))
    } else {
      appStore.showSuccess(
        t('admin.channels.health.auditSuccess', {
          count: res.audit_result.model_count
        })
      )
    }
  } catch (error: unknown) {
    if (!disposed) {
      appStore.showError(extractApiErrorMessage(error, t('admin.channels.health.auditError')))
    }
  } finally {
    auditing.value = false
  }
}

function handleJumpToChannel(channelId: number) {
  showAnomalyDialog.value = false
  emit('edit-channel', channelId)
}

defineExpose({ loadHealth })

onMounted(() => {
  loadHealth()
})

onUnmounted(() => {
  disposed = true
  healthSeq += 1
})
</script>
