<template>
  <div>
    <!-- Centered Hero + Category Pills + ⌘K Search -->
    <PlazaHeroBanner
      :total-models="allModels.length"
      :total-groups="groups.length"
      :category="selectedCategory"
      :category-counts="categoryCounts"
      :search="searchQuery"
      :embedded="embedded"
      @update:category="onCategoryChange"
      @update:search="onSearchChange"
    />

    <!-- Optional Admin Markdown Announcement + Anonymous Notice -->
    <div
      v-if="descriptionHtml || (!isAuthenticated && !loading && !error && allModels.length > 0)"
      class="space-y-3 border-b border-gray-200/75 dark:border-dark-800/80"
      :class="embedded ? 'px-0 py-3' : 'px-4 py-4 sm:px-6 lg:px-8'"
    >
      <div
        v-if="descriptionHtml"
        class="plaza-description rounded-xl border border-gray-200 bg-gray-50/70 px-4 py-3 text-xs text-gray-700 dark:border-dark-800 dark:bg-dark-900 dark:text-dark-300"
        v-html="descriptionHtml"
      />
      <p
        v-if="!isAuthenticated && !loading && !error && allModels.length > 0"
        class="flex items-center gap-1.5 text-xs text-gray-400 dark:text-dark-500"
      >
        <Icon name="infoCircle" size="xs" />
        <span>{{ t('modelPlaza.anonymousHint') }}</span>
      </p>
    </div>

    <!-- Main Two-Column Catalog Workspace -->
    <div
      :class="
        embedded
          ? 'bg-transparent px-0 pt-4'
          : 'bg-gray-50/55 px-4 py-6 dark:bg-dark-950 sm:px-6 lg:px-8'
      "
    >
      <!-- Loading State -->
      <div
        v-if="loading"
        class="grid grid-cols-1"
        :class="
          embedded
            ? 'gap-4 2xl:grid-cols-[208px_minmax(0,1fr)]'
            : 'gap-6 xl:grid-cols-[260px_minmax(0,1fr)]'
        "
      >
        <div
          class="hidden h-[420px] animate-pulse rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]"
          :class="embedded ? '2xl:block' : 'xl:block'"
        />
        <div class="space-y-4">
          <div class="h-12 animate-pulse rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]" />
          <div class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
            <div
              v-for="idx in 6"
              :key="idx"
              class="h-52 animate-pulse rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]"
            />
          </div>
        </div>
      </div>

      <!-- Error State -->
      <div
        v-else-if="error"
        class="rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-6 py-14 text-center text-sm text-gray-600 dark:text-dark-300"
      >
        {{ t('modelPlaza.loadFailed') }}
      </div>

      <!-- Loaded Workspace -->
      <div
        v-else
        class="grid grid-cols-1 items-start"
        :class="
          embedded
            ? 'gap-4 2xl:grid-cols-[208px_minmax(0,1fr)]'
            : 'gap-6 xl:grid-cols-[260px_minmax(0,1fr)]'
        "
      >
        <!-- Left Desktop Filter Sidebar (docked at 2xl in console embedded mode to eliminate horizontal squeeze on 1280px laptops) -->
        <aside
          class="hidden rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] p-4 shadow-[0_1px_2px_rgba(0,0,0,0.02)]"
          :class="embedded ? '2xl:sticky 2xl:top-4 2xl:block' : 'xl:sticky xl:top-20 xl:block'"
        >
          <PlazaSidebarFilters
            :active-filter-count="activeFilterCount"
            :selected-group-id="selectedGroupId"
            :selected-vendor="selectedVendor"
            :selected-tag="selectedTag"
            :selected-billing="selectedBilling"
            :selected-endpoint="selectedEndpoint"
            :group-options="groupOptions"
            :vendor-options="vendorOptions"
            :tag-options="tagOptions"
            :billing-options="billingOptions"
            :endpoint-options="endpointOptions"
            @reset="resetFilters"
            @update:selected-group-id="onGroupChange"
            @update:selected-vendor="onVendorChange"
            @update:selected-tag="onTagChange"
            @update:selected-billing="onBillingChange"
            @update:selected-endpoint="onEndpointChange"
          />
        </aside>

        <!-- Right Result Stream -->
        <div class="min-w-0 space-y-3.5">
          <!-- Control Toolbar (includes inline ⌘K search in console embedded mode) -->
          <PlazaToolbar
            :filtered-count="filteredModels.length"
            :total-count="allModels.length"
            :active-filter-count="activeFilterCount"
            :price-mode="priceMode"
            :token-unit="tokenUnit"
            :sort-by="sortBy"
            :view-mode="viewMode"
            :embedded="embedded"
            :search="searchQuery"
            @open-mobile-filters="mobileFiltersOpen = true"
            @update:search="onSearchChange"
            @update:price-mode="priceMode = $event"
            @update:token-unit="tokenUnit = $event"
            @update:sort-by="sortBy = $event"
            @update:view-mode="onViewModeChange"
          />

          <!-- Quick Active Filter Chips Bar (one-click clear when filters active in drawer mode) -->
          <div
            v-if="activeFilterChips.length > 0"
            class="flex flex-wrap items-center gap-1.5"
            :class="embedded ? '2xl:hidden' : 'xl:hidden'"
          >
            <button
              v-for="chip in activeFilterChips"
              :key="chip.key"
              type="button"
              class="inline-flex h-6 items-center gap-1 rounded-full border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-2.5 text-[11px] font-medium text-gray-700 transition-colors hover:border-gray-400 hover:text-gray-950 dark:text-dark-200 dark:hover:text-white"
              @click="chip.clear()"
            >
              <span>{{ chip.label }}</span>
              <Icon name="x" size="xs" class="text-gray-400" />
            </button>
            <button
              type="button"
              class="px-1.5 text-[11px] font-medium text-gray-500 transition-colors hover:text-gray-950 dark:text-dark-400 dark:hover:text-white"
              @click="resetFilters"
            >
              {{ t('portal.pricingPage.resetFilters') }}
            </button>
          </div>

          <!-- Selected Group Context Banner -->
          <PlazaGroupContextBanner
            v-if="selectedGroupObj"
            :group="selectedGroupObj"
            @clear="onGroupChange('all')"
          />

          <!-- Cards / Table Results -->
          <template v-if="paginatedModels.length > 0">
            <div
              v-if="viewMode === 'cards'"
              class="grid grid-cols-1 gap-4 md:grid-cols-2"
              :class="embedded ? 'xl:grid-cols-3' : 'lg:grid-cols-3'"
            >
              <PlazaModelCard
                v-for="item in paginatedModels"
                :key="item.name"
                :item="item"
                :selected-group-id="selectedGroupId"
                :price-mode="priceMode"
                :token-unit="tokenUnit"
                @open-detail="detailModel = $event"
              />
            </div>

            <PlazaModelCompactTable
              v-else
              :items="paginatedModels"
              :selected-group-id="selectedGroupId"
              :price-mode="priceMode"
              :token-unit="tokenUnit"
              @open-detail="detailModel = $event"
            />

            <!-- Pagination -->
            <div
              v-if="totalPages > 1"
              class="flex items-center justify-between border-t border-[var(--vsve-kumo-hairline)] pt-4 text-xs"
            >
              <button
                type="button"
                :disabled="currentPage <= 1"
                class="rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3 py-1.5 font-medium text-gray-700 transition-colors hover:bg-[var(--vsve-kumo-recessed)] disabled:cursor-not-allowed disabled:opacity-40 dark:text-dark-200"
                @click="currentPage--"
              >
                {{ t('portal.pricingPage.prevPage') }}
              </button>
              <span class="vsve-mono-num text-gray-500 dark:text-dark-400">
                {{ t('portal.pricingPage.pageInfo', { page: currentPage, total: totalPages }) }}
              </span>
              <button
                type="button"
                :disabled="currentPage >= totalPages"
                class="rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3 py-1.5 font-medium text-gray-700 transition-colors hover:bg-[var(--vsve-kumo-recessed)] disabled:cursor-not-allowed disabled:opacity-40 dark:text-dark-200"
                @click="currentPage++"
              >
                {{ t('portal.pricingPage.nextPage') }}
              </button>
            </div>
          </template>

          <!-- Empty State -->
          <div
            v-else
            class="rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/60 px-6 py-16 text-center"
          >
            <p class="text-sm font-medium text-gray-700 dark:text-dark-200">
              {{ hasAnyFilterOrSearch ? t('modelPlaza.noSearchResult') : t('modelPlaza.empty') }}
            </p>
            <button
              v-if="hasAnyFilterOrSearch"
              type="button"
              class="mt-3 inline-flex h-8 items-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3 text-xs font-medium text-gray-700 transition-colors hover:bg-[var(--vsve-kumo-recessed)] dark:text-dark-200"
              @click="resetAll"
            >
              {{ t('portal.pricingPage.resetFilters') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Filter Slide-Over Drawer (shown below 2xl in embedded console mode, below xl in public portal mode) -->
    <Teleport to="body">
      <div
        v-if="mobileFiltersOpen"
        class="fixed inset-0 z-[85] flex"
        :class="embedded ? '2xl:hidden' : 'xl:hidden'"
        role="dialog"
        aria-modal="true"
      >
        <div
          class="fixed inset-0 bg-black/45 backdrop-blur-[2px]"
          @click="mobileFiltersOpen = false"
        />
        <div
          class="relative z-10 flex h-dvh w-80 max-w-[85vw] flex-col border-r border-gray-200 bg-white shadow-xl dark:border-dark-800 dark:bg-dark-950"
        >
          <div class="flex items-center justify-between border-b border-gray-200 px-4 py-3 dark:border-dark-800">
            <span class="text-xs font-semibold uppercase tracking-wider text-gray-900 dark:text-white">
              {{ t('portal.pricingPage.filtersTitle') }}
            </span>
            <button
              type="button"
              class="inline-flex h-7 w-7 items-center justify-center rounded-md text-gray-400 hover:bg-gray-100 hover:text-gray-900 dark:hover:bg-dark-800 dark:hover:text-white"
              @click="mobileFiltersOpen = false"
            >
              <Icon name="x" size="xs" />
            </button>
          </div>
          <div class="flex-1 overflow-y-auto p-4">
            <PlazaSidebarFilters
              :active-filter-count="activeFilterCount"
              :selected-group-id="selectedGroupId"
              :selected-vendor="selectedVendor"
              :selected-tag="selectedTag"
              :selected-billing="selectedBilling"
              :selected-endpoint="selectedEndpoint"
              :group-options="groupOptions"
              :vendor-options="vendorOptions"
              :tag-options="tagOptions"
              :billing-options="billingOptions"
              :endpoint-options="endpointOptions"
              @reset="resetFilters"
              @update:selected-group-id="onGroupChange"
              @update:selected-vendor="onVendorChange"
              @update:selected-tag="onTagChange"
              @update:selected-billing="onBillingChange"
              @update:selected-endpoint="onEndpointChange"
            />
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Model Detail Slide-Over Drawer -->
    <PlazaModelDetailDrawer
      :model="detailModel"
      :selected-group-id="selectedGroupId"
      :token-unit="tokenUnit"
      @close="detailModel = null"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import Icon from '@/components/icons/Icon.vue'
import { useAuthStore } from '@/stores/auth'
import type { ModelPlazaGroup, ModelPlazaResponse } from '@/api/modelPlaza'
import PlazaHeroBanner from './PlazaHeroBanner.vue'
import PlazaSidebarFilters, {
  type FilterCountOption,
  type FilterGroupOption,
  type FilterVendorOption,
} from './PlazaSidebarFilters.vue'
import PlazaToolbar from './PlazaToolbar.vue'
import PlazaGroupContextBanner from './PlazaGroupContextBanner.vue'
import PlazaModelCard from './PlazaModelCard.vue'
import PlazaModelCompactTable from './PlazaModelCompactTable.vue'
import PlazaModelDetailDrawer from './PlazaModelDetailDrawer.vue'
import {
  buildAggregatedCatalog,
  getActiveOffer,
  getDisplayPrice,
  getVendorLabel,
  type AggregatedModelItem,
  type BillingFilterType,
  type CapabilityTag,
  type EndpointType,
  type ModelCategory,
  type ModelVendorId,
  type PriceMode,
  type SortOption,
  type TokenUnit,
} from './catalogUtils'

const props = defineProps<{
  response: ModelPlazaResponse | null
  loading: boolean
  error?: boolean
  embedded?: boolean
}>()

const { t } = useI18n()
const route = useRoute()
const authStore = useAuthStore()
const isAuthenticated = computed(() => authStore.isAuthenticated)

const selectedCategory = ref<ModelCategory>('all')
const searchQuery = ref(typeof route.query.q === 'string' ? route.query.q : '')
const selectedGroupId = ref<number | 'all'>('all')
const selectedVendor = ref<ModelVendorId | 'all'>('all')
const selectedTag = ref<CapabilityTag | 'all'>('all')
const selectedBilling = ref<BillingFilterType | 'all'>('all')
const selectedEndpoint = ref<EndpointType | 'all'>('all')

const priceMode = ref<PriceMode>('paid')
const tokenUnit = ref<TokenUnit>('1m')
const sortBy = ref<SortOption>('name_asc')
const viewMode = ref<'cards' | 'table'>(props.embedded ? 'table' : 'cards')
const currentPage = ref(1)
const mobileFiltersOpen = ref(false)
const detailModel = ref<AggregatedModelItem | null>(null)

const groups = computed<ModelPlazaGroup[]>(() => props.response?.groups ?? [])
const allModels = computed<AggregatedModelItem[]>(() => buildAggregatedCatalog(groups.value))

const descriptionHtml = computed(() => {
  const md = props.response?.description?.trim()
  if (!md) return ''
  return DOMPurify.sanitize(marked.parse(md) as string)
})

const categoryCounts = computed<Record<ModelCategory, number>>(() => {
  const counts: Record<ModelCategory, number> = {
    all: allModels.value.length,
    chat: 0,
    image: 0,
    video: 0,
  }
  for (const m of allModels.value) {
    counts[m.category]++
  }
  return counts
})

const categoryScopedModels = computed(() => {
  if (selectedCategory.value === 'all') return allModels.value
  return allModels.value.filter((m) => m.category === selectedCategory.value)
})

const groupOptions = computed<FilterGroupOption[]>(() => {
  return [...groups.value]
    .map((g) => ({
      id: g.id,
      name: g.name,
      effectiveRate: g.user_rate_multiplier ?? g.rate_multiplier ?? 1,
      count: (g.models ?? []).length,
    }))
    .filter((g) => g.count > 0)
    .sort((a, b) => a.effectiveRate - b.effectiveRate || a.name.localeCompare(b.name))
})

const vendorOptions = computed<FilterVendorOption[]>(() => {
  const counts = new Map<ModelVendorId, number>()
  for (const m of categoryScopedModels.value) {
    counts.set(m.vendor, (counts.get(m.vendor) ?? 0) + 1)
  }
  return Array.from(counts.entries())
    .map(([vendor, count]) => ({ vendor, label: getVendorLabel(vendor), count }))
    .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label))
})

