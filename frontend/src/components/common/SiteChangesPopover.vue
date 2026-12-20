<template>
  <div v-if="featureVisible" ref="containerRef" class="relative">
    <!-- Navbar Trigger Pill (Kumo Monochrome, sits between AnnouncementBell and CurrencySwitcher) -->
    <button
      type="button"
      class="relative inline-flex h-8 items-center gap-1.5 rounded-lg px-2 text-xs font-medium text-gray-600 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-300 dark:hover:text-white"
      :class="{
        'bg-[var(--vsve-kumo-recessed)] text-gray-950 dark:text-white': isOpen,
      }"
      :aria-label="t('siteChanges.title')"
      :aria-expanded="isOpen"
      @click="togglePopover"
    >
      <Icon name="activity" size="sm" />
      <span class="hidden sm:inline">{{ t('siteChanges.navLabel') }}</span>
      <span
        v-if="hasUnread"
        class="absolute right-1 top-1 flex h-2 w-2"
      >
        <span class="relative inline-flex h-2 w-2 rounded-full bg-red-500"></span>
      </span>
    </button>

    <!-- Dropdown Popover -->
    <transition name="dropdown">
      <div
        v-if="isOpen"
        class="absolute right-0 z-[75] mt-2 flex w-[420px] max-w-[calc(100vw-1.5rem)] flex-col overflow-hidden rounded-xl bg-[var(--vsve-kumo-base)] shadow-2xl ring-1 ring-[var(--vsve-kumo-hairline)]"
        role="dialog"
        :aria-label="t('siteChanges.title')"
      >
        <!-- Header -->
        <div class="flex items-center justify-between gap-2 px-4 pb-2.5 pt-3.5">
          <div class="flex min-w-0 items-baseline gap-2">
            <h2 class="text-sm font-semibold text-gray-950 dark:text-white">
              {{ t('siteChanges.title') }}
            </h2>
            <span v-if="updatedAtLabel" class="vsve-mono-num truncate text-[11px] text-gray-400 dark:text-dark-400">
              {{ t('siteChanges.updatedAt', { time: updatedAtLabel }) }}
            </span>
          </div>
          <button
            type="button"
            class="inline-flex h-7 w-7 items-center justify-center rounded-lg text-gray-400 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-400 dark:hover:text-white"
            :aria-label="t('common.close')"
            @click="closePopover"
          >
            <Icon name="x" size="xs" />
          </button>
        </div>

        <!-- Filter Pills + Search -->
        <div class="space-y-2.5 border-b border-[var(--vsve-kumo-hairline)] px-4 pb-3">
          <div class="flex flex-wrap items-center gap-1.5">
            <button
              v-for="tab in filterTabs"
              :key="tab.value"
              type="button"
              class="inline-flex items-center gap-1 rounded-full border px-2.5 py-1 text-xs font-medium transition-all"
              :class="
                activeType === tab.value
                  ? 'border-gray-950 bg-gray-950 text-white dark:border-white dark:bg-white dark:text-gray-950'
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

          <div class="relative">
            <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3 text-gray-400 dark:text-dark-500">
              <Icon name="search" size="xs" />
            </div>
            <input
              v-model="searchQuery"
              type="text"
              class="h-[34px] w-full rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/60 pl-8 pr-8 text-xs text-gray-950 placeholder-gray-400 transition-colors focus:border-gray-950 focus:bg-[var(--vsve-kumo-base)] focus:outline-none dark:text-white dark:placeholder-dark-500 dark:focus:border-white"
              :placeholder="t('siteChanges.searchPlaceholder')"
              @input="onSearchInput"
            />
            <button
              v-if="searchQuery"
              type="button"
              class="absolute inset-y-0 right-0 flex items-center pr-2.5 text-gray-400 hover:text-gray-700 dark:hover:text-dark-200"
              :aria-label="t('common.clear')"
              @click="clearSearch"
            >
              <Icon name="x" size="xs" />
            </button>
          </div>
        </div>

        <!-- Scrollable Change Timeline -->
        <div class="max-h-[420px] overflow-y-auto px-4 py-3">
          <SiteChangesFeed
            :items="items"
            :loading="loading"
            compact
            :has-filter="activeType !== 'all' || searchQuery.trim().length > 0"
          />
        </div>

        <!-- Sticky Footer -->
        <div
          class="flex items-center justify-between gap-2 border-t border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/70 px-4 py-2.5 text-[11px] text-gray-500 dark:text-dark-400"
        >
          <span class="truncate">{{ t('siteChanges.disclaimer') }}</span>
          <button
            type="button"
            class="inline-flex shrink-0 items-center gap-0.5 font-medium text-gray-950 transition-colors hover:underline dark:text-white"
            @click="goToFullPage"
          >
            <span>{{ t('siteChanges.viewAll') }}</span>
            <span aria-hidden="true">&rarr;</span>
          </button>
        </div>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import SiteChangesFeed from './SiteChangesFeed.vue'
