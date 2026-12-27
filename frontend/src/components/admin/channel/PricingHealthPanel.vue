<template>
  <VsveLayerCard
    :title="t('admin.channels.health.title')"
    :description="t('admin.channels.health.subtitle')"
    :danger="hasCriticalAnomaly"
    body-class="px-4 py-3.5 sm:px-5"
  >
    <template #icon>
      <Icon name="shield" size="sm" />
    </template>

    <template #header-extra>
      <span
        v-if="health"
        class="inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-[11px] font-medium"
        :class="statusBadgeClass"
      >
        <span class="h-1.5 w-1.5 rounded-full" :class="statusDotClass" />
        {{ statusBadgeText }}
      </span>
      <button
        type="button"
        class="btn btn-secondary btn-sm"
        :disabled="auditing || loading"
        data-testid="pricing-health-audit-btn"
        @click="handleAuditNow"
      >
        <Icon name="refresh" size="xs" class="mr-1.5" :class="auditing ? 'animate-spin' : ''" />
        {{ auditing ? t('admin.channels.health.auditing') : t('admin.channels.health.auditNow') }}
      </button>
      <button
        type="button"
        class="btn btn-secondary btn-sm"
        :disabled="loading || !health"
        data-testid="pricing-health-diffs-btn"
        @click="showDiffDialog = true"
      >
        {{ t('admin.channels.health.viewDiffs') }}
        <span
          v-if="priceChangeCount > 0"
          class="ml-1 rounded bg-amber-100 px-1.5 py-0.2 font-mono text-[10px] text-amber-800 dark:bg-amber-900/40 dark:text-amber-300"
        >
          {{ priceChangeCount }}
        </span>
      </button>
      <button
        type="button"
        class="btn btn-sm"
        :class="actionableAnomalyCount > 0 ? 'btn-primary' : 'btn-secondary'"
        :disabled="loading || !health"
        data-testid="pricing-health-anomalies-btn"
        @click="showAnomalyDialog = true"
      >
        {{ t('admin.channels.health.handleAnomalies') }}
        <span
          v-if="actionableAnomalyCount > 0"
          class="ml-1 rounded bg-white/20 px-1.5 py-0.2 font-mono text-[10px]"
        >
          {{ actionableAnomalyCount }}
        </span>
      </button>
    </template>

    <!-- Skeleton Loading -->
    <div v-if="loading && !health" class="grid grid-cols-2 gap-2.5 sm:grid-cols-4 xl:grid-cols-7">
      <div
        v-for="idx in 7"
        :key="idx"
        class="h-14 animate-pulse rounded-lg bg-[var(--vsve-kumo-recessed)]"
      />
    </div>

    <!-- Error + Retry -->
    <div
      v-else-if="loadError && !health"
      class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-red-200/80 bg-red-50/50 px-3.5 py-2.5 text-xs text-red-700 dark:border-red-900/50 dark:bg-red-950/20 dark:text-red-300"
    >
      <span>{{ loadError }}</span>
      <button type="button" class="btn btn-secondary btn-xs" @click="loadHealth">
        {{ t('admin.channels.health.retry') }}
      </button>
    </div>

    <!-- Metric Grid -->
    <div v-else-if="health" class="space-y-3">
      <div class="grid grid-cols-2 gap-px overflow-hidden rounded-lg bg-[var(--vsve-kumo-hairline)] ring-1 ring-[var(--vsve-kumo-hairline)] sm:grid-cols-4 xl:grid-cols-7">
        <div
          v-for="item in metricCells"
          :key="item.key"
          class="bg-[var(--vsve-kumo-base)] px-3.5 py-2.5"
        >
          <div class="text-[11px] font-medium text-gray-500 dark:text-dark-400">
            {{ item.label }}
          </div>
          <div class="mt-1 font-mono text-lg font-semibold tabular-nums" :class="item.toneClass">
            {{ item.value }}
          </div>
        </div>
      </div>

      <!-- Footer metadata line -->
      <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-1 text-xs text-gray-500 dark:text-dark-400">
        <div class="flex flex-wrap items-center gap-x-5 gap-y-1">
          <span>
            {{ t('admin.channels.health.lastAudit') }}:
            <strong class="font-mono font-medium text-gray-800 dark:text-gray-200">
              {{ formatDateShort(health.sync_health.last_weekly_audit_at || health.sync_health.last_sync_at) }}
            </strong>
          </span>
          <span>
            {{ t('admin.channels.health.nextAudit') }}:
            <strong
              class="font-mono font-medium"
              :class="health.sync_health.weekly_audit_overdue ? 'text-amber-600 dark:text-amber-400' : 'text-gray-800 dark:text-gray-200'"
            >
              {{ formatDateShort(health.sync_health.weekly_audit_due_at) }}
            </strong>
          </span>
        </div>
        <span
          v-if="health.sync_health.last_sync_error"
          class="max-w-md truncate text-red-600 dark:text-red-400"
          :title="health.sync_health.last_sync_error"
        >
          {{ health.sync_health.last_sync_error }}
        </span>
      </div>
    </div>
  </VsveLayerCard>

  <!-- Price Diffs Dialog -->
  <BaseDialog
    :show="showDiffDialog"
    :title="t('admin.channels.health.diffModalTitle')"
    width="wide"
    @close="showDiffDialog = false"
  >
    <div v-if="!health || health.price_changes.length === 0" class="py-8 text-center text-sm text-gray-500 dark:text-dark-400">
      {{ t('admin.channels.health.noDiffs') }}
    </div>
    <div v-else class="max-h-[60vh] overflow-auto">
      <table class="w-full text-left text-xs">
        <thead class="sticky top-0 bg-[var(--vsve-kumo-elevated)] text-[11px] text-gray-500 dark:text-dark-400">
          <tr>
            <th class="px-3 py-2 font-medium">{{ t('admin.channels.health.colModel') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.channels.health.colOldRate') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.channels.health.colNewRate') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.channels.health.colDirection') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--vsve-kumo-hairline)]">
          <tr v-for="item in health.price_changes" :key="item.model">
            <td class="px-3 py-2 font-mono text-gray-900 dark:text-white">{{ item.model }}</td>
            <td class="px-3 py-2 font-mono text-gray-600 dark:text-dark-300">
              {{ formatPerMillion(item.old_input_price) }} / {{ formatPerMillion(item.old_output_price) }}
            </td>
            <td class="px-3 py-2 font-mono text-gray-900 dark:text-white">
              {{ formatPerMillion(item.new_input_price) }} / {{ formatPerMillion(item.new_output_price) }}
            </td>
            <td class="px-3 py-2">
              <span
                class="inline-flex rounded px-1.5 py-0.5 text-[11px] font-medium"
                :class="
                  item.direction === 'increased'
                    ? 'bg-red-50 text-red-700 dark:bg-red-900/30 dark:text-red-300'
                    : 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
                "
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
    <div v-if="actionableAnomalies.length === 0" class="py-8 text-center text-sm text-gray-500 dark:text-dark-400">
      {{ t('admin.channels.health.noAnomalies') }}
    </div>
    <div v-else class="max-h-[60vh] overflow-auto">
      <table class="w-full text-left text-xs">
        <thead class="sticky top-0 bg-[var(--vsve-kumo-elevated)] text-[11px] text-gray-500 dark:text-dark-400">
          <tr>
            <th class="px-3 py-2 font-medium">{{ t('admin.channels.health.colModel') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.channels.health.colChannel') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.channels.health.colIssue') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.channels.health.colDetail') }}</th>
            <th class="px-3 py-2 text-right font-medium">{{ t('admin.channels.health.colAction') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--vsve-kumo-hairline)]">
          <tr v-for="(item, idx) in actionableAnomalies" :key="`${item.channel_id || 0}-${item.model}-${item.issue_type}-${idx}`">
            <td class="px-3 py-2.5 font-mono text-gray-900 dark:text-white">{{ item.model }}</td>
            <td class="px-3 py-2.5 text-gray-700 dark:text-gray-300">
              <span v-if="item.channel_name">{{ item.channel_name }}</span>
              <span v-else class="text-gray-400">-</span>
              <span v-if="item.platform" class="ml-1.5 text-[11px] text-gray-400">({{ item.platform }})</span>
            </td>
            <td class="px-3 py-2.5">
              <span class="inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[11px] font-medium" :class="issueBadgeClass(item)">
                <span class="font-mono">{{ item.severity }}</span>
                <span>{{ t('admin.channels.health.issueTypes.' + item.issue_type) }}</span>
              </span>
            </td>
            <td class="max-w-xs px-3 py-2.5 text-gray-600 dark:text-dark-300">{{ item.detail }}</td>
            <td class="px-3 py-2.5 text-right">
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
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { PricingHealthAnomaly, PricingHealthResponse } from '@/api/admin/channels'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import VsveLayerCard from '@/components/console/VsveLayerCard.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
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

const hasCriticalAnomaly = computed(() => {
  const s = health.value?.summary
  if (!s) return false
  return s.missing_pricing_models > 0 || s.cost_inverted_models > 0 || s.invalid_pricing_models > 0
})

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
  if (!sh) return ''
  if (sh.consecutive_sync_failures > 0) {
    return 'border-red-200 bg-red-50 text-red-700 dark:border-red-900/60 dark:bg-red-950/30 dark:text-red-300'
  }
  if (sh.weekly_audit_overdue) {
    return 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900/60 dark:bg-amber-950/30 dark:text-amber-300'
  }
  return 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-700 dark:text-gray-200'
})

