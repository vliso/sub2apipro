<template>
  <div
    class="flex flex-wrap items-center justify-between gap-2.5 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3.5 py-2.5 shadow-[0_1px_2px_rgba(0,0,0,0.02)]"
  >
    <!-- Left: Filter Trigger + Inline Embedded Search + Live Result Count -->
    <div class="flex min-w-0 flex-1 flex-wrap items-center gap-2.5">
      <button
        type="button"
        class="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-2.5 text-xs font-medium text-gray-700 transition-colors hover:bg-[var(--vsve-kumo-recessed)] dark:text-dark-200"
        :class="embedded ? '2xl:hidden' : 'xl:hidden'"
        @click="$emit('open-mobile-filters')"
      >
        <Icon name="filter" size="xs" />
        <span>{{ t('portal.pricingPage.filtersTitle') }}</span>
        <span
          v-if="activeFilterCount > 0"
          class="vsve-mono-num inline-flex h-4 min-w-[16px] items-center justify-center rounded-full bg-gray-950 px-1 font-mono text-[10px] font-semibold text-white dark:bg-white dark:text-gray-950"
        >
          {{ activeFilterCount }}
        </span>
      </button>

      <!-- Inline Search Input (Console Embedded Mode — merges search + controls into one sleek row) -->
      <div v-if="embedded" class="relative min-w-[180px] max-w-xs flex-1">
        <div
          class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-2.5 text-gray-400 dark:text-dark-500"
        >
          <Icon name="search" size="xs" />
        </div>
        <input
          ref="searchInputRef"
          :value="search"
          type="text"
          class="h-8 w-full rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/70 pl-8 pr-12 text-xs text-gray-950 placeholder-gray-400 transition-colors focus:border-gray-950 focus:bg-[var(--vsve-kumo-base)] focus:outline-none dark:text-white dark:placeholder-dark-500 dark:focus:border-white"
          :placeholder="t('portal.pricingPage.searchPlaceholder')"
          @input="$emit('update:search', ($event.target as HTMLInputElement).value)"
          @keydown.escape="$emit('update:search', '')"
        />
        <div class="absolute inset-y-0 right-0 flex items-center pr-2">
          <button
            v-if="search"
            type="button"
            class="inline-flex h-5 w-5 items-center justify-center rounded text-gray-400 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-700 dark:hover:text-dark-200"
            :aria-label="t('common.clear')"
            @click="$emit('update:search', '')"
          >
            <Icon name="x" size="xs" />
          </button>
          <kbd
            v-else
            class="hidden select-none items-center rounded border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-1 py-0.5 font-mono text-[10px] font-medium leading-none text-gray-400 dark:text-dark-400 sm:inline-flex"
          >
            ⌘K
          </kbd>
        </div>
      </div>

      <span class="vsve-mono-num whitespace-nowrap text-xs text-gray-500 dark:text-dark-400">
        <strong class="font-semibold text-gray-950 dark:text-white">{{ filteredCount }}</strong>
        <span> / {{ totalCount }} {{ t('portal.pricingPage.modelsUnit') }}</span>
      </span>
    </div>

    <!-- Right: Uniform h-8 (32px) Controls -->
    <div class="flex flex-wrap items-center gap-2">
      <!-- Price Mode Toggle: Paid vs Official -->
      <div
        class="inline-flex h-8 items-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-recessed)] p-0.5"
      >
        <button
          type="button"
          class="inline-flex h-full items-center justify-center rounded-md px-2.5 text-[11px] font-medium leading-none transition-colors"
          :class="
            priceMode === 'paid'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs dark:text-white'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
          "
          @click="$emit('update:priceMode', 'paid')"
        >
          {{ t('portal.pricingPage.priceModePaid') }}
        </button>
        <button
          type="button"
          class="inline-flex h-full items-center justify-center rounded-md px-2.5 text-[11px] font-medium leading-none transition-colors"
          :class="
            priceMode === 'official'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs dark:text-white'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
          "
          @click="$emit('update:priceMode', 'official')"
        >
          {{ t('portal.pricingPage.priceModeOfficial') }}
        </button>
      </div>

      <!-- Token Unit Toggle: /1M vs /1K -->
      <div
        class="inline-flex h-8 items-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-recessed)] p-0.5"
      >
        <button
          type="button"
          class="vsve-mono-num inline-flex h-full items-center justify-center rounded-md px-2.5 font-mono text-[11px] font-medium leading-none transition-colors"
          :class="
            tokenUnit === '1m'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs dark:text-white'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
          "
          @click="$emit('update:tokenUnit', '1m')"
        >
          /1M
        </button>
        <button
          type="button"
          class="vsve-mono-num inline-flex h-full items-center justify-center rounded-md px-2.5 font-mono text-[11px] font-medium leading-none transition-colors"
          :class="
            tokenUnit === '1k'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs dark:text-white'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
          "
          @click="$emit('update:tokenUnit', '1k')"
        >
          /1K
        </button>
      </div>

      <!-- Custom Pixel-Aligned h-8 Sort Dropdown -->
      <div ref="sortRef" class="relative inline-flex h-8 items-center">
        <button
          type="button"
          class="inline-flex h-8 items-center gap-1.5 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2.5 text-[11px] font-medium leading-none text-gray-700 transition-colors hover:border-gray-400 hover:text-gray-950 dark:text-dark-200 dark:hover:text-white"
          :aria-label="t('portal.pricingPage.sortLabel')"
          :aria-expanded="sortMenuOpen"
          @click.stop="sortMenuOpen = !sortMenuOpen"
        >
          <span class="whitespace-nowrap">{{ currentSortLabel }}</span>
          <Icon
            name="chevronDown"
            size="xs"
            class="text-gray-400 transition-transform duration-150 dark:text-dark-400"
            :class="sortMenuOpen ? 'rotate-180' : ''"
          />
        </button>

        <div
          v-if="sortMenuOpen"
          class="absolute right-0 top-full z-40 mt-1.5 w-40 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] p-1 shadow-lg"
        >
          <button
            v-for="opt in sortOptions"
            :key="opt.value"
            type="button"
            class="flex w-full items-center justify-between rounded-lg px-2.5 py-1.5 text-left text-xs font-medium transition-colors"
            :class="
              sortBy === opt.value
                ? 'bg-gray-950 text-white dark:bg-white dark:text-gray-950'
                : 'text-gray-700 hover:bg-[var(--vsve-kumo-recessed)] dark:text-dark-200'
            "
            @click="selectSort(opt.value)"
          >
            <span>{{ opt.label }}</span>
            <Icon v-if="sortBy === opt.value" name="check" size="xs" />
          </button>
        </div>
      </div>

      <!-- View Mode Toggle: Cards vs Table -->
      <div
        class="inline-flex h-8 items-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-recessed)] p-0.5"
      >
        <button
          type="button"
          class="inline-flex h-full items-center justify-center gap-1 rounded-md px-2.5 text-[11px] font-medium leading-none transition-colors"
          :class="
            viewMode === 'cards'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs dark:text-white'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
          "
          :title="t('portal.pricingPage.viewCards')"
          @click="$emit('update:viewMode', 'cards')"
        >
          <Icon name="grid" size="xs" />
          <span class="hidden sm:inline">{{ t('portal.pricingPage.viewCardsShort') }}</span>
        </button>
        <button
          type="button"
          class="inline-flex h-full items-center justify-center gap-1 rounded-md px-2.5 text-[11px] font-medium leading-none transition-colors"
          :class="
            viewMode === 'table'
              ? 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs dark:text-white'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
          "
          :title="t('portal.pricingPage.viewTable')"
          @click="$emit('update:viewMode', 'table')"
        >
          <Icon name="menu" size="xs" />
          <span class="hidden sm:inline">{{ t('portal.pricingPage.viewTableShort') }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { PriceMode, SortOption, TokenUnit } from './catalogUtils'

const props = defineProps<{
  filteredCount: number
  totalCount: number
  activeFilterCount: number
  priceMode: PriceMode
  tokenUnit: TokenUnit
  sortBy: SortOption
  viewMode: 'cards' | 'table'
  embedded?: boolean
  search?: string
}>()

const emit = defineEmits<{
  'open-mobile-filters': []
  'update:search': [value: string]
  'update:priceMode': [value: PriceMode]
  'update:tokenUnit': [value: TokenUnit]
  'update:sortBy': [value: SortOption]
  'update:viewMode': [value: 'cards' | 'table']
}>()

const { t } = useI18n()
const sortRef = ref<HTMLElement | null>(null)
const searchInputRef = ref<HTMLInputElement | null>(null)
const sortMenuOpen = ref(false)

const sortOptions = computed<Array<{ value: SortOption; label: string }>>(() => [
  { value: 'name_asc', label: t('portal.pricingPage.sort.nameAsc') },
  { value: 'input_asc', label: t('portal.pricingPage.sort.inputAsc') },
  { value: 'input_desc', label: t('portal.pricingPage.sort.inputDesc') },
  { value: 'output_asc', label: t('portal.pricingPage.sort.outputAsc') },
  { value: 'output_desc', label: t('portal.pricingPage.sort.outputDesc') },
  { value: 'per_call_asc', label: t('portal.pricingPage.sort.perCallAsc') },
])

const currentSortLabel = computed(
  () => sortOptions.value.find((o) => o.value === props.sortBy)?.label ?? sortOptions.value[0].label
)

function selectSort(value: SortOption) {
  emit('update:sortBy', value)
  sortMenuOpen.value = false
}

function handleOutsideClick(e: MouseEvent) {
  if (sortMenuOpen.value && sortRef.value && !sortRef.value.contains(e.target as Node)) {
    sortMenuOpen.value = false
  }
}

function handleGlobalKeydown(e: KeyboardEvent) {
  if (!props.embedded) return
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    searchInputRef.value?.focus()
    searchInputRef.value?.select()
  }
}

onMounted(() => {
  document.addEventListener('click', handleOutsideClick)
  window.addEventListener('keydown', handleGlobalKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleOutsideClick)
  window.removeEventListener('keydown', handleGlobalKeydown)
})
</script>
