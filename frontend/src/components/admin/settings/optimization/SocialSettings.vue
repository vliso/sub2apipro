<template>
  <div class="space-y-6">
    <section class="card">
      <header class="border-b border-gray-100 px-4 py-4 dark:border-dark-700 sm:px-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white">{{ localText('base') }}</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ localText('hint') }}</p>
      </header>
      <div class="grid min-w-0 gap-6 p-4 sm:p-6 lg:grid-cols-2">
        <div class="min-w-0 space-y-5">
          <ContentField
            v-model="social.title"
            :limit="256"
            :label="localText('title')"
            :placeholder="home.title"
            :inherited="localText('seo')"
          />
          <ContentField
            v-model="social.description"
            :limit="2000"
            :rows="3"
            :label="localText('desc')"
            :placeholder="home.description"
            :inherited="localText('seo')"
          />
          <ShareImage
            id="opt-image"
            v-model="social.image"
            class="scroll-mt-28"
            placeholder="https://example.com/cover.png"
            inherited=""
          />
          <div class="space-y-4 border-t border-gray-100 pt-4 text-sm dark:border-dark-700">
            <div class="flex items-center justify-between gap-2">
              <span>Open Graph</span>
              <Toggle v-model="social.og" aria-label="Open Graph" />
            </div>
            <div class="flex items-center justify-between gap-2">
              <span>X / Twitter Card</span>
              <Toggle v-model="social.twitter" aria-label="X / Twitter Card" />
            </div>
            <label v-if="social.twitter" class="block">
              {{ localText('card') }}
              <select v-model="social.card" class="input mt-2">
                <option value="summary_large_image">{{ localText('large') }}</option>
                <option value="summary">{{ localText('small') }}</option>
              </select>
            </label>
          </div>
        </div>
        <SocialPreview :page="home" :small="small" :enabled="social.twitter || social.og" />
      </div>
    </section>
    <PageOverrides
      :title="localText('pages')"
      :hint="localText('override')"
      :paths="publicPaths"
      :customized="customized"
    >
      <template #default="{ path }">
        <div class="min-w-0 space-y-4">
          <ContentField
            v-model="social.pages[path].title"
            :limit="256"
            :label="localText('title')"
            :placeholder="preview(path).shareTitle"
            :inherited="social.title ? localText('auto') : localText('seo')"
          />
          <ContentField
            v-model="social.pages[path].description"
            :limit="2000"
            :rows="3"
            :label="localText('desc')"
            :placeholder="preview(path).shareDescription"
            :inherited="social.description ? localText('auto') : localText('seo')"
          />
          <ShareImage
            v-model="social.pages[path].image"
            :inherited="social.image ? localText('auto') : ''"
            :placeholder="social.image.startsWith('data:') ? localText('auto') : social.image"
          />
        </div>
        <SocialPreview :page="preview(path)" :small="small" :enabled="social.twitter || social.og" />
      </template>
    </PageOverrides>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'
import { publicPaths, type Optimization, type PagePath, type SiteDefaults } from '@/types/optimization'
import { contentPreview } from './contentPreview'
import ContentField from './ContentField.vue'
import PageOverrides from './PageOverrides.vue'
import ShareImage from './ShareImage.vue'
import SocialPreview from './SocialPreview.vue'

const settings = defineModel<Optimization>({ required: true })
const props = defineProps<{ site: SiteDefaults }>()
const social = computed(() => settings.value.social)
const preview = (path: PagePath) => contentPreview(settings.value, props.site, path)
const home = computed(() => preview('/'))
const small = computed(() => social.value.twitter && social.value.card === 'summary')
const customized = (path: PagePath) => {
  const { title, description, image } = social.value.pages[path]
  return !!(title.trim() || description.trim() || image.trim())
}
const { t: localText } = useI18n({
  useScope: 'local',
  messages: {
    zh: {
      base: '默认分享设置',
      hint: '留空时，各页面沿用自己的 SEO 标题和描述。预览以首页为例。',
      title: '分享标题',
      desc: '分享描述',
      seo: '继承页面 SEO',
      card: 'X 卡片样式',
      large: '大图卡片',
      small: '摘要卡片',
      pages: '页面独立分享',
      override: '单页分享设置优先于默认分享设置，清空即可恢复继承。',
      auto: '继承默认分享'
    },
    en: {
      base: 'Social defaults',
      hint: 'Leave blank to use each page’s SEO title and description. The preview shows the home page.',
      title: 'Share title',
      desc: 'Share description',
      seo: 'From page SEO',
      card: 'X card style',
      large: 'Large image',
      small: 'Summary',
      pages: 'Page sharing',
      override: 'Page settings take priority. Clear a field to restore inheritance.',
      auto: 'From social defaults'
    }
  }
})
</script>
