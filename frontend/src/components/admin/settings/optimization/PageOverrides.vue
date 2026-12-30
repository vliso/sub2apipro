<template>
  <section class="card">
    <header class="border-b border-gray-100 px-4 py-4 dark:border-dark-700 sm:px-6">
      <h3 class="text-lg font-semibold text-gray-900 dark:text-white">{{ title }}</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ hint }}</p>
    </header>
    <div
      v-for="path in paths"
      :key="path"
      class="border-b border-gray-100 last:border-0 dark:border-dark-700"
    >
      <button
        type="button"
        class="flex w-full items-center gap-3 px-4 py-4 text-left text-sm sm:px-6"
        :aria-expanded="current === path"
        @click="current = current === path ? undefined : path"
      >
        <span class="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1">
          <span class="font-medium">{{ labels[path] }}</span>
          <code class="text-xs text-gray-500 dark:text-gray-400">{{ path }}</code>
        </span>
        <span class="text-xs text-gray-500 dark:text-gray-400">{{
          customized(path) ? localText('custom') : localText('auto')
        }}</span>
        <Icon name="chevronDown" size="sm" :class="{ 'rotate-180': current === path }" />
      </button>
      <div v-if="current === path" class="grid min-w-0 gap-6 px-4 pb-6 sm:px-6 lg:grid-cols-2">
        <slot :path="path" />
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { PagePath } from '@/types/optimization'
import { pageLabels } from './contentPreview'

defineProps<{
  title: string
  hint: string
  paths: readonly PagePath[]
  customized: (path: PagePath) => boolean
}>()
const current = ref<PagePath>()
const { t: localText, locale } = useI18n({
  useScope: 'local',
  messages: {
    zh: { custom: '自定义', auto: '自动生成' },
    en: { custom: 'Custom', auto: 'Automatic' }
  }
})
const labels = computed(() => (locale.value.startsWith('zh') ? pageLabels.zh : pageLabels.en))
</script>
