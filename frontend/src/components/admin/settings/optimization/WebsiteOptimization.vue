<template>
  <div class="website-optimization min-w-0 space-y-6 text-sm text-gray-900 dark:text-white">
    <div class="card">
      <header class="px-4 pb-4 pt-5 sm:px-6">
        <div class="flex flex-wrap items-center gap-3">
          <h2 class="text-lg font-semibold">{{ l('网站优化', 'Website optimization') }}</h2>
          <span v-if="hasDraft" class="text-xs font-medium text-amber-700 dark:text-amber-400">{{
            l('有未保存的修改', 'Unsaved changes')
          }}</span>
        </div>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          {{
            l(
              '管理网站搜索展示、AI 搜索优化、社交分享与收录规则。',
              'Manage search appearance, AI content, social sharing and indexing.'
            )
          }}
        </p>
        <div
          v-if="!site.backend_mode_enabled && ['overview', 'seo', 'indexing'].includes(section) && (!draftOrigin || draftOrigin !== savedOrigin)"
          class="mt-3 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs leading-5 text-gray-600 dark:text-dark-300"
          aria-live="polite"
        >
          <span v-if="draftOrigin" class="min-w-0 break-words [overflow-wrap:anywhere]">
            {{ l('草稿域名', 'Draft origin') }} · {{ draftOrigin }}
            {{ l('保存后生效。返回优化概览查看复检结果。', 'Save to apply, then return to Overview to check the published result.') }}
          </span>
          <template v-else>
            <span class="w-full">
              {{ model.indexing.sitemap && model.indexing.index
                ? l('网站地图需要完整网址。缺少公开域名时，即使开关已打开，搜索引擎也无法从网站地图发现页面。',
                  'Sitemap entries need absolute URLs. Without a public domain, crawlers cannot discover pages through the sitemap even when it is enabled.')
                : l('缺少公开域名，无法自动生成规范网址和结构化数据。',
                  'A public domain is needed to generate canonical URLs and structured data.') }}
            </span>
            <button
              v-if="currentOrigin && !model.seo.canonical.trim() && !site.frontend_url?.trim()"
              type="button"
              class="btn btn-secondary btn-sm min-h-11 max-w-full !whitespace-normal break-all text-left"
              @click="useCurrentOrigin"
            >
              {{ l('使用当前域名', 'Use current origin') }} · {{ currentOrigin }}
            </button>
            <span>{{ l('请确认这是对外地址。后台独立部署时，请手动填写公开站点的规范域名。',
              'Confirm this is the public address. If the admin site is separate, enter the public domain manually.') }}</span>
          </template>
        </div>
        <p v-if="section === 'verification' && savedOrigin && savedOrigin !== currentOrigin"
          class="opt-hint [overflow-wrap:anywhere]">
          {{ l('仅检查当前站点的首页标签，请另行确认公开站点', 'Only the current home page was checked. Verify the public site separately') }}
          · {{ savedOrigin }}
        </p>
      </header>
      <div class="px-4 pb-4 lg:hidden">
        <Select
          v-model="section"
          :aria-label="l('网站优化栏目', 'Optimization section')"
          :searchable="false"
          :options="items"
        />
      </div>
      <nav
        class="hidden gap-5 border-t border-gray-100 px-6 lg:flex xl:gap-8 dark:border-dark-700"
        :aria-label="l('网站优化栏目', 'Optimization section')"
      >
        <button
          v-for="item in items"
          :key="item.value"
          type="button"
          :data-section="item.value"
          :aria-current="section === item.value ? 'page' : undefined"
          class="flex items-center gap-1.5 whitespace-nowrap border-b-2 py-3.5 text-[13px] font-medium transition-colors"
          :class="
            section === item.value
              ? 'border-current font-semibold text-gray-950 dark:text-white'
              : 'border-transparent text-gray-500 hover:text-gray-950 dark:text-dark-400 dark:hover:text-white'
          "
          @click="section = item.value"
        >
          <Icon :name="item.icon" size="sm" />{{ item.label }}
        </button>
      </nav>
    </div>
    <OptimizationOverview
      v-if="section === 'overview'"
      :l="l"
      :issues="issues"
      :files="files"
      :busy="busy"
      :checked="checked"
      :origin="savedOrigin"
      :current-origin="currentOrigin"
      :has-draft="hasDraft"
      @refresh="refresh"
      @jump="jump"
    />
    <SeoSettings v-else-if="section === 'seo'" v-model="model" :site="site" />
    <GeoSettings v-else-if="section === 'geo'" v-model="model" :site="site" />
    <SocialSettings v-else-if="section === 'social'" v-model="model" :site="site" />
    <IndexingSettings
      v-else-if="section === 'indexing'"
      v-model="model"
      :l="l"
      :private-plaza="!site.model_plaza_enabled || !!site.model_plaza_require_auth"
      :backend-only="!!site.backend_mode_enabled"
      :origin="draftOrigin"
      :has-draft="hasDraft"
      @jump="jump"
    />
    <SiteVerification v-else v-model="model" :l="l" :output="output" />
  </div>