const tagOptions = computed<FilterCountOption<CapabilityTag>[]>(() => {
  const order: CapabilityTag[] = ['reasoning', 'cache', 'long_context', 'time_pricing', 'multimodal', 'tools']
  const counts = new Map<CapabilityTag, number>()
  for (const m of categoryScopedModels.value) {
    for (const tag of m.tags) {
      counts.set(tag, (counts.get(tag) ?? 0) + 1)
    }
  }
  return order
    .filter((tag) => (counts.get(tag) ?? 0) > 0)
    .map((tag) => ({
      value: tag,
      label: t(`portal.pricingPage.tags.${tag}`),
      count: counts.get(tag) ?? 0,
    }))
})

const billingOptions = computed<FilterCountOption<BillingFilterType>[]>(() => {
  const order: BillingFilterType[] = ['token', 'tiered', 'per_request', 'image']
  const counts = new Map<BillingFilterType, number>()
  for (const m of categoryScopedModels.value) {
    for (const b of m.billingTypes) {
      counts.set(b, (counts.get(b) ?? 0) + 1)
    }
  }
  return order
    .filter((b) => (counts.get(b) ?? 0) > 0)
    .map((b) => ({
      value: b,
      label: t(`portal.pricingPage.billing.${b}`),
      count: counts.get(b) ?? 0,
    }))
})

