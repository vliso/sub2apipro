<template>
  <PortalLayout>
    <!-- Header -->
    <section class="border-b border-gray-200/75 px-4 py-8 dark:border-dark-800/80 sm:px-8 lg:px-10">
      <div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <h1 class="text-2xl font-semibold tracking-tight text-gray-900 dark:text-white sm:text-3xl">
            {{ t('portal.statusPage.title') }}
          </h1>
          <p class="mt-1.5 text-xs text-gray-500 dark:text-dark-400 sm:text-sm">
            {{ t('portal.statusPage.subtitle') }}
          </p>
        </div>

        <div class="flex items-center gap-3">
          <span v-if="lastCheckedTime" class="vsve-mono-num text-xs text-gray-400 dark:text-dark-500">
            {{ t('portal.statusPage.lastChecked', { time: lastCheckedTime }) }}
          </span>
          <button
            type="button"
            :disabled="refreshing"
            class="inline-flex h-9 items-center gap-1.5 rounded-full border border-gray-200 bg-white px-4 text-xs font-medium text-gray-900 transition-colors hover:border-gray-400 hover:bg-gray-50 disabled:opacity-50 dark:border-dark-700 dark:bg-dark-900 dark:text-white dark:hover:border-dark-500"
            @click="refreshStatus"
          >
            <Icon name="refresh" size="xs" :class="{ 'animate-spin': refreshing }" />
            <span>
              {{ refreshing ? t('portal.statusPage.refreshing') : t('portal.statusPage.refreshBtn') }}
            </span>
          </button>
        </div>
      </div>
    </section>

    <!-- Overall Operational Banner + Core Telemetry Metrics -->
    <section class="border-b border-gray-200/75 px-4 py-8 dark:border-dark-800/80 sm:px-8 lg:px-10">
      <div
        class="flex flex-col justify-between gap-4 rounded-2xl border border-gray-200 bg-gray-50/70 p-5 dark:border-dark-800 dark:bg-dark-900 sm:flex-row sm:items-center sm:px-6"
      >
        <div class="flex items-center gap-3">
          <span
            class="h-2.5 w-2.5 shrink-0 rounded-full"
            :class="
              refreshing && !hasProbedOnce
                ? 'bg-gray-400'
                : gatewayHealthy && !hasDegradedChannels
                  ? 'bg-emerald-500'
                  : 'bg-amber-500'
            "
          />
          <span class="text-sm font-semibold text-gray-900 dark:text-white">
            {{
              refreshing && !hasProbedOnce
                ? t('portal.statusPage.overallChecking')
                : gatewayHealthy && !hasDegradedChannels
                  ? t('portal.statusPage.overallHealthy')
                  : t('portal.statusPage.overallDegraded')
            }}
          </span>
        </div>

        <router-link
          v-if="isAuthenticated"
          to="/monitor"
          class="inline-flex items-center gap-1 text-xs font-medium text-gray-700 underline-offset-4 hover:text-gray-900 hover:underline dark:text-dark-200 dark:hover:text-white"
        >
          <span>{{ t('portal.statusPage.openFullMonitor') }}</span>
          <span aria-hidden="true">&rarr;</span>
        </router-link>
      </div>

      <!-- 4 Tabular Metric Cards -->
      <div class="mt-5 grid grid-cols-2 gap-3.5 lg:grid-cols-4">
        <div class="rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-800 dark:bg-dark-900">
          <span class="block text-[11px] font-medium uppercase tracking-wider text-gray-400 dark:text-dark-500">
            {{ t('portal.statusPage.gatewayLatency') }}
          </span>
          <span class="vsve-mono-num mt-1.5 block font-mono text-xl font-semibold text-gray-900 dark:text-white">
            {{ gatewayLatencyMs !== null ? `${gatewayLatencyMs} ms` : '—' }}
          </span>
        </div>

        <div class="rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-800 dark:bg-dark-900">
          <span class="block text-[11px] font-medium uppercase tracking-wider text-gray-400 dark:text-dark-500">
            {{ t('portal.statusPage.activeGroups') }}
          </span>
          <span class="vsve-mono-num mt-1.5 block font-mono text-xl font-semibold text-gray-900 dark:text-white">
            {{ plazaGroups.length }}
          </span>
        </div>

        <div class="rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-800 dark:bg-dark-900">
          <span class="block text-[11px] font-medium uppercase tracking-wider text-gray-400 dark:text-dark-500">
            {{ t('portal.statusPage.availableModels') }}
          </span>
          <span class="vsve-mono-num mt-1.5 block font-mono text-xl font-semibold text-gray-900 dark:text-white">
            {{ uniqueModelCount }}
          </span>
        </div>

        <div class="rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-800 dark:bg-dark-900">
          <span class="block text-[11px] font-medium uppercase tracking-wider text-gray-400 dark:text-dark-500">
            {{ t('portal.statusPage.monitoredChannels') }}
          </span>
          <span class="vsve-mono-num mt-1.5 block font-mono text-xl font-semibold text-gray-900 dark:text-white">
            {{ isAuthenticated ? monitors.length : '—' }}
          </span>
        </div>
      </div>
    </section>

    <!-- Authenticated Live Channel Heartbeat Bars -->
    <section
      v-if="isAuthenticated && monitors.length > 0"
      class="border-b border-gray-200/75 px-4 py-8 dark:border-dark-800/80 sm:px-8 lg:px-10"
    >
      <h2 class="text-base font-semibold tracking-tight text-gray-900 dark:text-white">
        {{ t('portal.statusPage.channelsSectionTitle') }}
      </h2>

      <div class="mt-4 divide-y divide-gray-100 overflow-hidden rounded-xl border border-gray-200 dark:divide-dark-800 dark:border-dark-800">
        <div
          v-for="ch in monitors"
          :key="ch.id"
          class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between"
        >
          <div class="min-w-0">
            <div class="flex items-center gap-2">
              <span
                class="h-2 w-2 shrink-0 rounded-full"
                :class="statusDotClass(ch.primary_status)"
              />
              <span class="truncate text-sm font-medium text-gray-900 dark:text-white">
                {{ ch.name }}
              </span>
              <span class="rounded border border-gray-200 px-1.5 py-0.5 font-mono text-[10px] text-gray-500 dark:border-dark-700 dark:text-dark-400">
                {{ ch.primary_model }}
              </span>
            </div>
            <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
              {{ ch.group_name }} &middot; {{ ch.provider }}
            </p>
          </div>

          <div class="flex items-center gap-5">
            <!-- Compact Heartbeat Bars -->
            <div v-if="ch.timeline?.length" class="hidden items-center gap-0.5 sm:flex">
              <span
                v-for="(pt, idx) in ch.timeline.slice(-24)"
                :key="idx"
                class="h-5 w-1 rounded-sm"
                :class="statusBarClass(pt.status)"
              />
            </div>

            <div class="text-right">
              <span class="block text-[10px] uppercase tracking-wider text-gray-400 dark:text-dark-500">
                {{ t('portal.statusPage.availability7d') }}
              </span>
              <span class="vsve-mono-num font-mono text-xs font-semibold text-gray-900 dark:text-white">
                {{ Number(ch.availability_7d ?? 0).toFixed(2) }}%
              </span>
            </div>

            <div class="w-16 text-right">
              <span class="block text-[10px] uppercase tracking-wider text-gray-400 dark:text-dark-500">
                {{ t('portal.statusPage.latestLatency') }}
              </span>
              <span class="vsve-mono-num font-mono text-xs font-semibold text-gray-900 dark:text-white">
                {{ ch.primary_latency_ms != null ? `${ch.primary_latency_ms}ms` : '—' }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Active Model Groups Overview + Login Prompt for Anonymous Visitors -->
    <section class="px-4 py-8 sm:px-8 lg:px-10">
      <div class="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
        <h2 class="text-base font-semibold tracking-tight text-gray-900 dark:text-white">
          {{ t('portal.statusPage.groupsSectionTitle') }}
        </h2>
      </div>

      <div
        v-if="plazaGroups.length > 0"
        class="mt-4 grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-3"
      >
        <div
          v-for="g in plazaGroups"
          :key="g.id"
          class="flex items-center justify-between rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-800 dark:bg-dark-900"
        >
          <div class="min-w-0">
            <div class="flex items-center gap-2">
              <span class="h-2 w-2 shrink-0 rounded-full bg-emerald-500" />
              <span class="truncate text-sm font-medium text-gray-900 dark:text-white">
                {{ g.name }}
              </span>
            </div>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ g.platform }} &middot; {{ g.models.length }} models
            </p>
          </div>
          <span class="rounded-md border border-gray-200 bg-gray-50 px-2 py-0.5 text-xs font-medium text-gray-700 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200">
            {{ t('portal.statusPage.statusUp') }}
          </span>
        </div>
      </div>

      <div
        v-else
        class="mt-4 rounded-xl border border-gray-200/80 px-6 py-8 text-center text-xs text-gray-500 dark:border-dark-800 dark:text-dark-400"
      >
        {{ t('portal.statusPage.noPublicGroups') }}
      </div>

      <!-- Anonymous Callout to Sign In for Per-Channel Heartbeat Telemetry -->
      <div
        v-if="!isAuthenticated"
        class="mt-6 flex flex-col items-start justify-between gap-4 rounded-xl border border-gray-200 bg-gray-50/70 p-5 dark:border-dark-800 dark:bg-dark-900 sm:flex-row sm:items-center"
      >
        <p class="text-xs leading-relaxed text-gray-600 dark:text-dark-300">
          {{ t('portal.statusPage.loginForChannelDetail') }}
        </p>
        <button
          type="button"
          class="inline-flex h-9 shrink-0 items-center gap-1.5 rounded-full bg-[#09090b] px-4 text-xs font-medium text-white transition-colors hover:bg-[#27272a] dark:bg-[#fafafa] dark:text-[#09090b] dark:hover:bg-[#e4e4e7]"
          @click="openAuthModal('login', '/status')"
        >
          <span>{{ t('portal.statusPage.loginToViewMonitors') }}</span>
          <span aria-hidden="true">&rarr;</span>
        </button>
      </div>
    </section>
  </PortalLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import PortalLayout from '@/components/layout/PortalLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { buildGatewayUrl } from '@/api/url'