const statusDotClass = computed(() => {
  const sh = health.value?.sync_health
  if (!sh) return 'bg-gray-400'
  if (sh.consecutive_sync_failures > 0) return 'bg-red-500'
  if (sh.weekly_audit_overdue) return 'bg-amber-500'
  return 'bg-emerald-500'
})

const metricCells = computed(() => {
  const s = health.value?.summary
  if (!s) return []
  return [
    {
      key: 'discovered',
      label: t('admin.channels.health.discovered'),
      value: s.discovered_models,
      toneClass: 'text-gray-950 dark:text-white',
    },
    {
      key: 'healthy',
      label: t('admin.channels.health.healthy'),
      value: s.healthy_models,
      toneClass: 'text-emerald-600 dark:text-emerald-400',
    },
    {
      key: 'missing',
      label: t('admin.channels.health.missing'),
      value: s.missing_pricing_models + s.invalid_pricing_models,
      toneClass: s.missing_pricing_models + s.invalid_pricing_models > 0
        ? 'text-red-600 dark:text-red-400'
        : 'text-gray-950 dark:text-white',
    },
    {
      key: 'increased',
      label: t('admin.channels.health.priceIncreased'),
      value: s.price_increased_models,
      toneClass: s.price_increased_models > 0
        ? 'text-amber-600 dark:text-amber-400'
        : 'text-gray-950 dark:text-white',
    },
    {
      key: 'expired',
      label: t('admin.channels.health.expired'),
      value: s.expired_pricing_models,
      toneClass: s.expired_pricing_models > 0
        ? 'text-amber-600 dark:text-amber-400'
        : 'text-gray-950 dark:text-white',
    },
    {
      key: 'inverted',
      label: t('admin.channels.health.costInverted'),
      value: s.cost_inverted_models,
      toneClass: s.cost_inverted_models > 0
        ? 'text-red-600 dark:text-red-400'
        : 'text-gray-950 dark:text-white',
    },
    {
      key: 'disabled',
      label: t('admin.channels.health.disabled'),
      value: s.disabled_models,
      toneClass: 'text-gray-500 dark:text-dark-400',
    },
  ]
})

