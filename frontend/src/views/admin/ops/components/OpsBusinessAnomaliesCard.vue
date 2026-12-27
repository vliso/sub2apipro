<template>
  <VsveLayerCard
    :title="t('admin.ops.businessAnomalies.title')"
    :description="t('admin.ops.businessAnomalies.subtitle')"
    :danger="hasP0"
    body-class="p-0"
  >
    <template #icon>
      <Icon name="shield" size="sm" />
    </template>

    <template #header-extra>
      <span
        v-if="data"
        class="inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-[11px] font-medium"
        :class="summaryBadgeClass"
      >
        <span class="h-1.5 w-1.5 rounded-full" :class="summaryDotClass" />
        {{
          hasAnyActive
            ? t('admin.ops.businessAnomalies.activeCount', { p0: data.p0_count, p1: data.p1_count })
            : t('admin.ops.businessAnomalies.allClear')
        }}
      </span>
      <button
        type="button"
        class="btn btn-secondary btn-xs"
        :disabled="loading"
        data-testid="ops-business-anomalies-refresh"
        @click="fetchAnomalies"
      >
        <Icon name="refresh" size="xs" class="mr-1" :class="loading ? 'animate-spin' : ''" />
        {{ t('admin.ops.businessAnomalies.refresh') }}
      </button>
    </template>

    <!-- Skeleton -->
    <div v-if="loading && !data" class="grid grid-cols-1 gap-px bg-[var(--vsve-kumo-hairline)] md:grid-cols-2">
      <div v-for="idx in 6" :key="idx" class="h-16 animate-pulse bg-[var(--vsve-kumo-base)] px-5 py-3.5" />
    </div>

    <!-- Error + Retry -->
    <div
      v-else-if="loadError && !data"
      class="flex flex-wrap items-center justify-between gap-3 px-5 py-4 text-xs text-red-600 dark:text-red-400"
    >
      <span>{{ loadError }}</span>
      <button type="button" class="btn btn-secondary btn-xs" @click="fetchAnomalies">
        {{ t('admin.ops.businessAnomalies.retry') }}
      </button>
    </div>

    <!-- 2-Column Clean List -->
    <div
      v-else-if="data"
      class="grid grid-cols-1 gap-px bg-[var(--vsve-kumo-hairline)] lg:grid-cols-2"
    >
      <div
        v-for="item in data.items"
        :key="item.code"
        class="flex items-start justify-between gap-3 bg-[var(--vsve-kumo-base)] px-4 py-3.5 transition-colors hover:bg-[var(--vsve-kumo-elevated)]/50 sm:px-5"
        :data-testid="`ops-business-anomaly-${item.code}`"
      >
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <span
              class="inline-flex h-2 w-2 shrink-0 rounded-full"
              :class="itemDotClass(item)"
            />
            <span
              class="inline-flex rounded px-1.5 py-0.5 font-mono text-[10px] font-semibold"
              :class="severityChipClass(item)"
            >
              {{ item.severity }}
            </span>
            <span class="text-xs font-semibold text-gray-900 dark:text-white">
              {{ itemTitle(item.code) }}
            </span>
            <span
              v-if="item.active && item.count > 0"
              class="rounded bg-[var(--vsve-kumo-recessed)] px-1.5 py-0.5 font-mono text-[11px] font-medium text-gray-800 dark:text-gray-200"
            >
              {{ item.count }}
            </span>
            <span
              v-if="!item.active"
              class="text-[11px] font-medium text-emerald-600 dark:text-emerald-400"
            >
              {{ t('admin.ops.businessAnomalies.statusNormal') }}
            </span>
          </div>
          <p class="mt-1 text-xs text-gray-600 dark:text-dark-300">
            {{ item.detail }}
          </p>
          <p v-if="basisLabel(item.basis_note)" class="mt-0.5 text-[11px] text-gray-400 dark:text-dark-400">
            {{ basisLabel(item.basis_note) }}
          </p>
        </div>

        <button
          type="button"
          class="btn btn-secondary btn-xs shrink-0"
          :data-testid="`ops-business-anomaly-go-${item.code}`"
          @click="handleDrilldown(item)"
        >
          {{ t('admin.ops.businessAnomalies.drilldown') }}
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

const summaryBadgeClass = computed(() => {
  if (hasP0.value) {
    return 'border-red-200 bg-red-50 text-red-700 dark:border-red-900/60 dark:bg-red-950/30 dark:text-red-300'
  }
  if (hasAnyActive.value) {
    return 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900/60 dark:bg-amber-950/30 dark:text-amber-300'
  }
  return 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-700 dark:text-gray-200'
})

const summaryDotClass = computed(() => {
  if (hasP0.value) return 'bg-red-500'
  if (hasAnyActive.value) return 'bg-amber-500'
  return 'bg-emerald-500'
})

function itemDotClass(item: OpsBusinessAnomaly): string {
  if (!item.active) return 'bg-emerald-500'
  return item.severity === 'P0' ? 'bg-red-500' : 'bg-amber-500'
}

function severityChipClass(item: OpsBusinessAnomaly): string {
  if (!item.active) {
    return 'bg-[var(--vsve-kumo-recessed)] text-gray-500 dark:text-dark-400'
  }
  return item.severity === 'P0'
    ? 'bg-red-50 text-red-700 dark:bg-red-900/30 dark:text-red-300'
    : 'bg-amber-50 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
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
  abortController = new AbortController()
  loading.value = true
  loadError.value = ''
  try {
    data.value = await opsAPI.getBusinessAnomalies({ signal: abortController.signal })
  } catch (error: unknown) {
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
    loading.value = false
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
})
</script>
