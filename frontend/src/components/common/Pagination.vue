<template>
  <div
    class="flex items-center justify-between border-t border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-4 py-2.5 sm:px-5"
  >
    <div class="flex flex-1 items-center justify-between sm:hidden">
      <!-- Mobile pagination -->
      <button
        @click="goToPage(page - 1)"
        :disabled="page === 1"
        class="inline-flex items-center rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3 py-1.5 text-xs font-medium text-gray-700 hover:bg-[var(--vsve-kumo-recessed)] disabled:cursor-not-allowed disabled:opacity-40 dark:text-gray-200"
      >
        {{ t('pagination.previous') }}
      </button>
      <span class="vsve-mono-num text-xs text-gray-500 dark:text-dark-400">
        {{ totalIsLowerBound
          ? t('pagination.pageOfAtLeast', { page, total: totalPages })
          : t('pagination.pageOf', { page, total: totalPages }) }}
      </span>
      <button
        @click="goToPage(page + 1)"
        :disabled="page === totalPages"
        class="ml-3 inline-flex items-center rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3 py-1.5 text-xs font-medium text-gray-700 hover:bg-[var(--vsve-kumo-recessed)] disabled:cursor-not-allowed disabled:opacity-40 dark:text-gray-200"
      >
        {{ t('pagination.next') }}
      </button>
    </div>

    <div class="hidden sm:flex sm:flex-1 sm:items-center sm:justify-between">
      <!-- Desktop pagination info -->
      <div class="flex items-center space-x-4">
        <p class="vsve-mono-num text-xs text-gray-500 dark:text-dark-400">
          {{ t('pagination.showing') }}
          <span class="font-medium text-gray-900 dark:text-white">{{ fromItem }}</span>
          {{ t('pagination.to') }}
          <span class="font-medium text-gray-900 dark:text-white">{{ toItem }}</span>
          {{ totalIsLowerBound ? t('pagination.ofAtLeast') : t('pagination.of') }}
          <span class="font-medium text-gray-900 dark:text-white">{{ total }}</span>
          {{ t('pagination.results') }}
        </p>

        <!-- Page size selector -->
        <div v-if="showPageSizeSelector" class="flex items-center space-x-2">
          <span class="text-xs text-gray-500 dark:text-dark-400"
            >{{ t('pagination.perPage') }}:</span
          >
          <div class="page-size-select w-20">
            <Select
              :model-value="pageSize"
              :options="pageSizeSelectOptions"
              @update:model-value="handlePageSizeChange"
            />
          </div>
        </div>

        <div v-if="showJump" class="flex items-center space-x-2">
          <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('pagination.jumpTo') }}</span>
          <input
            v-model="jumpPage"
            type="number"
            min="1"
            :max="totalPages"
            class="input vsve-mono-num w-16 py-1 text-xs"
            :placeholder="t('pagination.jumpPlaceholder')"
            @keyup.enter="submitJump"
          />
          <button type="button" class="btn btn-ghost btn-sm" @click="submitJump">
            {{ t('pagination.jumpAction') }}
          </button>
        </div>
      </div>

      <!-- Desktop pagination buttons -->
      <nav
        class="relative z-0 inline-flex items-center gap-1"
        aria-label="Pagination"
      >
        <!-- Previous button -->
        <button
          @click="goToPage(page - 1)"
          :disabled="page === 1"
          class="inline-flex h-7 w-7 items-center justify-center rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 disabled:cursor-not-allowed disabled:opacity-40 dark:text-dark-300 dark:hover:text-white"
          :aria-label="t('pagination.previous')"
        >
          <Icon name="chevronLeft" size="sm" />
        </button>

        <!-- Page numbers -->
        <button
          v-for="(pageNum, index) in visiblePages"
          :key="`${pageNum}-${index}`"
          @click="typeof pageNum === 'number' && goToPage(pageNum)"
          :disabled="typeof pageNum !== 'number'"
          :class="[
            'vsve-mono-num inline-flex h-7 min-w-[28px] items-center justify-center rounded-md px-2 text-xs font-medium transition-colors',
            pageNum === page
              ? 'bg-gray-950 text-white dark:bg-white dark:text-gray-950'
              : 'border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-300 dark:hover:text-white',
            typeof pageNum !== 'number' && 'cursor-default border-transparent bg-transparent hover:bg-transparent'
          ]"
          :aria-label="
            typeof pageNum === 'number' ? t('pagination.goToPage', { page: pageNum }) : undefined
          "
          :aria-current="pageNum === page ? 'page' : undefined"
        >
          {{ pageNum }}
        </button>

        <!-- Next button -->
        <button
          @click="goToPage(page + 1)"
          :disabled="page === totalPages"
          class="inline-flex h-7 w-7 items-center justify-center rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 disabled:cursor-not-allowed disabled:opacity-40 dark:text-dark-300 dark:hover:text-white"
          :aria-label="t('pagination.next')"
        >
          <Icon name="chevronRight" size="sm" />
        </button>
      </nav>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import Select from './Select.vue'
