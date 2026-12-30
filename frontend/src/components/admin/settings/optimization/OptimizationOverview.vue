<template>
  <div class="space-y-6">
    <section class="card">
      <header class="opt-head flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2>{{ l('配置检查', 'Configuration checks') }}</h2>
          <p>
            {{
              l(
                '匿名读取本站首页和公开文件，检查已保存的配置。',
                'Checks saved settings using anonymous requests to this site.'
              )
            }}
          </p>
        </div>
        <button
          type="button"
          class="btn btn-secondary !px-3 !py-2 !text-xs"
          :disabled="busy"
          @click="$emit('refresh')"
        >
          <Icon name="refresh" size="sm" :class="{ 'animate-spin': busy }" />{{
            busy ? l('检查中', 'Checking') : l('重新检查', 'Check again')
          }}
        </button>
      </header>
      <div class="px-4 sm:px-6" aria-live="polite">
        <div v-if="busy" class="py-5 text-gray-500 dark:text-dark-400">
          {{ l('正在检查已发布内容…', 'Checking published content…') }}
        </div>
        <template v-else>
          <div
            v-for="row in problems"
            :key="row.label"
            class="flex items-center justify-between gap-3 border-b border-gray-100 py-4 dark:border-dark-700"
          >
            <div class="flex min-w-0 items-start gap-3">
              <Icon
                :name="row.status === 'error' ? 'xCircle' : 'exclamationTriangle'"
                size="sm"
                :class="row.status === 'error' ? 'text-red-500' : 'text-amber-500'"
                class="mt-0.5 shrink-0"
              />
              <div class="min-w-0 break-words">
                <h3 class="font-medium">{{ row.label }}</h3>
                <p class="opt-hint">{{ row.detail }}</p>
              </div>
            </div>
            <button type="button" class="opt-action" @click="$emit('jump', row.section, row.targetId ?? row.id)">
              {{ l('去设置', 'Edit') }} <Icon name="arrowRight" size="xs" />
            </button>
          </div>
          <div
            v-if="!problems.length"
            class="flex items-center gap-2 border-b border-gray-100 py-4 dark:border-dark-700"
          >
            <Icon name="checkCircle" size="sm" class="text-emerald-600" />{{
              l('本站已启用的检查均已通过。', 'All enabled checks passed on this site.')
            }}
          </div>
          <details v-if="passed.length" class="py-4">
            <summary class="cursor-pointer text-gray-500 dark:text-gray-400">
              {{ l('已通过的检查', 'Passed checks') }}
            </summary>
            <div class="mt-3 grid gap-2 md:grid-cols-2">
              <button
                v-for="row in passed"
                :key="row.label"
                type="button"
                class="flex items-center gap-2 py-1 text-left text-sm hover:underline"
                @click="$emit('jump', row.section, row.id)"
              >
                <Icon name="check" class="shrink-0 text-emerald-600" size="sm" /><span class="break-all">{{
                  row.label
                }}</span>
              </button>
            </div>
          </details>
        </template>
      </div>
    </section>
    <section class="card">
      <header class="opt-head">
        <h2>{{ l('公开文件', 'Public files') }}</h2>
        <p v-if="differentOrigin" class="break-all">
          {{ l('仅检查当前站点', 'Checked on this site only') }} · {{ currentOrigin }}<br />
          {{ l('公开域名需单独访问确认', 'Open the public site separately to verify publication') }} · {{ origin }}
        </p>
        <p>
          {{
            l('预览和下载使用最近一次检查的响应。', 'Preview and download use the last checked response.')
          }}
          <span v-if="checked">{{ l('检查时间', 'Checked') }} {{ checked }}</span>
        </p>
      </header>
      <div class="divide-y divide-gray-100 px-4 sm:px-6 dark:divide-dark-700">
        <div v-for="f in files" :key="f.name" class="flex flex-wrap items-center justify-between gap-3 py-4">
          <div class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1">
            <span class="w-28 font-mono text-[13px] font-medium">{{ f.name }}</span>
            <span class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-dark-400">
              <span
                class="h-1.5 w-1.5 rounded-full"
                :class="!f.enabled || busy ? 'bg-gray-400' : f.error ? 'bg-red-500' : 'bg-emerald-500'"
              ></span>
              {{ fileStatus(f) }}
            </span>
            <span v-if="f.content" class="text-xs tabular-nums text-gray-500 dark:text-dark-400">{{
              size(f.content)
            }}</span>
          </div>
          <div v-if="f.enabled && (f.content || differentOrigin)" class="flex max-w-full flex-wrap items-center gap-3 sm:gap-4">
            <button v-if="f.content" type="button" class="opt-action" @click="selected = f">{{ l('预览', 'Preview') }}</button>
            <button type="button" class="opt-action" @click="copyToClipboard(url(f))">
              {{ l('复制链接', 'Copy link') }}
            </button>
            <button v-if="f.content" type="button" class="opt-action" @click="download(f)">{{ l('下载', 'Download') }}</button>
            <a class="opt-action" :href="url(f)" target="_blank" rel="noopener noreferrer"
              >{{ l('访问', 'Open') }}<Icon name="externalLink" size="xs"
            /></a>
          </div>
          <button
            v-else-if="!busy || !f.enabled"
            type="button"
            class="opt-action"
            @click="editFile(f)"
          >
            {{ l('去设置', 'Edit') }}<Icon name="arrowRight" size="xs" />
          </button>
        </div>
      </div>
    </section>
    <BaseDialog :show="!!selected" :title="selected?.name || ''" width="wide" @close="selected = undefined">
      <template v-if="selected">
        <p class="mb-3 break-all text-sm text-gray-500 dark:text-dark-400">{{ currentOrigin }}/{{ selected.name }}</p>
        <pre
          class="max-h-[55vh] overflow-auto whitespace-pre-wrap break-all rounded-lg bg-gray-50 p-4 text-xs leading-6 dark:bg-dark-900"
          >{{ selected.content }}</pre
        >
      </template>
      <template #footer>
        <div v-if="selected" class="flex flex-wrap justify-end gap-3">
          <button type="button" class="btn btn-secondary" @click="copyToClipboard(selected.content || '')">
            {{ l('复制内容', 'Copy text') }}
          </button>
          <button type="button" class="btn btn-primary" @click="download(selected)">
            {{ l('下载文件', 'Download') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useClipboard } from '@/composables/useClipboard'
import { blockedReason, type Issue, type PublicFile } from './checks'
import type { Text, Section } from './config'
const props = defineProps<{
  l: Text
  issues: Issue[]
  files: PublicFile[]
  busy: boolean
  checked: string
  origin: string
  currentOrigin: string
}>()
const emit = defineEmits<{ jump: [section: Section, id: string]; refresh: [] }>()
const selected = ref<PublicFile>()
watch(() => props.files, () => { selected.value = undefined })
const differentOrigin = computed(() => !!props.origin && props.origin !== props.currentOrigin)
function fileStatus(file: PublicFile) {
  const l = props.l
  if (file.blocked) return blockedReason(file.blocked, l)
  if (!file.enabled) return l('未启用', 'Off')
  if (props.busy) return l('检查中', 'Checking')
  if (file.error) return l('异常', 'Failed')
  return differentOrigin.value ? l('本站正常', 'Local check passed') : l('已生效', 'Live')
}
function editFile(f: PublicFile) {
  if (f.blocked === 'origin') emit('jump', 'seo', 'opt-canonical')
  else emit('jump', f.section, f.blocked === 'index' ? 'opt-index' : f.id)
}
const { copyToClipboard } = useClipboard()
const problems = computed(() => [
  ...props.issues.filter((i) => i.status === 'error'),
  ...props.issues.filter((i) => i.status === 'warning')
])
const passed = computed(() => props.issues.filter((i) => i.status === 'ok'))
function url(f: PublicFile) {
  return (props.origin || props.currentOrigin) + '/' + f.name
}
function size(text: string) {
  const n = new Blob([text]).size
  return n < 1024 ? n + ' B' : (n / 1024).toFixed(1) + ' KB'
}
function download(f: PublicFile) {
  const a = document.createElement('a')
  a.href = URL.createObjectURL(
    new Blob([f.content ?? ''], { type: f.name.endsWith('.xml') ? 'application/xml' : 'text/plain' })
  )
  a.download = f.name
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 1000)
}
</script>
