<template>
  <AppLayout hide-page-header>
    <div class="space-y-4">
      <!-- Standardized Console Page Header (18px title + subtitle + admin cleanup + refresh button) -->
      <VsvePageHeader :title="t('siteChanges.title')" :subtitle="headerSubtitle">
        <template #actions>
          <div class="flex items-center gap-2">
            <button
              v-if="isAdmin"
              type="button"
              data-testid="site-changes-cleanup-trigger"
              class="inline-flex h-8 items-center gap-1.5 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2.5 text-xs font-medium text-gray-700 transition-colors hover:border-red-300 hover:bg-red-50/70 hover:text-red-600 disabled:opacity-50 dark:text-dark-200 dark:hover:border-red-800/60 dark:hover:bg-red-950/30 dark:hover:text-red-400"
              :disabled="loading || cleaning"
              @click="openCleanupDialog"
            >
              <Icon name="trash" size="xs" />
              <span>{{ t('siteChanges.cleanup.button') }}</span>
            </button>
            <button
              type="button"
              class="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 disabled:opacity-50 dark:text-dark-300 dark:hover:text-white"
              :disabled="loading"
              :title="t('common.refresh')"
              :aria-label="t('common.refresh')"
              @click="handleRefresh"
            >
              <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" />
            </button>
          </div>
        </template>
      </VsvePageHeader>

      <!-- Filter Pills -->
      <div class="flex flex-wrap items-center gap-2">
        <button
          v-for="tab in filterTabs"
          :key="tab.value"
          type="button"
          class="inline-flex items-center gap-1.5 rounded-full border px-3.5 py-1.5 text-xs font-medium transition-all"
          :class="
            activeType === tab.value
              ? 'border-gray-950 bg-gray-950 text-white shadow-xs dark:border-white dark:bg-white dark:text-gray-950'
              : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 hover:border-gray-400 hover:text-gray-950 dark:text-dark-300 dark:hover:text-white'
          "
          @click="selectType(tab.value)"
        >
          <span>{{ tab.label }}</span>
          <span
            class="vsve-mono-num font-mono text-[11px]"
            :class="
              activeType === tab.value
                ? 'text-white/80 dark:text-gray-950/75'
                : 'text-gray-400 dark:text-dark-400'
            "
          >
            {{ tab.count }}
          </span>
        </button>
      </div>

      <!-- Search Input -->
      <div class="relative">
        <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3.5 text-gray-400 dark:text-dark-500">
          <Icon name="search" size="sm" />
        </div>
        <input
          v-model="searchQuery"
          type="text"
          class="h-10 w-full rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] pl-10 pr-10 text-xs text-gray-950 placeholder-gray-400 shadow-xs transition-colors focus:border-gray-950 focus:outline-none dark:text-white dark:placeholder-dark-500 dark:focus:border-white sm:text-sm"
          :placeholder="t('siteChanges.searchPlaceholder')"
          @input="onSearchInput"
        />
        <button
          v-if="searchQuery"
          type="button"
          class="absolute inset-y-0 right-0 flex items-center pr-3 text-gray-400 hover:text-gray-700 dark:hover:text-dark-200"
          :aria-label="t('common.clear')"
          @click="clearSearch"
        >
          <Icon name="x" size="xs" />
        </button>
      </div>

      <!-- Error Banner -->
      <div
        v-if="errorMessage"
        role="alert"
        class="rounded-xl border border-red-200 bg-red-50/70 px-4 py-3 text-xs text-red-700 dark:border-red-900/50 dark:bg-red-950/30 dark:text-red-300"
      >
        {{ errorMessage }}
      </div>

      <!-- Main Change Timeline -->
      <SiteChangesFeed
        :items="items"
        :loading="loading"
        :has-filter="activeType !== 'all' || searchQuery.trim().length > 0"
        :can-delete="isAdmin"
        :deleting-id="deletingItemId"
        @delete="requestDeleteSingle"
      />

      <!-- Pagination -->
      <div
        v-if="totalPages > 1"
        class="flex items-center justify-between border-t border-[var(--vsve-kumo-hairline)] pt-4 text-xs"
      >
        <button
          type="button"
          :disabled="page <= 1 || loading"
          class="rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3 py-1.5 font-medium text-gray-700 transition-colors hover:bg-[var(--vsve-kumo-recessed)] disabled:cursor-not-allowed disabled:opacity-40 dark:text-dark-200"
          @click="goToPage(page - 1)"
        >
          {{ t('portal.pricingPage.prevPage') }}
        </button>
        <span class="vsve-mono-num text-gray-500 dark:text-dark-400">
          {{ t('portal.pricingPage.pageInfo', { page, total: totalPages }) }}
        </span>
        <button
          type="button"
          :disabled="page >= totalPages || loading"
          class="rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3 py-1.5 font-medium text-gray-700 transition-colors hover:bg-[var(--vsve-kumo-recessed)] disabled:cursor-not-allowed disabled:opacity-40 dark:text-dark-200"
          @click="goToPage(page + 1)"
        >
          {{ t('portal.pricingPage.nextPage') }}
        </button>
      </div>
    </div>

    <!-- Admin Cleanup Modal -->
    <BaseDialog
      v-if="isAdmin"
      :show="showCleanupModal"
      :title="t('siteChanges.cleanup.modalTitle')"
      width="narrow"
      @close="closeCleanupDialog"
    >
      <div class="space-y-4">
        <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-400">
          {{ t('siteChanges.cleanup.modalDesc') }}
        </p>

        <!-- Cleanup Scope Options -->
        <div class="space-y-2">
          <label class="block text-xs font-medium text-gray-700 dark:text-dark-200">
            {{ t('siteChanges.cleanup.scopeLabel') }}
          </label>
          <div class="grid grid-cols-1 gap-2">
            <button
              v-for="opt in cleanupScopeOptions"
              :key="opt.value"
              type="button"
              class="flex items-center justify-between rounded-xl border px-3.5 py-2.5 text-left text-xs transition-all"
              :class="
                cleanupScope === opt.value
                  ? 'border-gray-950 bg-[var(--vsve-kumo-elevated)] font-semibold text-gray-950 dark:border-white dark:text-white'
                  : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-700 hover:border-gray-400 dark:text-dark-300 dark:hover:border-dark-500'
              "
              @click="selectCleanupScope(opt.value)"
            >
              <span>{{ opt.label }}</span>
              <span
                class="flex h-4 w-4 shrink-0 items-center justify-center rounded-full border"
                :class="
                  cleanupScope === opt.value
                    ? 'border-gray-950 bg-gray-950 text-white dark:border-white dark:bg-white dark:text-gray-950'
                    : 'border-gray-300 dark:border-dark-600'
                "
              >
                <Icon v-if="cleanupScope === opt.value" name="check" size="xs" />
              </span>
            </button>
          </div>
        </div>

        <!-- Reset Baseline Option -->
        <label
          class="flex cursor-pointer items-start gap-2.5 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/60 p-3"
        >
          <input
            v-model="cleanupResetBaseline"
            type="checkbox"
            class="mt-0.5 h-4 w-4 rounded border-gray-300 text-gray-950 focus:ring-gray-950 dark:border-dark-600 dark:bg-dark-800"
          />
          <span class="text-xs leading-relaxed">
            <span class="block font-medium text-gray-900 dark:text-white">
              {{ t('siteChanges.cleanup.resetBaselineLabel') }}
            </span>
            <span class="mt-0.5 block text-[11px] text-gray-500 dark:text-dark-400">
              {{ t('siteChanges.cleanup.resetBaselineHint') }}
            </span>
          </span>
        </label>
      </div>

      <template #footer>
        <div class="flex justify-end gap-2.5">
          <button
            type="button"
            class="btn btn-secondary btn-sm"
            :disabled="cleaning"
            @click="closeCleanupDialog"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 rounded-lg bg-red-600 px-3.5 py-2 text-xs font-medium text-white transition-colors hover:bg-red-700 disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="cleaning"
            @click="confirmCleanup"
          >
            <span v-if="cleaning" class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent" />
            <span>{{ cleaning ? t('siteChanges.cleanup.cleaning') : t('siteChanges.cleanup.confirmButton') }}</span>
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Single Item Delete Confirmation -->
    <ConfirmDialog
      v-if="isAdmin"
      :show="Boolean(pendingDeleteItem)"
      :title="t('siteChanges.cleanup.deleteSingleTitle')"
      :message="t('siteChanges.cleanup.deleteSingleConfirm', { model: pendingDeleteItem?.model_name || '' })"
      :confirm-text="t('common.delete')"
      danger
      @confirm="confirmDeleteSingle"
      @cancel="pendingDeleteItem = null"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import VsvePageHeader from '@/components/console/VsvePageHeader.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import SiteChangesFeed from '@/components/common/SiteChangesFeed.vue'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores'
