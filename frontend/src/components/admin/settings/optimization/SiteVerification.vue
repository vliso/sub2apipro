<template>
  <section class="card">
    <header class="opt-head">
      <h2>{{ l('站点验证', 'Site verification') }}</h2>
      <p>
        {{
          l(
            '粘贴验证码或完整的 meta 标签。保存后会在首页输出标签，请回到对应平台完成所有权验证。',
            'Paste a token or meta tag. After saving, return to the provider to verify ownership.'
          )
        }}
      </p>
    </header>
    <div class="grid gap-x-8 gap-y-6 p-4 sm:p-6 lg:grid-cols-2">
      <div v-for="[key, name, link] of providers" :id="'verify-' + key" :key="key" class="min-w-0 space-y-2">
        <div class="flex items-center justify-between gap-3">
          <label class="break-all font-medium" :for="'verification-' + key">{{ name }}</label>
          <a v-if="link" class="opt-action" :href="link" target="_blank" rel="noopener noreferrer"
            >{{ l('前往平台', 'Visit') }}<Icon name="externalLink" size="xs"
          /></a>
          <button v-else type="button" class="opt-action" @click="delete codes[key]">
            {{ l('删除', 'Remove') }}
          </button>
        </div>
        <input
          :id="'verification-' + key"
          class="input"
          :value="codes[key]"
          :placeholder="key"
          autocomplete="off"
          spellcheck="false"
          @keydown.enter.prevent
          @input="onInput(key, $event)"
        />
        <div v-if="codes[key]" class="flex flex-wrap items-center justify-between gap-2 text-xs">
          <span v-if="!validCode(codes[key])" class="text-red-600 dark:text-red-400">{{
            l('请检查标签名称与验证码', 'Check the name and token')
          }}</span>
          <template v-else>
            <span class="text-gray-500 dark:text-gray-400">{{
              output[key] === codes[key] ? l('首页已输出', 'Found on home page') : l('待检查', 'Not checked')
            }}</span>
            <button type="button" class="opt-action" @click="copyToClipboard(tag(key))">
              {{ l('复制标签', 'Copy tag') }}
            </button>
          </template>
        </div>
        <code
          v-if="codes[key] && validCode(codes[key])"
          class="block break-all rounded-lg bg-gray-50 p-3 text-xs leading-5 text-gray-500 dark:bg-dark-700 dark:text-dark-300"
          >{{ tag(key) }}</code
        >
      </div>
    </div>
    <div class="space-y-3 border-t border-gray-100 p-4 dark:border-dark-700 sm:px-6">
      <label for="opt-add" class="font-medium">{{ l('其他平台', 'Other providers') }}</label>
      <div class="flex flex-wrap items-center gap-2">
        <input
          id="opt-add"
          v-model.trim="nextName"
          class="input min-w-0 flex-1"
          placeholder="example-site-verification"
          @keydown.enter.prevent="add"
        />
        <button class="btn btn-secondary" type="button" :disabled="!canAdd" @click="add">
          {{ l('添加', 'Add') }}
        </button>
      </div>
      <p class="opt-hint">
        {{
          l(
            '填写 meta 标签中的 name，名称应含 verification 或 verify。',
            'Use the meta name containing verification or verify.'
          )
        }}
      </p>
    </div>
  </section>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { validKey, validCode, verificationProviders, parseVerification, type Text } from './config'
import type { Optimization } from '@/types/optimization'
defineProps<{ l: Text; output: Record<string, string> }>()
const model = defineModel<Optimization>({ required: true })
const { copyToClipboard } = useClipboard()
const codes = computed(() => model.value.verification)
const nextName = ref('')
const providers = computed(() => [
  ...verificationProviders,
  ...Object.keys(codes.value)
    .filter((k) => !verificationProviders.some(([name]) => name === k))
    .map((k) => [k, k, ''] as const)
])
const canAdd = computed(
  () =>
    validKey(nextName.value) &&
    !providers.value.some(([key]) => key.toLowerCase() === nextName.value.toLowerCase()) &&
    providers.value.length < 32
)
function add() {
  if (!canAdd.value) return
  codes.value[nextName.value] = ''
  nextName.value = ''
}
function onInput(key: string, e: Event) {
  const el = e.target as HTMLInputElement
  el.value = parseVerification(el.value, key)
  if (!el.value && verificationProviders.some(([k]) => k === key)) delete codes.value[key]
  else codes.value[key] = el.value
}
function tag(key: string) {
  return '<meta name="' + key + '" content="' + codes.value[key] + '">'
}
</script>
