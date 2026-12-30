<template>
  <ContentPreview :title="localText('preview')">
    <div
      class="overflow-hidden rounded-xl border border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-800"
      :class="{ 'flex items-center': small }"
    >
      <div
        v-if="url"
        class="relative flex shrink-0 items-center justify-center bg-gray-100 dark:bg-dark-700"
        :class="small ? 'aspect-square w-1/3' : 'aspect-[1200/630]'"
      >
        <img
          v-if="!failed"
          :src="url"
          alt=""
          referrerpolicy="no-referrer"
          class="absolute inset-0 h-full w-full object-cover"
          @error="failed = true"
        />
        <span v-else class="p-2 text-xs text-gray-500 dark:text-gray-300">{{
          localText('unavailable')
        }}</span>
      </div>
      <div class="min-w-0 space-y-1 p-4">
        <p class="truncate text-xs text-gray-500 dark:text-gray-400">
          {{ getOrigin(page.canonical) || page.name }}
        </p>
        <p class="line-clamp-2 font-medium">{{ page.socialTitle }}</p>
        <p class="line-clamp-3 text-sm text-gray-600 dark:text-gray-300">{{ page.socialDescription }}</p>
      </div>
    </div>
    <p v-if="!enabled" class="mt-2 text-xs text-amber-700 dark:text-amber-300">{{ localText('off') }}</p>
  </ContentPreview>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import ContentPreview from './ContentPreview.vue'
import { getOrigin, type contentPreview } from './contentPreview'

const props = defineProps<{ page: ReturnType<typeof contentPreview>; small: boolean; enabled: boolean }>()
const { t: localText } = useI18n({
  useScope: 'local',
  messages: {
    zh: { preview: '分享卡片预览', unavailable: '图片加载失败', off: '已关闭所有分享标签，预览仅供编辑。' },
    en: {
      preview: 'Social preview',
      unavailable: 'Image unavailable',
      off: 'All social tags are disabled. This is a draft preview.'
    }
  }
})
const failed = ref(false)
const url = computed(() => {
  const value = props.page.image
  return getOrigin(value) || /^data:image\/(png|jpeg|webp);base64,/i.test(value) ? value : ''
})
watch(url, () => {
  failed.value = false
})
</script>
