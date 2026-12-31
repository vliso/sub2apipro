<template>
  <div class="space-y-6">
    <section class="card">
      <header class="border-b border-gray-100 px-4 py-4 dark:border-dark-700 sm:px-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white">{{ localText('base') }}</h3>
        <p id="opt-home-title" tabindex="-1" class="mt-1 scroll-mt-28 text-sm text-gray-500 dark:text-gray-400">
          {{ localText('baseHint') }}
        </p>
      </header>
      <div class="grid min-w-0 gap-6 p-4 sm:p-6 lg:grid-cols-2">
        <div class="min-w-0 space-y-5">
          <ContentField
            v-model="seo.description"
            anchor="opt-description"
            :label="localText('desc')"
            :limit="2000"
            :guide="160"
            :rows="3"
            :placeholder="site.site_subtitle?.trim()"
            :inherited="localText('subtitle')"
          />
          <OptimizationTags v-model="seo.keywords" :label="localText('keywords')" />
          <ContentField
            v-model="seo.canonical"
            anchor="opt-canonical"
            :label="localText('domain')"
            :limit="2048"
            :placeholder="inheritedOrigin || 'https://example.com'"
            :hint="localText('urlHint')"
            :inherited="inheritedOrigin ? localText(site.frontend_url?.trim() ? 'frontend' : 'server') : ''"
            url
          />
          <ContentField
            v-model="seo.template"
            anchor="opt-template"
            :label="localText('template')"
            :limit="256"
            placeholder="{page} - {site}"
            :hint="localText('templateHint', { page: '{page}', site: '{site}' })"
          />
          <p class="!mt-1.5 break-words text-xs text-gray-500 dark:text-gray-400">
            {{ localText('example') }} · {{ preview('/pricing').title }}
          </p>
        </div>
        <SeoPreview :page="home" :indexed="isIndexed('/')" />
      </div>
    </section>

    <PageOverrides
      id="opt-page-overrides"
      :title="localText('pages')"
      :hint="localText('override')"
      :paths="publicPaths"
      :customized="customized"
    >
      <template #default="{ path }">
        <div class="min-w-0 space-y-4">
          <ContentField
            v-model="seo.pages[path].description"
            :limit="2000"
            :guide="160"
            :rows="3"
            :label="localText('desc')"
            :placeholder="preview(path).defaultDescription"
            :inherited="localText('auto')"
          />
          <ContentField
            v-model="seo.pages[path].canonical"
            :limit="2048"
            :label="localText('canonical')"
            :placeholder="preview(path).defaultCanonical"
            :inherited="localText('auto')"
            url
          />
        </div>
        <SeoPreview :page="preview(path)" :indexed="isIndexed(path)" />
      </template>
    </PageOverrides>

    <details id="opt-schema" class="card">
      <summary class="cursor-pointer px-4 py-4 text-base font-medium sm:px-6">
        {{ localText('advanced') }}
      </summary>
      <div class="space-y-5 border-t border-gray-100 p-4 dark:border-dark-700 sm:p-6">
        <ContentField v-model="seo.author" :label="localText('author')" :limit="256" />
        <fieldset>
          <legend class="mb-3 text-sm font-medium">{{ localText('schema') }}</legend>
          <div class="grid gap-3 md:grid-cols-3">
            <label
              v-for="kind in schemaTypes"
              :key="kind"
              class="flex cursor-pointer items-start gap-2 text-sm"
            >
              <input v-model="seo.schema" type="checkbox" :value="kind" class="mt-1 accent-primary-600" />
              <span
                >{{ kind
                }}<span class="mt-1 block text-xs text-gray-500 dark:text-gray-400">{{
                  localText(kind)
                }}</span></span
              >
            </label>
          </div>
        </fieldset>
      </div>
    </details>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { publicPaths, type Optimization, type PagePath, type SiteDefaults } from '@/types/optimization'
import ContentField from './ContentField.vue'
import OptimizationTags from './OptimizationTags.vue'
import PageOverrides from './PageOverrides.vue'
import SeoPreview from './SeoPreview.vue'
import { contentPreview, getOrigin } from './contentPreview'

const settings = defineModel<Optimization>({ required: true })
const props = defineProps<{ site: SiteDefaults }>()
const seo = computed(() => settings.value.seo)
const schemaTypes = ['WebSite', 'Organization', 'BreadcrumbList']
const preview = (path: PagePath) => contentPreview(settings.value, props.site, path)
const home = computed(() => preview('/'))
const inheritedOrigin = computed(() =>
  getOrigin(props.site.frontend_url?.trim() || props.site.optimization_fallback_origin || '')
)
const isIndexed = (path: PagePath) =>
  !props.site.backend_mode_enabled &&
  (path !== '/pricing' || (!!props.site.model_plaza_enabled && !props.site.model_plaza_require_auth)) &&
  settings.value.indexing.index && settings.value.indexing.pages[path].index
const customized = (path: PagePath) => {
  const { description, canonical } = seo.value.pages[path]
  return !!(description.trim() || canonical.trim())
}
const { t: localText } = useI18n({
  useScope: 'local',
  messages: {
    zh: {
      base: '基础 SEO',
      baseHint: '首页标题由「通用设置」中的站点名称和副标题自动生成。副标题留空时只显示站点名称。',
      desc: '页面描述',
      subtitle: '继承站点副标题',
      keywords: '网站关键词（可选）',
      domain: '规范域名',
      frontend: '继承前端地址',
      server: '继承服务端配置',
      urlHint: '填写协议和域名，不加路径。网站地图和公开链接将使用此地址。',
      template: '页面标题模板',
      templateHint: '{page} 表示页面名称，{site} 表示站点名称。模板用于首页以外的公开页面。',
      example: '示例',
      pages: '页面独立 SEO',
      override: '可单独设置各页的描述和规范网址，留空时沿用默认值。收录策略请在「收录管理」修改。',
      canonical: '规范网址',
      auto: '自动生成',
      advanced: '作者与结构化数据',
      author: '网站作者（可选）',
      schema: '允许输出的 JSON-LD 类型',
      WebSite: '网站名称和地址',
      Organization: '品牌与组织信息',
      BreadcrumbList: '页面所在层级'
    },
    en: {
      base: 'SEO defaults',
      baseHint:
        'The home page title uses the site name and subtitle from General. Leave the subtitle blank to show only the site name.',
      desc: 'Description',
      subtitle: 'From site subtitle',
      keywords: 'Keywords (optional)',
      domain: 'Canonical domain',
      frontend: 'From frontend URL',
      server: 'From server settings',
      urlHint: 'Use a scheme and domain without a path. This address powers the sitemap and public links.',
      template: 'Page title template',
      templateHint:
        '{page} is the page name and {site} is the site name. Applies to public pages other than the home page.',
      example: 'Example',
      pages: 'Page SEO',
      override:
        'Set a description and canonical URL for each page, or leave them blank to use the defaults. Manage visibility under Indexing.',
      canonical: 'Canonical URL',
      auto: 'Automatic',
      advanced: 'Author and structured data',
      author: 'Site author (optional)',
      schema: 'Allowed JSON-LD types',
      WebSite: 'Site name and URL',
      Organization: 'Brand and organization',
      BreadcrumbList: 'Page hierarchy'
    }
  }
})
</script>
