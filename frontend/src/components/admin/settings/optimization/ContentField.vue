<template>
  <div :id="anchor" class="min-w-0 scroll-mt-28">
    <div class="mb-2 flex flex-wrap items-baseline justify-between gap-x-2 gap-y-1 text-xs">
      <label :for="id" class="text-sm font-medium text-gray-700 dark:text-gray-300">{{ label }}</label>
      <button
        v-if="model && inherited !== undefined"
        type="button"
        class="text-gray-500 underline-offset-2 hover:underline dark:text-gray-400"
        :aria-label="label + ' · ' + localText('reset')"
        @click="model = ''"
      >
        {{ localText('reset') }}
      </button>
      <span v-else-if="inherited" class="text-gray-500 dark:text-gray-400">{{ inherited }}</span>
    </div>
    <textarea
      v-if="rows"
      :id="id"
      v-model="model"
      class="input resize-y"
      :rows="rows"
      :maxlength="limit"
      :placeholder="placeholder"
      :aria-describedby="hint ? id + '-hint' : undefined"
    />
    <input
      v-else
      :id="id"
      v-model="model"
      type="text"
      :inputmode="url ? 'url' : 'text'"
      class="input"
      :maxlength="limit"
      :placeholder="placeholder"
      :aria-describedby="hint ? id + '-hint' : undefined"
      :aria-invalid="invalid"
      @keydown.enter.prevent
    />
    <p v-if="invalid" class="mt-1 text-xs text-red-600 dark:text-red-400">
      {{ localText(anchor === 'opt-canonical' ? 'origin' : 'url') }}
    </p>
    <div
      v-if="hint || guide"
      class="mt-1.5 flex items-baseline justify-between gap-2 text-xs leading-5 text-gray-500 dark:text-gray-400"
    >
      <span :id="id + '-hint'" class="min-w-0 break-words">{{ hint }}</span>
      <span
        v-if="guide"
        class="shrink-0 tabular-nums"
        :class="{ 'text-amber-700 dark:text-amber-300': count > guide }"
      >
        {{ count }} / {{ guide }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { validURL } from './config'

const props = defineProps<{
  anchor?: string
  label: string
  limit: number
  guide?: number
  url?: boolean
  rows?: number
  inherited?: string
  hint?: string
  placeholder?: string
}>()
const model = defineModel<string>({ required: true })
const id = useId()
const count = computed(() => Array.from(model.value.trim() || props.placeholder || '').length)
const invalid = computed(
  () => !!props.url && !!model.value && !validURL(model.value, props.anchor === 'opt-canonical')
)
const { t: localText } = useI18n({
  useScope: 'local',
  messages: {
    zh: {
      reset: '恢复默认',
      url: '请填写完整的 HTTP 或 HTTPS 地址。',
      origin: '请仅填写协议、域名和可选端口。'
    },
    en: {
      reset: 'Reset',
      url: 'Enter a complete HTTP or HTTPS URL.',
      origin: 'Use a scheme, hostname and optional port only.'
    }
  }
})
</script>