function issueBadgeClass(item: PricingHealthAnomaly): string {
  if (item.severity === 'P0') {
    return 'bg-red-50 text-red-700 dark:bg-red-900/30 dark:text-red-300'
  }
  if (item.severity === 'P1') {
    return 'bg-amber-50 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
  }
  return 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-gray-300'
}

function formatDateShort(iso?: string | null): string {
  if (!iso) return t('admin.channels.health.neverSynced')
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toISOString().slice(0, 10)
}

function formatPerMillion(perToken: number): string {
  const perM = perToken * 1_000_000
  if (perM === 0) return '$0'
  return `$${perM < 0.01 ? perM.toFixed(4) : perM.toFixed(2)}`
}

async function loadHealth() {
  loading.value = true
  loadError.value = ''
  try {
    health.value = await adminAPI.channels.getPricingHealth()
  } catch (error: unknown) {
    loadError.value = extractApiErrorMessage(error, t('admin.channels.health.loadError'))
  } finally {
    loading.value = false
  }
}

async function handleAuditNow() {
  if (auditing.value) return
  auditing.value = true
  try {
    const res = await adminAPI.channels.triggerPricingAuditSync()
    health.value = res.health
    if (res.audit_result.remote_sync_skipped) {
      appStore.showSuccess(t('admin.channels.health.auditRemoteSkipped'))
    } else if (res.audit_result.price_increase_count > 0) {
      appStore.showSuccess(
        t('admin.channels.health.auditSuccessWithIncrease', {
          count: res.audit_result.price_increase_count,
        })
      )
    } else {
      appStore.showSuccess(
        t('admin.channels.health.auditSuccess', {
          count: res.audit_result.model_count,
        })
      )
    }
  } catch (error: unknown) {
    appStore.showError(extractApiErrorMessage(error, t('admin.channels.health.auditError')))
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
</script>
