<template>
  <VsveLayerCard
    :title="t('admin.ops.businessAnomalies.title')"
    :description="t('admin.ops.businessAnomalies.subtitle')"
    body-class="p-0"
  >
    <template #icon>
      <Icon name="shield" size="sm" />
    </template>

    <template #header-extra>
      <span
        v-if="data"
        class="badge"
        :class="summaryBadgeClass"
      >
        <span class="h-1.5 w-1.5 shrink-0 rounded-full" :class="summaryDotClass" />
        {{
          hasAnyActive
            ? t('admin.ops.businessAnomalies.activeCount', { p0: data.p0_count, p1: data.p1_count })
            : t('admin.ops.businessAnomalies.allClear')
        }}
      </span>
      <button
        type="button"
        class="btn btn-secondary btn-sm h-8"
        :disabled="loading"
        data-testid="ops-business-anomalies-refresh"
        @click="fetchAnomalies"
      >
        <Icon name="refresh" size="xs" :class="loading ? 'animate-spin' : ''" />
        <span>{{ t('admin.ops.businessAnomalies.refresh') }}</span>
      </button>
    </template>

    <!-- Skeleton -->
    <div v-if="loading && !data" class="grid grid-cols-1 gap-px bg-[var(--vsve-kumo-hairline)] lg:grid-cols-2">
      <div v-for="idx in 6" :key="idx" class="h-[72px] animate-pulse bg-[var(--vsve-kumo-base)] px-5 py-3.5" />
    </div>

    <!-- Error + Retry -->
    <div v-else-if="loadError && !data" class="p-4 sm:px-5">
      <InlineErrorRetry
        :message="loadError"
        :retry-label="t('admin.ops.businessAnomalies.retry')"
        @retry="fetchAnomalies"
      />
    </div>

    <!-- 2-Column Single-Layer Hairline List -->
    <div
      v-else-if="data"
      class="grid grid-cols-1 gap-px bg-[var(--vsve-kumo-hairline)] lg:grid-cols-2"
    >
      <div
        v-for="item in sortedItems"
        :key="item.code"
        class="flex items-center justify-between gap-4 bg-[var(--vsve-kumo-base)] px-4 py-3.5 transition-colors hover:bg-[var(--vsve-kumo-elevated)]/55 sm:px-5"
        :class="itemAccentClass(item)"
        :data-testid="`ops-business-anomaly-${item.code}`"
      >
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <span
              class="inline-block h-1.5 w-1.5 shrink-0 rounded-full"
              :class="itemDotClass(item)"
            />
            <span
              class="badge px-1.5 py-0 font-mono text-[10px] leading-4"
              :class="severityChipClass(item)"
            >
              {{ item.severity }}
            </span>
            <span
              class="text-[13px] font-medium"
              :class="item.active ? 'text-gray-950 dark:text-white' : 'text-gray-600 dark:text-dark-300'"
            >
              {{ itemTitle(item.code) }}
            </span>
            <span
              v-if="item.active && item.count > 0"
              class="vsve-mono-num rounded-md bg-[var(--vsve-kumo-recessed)] px-1.5 py-0.5 font-mono text-[11px] font-semibold leading-none text-gray-900 dark:text-white"
            >
              {{ item.count }}
            </span>
            <span
              v-if="!item.active"
              class="text-[11px] font-medium text-emerald-600 dark:text-emerald-400"
            >
              {{ t('admin.ops.businessAnomalies.statusNormal') }}
            </span>
            <HelpTooltip
              v-if="basisLabel(item.basis_note)"
              :content="basisLabel(item.basis_note)"
              width-class="w-60"
            />
          </div>
          <p
            class="mt-1 truncate text-xs"
            :class="item.active ? 'text-gray-700 dark:text-dark-200' : 'text-gray-400 dark:text-dark-400'"
            :title="item.detail"
          >
            {{ item.detail }}
          </p>
        </div>

        <button
          v-if="item.drilldown_route"
          type="button"
          class="btn btn-xs shrink-0"
          :class="item.active ? 'btn-secondary' : 'btn-ghost'"
          :data-testid="`ops-business-anomaly-go-${item.code}`"
          @click="handleDrilldown(item)"
        >
          <span>{{ t('admin.ops.businessAnomalies.drilldown') }}</span>
          <Icon name="chevronRight" size="xs" />
        </button>
      </div>
    </div>
  </VsveLayerCard>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  opsAPI,
  type OpsBusinessAnomaliesResponse,
  type OpsBusinessAnomaly
} from '@/api/admin/ops'
import { extractApiErrorMessage } from '@/utils/apiError'
import VsveLayerCard from '@/components/console/VsveLayerCard.vue'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import InlineErrorRetry from '@/components/common/InlineErrorRetry.vue'
import Icon from '@/components/icons/Icon.vue'

