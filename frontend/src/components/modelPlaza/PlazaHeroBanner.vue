<template>
  <!-- Console Embedded Mode: tight, left-aligned control bar flush with page header -->
  <section
    v-if="embedded"
    class="border-b border-gray-200/75 pb-4 pt-0 dark:border-dark-800/80"
  >
    <div class="flex flex-col gap-3">
      <div class="flex flex-col gap-2.5 sm:flex-row sm:items-center sm:justify-between">
        <p class="text-xs text-gray-500 dark:text-dark-400">
          {{
            t('portal.pricingPage.heroStats', {
              models: totalModels,
              groups: totalGroups,
            })
          }}
        </p>

        <!-- Category Pills -->
        <div class="flex flex-wrap items-center gap-1.5">
          <button
            v-for="cat in categoryTabs"
            :key="cat.value"
            type="button"
            class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-medium transition-all"
            :class="
              category === cat.value
                ? 'border-gray-900 bg-gray-900 text-white shadow-sm dark:border-white dark:bg-white dark:text-gray-950'
                : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 hover:text-gray-900 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-300 dark:hover:border-dark-600 dark:hover:text-white'
            "
            @click="$emit('update:category', cat.value)"
          >
            <span>{{ cat.label }}</span>
            <span
              class="vsve-mono-num rounded-full px-1.5 py-0.5 font-mono text-[10px] leading-none"
              :class="
                category === cat.value
                  ? 'bg-white/20 text-white dark:bg-gray-950/15 dark:text-gray-950'
                  : 'bg-gray-100 text-gray-500 dark:bg-dark-800 dark:text-dark-400'
              "
            >
              {{ cat.count }}
            </span>
          </button>
        </div>
      </div>

      <!-- Full-width Search Input with ⌘K shortcut -->
      <div class="relative">
        <div
          class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3.5 text-gray-400 dark:text-dark-500"
        >
          <Icon name="search" size="sm" />
        </div>
        <input
          ref="inputRef"
          :value="search"
          type="text"
          class="h-10 w-full rounded-xl border border-gray-200 bg-white pl-10 pr-14 text-xs text-gray-900 placeholder-gray-400 shadow-xs transition-colors focus:border-gray-900 focus:outline-none dark:border-dark-700 dark:bg-dark-900 dark:text-white dark:placeholder-dark-500 dark:focus:border-white sm:text-sm"
          :placeholder="t('portal.pricingPage.searchPlaceholder')"
          @input="$emit('update:search', ($event.target as HTMLInputElement).value)"
          @keydown.escape="$emit('update:search', '')"
        />
        <div class="absolute inset-y-0 right-0 flex items-center pr-3">
          <button
            v-if="search"
            type="button"
            class="inline-flex h-6 w-6 items-center justify-center rounded-md text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-800 dark:hover:text-dark-200"
            :aria-label="t('common.clear')"
            @click="$emit('update:search', '')"
          >
            <Icon name="x" size="xs" />
          </button>
          <kbd
            v-else
            class="hidden select-none items-center gap-0.5 rounded-md border border-gray-200 bg-gray-50 px-1.5 py-0.5 font-mono text-[10px] font-medium text-gray-400 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-400 sm:inline-flex"
          >
            ⌘K
          </kbd>
        </div>
      </div>
    </div>
  </section>

  <!-- Public Portal Mode: Centered Hero Banner -->
  <section
    v-else
    class="border-b border-gray-200/75 px-4 py-8 text-center dark:border-dark-800/80 sm:px-6 lg:px-8 lg:py-10"
  >
    <div class="mx-auto max-w-3xl">
      <h1
        class="text-2xl font-semibold tracking-tight text-gray-900 dark:text-white sm:text-3xl"
      >
        {{ t('portal.pricingPage.title') }}
      </h1>
      <p class="mt-2 text-xs text-gray-500 dark:text-dark-400 sm:text-sm">
        {{
          t('portal.pricingPage.heroStats', {
            models: totalModels,
            groups: totalGroups,
          })
        }}
      </p>

      <!-- Category Pills -->
      <div class="mt-5 flex flex-wrap items-center justify-center gap-2">
        <button
          v-for="cat in categoryTabs"
          :key="cat.value"
          type="button"
          class="inline-flex items-center gap-1.5 rounded-full border px-3.5 py-1.5 text-xs font-medium transition-all"
          :class="
            category === cat.value
              ? 'border-gray-900 bg-gray-900 text-white shadow-sm dark:border-white dark:bg-white dark:text-gray-950'
              : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 hover:text-gray-900 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-300 dark:hover:border-dark-600 dark:hover:text-white'
          "
          @click="$emit('update:category', cat.value)"
        >
          <span>{{ cat.label }}</span>
          <span
            class="vsve-mono-num rounded-full px-1.5 py-0.5 font-mono text-[10px] leading-none"
            :class="
              category === cat.value
                ? 'bg-white/20 text-white dark:bg-gray-950/15 dark:text-gray-950'
                : 'bg-gray-100 text-gray-500 dark:bg-dark-800 dark:text-dark-400'
            "
          >
            {{ cat.count }}
          </span>
        </button>
      </div>

      <!-- Centered Search Input with ⌘K shortcut -->
      <div class="mx-auto mt-5 max-w-2xl">
        <div class="relative">
          <div
            class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3.5 text-gray-400 dark:text-dark-500"
          >
            <Icon name="search" size="sm" />
          </div>
          <input
            ref="inputRef"
            :value="search"
            type="text"
            class="h-11 w-full rounded-xl border border-gray-200 bg-white pl-10 pr-16 text-xs text-gray-900 placeholder-gray-400 shadow-sm transition-colors focus:border-gray-900 focus:outline-none dark:border-dark-700 dark:bg-dark-900 dark:text-white dark:placeholder-dark-500 dark:focus:border-white sm:text-sm"
            :placeholder="t('portal.pricingPage.searchPlaceholder')"
            @input="$emit('update:search', ($event.target as HTMLInputElement).value)"
            @keydown.escape="$emit('update:search', '')"
          />
          <div class="absolute inset-y-0 right-0 flex items-center pr-3">
            <button
              v-if="search"
              type="button"
              class="inline-flex h-6 w-6 items-center justify-center rounded-md text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-800 dark:hover:text-dark-200"
              :aria-label="t('common.clear')"
              @click="$emit('update:search', '')"
            >
              <Icon name="x" size="xs" />
            </button>
            <kbd
              v-else
              class="hidden select-none items-center gap-0.5 rounded-md border border-gray-200 bg-gray-50 px-1.5 py-0.5 font-mono text-[10px] font-medium text-gray-400 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-400 sm:inline-flex"
            >
              ⌘K
            </kbd>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { ModelCategory } from './catalogUtils'

const props = defineProps<{
  totalModels: number
  totalGroups: number
  category: ModelCategory
  categoryCounts: Record<ModelCategory, number>
  search: string
  embedded?: boolean
}>()

defineEmits<{
  'update:category': [value: ModelCategory]
  'update:search': [value: string]
}>()

const { t } = useI18n()
const inputRef = ref<HTMLInputElement | null>(null)

const categoryTabs = computed(() => {
  const tabs: Array<{ value: ModelCategory; label: string; count: number }> = [
    { value: 'all', label: t('portal.pricingPage.categories.all'), count: props.categoryCounts.all },
    { value: 'chat', label: t('portal.pricingPage.categories.chat'), count: props.categoryCounts.chat },
  ]
  if (props.categoryCounts.image > 0) {
    tabs.push({
      value: 'image',
      label: t('portal.pricingPage.categories.image'),
      count: props.categoryCounts.image,
    })
  }
  if (props.categoryCounts.video > 0) {
    tabs.push({
      value: 'video',
      label: t('portal.pricingPage.categories.video'),
      count: props.categoryCounts.video,
    })
  }
  return tabs
})

function handleGlobalKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    inputRef.value?.focus()
    inputRef.value?.select()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleGlobalKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
})
</script>