</template>
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Optimization, SiteDefaults } from '@/types/optimization'
import Icon from '@/components/icons/Icon.vue'
import Select from '@/components/common/Select.vue'
import { sections, type Section } from './config'
import { inspect, filesFor, type Issue, type PublicFile } from './checks'
import { getOrigin, publicOrigin } from './contentPreview'
import OptimizationOverview from './OptimizationOverview.vue'
import SeoSettings from './SeoSettings.vue'
import GeoSettings from './GeoSettings.vue'
import SocialSettings from './SocialSettings.vue'
import IndexingSettings from './IndexingSettings.vue'
import SiteVerification from './SiteVerification.vue'
const props = defineProps<{
  site: SiteDefaults
  savedSite: SiteDefaults
  saved: Optimization
  dirty: boolean
}>()
const model = defineModel<Optimization>({ required: true })
const section = defineModel<Section>('section', { required: true })
const currentOrigin = getOrigin(window.location.origin)
const savedOrigin = computed(() => publicOrigin(props.saved, props.savedSite))
const draftOrigin = computed(() => publicOrigin(model.value, props.site))
const hasDraft = computed(() => props.dirty || (Object.keys(props.site) as (keyof SiteDefaults)[])
  .some((key) => props.site[key] !== props.savedSite[key]))
function useCurrentOrigin() {
  if (!currentOrigin || draftOrigin.value || model.value.seo.canonical.trim()) return
  model.value = { ...model.value, seo: { ...model.value.seo, canonical: currentOrigin } }
}
const { locale } = useI18n()
function l(zh: string, en: string) {
  return locale.value.startsWith('zh') ? zh : en
}
const items = computed(() => {
  const labels = [
    l('优化概览', 'Overview'),
    l('SEO 优化', 'SEO'),
    l('GEO 优化', 'GEO'),
    l('社交分享', 'Sharing'),
    l('收录管理', 'Indexing'),
    l('站点验证', 'Verification')
  ]
  const icons = ['grid', 'search', 'sparkles', 'link', 'globe', 'badge'] as const
  return sections.map((value, i) => ({ value, label: labels[i], icon: icons[i] }))
})
const files = shallowRef<PublicFile[]>([])
const issues = ref<Issue[]>([])
const output = ref<Record<string, string>>({})
const checked = ref('')
const busy = ref(false)
let active: AbortController | undefined
async function refresh() {
  active?.abort()
  const current = (active = new AbortController())
  const timeout = setTimeout(() => current.abort(), 12000)
  files.value = filesFor(props.saved, props.savedSite)
  output.value = {}
  issues.value = []
  busy.value = true
  checked.value = ''
  try {
    const result = await inspect(props.saved, props.savedSite, l, current.signal)
    if (active !== current) return
    files.value = result.files
    issues.value = result.issues
    output.value = result.output
    checked.value = new Date().toLocaleTimeString(locale.value)
  } finally {
    clearTimeout(timeout)
    if (current === active) busy.value = false
  }
}
watch(
  [() => props.saved, () => props.savedSite, locale],
  () => {
    checked.value = ''
    output.value = {}
    active?.abort()
    active = undefined
    busy.value = false
    if (['overview', 'verification'].includes(section.value)) void refresh()
  },
  { immediate: true }
)
watch(section, (s) => {
  if (!checked.value && !busy.value && ['overview', 'verification'].includes(s)) void refresh()
})
onBeforeUnmount(() => {
  active?.abort()
  active = undefined
})
async function jump(target: Section, id: string) {
  section.value = target
  await nextTick()
  const el = document.getElementById(id)
  if (!el) return
  if (el instanceof HTMLDetailsElement) el.open = true
  const details = el.closest('details')
  if (details) details.open = true
  el.scrollIntoView?.({ block: 'center' })
  const control = el.matches('input,textarea,button,[tabindex]') ? el
    : el.querySelector<HTMLElement>('input:not(:disabled),textarea:not(:disabled)') ??
      el.querySelector<HTMLElement>('button:not(:disabled),summary')
  control?.focus({ preventScroll: true })
  if (!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches)
    el.animate?.([{ opacity: 0.6 }, { opacity: 1 }], { duration: 420 })
}
</script>
<style scoped>
.website-optimization :deep(.opt-head) {
  @apply border-b border-gray-100 px-4 py-4 sm:px-6 dark:border-dark-700;
}
.website-optimization :deep(.opt-head h2) {
  @apply text-lg font-semibold text-gray-900 dark:text-white;
}
.website-optimization :deep(.opt-head p) {
  @apply mt-1 text-sm text-gray-500 dark:text-gray-400;
}
.website-optimization :deep(.opt-action) {
  @apply inline-flex shrink-0 items-center gap-1 whitespace-nowrap py-1 text-xs font-medium text-gray-600 underline-offset-4 hover:text-gray-950 hover:underline dark:text-gray-300 dark:hover:text-white;
}
.website-optimization :deep(.opt-hint) {
  @apply mt-1 text-xs leading-5 text-gray-500 dark:text-gray-400;
}
</style>