const endpointOptions = computed<FilterCountOption<EndpointType>[]>(() => {
  const order: EndpointType[] = ['openai_chat', 'openai_responses', 'anthropic', 'gemini']
  const counts = new Map<EndpointType, number>()
  for (const m of categoryScopedModels.value) {
    for (const ep of m.endpoints) {
      counts.set(ep, (counts.get(ep) ?? 0) + 1)
    }
  }
  return order
    .filter((ep) => (counts.get(ep) ?? 0) > 0)
    .map((ep) => ({
      value: ep,
      label: t(`portal.pricingPage.endpoints.${ep}`),
      count: counts.get(ep) ?? 0,
    }))
})

const selectedGroupObj = computed<ModelPlazaGroup | null>(() => {
  if (selectedGroupId.value === 'all') return null
  return groups.value.find((g) => g.id === selectedGroupId.value) ?? null
})

const activeFilterCount = computed(() => {
  let count = 0
  if (selectedGroupId.value !== 'all') count++
  if (selectedVendor.value !== 'all') count++
  if (selectedTag.value !== 'all') count++
  if (selectedBilling.value !== 'all') count++
  if (selectedEndpoint.value !== 'all') count++
  return count
})

const activeFilterChips = computed<Array<{ key: string; label: string; clear: () => void }>>(() => {
  const chips: Array<{ key: string; label: string; clear: () => void }> = []
  if (selectedGroupObj.value) {
    chips.push({
      key: `group:${selectedGroupObj.value.id}`,
      label: selectedGroupObj.value.name,
      clear: () => onGroupChange('all'),
    })
  }
  if (selectedVendor.value !== 'all') {
    chips.push({
      key: `vendor:${selectedVendor.value}`,
      label: getVendorLabel(selectedVendor.value),
      clear: () => onVendorChange('all'),
    })
  }
  if (selectedTag.value !== 'all') {
    chips.push({
      key: `tag:${selectedTag.value}`,
      label: t(`portal.pricingPage.tags.${selectedTag.value}`),
      clear: () => onTagChange('all'),
    })
  }
  if (selectedBilling.value !== 'all') {
    chips.push({
      key: `billing:${selectedBilling.value}`,
      label: t(`portal.pricingPage.billing.${selectedBilling.value}`),
      clear: () => onBillingChange('all'),
    })
  }
  if (selectedEndpoint.value !== 'all') {
    chips.push({
      key: `endpoint:${selectedEndpoint.value}`,
      label: t(`portal.pricingPage.endpoints.${selectedEndpoint.value}`),
      clear: () => onEndpointChange('all'),
    })
  }
  return chips
})

