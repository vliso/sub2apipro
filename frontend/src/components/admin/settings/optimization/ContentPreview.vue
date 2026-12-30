<template>
  <aside
    class="min-w-0 self-start rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-900/40 lg:sticky lg:top-28"
  >
    <button
      type="button"
      class="flex w-full items-center justify-between text-sm font-medium lg:hidden"
      :aria-expanded="expanded"
      :aria-controls="id"
      @click="expanded = !expanded"
    >
      {{ title }}
      <Icon name="chevronDown" size="sm" :class="{ 'rotate-180': expanded }" />
    </button>
    <div :id="id" class="space-y-3" :class="expanded ? 'mt-3 lg:mt-0' : 'hidden lg:block'">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h4 class="hidden text-sm font-medium lg:block">{{ title }}</h4>
        <div class="flex rounded-lg border border-gray-200 p-0.5 dark:border-dark-600">
          <button
            v-for="mode in ['desktop', 'mobile'] as const"
            :key="mode"
            type="button"
            class="rounded-md px-2 py-1 text-xs"
            :aria-pressed="device === mode"
            :class="
              device === mode ? 'bg-white shadow-sm dark:bg-dark-700' : 'text-gray-500 dark:text-gray-400'
            "
            @click="device = mode"
          >
            {{ localText(mode) }}
          </button>
        </div>
      </div>
      <div
        class="mx-auto break-words [overflow-wrap:anywhere]"
        :class="{ 'max-w-[19rem]': device === 'mobile' }"
      >
        <slot />
      </div>
      <p class="text-xs leading-5 text-gray-500 dark:text-gray-400">{{ localText('hint') }}</p>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

defineProps<{ title: string }>()
const expanded = ref(false)
const device = ref<'desktop' | 'mobile'>('desktop')
const id = useId()
const { t: localText } = useI18n({
  useScope: 'local',
  messages: {
    zh: { desktop: '桌面', mobile: '手机', hint: '预览使用当前草稿，实际显示由平台决定。' },
    en: {
      desktop: 'Desktop',
      mobile: 'Mobile',
      hint: 'Draft preview. Each platform controls the final appearance.'
    }
  }
})
</script>