import {
  clearSiteChanges,
  deleteSiteChange,
  getSiteChanges,
  type ClearSiteChangesRequest,
  type SiteChangeCounts,
  type SiteChangeTypeFilter,
  type SiteModelChange,
} from '@/api/siteChanges'
import {
  formatSiteChangeUpdatedAt,
  isSiteChangesAbortError,
  markSiteChangesSeen,
  syncSiteChangesSummary,
} from '@/composables/useSiteChangesState'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()
const isAdmin = computed(() => authStore.isAdmin)

type CleanupScope = 'all' | 'before_7' | 'before_30' | 'current_type'

const showCleanupModal = ref(false)
const cleanupScope = ref<CleanupScope>('before_30')
const cleanupResetBaseline = ref(false)
const cleaning = ref(false)
const pendingDeleteItem = ref<SiteModelChange | null>(null)
const deletingItemId = ref<number | null>(null)

const cleanupScopeOptions = computed(() => {
  const opts: { value: CleanupScope; label: string }[] = [
    { value: 'all', label: t('siteChanges.cleanup.scopeAll') },
    { value: 'before_7', label: t('siteChanges.cleanup.scopeBefore7') },
    { value: 'before_30', label: t('siteChanges.cleanup.scopeBefore30') },
  ]
  if (activeType.value !== 'all') {
    const activeTabLabel = filterTabs.value.find((tab) => tab.value === activeType.value)?.label || activeType.value
    opts.push({
      value: 'current_type',
      label: t('siteChanges.cleanup.scopeCurrentType', { type: activeTabLabel }),
    })
  }
  return opts
})

