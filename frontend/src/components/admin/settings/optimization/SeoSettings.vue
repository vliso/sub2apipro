<template>
  <div class="space-y-6">
    <section class="card">
      <header class="border-b border-gray-100 px-4 py-4 dark:border-dark-700 sm:px-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white">{{ localText('base') }}</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ localText('baseHint') }}</p>
      </header>
      <div class="grid min-w-0 gap-6 p-4 sm:p-6 lg:grid-cols-2">
        <div class="min-w-0 space-y-5">
          <ContentField
            v-model="seo.title"
            anchor="opt-title"
            :label="localText('home')"
            :limit="256"
            :guide="60"
            :placeholder="home.inheritedHomeTitle"
            :inherited="localText('site')"
          />
          <ContentField
            v-model="seo.description"
            anchor="opt-description"
            :label="localText('desc')"
            :limit="2000"
            :guide="160"
            :rows="3"
            :placeholder="site.site_subtitle"
            :inherited="localText('subtitle')"
          />
          <OptimizationTags v-model="seo.keywords" :label="localText('keywords')" />
          <ContentField
            v-model="seo.canonical"
            anchor="opt-canonical"
            :label="localText('domain')"
            :limit="2048"
              :placeholder="getOrigin(site.frontend_url || site.optimization_fallback_origin || '') || 'https://example.com'"
            :hint="localText('urlHint')"
            :inherited="localText('frontend')"
            url
          />
          <ContentField
            v-model="seo.template"
            :label="localText('template')"
            :limit="256"
            placeholder="{page} - {site}"
            :hint="localText('templateHint', { page: '{page}', site: '{site}' })"
          />
          <p class="!mt-1.5 break-words text-xs text-gray-500 dark:text-gray-400">
            {{ localText('example') }} · {{ preview('/pricing').defaultTitle }}
          </p>
        </div>
        <SeoPreview :page="home" :indexed="isIndexed('/')" />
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
            v-model="seo.pages[path].title"
            :limit="256"
            :guide="60"
            :label="localText('title')"
            :placeholder="preview(path).defaultTitle"
            :inherited="localText('auto')"
          />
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
const isIndexed = (path: PagePath) =>
  !props.site.backend_mode_enabled &&
  (path !== '/pricing' || (!!props.site.model_plaza_enabled && !props.site.model_plaza_require_auth)) &&
  settings.value.indexing.index && settings.value.indexing.pages[path].index
const customized = (path: PagePath) => Object.values(seo.value.pages[path]).some((v) => v.trim() !== '')
const { t: localText } = useI18n({
  useScope: 'local',
  messages: {
    zh: {
      base: '基础 SEO',
      baseHint: '留空使用站点默认信息。标题和描述旁的数字是建议长度，超出后仍可保存。',
      home: '首页标题',
      title: '页面标题',
      desc: '页面描述',
      site: '继承站点名称和副标题',
      subtitle: '继承站点副标题',
      keywords: '网站关键词（可选）',
      domain: '规范域名',
      frontend: '继承前端地址',
      urlHint: '填写协议和域名，不加路径。网站地图和公开链接将使用此地址。',
      template: '页面标题模板',
      templateHint: '{page} 表示页面名称，{site} 表示站点名称。模板用于首页以外的公开页面。',
      example: '示例',
      pages: '页面独立 SEO',
      override: '单页设置优先于上方默认值。自定义标题按原文展示。收录策略请在「收录管理」修改。',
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
        'Leave fields empty to inherit site defaults. Title and description counts are guidelines only.',
      home: 'Home title',
      title: 'Page title',
      desc: 'Description',
      site: 'From site name and subtitle',
      subtitle: 'From site subtitle',
      keywords: 'Keywords (optional)',
      domain: 'Canonical domain',
      frontend: 'From frontend URL',
      urlHint: 'Use a scheme and domain without a path. This address powers the sitemap and public links.',
      template: 'Page title template',
      templateHint:
        '{page} is the page name and {site} is the site name. Applies to public pages other than the home page.',
      example: 'Example',
      pages: 'Page SEO',
      override:
        'Page overrides take precedence. Custom titles appear as written. Manage page visibility under Indexing.',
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