const hasAnyFilterOrSearch = computed(
  () =>
    activeFilterCount.value > 0 ||
    selectedCategory.value !== 'all' ||
    searchQuery.value.trim() !== ''
)

const filteredModels = computed<AggregatedModelItem[]>(() => {
  const q = searchQuery.value.trim().toLowerCase()

  const list = categoryScopedModels.value.filter((item) => {
    if (selectedGroupId.value !== 'all' && !item.offers.some((o) => o.groupId === selectedGroupId.value)) {
      return false
    }
    if (selectedVendor.value !== 'all' && item.vendor !== selectedVendor.value) {
      return false
    }
    if (selectedTag.value !== 'all' && !item.tags.includes(selectedTag.value)) {
      return false
    }
    if (selectedBilling.value !== 'all' && !item.billingTypes.includes(selectedBilling.value)) {
      return false
    }
    if (selectedEndpoint.value !== 'all' && !item.endpoints.includes(selectedEndpoint.value)) {
      return false
    }
    return !q || item.name.toLowerCase().includes(q)
      || item.vendorLabel.toLowerCase().includes(q)
      || item.offers.some(o => o.groupName.toLowerCase().includes(q) || o.platform.toLowerCase().includes(q))
      || item.tags.some(tag => t(`portal.pricingPage.tags.${tag}`).toLowerCase().includes(q))
      || item.endpoints.some(ep => t(`portal.pricingPage.endpoints.${ep}`).toLowerCase().includes(q))
  })

  const sort = sortBy.value
  if (sort === 'name_asc') return list.sort((a, b) => a.name.localeCompare(b.name))

  const field = sort === 'per_call_asc' ? 'perRequest' : sort.startsWith('input') ? 'input' : 'output'
  const direction = sort.endsWith('_asc') ? 1 : -1
  const missing = direction === 1 ? Infinity : -Infinity
  return list.map(item => ({
    item,
    price: getDisplayPrice(getActiveOffer(item, selectedGroupId.value), field, priceMode.value) ?? missing,
  })).sort((a, b) => direction * (a.price - b.price) || a.item.name.localeCompare(b.item.name))
    .map(row => row.item)
})