function openCleanupDialog(): void {
  selectCleanupScope('before_30')
  showCleanupModal.value = true
}

function closeCleanupDialog(): void {
  if (cleaning.value) return
  showCleanupModal.value = false
}

function selectCleanupScope(scope: CleanupScope): void {
  cleanupScope.value = scope
  cleanupResetBaseline.value = scope === 'all'
}

async function confirmCleanup(): Promise<void> {
  if (cleaning.value) return
  cleaning.value = true
  try {
    let payload: ClearSiteChangesRequest
    switch (cleanupScope.value) {
      case 'before_7':
      case 'before_30':
        payload = { mode: 'before', before_days: cleanupScope.value === 'before_7' ? 7 : 30 }
        break
      case 'current_type':
        if (activeType.value === 'all') return
        payload = { mode: 'all', change_type: activeType.value }
        break
      case 'all':
        payload = { mode: 'all', confirm_all: true }
        break
      default:
        return
    }
    const res = await clearSiteChanges({ ...payload, reset_baseline: cleanupResetBaseline.value })
    showCleanupModal.value = false
    appStore.showSuccess(t('siteChanges.cleanup.success', { count: res.deleted_count }))
    page.value = 1
    await loadChanges(false)
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('siteChanges.cleanup.failed')))
  } finally {
    cleaning.value = false
  }
}

function requestDeleteSingle(item: SiteModelChange): void {
  pendingDeleteItem.value = item
}