const props = withDefaults(
  defineProps<{
    refreshToken?: number
  }>(),
  {
    refreshToken: 0
  }
)

const { t } = useI18n()
const router = useRouter()

const loading = ref(false)
const loadError = ref('')
const data = ref<OpsBusinessAnomaliesResponse | null>(null)
let abortController: AbortController | null = null

const hasP0 = computed(() => (data.value?.p0_count ?? 0) > 0)
const hasAnyActive = computed(() => (data.value?.p0_count ?? 0) + (data.value?.p1_count ?? 0) > 0)

const SEVERITY_RANK: Record<string, number> = { P0: 0, P1: 1 }

// Active anomalies surface first while preserving strict weak ordering across severities
const sortedItems = computed(() => {
  const list = data.value?.items ?? []
  return [...list].sort((a, b) => {
    if (a.active !== b.active) return a.active ? -1 : 1
    return (SEVERITY_RANK[a.severity] ?? 99) - (SEVERITY_RANK[b.severity] ?? 99)
  })
})

const summaryBadgeClass = computed(() => {
  if (hasP0.value) return 'badge-danger'
  if (hasAnyActive.value) return 'badge-warning'
  return 'badge-gray'
})

const summaryDotClass = computed(() => {
  if (hasP0.value) return 'bg-red-500'
  if (hasAnyActive.value) return 'bg-amber-500'
  return 'bg-emerald-500'
})

function itemAccentClass(item: OpsBusinessAnomaly): string {
  if (!item.active) return ''
  return item.severity === 'P0'
    ? 'border-l-2 border-l-red-500'
    : 'border-l-2 border-l-amber-500'
}

function itemDotClass(item: OpsBusinessAnomaly): string {
  if (!item.active) return 'bg-emerald-500'
  return item.severity === 'P0' ? 'bg-red-500' : 'bg-amber-500'
}

function severityChipClass(item: OpsBusinessAnomaly): string {
  if (!item.active) return 'badge-gray'
  return item.severity === 'P0' ? 'badge-danger' : 'badge-warning'
}

function itemTitle(code: string): string {
  const key = `admin.ops.businessAnomalies.items.${code}`
  const translated = t(key)
  return translated === key ? code : translated
}

function basisLabel(basis?: string): string {
  if (basis === 'account_stats_cost_basis') {
    return t('admin.ops.businessAnomalies.basisAccountStats')
  }
  if (basis === 'billing_cache_read_ratio') {
    return t('admin.ops.businessAnomalies.basisBillingCache')
  }
  return ''
}

function handleDrilldown(item: OpsBusinessAnomaly) {
  if (!item.drilldown_route) return
  router.push({
    path: item.drilldown_route,
    query: item.drilldown_query || undefined
  })
}

async function fetchAnomalies() {
  abortController?.abort()
  const controller = new AbortController()
  abortController = controller
  loading.value = true
  loadError.value = ''
  try {
    const result = await opsAPI.getBusinessAnomalies({ signal: controller.signal })
    if (!controller.signal.aborted) data.value = result
  } catch (error: unknown) {
    if (controller.signal.aborted) return
    if (
      error &&
      typeof error === 'object' &&
      ((error as { name?: string }).name === 'CanceledError' ||
        (error as { name?: string }).name === 'AbortError' ||
        (error as { code?: string }).code === 'ERR_CANCELED')
    ) {
      return
    }
    loadError.value = extractApiErrorMessage(error, t('admin.ops.businessAnomalies.loadError'))
  } finally {
    if (abortController === controller) {
      loading.value = false
      abortController = null
    }
  }
}

watch(
  () => props.refreshToken,
  (val, oldVal) => {
    if (val !== oldVal && val > 0) {
      fetchAnomalies()
    }
  }
)

onMounted(() => {
  fetchAnomalies()
})

onUnmounted(() => {
  abortController?.abort()
  abortController = null
})
</script>