import {
  getSiteChanges,
  type SiteChangeTypeFilter,
  type SiteModelChange,
} from '@/api/siteChanges'
import { useAuthModal } from '@/composables/useAuthModal'
import {
  isSiteChangesAbortError,
  useSiteChangesState,
} from '@/composables/useSiteChangesState'
import { useAppStore, useAuthStore } from '@/stores'

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()
const { openAuthModal } = useAuthModal()
const {
  latestUpdatedAt,
  latestCounts,
  hasUnread,
  markSiteChangesSeen,
  syncSiteChangesSummary,
  prefetchSiteChangesIndicator,
  formatSiteChangeUpdatedAt,
} = useSiteChangesState()

const containerRef = ref<HTMLElement | null>(null)
const isOpen = ref(false)
const loading = ref(false)
const activeType = ref<SiteChangeTypeFilter>('all')
const searchQuery = ref('')
const items = ref<SiteModelChange[]>([])
let searchTimer: ReturnType<typeof setTimeout> | null = null
let activeController: AbortController | null = null

const featureVisible = computed(() => {
  if (appStore.backendModeEnabled) return false
  const ps = appStore.cachedPublicSettings
  if (!ps || !ps.model_plaza_enabled) return false
  if (ps.site_changes_enabled === false) return false
  if (ps.model_plaza_require_auth && !authStore.isAuthenticated) return false
  return true
})

const updatedAtLabel = computed(() =>
  formatSiteChangeUpdatedAt(latestUpdatedAt.value, t)
)

const filterTabs = computed(() => [
  { value: 'all' as SiteChangeTypeFilter, label: t('siteChanges.tabs.all'), count: latestCounts.value.all },
  { value: 'added' as SiteChangeTypeFilter, label: t('siteChanges.tabs.added'), count: latestCounts.value.added },
  { value: 'removed' as SiteChangeTypeFilter, label: t('siteChanges.tabs.removed'), count: latestCounts.value.removed },
  {
    value: 'price_changed' as SiteChangeTypeFilter,
    label: t('siteChanges.tabs.priceChanged'),
    count: latestCounts.value.price_changed,
  },
])

async function fetchChanges(pageSize = 20): Promise<void> {
  if (!featureVisible.value) return
  if (activeController) {
    activeController.abort()
  }
  const controller = new AbortController()
  activeController = controller
  loading.value = true
  try {
    const res = await getSiteChanges(
      {
        type: activeType.value,
        q: searchQuery.value,
        page: 1,
        page_size: pageSize,
      },
      { signal: controller.signal }
    )
    if (controller.signal.aborted) return
    items.value = res.items || []
    syncSiteChangesSummary(
      res.updated_at || null,
      res.counts || { all: 0, added: 0, removed: 0, price_changed: 0 }
    )
    if (isOpen.value && res.updated_at) {
      markSiteChangesSeen(res.updated_at)
    }
  } catch (err) {
    if (isSiteChangesAbortError(err)) return
    // non-fatal for navbar indicator
  } finally {
    if (activeController === controller) {
      activeController = null
    }
    if (!controller.signal.aborted) {
      loading.value = false
    }
  }
}

function togglePopover(): void {
  isOpen.value = !isOpen.value
  if (isOpen.value) {
    if (latestUpdatedAt.value) {
      markSiteChangesSeen(latestUpdatedAt.value)
    }
    void fetchChanges(20)
  }
}

function closePopover(): void {
  isOpen.value = false
}

function selectType(type: SiteChangeTypeFilter): void {
  if (activeType.value === type) return
  activeType.value = type
  void fetchChanges(20)
}

function onSearchInput(): void {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    void fetchChanges(20)
  }, 260)
}

function clearSearch(): void {
  searchQuery.value = ''
  if (searchTimer) clearTimeout(searchTimer)
  void fetchChanges(20)
}

async function goToFullPage(): Promise<void> {
  closePopover()
  if (!authStore.isAuthenticated) {
    await openAuthModal('login', '/changes')
    return
  }
  await router.push('/changes')
}

function handleOutsideClick(event: MouseEvent): void {
  if (!isOpen.value) return
  if (containerRef.value && !containerRef.value.contains(event.target as Node)) {
    closePopover()
  }
}

function handleEscape(event: KeyboardEvent): void {
  if (event.key === 'Escape' && isOpen.value) {
    closePopover()
  }
}

watch(
  featureVisible,
  (visible) => {
    if (visible) {
      void prefetchSiteChangesIndicator()
    }
  },
  { immediate: true }
)

onMounted(() => {
  document.addEventListener('click', handleOutsideClick)
  window.addEventListener('keydown', handleEscape)
})

onBeforeUnmount(() => {
  if (searchTimer) clearTimeout(searchTimer)
  if (activeController) activeController.abort()
  document.removeEventListener('click', handleOutsideClick)
  window.removeEventListener('keydown', handleEscape)
})
</script>
