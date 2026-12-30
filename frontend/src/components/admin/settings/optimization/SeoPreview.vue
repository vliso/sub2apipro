<template>
  <ContentPreview :title="localText('preview')">
    <div
      class="space-y-2 rounded-xl border border-gray-100 bg-white p-4 dark:border-dark-700 dark:bg-dark-800"
    >
      <p class="text-sm font-medium">{{ page.name }}</p>
      <p class="truncate text-xs text-gray-500 dark:text-gray-400">
        {{ page.canonical || localText('noURL') }}
      </p>
      <p class="line-clamp-2 text-lg leading-6 text-blue-700 dark:text-blue-300">{{ page.title }}</p>
      <p class="line-clamp-3 text-sm leading-5 text-gray-600 dark:text-gray-300">
        {{ page.description || localText('noDescription') }}
      </p>
    </div>
    <p v-if="!indexed" class="mt-2 text-xs text-amber-700 dark:text-amber-300">{{ localText('noIndex') }}</p>
  </ContentPreview>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import ContentPreview from './ContentPreview.vue'
import type { contentPreview } from './contentPreview'

defineProps<{ page: ReturnType<typeof contentPreview>; indexed: boolean }>()
const { t: localText } = useI18n({
  useScope: 'local',
  messages: {
    zh: {
      preview: '搜索结果预览',
      noURL: '未设置规范域名',
      noDescription: '暂未填写描述',
      noIndex: '当前访问权限或收录规则不允许索引此页。'
    },
    en: {
      preview: 'Search preview',
      noURL: 'No canonical domain set',
      noDescription: 'No description yet',
      noIndex: 'Indexing is off for this page.'
    }
  }
})
</script>