import { getConfiguredTablePageSizeOptions, normalizeTablePageSize } from '@/utils/tablePreferences'
import { setPersistedPageSize } from '@/composables/usePersistedPageSize'

const { t } = useI18n()

interface Props {
  total: number
  totalIsLowerBound?: boolean
  page: number
  pageSize: number
  pageSizeOptions?: number[]
  showPageSizeSelector?: boolean
  showJump?: boolean
}

interface Emits {
  (e: 'update:page', page: number): void
  (e: 'update:pageSize', pageSize: number): void
}

const props = withDefaults(defineProps<Props>(), {
  totalIsLowerBound: false,
  pageSizeOptions: () => getConfiguredTablePageSizeOptions(),
  showPageSizeSelector: true,
  showJump: false
})

const emit = defineEmits<Emits>()

const totalPages = computed(() => Math.ceil(props.total / props.pageSize))

const fromItem = computed(() => {
  if (props.total === 0) return 0
  return (props.page - 1) * props.pageSize + 1
})

const toItem = computed(() => {
  const to = props.page * props.pageSize
  return to > props.total ? props.total : to
})

const pageSizeSelectOptions = computed(() => {
  const options = Array.from(
    new Set([
      ...getConfiguredTablePageSizeOptions(),
      normalizeTablePageSize(props.pageSize)
    ])
  ).sort((a, b) => a - b)

  return options.map((size) => ({
    value: size,
    label: String(size)
  }))
})

const jumpPage = ref('')

const visiblePages = computed(() => {
  const pages: (number | string)[] = []
  const maxVisible = 7
  const total = totalPages.value

  if (total <= maxVisible) {
    // Show all pages if total is small
    for (let i = 1; i <= total; i++) {
      pages.push(i)
    }
  } else {
    // Always show first page
    pages.push(1)

    const start = Math.max(2, props.page - 2)
    const end = Math.min(total - 1, props.page + 2)

    // Add ellipsis before if needed
    if (start > 2) {
      pages.push('...')
    }

    // Add middle pages
    for (let i = start; i <= end; i++) {
      pages.push(i)
    }

    // Add ellipsis after if needed
    if (end < total - 1) {
      pages.push('...')
    }

    // Always show last page
    pages.push(total)
  }

  return pages
})

const goToPage = (newPage: number) => {
  if (newPage >= 1 && newPage <= totalPages.value && newPage !== props.page) {
    emit('update:page', newPage)
  }
}

const handlePageSizeChange = (value: string | number | boolean | null) => {
  if (value === null || typeof value === 'boolean') return
  const newPageSize = normalizeTablePageSize(typeof value === 'string' ? parseInt(value, 10) : value)
  setPersistedPageSize(newPageSize)
  emit('update:pageSize', newPageSize)
}

const submitJump = () => {
  const value = String(jumpPage.value).trim()
  if (!value) return
  const pageNum = Number.parseInt(value, 10)
  if (Number.isNaN(pageNum)) return
  const nextPage = Math.min(Math.max(pageNum, 1), totalPages.value)
  jumpPage.value = ''
  goToPage(nextPage)
}
</script>

<style scoped>
.page-size-select :deep(.select-trigger) {
  @apply px-3 py-1.5 text-sm;
}
</style>
