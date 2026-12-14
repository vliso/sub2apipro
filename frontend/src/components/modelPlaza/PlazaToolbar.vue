<template>
  <div
    class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-gray-200/90 bg-white px-3.5 py-2.5 shadow-[0_1px_2px_rgba(0,0,0,0.03)] dark:border-dark-800 dark:bg-dark-900"
  >
    <!-- Left: Mobile Filter Trigger + Live Result Count -->
    <div class="flex items-center gap-2.5">
      <button
        type="button"
        class="inline-flex h-8 items-center gap-1.5 rounded-lg border border-gray-200 bg-gray-50 px-2.5 text-xs font-medium text-gray-700 transition-colors hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200 dark:hover:bg-dark-700 xl:hidden"
        @click="$emit('open-mobile-filters')"
      >
        <Icon name="filter" size="xs" />
        <span>{{ t('portal.pricingPage.filtersTitle') }}</span>
        <span
          v-if="activeFilterCount > 0"
          class="vsve-mono-num inline-flex h-4 min-w-[16px] items-center justify-center rounded-full bg-gray-900 px-1 font-mono text-[10px] font-semibold text-white dark:bg-white dark:text-gray-950"
        >
          {{ activeFilterCount }}
        </span>
      </button>

      <span class="vsve-mono-num text-xs text-gray-500 dark:text-dark-400">
        <strong class="font-semibold text-gray-900 dark:text-white">{{ filteredCount }}</strong>
        <span> / {{ totalCount }} {{ t('portal.pricingPage.modelsUnit') }}</span>
      </span>
    </div>

    <!-- Right: Uniform h-8 (32px) Controls -->
    <div class="flex flex-wrap items-center gap-2">
      <!-- Price Mode Toggle: Paid vs Official -->
      <div
        class="inline-flex h-8 items-center rounded-lg border border-gray-200 bg-gray-100/80 p-0.5 dark:border-dark-700 dark:bg-dark-800"
      >
        <button
          type="button"
          class="inline-flex h-full items-center justify-center rounded-md px-2.5 text-[11px] font-medium leading-none transition-colors"
          :class="
            priceMode === 'paid'
              ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-950 dark:text-white'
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
              ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-950 dark:text-white'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
          "
          @click="$emit('update:priceMode', 'official')"
        >
          {{ t('portal.pricingPage.priceModeOfficial') }}
        </button>
      </div>

      <!-- Token Unit Toggle: /1M vs /1K -->
      <div
        class="inline-flex h-8 items-center rounded-lg border border-gray-200 bg-gray-100/80 p-0.5 dark:border-dark-700 dark:bg-dark-800"
      >
        <button
          type="button"
          class="vsve-mono-num inline-flex h-full items-center justify-center rounded-md px-2.5 font-mono text-[11px] font-medium leading-none transition-colors"
          :class="
            tokenUnit === '1m'
              ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-950 dark:text-white'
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
              ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-950 dark:text-white'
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
          class="inline-flex h-8 items-center gap-1.5 rounded-lg border border-gray-200 bg-white px-2.5 text-[11px] font-medium leading-none text-gray-700 transition-colors hover:border-gray-300 hover:text-gray-900 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-200 dark:hover:border-dark-600 dark:hover:text-white"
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
          class="absolute right-0 top-full z-40 mt-1.5 w-40 rounded-xl border border-gray-200 bg-white p-1 shadow-lg dark:border-dark-700 dark:bg-dark-900"
        >
          <button
            v-for="opt in sortOptions"
            :key="opt.value"
            type="button"
            class="flex w-full items-center justify-between rounded-lg px-2.5 py-1.5 text-left text-xs font-medium transition-colors"
            :class="
              sortBy === opt.value
                ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-950'
                : 'text-gray-700 hover:bg-gray-100 dark:text-dark-200 dark:hover:bg-dark-800'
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
        class="inline-flex h-8 items-center rounded-lg border border-gray-200 bg-gray-100/80 p-0.5 dark:border-dark-700 dark:bg-dark-800"
      >
        <button
          type="button"
          class="inline-flex h-full items-center justify-center gap-1 rounded-md px-2.5 text-[11px] font-medium leading-none transition-colors"
          :class="
            viewMode === 'cards'
              ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-950 dark:text-white'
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
              ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-950 dark:text-white'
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
}>()

const emit = defineEmits<{
  'open-mobile-filters': []
  'update:priceMode': [value: PriceMode]
  'update:tokenUnit': [value: TokenUnit]
  'update:sortBy': [value: SortOption]
  'update:viewMode': [value: 'cards' | 'table']
}>()

const { t } = useI18n()
const sortRef = ref<HTMLElement | null>(null)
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

onMounted(() => {
  document.addEventListener('click', handleOutsideClick)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleOutsideClick)
})
</script>
