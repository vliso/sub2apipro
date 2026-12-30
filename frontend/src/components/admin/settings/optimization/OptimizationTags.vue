<template>
  <div class="min-w-0">
    <label :for="id" class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-300">{{
      label
    }}</label>
    <div
      class="input flex h-auto min-h-10 flex-wrap items-center gap-1.5 py-1.5 focus-within:ring-1 focus-within:ring-gray-400"
    >
      <span
        v-for="(tag, i) in tags"
        :key="tag + i"
        class="flex max-w-full items-center gap-1 rounded-md bg-gray-100 px-2 py-1 text-xs dark:bg-dark-700"
      >
        <span class="[overflow-wrap:anywhere]">{{ tag }}</span>
        <button
          type="button"
          :aria-label="localText('remove', { tag })"
          class="shrink-0 rounded p-0.5 hover:text-red-500"
          @click="remove(i)"
        >
          <Icon name="x" size="xs" />
        </button>
      </span>
      <input
        :id="id"
        v-model="pending"
        type="text"
        :placeholder="tags.length ? localText('add') : localText('hint')"
        :aria-invalid="!!error"
        :disabled="tags.length >= 50 && !pending"
        class="min-w-0 flex-1 basis-32 bg-transparent py-1 text-sm outline-none"
        @keydown="keydown"
        @blur="commit"
        @input="error = ''"
      />
    </div>
    <p v-if="error" role="alert" class="mt-1 text-xs text-red-600 dark:text-red-400">{{ error }}</p>
  </div>
</template>

<script setup lang="ts">
import { ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

defineProps<{ label: string }>()
const tags = defineModel<string[]>({ required: true })
const pending = ref('')
const id = useId()
const error = ref('')
const { t: localText } = useI18n({
  useScope: 'local',
  messages: {
    zh: {
      remove: '移除 {tag}',
      add: '添加',
      hint: '用逗号或回车分隔',
      limit: '每项最多 100 字，最多 50 项。超出部分尚未添加。'
    },
    en: {
      remove: 'Remove {tag}',
      add: 'Add',
      hint: 'Separate with commas or Enter',
      limit: 'Up to 50 entries, 100 characters each. Extra entries have not been added.'
    }
  }
})

function remove(index: number) {
  tags.value = tags.value.filter((_, i) => i !== index)
}
function commit() {
  const next = new Set(tags.value)
  const rejected: string[] = []
  for (const value of pending.value.split(/[,，\n]/).map((v) => v.trim())) {
    if (!value || next.has(value)) continue
    if (Array.from(value).length > 100 || next.size >= 50) rejected.push(value)
    else next.add(value)
  }
  if (next.size !== tags.value.length) tags.value = [...next]
  pending.value = rejected.join(', ')
  error.value = rejected.length ? localText('limit') : ''
}
function keydown(event: KeyboardEvent) {
  if (event.isComposing || !['Enter', ',', '，'].includes(event.key)) return
  event.preventDefault()
  commit()
}
</script>