import { getModelPlaza, type ModelPlazaGroup } from '@/api/modelPlaza'
import {
  channelMonitorUserAPI,
  type MonitorStatus,
  type UserMonitorView,
} from '@/api/channelMonitor'
import { useAuthModal } from '@/composables/useAuthModal'
import { useAppStore, useAuthStore } from '@/stores'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { openAuthModal } = useAuthModal()

const isAuthenticated = computed(() => authStore.isAuthenticated)

const refreshing = ref(false)
const hasProbedOnce = ref(false)
const gatewayHealthy = ref(true)
const gatewayLatencyMs = ref<number | null>(null)
const lastCheckedTime = ref('')
const plazaGroups = ref<ModelPlazaGroup[]>([])
const monitors = ref<UserMonitorView[]>([])

const uniqueModelCount = computed(() => {
  const set = new Set<string>()
  for (const g of plazaGroups.value) {
    for (const m of g.models) {
      set.add(m.name)
    }
  }
  return set.size
})

const hasDegradedChannels = computed(() =>
  monitors.value.some(
    (m) =>
      m.primary_status === 'degraded' ||
      m.primary_status === 'failed' ||
      m.primary_status === 'error'
  )
)

function statusDotClass(status: MonitorStatus | string): string {
  if (status === 'operational' || status === 'up' || status === 'healthy') return 'bg-emerald-500'
  if (status === 'degraded') return 'bg-amber-500'
  if (status === 'failed' || status === 'error' || status === 'down') return 'bg-red-500'
  return 'bg-gray-400'
}