const pageSize = computed(() => (viewMode.value === 'cards' ? 18 : 20))
const totalPages = computed(() => Math.max(1, Math.ceil(filteredModels.value.length / pageSize.value)))

watch(totalPages, (tp) => {
  if (currentPage.value > tp) currentPage.value = tp
})

const paginatedModels = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredModels.value.slice(start, start + pageSize.value)
})

function onCategoryChange(val: ModelCategory) {
  selectedCategory.value = val
  currentPage.value = 1
}
function onSearchChange(val: string) {
  searchQuery.value = val
  currentPage.value = 1
}
function onGroupChange(val: number | 'all') {
  selectedGroupId.value = val
  currentPage.value = 1
}
function onVendorChange(val: ModelVendorId | 'all') {
  selectedVendor.value = val
  currentPage.value = 1
}
function onTagChange(val: CapabilityTag | 'all') {
  selectedTag.value = val
  currentPage.value = 1
}
function onBillingChange(val: BillingFilterType | 'all') {
  selectedBilling.value = val
  currentPage.value = 1
}
function onEndpointChange(val: EndpointType | 'all') {
  selectedEndpoint.value = val
  currentPage.value = 1
}
function onViewModeChange(val: 'cards' | 'table') {
  viewMode.value = val
  currentPage.value = 1
}
function resetFilters() {
  selectedGroupId.value = 'all'
  selectedVendor.value = 'all'
  selectedTag.value = 'all'
  selectedBilling.value = 'all'
  selectedEndpoint.value = 'all'
  currentPage.value = 1
}
function resetAll() {
  resetFilters()
  selectedCategory.value = 'all'
  searchQuery.value = ''
}
</script>

<style scoped>
.plaza-description {
  line-height: 1.7;
  overflow-wrap: anywhere;
}
.plaza-description :deep(a) {
  text-decoration: underline;
  text-underline-offset: 2px;
}
</style>