async function confirmDeleteSingle(): Promise<void> {
  const target = pendingDeleteItem.value
  if (!target || deletingItemId.value != null) return
  pendingDeleteItem.value = null
  deletingItemId.value = target.id
  try {
    await deleteSiteChange(target.id)
    appStore.showSuccess(t('siteChanges.cleanup.deleteSingleSuccess'))
    await loadChanges(false)
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('siteChanges.cleanup.failed')))
  } finally {
    deletingItemId.value = null
  }
}

const loading = ref(true)
const errorMessage = ref('')
const activeType = ref<SiteChangeTypeFilter>('all')
const searchQuery = ref('')
const page = ref(1)
const pageSize = 30
const total = ref(0)
const updatedAt = ref<string | null>(null)
const counts = ref<SiteChangeCounts>({ all: 0, added: 0, removed: 0, price_changed: 0 })
const items = ref<SiteModelChange[]>([])
let searchTimer: ReturnType<typeof setTimeout> | null = null
let activeController: AbortController | null = null

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

const updatedAtFormatted = computed(() =>
  formatSiteChangeUpdatedAt(updatedAt.value, t, {
    includeTodayPrefix: true,
    includeYear: true,
  })
)

const headerSubtitle = computed(() => {
  if (updatedAtFormatted.value) {
    return `${t('siteChanges.updatedAt', { time: updatedAtFormatted.value })} · ${t('siteChanges.disclaimer')}`
  }
  return t('siteChanges.disclaimer')
})

const filterTabs = computed(() => [
  { value: 'all' as SiteChangeTypeFilter, label: t('siteChanges.tabs.all'), count: counts.value.all },
  { value: 'added' as SiteChangeTypeFilter, label: t('siteChanges.tabs.added'), count: counts.value.added },
  { value: 'removed' as SiteChangeTypeFilter, label: t('siteChanges.tabs.removed'), count: counts.value.removed },
  {
    value: 'price_changed' as SiteChangeTypeFilter,
    label: t('siteChanges.tabs.priceChanged'),
    count: counts.value.price_changed,
  },
])

async function loadChanges(forceRefresh = false): Promise<void> {
  if (activeController) {
    activeController.abort()
  }
  const controller = new AbortController()
  activeController = controller
  loading.value = true
  errorMessage.value = ''
  try {
    const res = await getSiteChanges(
      {
        type: activeType.value,
        q: searchQuery.value,
        page: page.value,
        page_size: pageSize,
        refresh: forceRefresh,
      },
      { signal: controller.signal }
    )
    if (controller.signal.aborted) return
    items.value = res.items || []
    counts.value = res.counts || { all: 0, added: 0, removed: 0, price_changed: 0 }
    total.value = res.total || 0
    updatedAt.value = res.updated_at || null
    syncSiteChangesSummary(res.updated_at || null, counts.value)
    if (res.updated_at) {
      markSiteChangesSeen(res.updated_at)
    }
  } catch (err) {
    if (isSiteChangesAbortError(err)) return
    errorMessage.value = t('siteChanges.loadFailed')
  } finally {
    if (activeController === controller) {
      activeController = null
    }
    if (!controller.signal.aborted) {
      loading.value = false
    }
  }
}

function selectType(type: SiteChangeTypeFilter): void {
  if (activeType.value === type) return
  activeType.value = type
  page.value = 1
  void loadChanges()
}

function onSearchInput(): void {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    page.value = 1
    void loadChanges()
  }, 260)
}

function clearSearch(): void {
  searchQuery.value = ''
  if (searchTimer) clearTimeout(searchTimer)
  page.value = 1
  void loadChanges()
}

function handleRefresh(): void {
  void loadChanges(true)
}

function goToPage(target: number): void {
  if (target < 1 || target > totalPages.value) return
  page.value = target
  void loadChanges()
}

onMounted(() => {
  void loadChanges()
})

onBeforeUnmount(() => {
  if (searchTimer) clearTimeout(searchTimer)
  if (activeController) activeController.abort()
})
</script>