function statusBarClass(status: MonitorStatus | string): string {
  if (status === 'operational' || status === 'up' || status === 'healthy') {
    return 'bg-emerald-500/85'
  }
  if (status === 'degraded') return 'bg-amber-500/85'
  if (status === 'failed' || status === 'error' || status === 'down') return 'bg-red-500/85'
  return 'bg-gray-300 dark:bg-dark-700'
}

async function probeGatewayHealth(): Promise<void> {
  const started = performance.now()
  try {
    const resp = await fetch(buildGatewayUrl('/health'), {
      method: 'GET',
      cache: 'no-store',
    })
    gatewayLatencyMs.value = Math.max(1, Math.round(performance.now() - started))
    gatewayHealthy.value = resp.ok
  } catch {
    gatewayLatencyMs.value = null
    gatewayHealthy.value = false
  }
}

async function refreshStatus(): Promise<void> {
  refreshing.value = true
  try {
    await probeGatewayHealth()

    const canFetchPlaza =
      appStore.cachedPublicSettings?.model_plaza_enabled !== false &&
      !(
        appStore.cachedPublicSettings?.model_plaza_require_auth === true &&
        !isAuthenticated.value
      )

    if (canFetchPlaza) {
      try {
        const plaza = await getModelPlaza()
        plazaGroups.value = plaza.groups ?? []
      } catch {
        plazaGroups.value = []
      }
    }

    if (isAuthenticated.value) {
      try {
        const res = await channelMonitorUserAPI.list()
        monitors.value = res.items ?? []
      } catch {
        monitors.value = []
      }
    } else {
      monitors.value = []
    }

    const now = new Date()
    lastCheckedTime.value = now.toLocaleTimeString([], {
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    })
  } finally {
    hasProbedOnce.value = true
    refreshing.value = false
  }
}

onMounted(async () => {
  if (!appStore.publicSettingsLoaded) {
    await appStore.fetchPublicSettings()
  }
  await refreshStatus()
})
</script>
