<template>
  <section id="opt-faq" class="card scroll-mt-28">
    <header
      class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-4 py-4 dark:border-dark-700 sm:px-6"
    >
      <h3 class="text-lg font-semibold text-gray-900 dark:text-white">{{ localText('faq') }}</h3>
      <button type="button" class="btn btn-secondary btn-sm" :disabled="items.length >= 100" @click="add()">
        <Icon name="plus" size="sm" class="mr-1" />{{ localText('add') }}
      </button>
    </header>
    <div class="space-y-4 p-4 sm:p-6">
      <p class="text-sm text-gray-500 dark:text-gray-400">{{ localText(active ? 'enabled' : 'disabled') }}</p>
      <div class="flex flex-wrap items-center gap-2 text-xs">
        <span>{{ localText('variables') }}</span>
        <code
          v-for="name in variables"
          :key="name"
          class="rounded bg-gray-100 px-1.5 py-1 dark:bg-dark-700"
          >{{ name }}</code
        >
      </div>
      <button
        type="button"
        class="btn btn-secondary btn-sm"
        :disabled="items.length > 98 || hasExamples"
        @click="addExamples"
      >
        {{ localText('examples') }}
      </button>
      <VueDraggable v-model="items" handle=".faq-grip" :animation="150">
        <div
          v-for="(entry, i) in items"
          :key="keyFor(entry)"
          class="space-y-3 border-t border-gray-100 py-4 dark:border-dark-700"
        >
          <div class="flex flex-wrap items-center gap-2">
            <span class="faq-grip flex cursor-grab items-center gap-2 text-sm font-medium">
              <Icon name="more" size="sm" />{{ localText('question') }} {{ i + 1 }}
            </span>
            <Toggle v-model="entry.enabled" size="sm" :aria-label="localText('enable') + ' ' + (i + 1)" />
            <button
              type="button"
              class="btn btn-secondary btn-sm ml-auto"
              :disabled="i === 0"
              :aria-label="localText('up')"
              @click="move(i, -1)"
            >
              <Icon name="arrowUp" size="sm" />
            </button>
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              :disabled="i === items.length - 1"
              :aria-label="localText('down')"
              @click="move(i, 1)"
            >
              <Icon name="arrowDown" size="sm" />
            </button>
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              :aria-label="localText('delete')"
              @click="items.splice(i, 1)"
            >
              <Icon name="trash" size="sm" />
            </button>
          </div>
          <input
            v-model="entry.question"
            class="input"
            maxlength="256"
            :placeholder="localText('question')"
            :aria-invalid="!entry.question.trim()"
            :aria-label="localText('question') + ' ' + (i + 1)"
            @keydown.enter.prevent
          />
          <textarea
            v-model="entry.answer"
            class="input"
            maxlength="4000"
            :rows="3"
            :placeholder="localText('answer')"
            :aria-invalid="!entry.answer.trim()"
            :aria-label="localText('answer') + ' ' + (i + 1)"
          />
          <p
            v-if="!entry.question.trim() || !entry.answer.trim()"
            class="text-xs text-amber-700 dark:text-amber-300"
          >
            {{ localText('required') }}
          </p>
        </div>
      </VueDraggable>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { VueDraggable } from 'vue-draggable-plus'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import Toggle from '@/components/common/Toggle.vue'
import type { Optimization } from '@/types/optimization'

defineProps<{ active: boolean }>()
const items = defineModel<Optimization['geo']['faq']>({ required: true })
const variables = [
  '{site_name}',
  '{site_url}',
  '{api_base_url}',
  '{docs_url}',
  '{pricing_url}',
  '{model_count}'
]
const { t: localText } = useI18n({
  useScope: 'local',
  messages: {
    zh: {
      faq: '常见问答',
      add: '添加问答',
      variables: '可用变量',
      enabled: '已启用的问答可出现在公开 AI 文件中。拖动左侧手柄或使用箭头调整次序。',
      disabled: '问答暂未同步。请检查 AI 文件、常见问答来源和首页 AI 收录设置。',
      enable: '启用问答',
      up: '上移',
      down: '下移',
      delete: '删除',
      question: '问题',
      answer: '回答',
      required: '请补全问题和回答，或删除这条问答。',
      examples: '添加两条预设问答',
      docs: '如何接入 API？',
      docsAnswer: '请查阅 {site} 的接口文档：{url}',
      price: '在哪里查看模型价格？',
      priceAnswer: '请访问模型广场：{url}'
    },
    en: {
      faq: 'Frequently asked questions',
      add: 'Add FAQ',
      variables: 'Variables',
      enabled: 'Enabled answers may appear in public AI files. Use the drag handle or arrows to reorder.',
      disabled: 'Check the AI file, FAQ source and home page AI settings to publish FAQs.',
      enable: 'Enable FAQ',
      up: 'Move up',
      down: 'Move down',
      delete: 'Delete',
      question: 'Question',
      answer: 'Answer',
      required: 'Complete both fields or remove this entry.',
      examples: 'Add two example questions',
      docs: 'How do I use the API?',
      docsAnswer: 'See the {site} API docs at {url}',
      price: 'Where can I find pricing?',
      priceAnswer: 'Visit the model plaza at {url}'
    }
  }
})

const ids = new WeakMap<object, number>()
let nextId = 0
function keyFor(item: object) {
  if (!ids.has(item)) ids.set(item, ++nextId)
  return ids.get(item)!
}
function add(question = '', answer = '') {
  items.value.push({ question, answer, enabled: true })
}
const hasExamples = computed(() =>
  items.value.some((x) => x.question === localText('docs') || x.question === localText('price'))
)
function addExamples() {
  add(localText('docs'), localText('docsAnswer', { site: '{site_name}', url: '{docs_url}' }))
  add(localText('price'), localText('priceAnswer', { url: '{pricing_url}' }))
}
function move(index: number, step: number) {
  const [item] = items.value.splice(index, 1)
  items.value.splice(index + step, 0, item)
}
</script>
