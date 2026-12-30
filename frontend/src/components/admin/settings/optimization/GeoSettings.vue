<template>
  <div class="space-y-6">
    <section class="card">
      <header class="border-b border-gray-100 px-4 py-4 dark:border-dark-700 sm:px-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white">{{ localText('brand') }}</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ localText('brandHint') }}</p>
      </header>
      <div class="grid grid-cols-1 gap-5 p-4 sm:p-6 md:grid-cols-2">
        <ContentField
          v-model="geo.name"
          :label="localText('name')"
          :placeholder="site.site_name"
          :limit="256"
          :inherited="localText('inherit')"
        />
        <OptimizationTags v-model="geo.aliases" :label="localText('aliases')" />
        <ContentField
          v-model="geo.positioning"
          :label="localText('positioning')"
          :limit="256"
          :placeholder="site.site_subtitle"
          :inherited="localText('subtitle')"
        />
        <ContentField
          v-model="geo.docs"
          :label="localText('docsUrl')"
          :placeholder="docsUrl"
          :limit="2048"
          :inherited="localText('auto')"
          url
        />
        <ContentField
          v-model="geo.intro"
          class="md:col-span-2"
          anchor="opt-intro"
          :label="localText('intro')"
          :rows="4"
          :limit="8000"
        />
        <OptimizationTags v-for="key in tagFields" :key="key" v-model="geo[key]" :label="localText(key)" />
      </div>
    </section>

    <section class="card">
      <header class="border-b border-gray-100 px-4 py-4 dark:border-dark-700 sm:px-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white">{{ localText('files') }}</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ localText('filesHint') }}</p>
      </header>
      <div class="space-y-5 p-4 sm:p-6">
        <div
          v-for="key in fileKeys"
          :id="'opt-' + key"
          :key="key"
          class="flex scroll-mt-28 items-center justify-between gap-4"
        >
          <div>
            <p class="text-sm font-medium">{{ fileNames[key] }}</p>
            <p class="mt-1 text-xs leading-5 text-gray-500 dark:text-gray-400">{{ localText(key) }}</p>
          </div>
          <Toggle v-model="geo[key]" :aria-label="fileNames[key]" />
        </div>
        <fieldset class="border-t border-gray-100 pt-4 dark:border-dark-700">
          <legend class="sr-only">{{ localText('sources') }}</legend>
          <h4 class="mb-3 text-sm font-medium">{{ localText('sources') }}</h4>
          <div class="grid gap-3 text-sm sm:grid-cols-2 lg:grid-cols-3">
            <label v-for="source in sources" :key="source" class="flex cursor-pointer items-center gap-2">
              <input v-model="geo.sources" type="checkbox" :value="source" class="accent-primary-600" />
              {{ localText(source) }}
            </label>
          </div>
          <p class="mt-3 text-xs leading-5 text-gray-500 dark:text-gray-400">{{ localText('sourceHint') }}</p>
          <p
            v-if="
              !geo.sources.includes('models') &&
              (geo.sources.includes('capabilities') || geo.sources.includes('prices'))
            "
            class="mt-1 text-xs text-amber-700 dark:text-amber-300"
          >
            {{ localText('needModels') }}
          </p>
        </fieldset>
      </div>
    </section>
    <GeoFaq
      v-model="geo.faq"
      :active="geo.sources.includes('faq') && (geo.llms || geo.full) && settings.indexing.pages['/'].ai"
    />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'
import type { Optimization, SiteDefaults } from '@/types/optimization'
import { getOrigin } from './contentPreview'
import ContentField from './ContentField.vue'
import GeoFaq from './GeoFaq.vue'
import OptimizationTags from './OptimizationTags.vue'

const settings = defineModel<Optimization>({ required: true })
const props = defineProps<{ site: SiteDefaults }>()
const geo = computed(() => settings.value.geo)
const docsUrl = computed(() => getOrigin(settings.value.seo.canonical || props.site.frontend_url) + '/docs')
const tagFields = ['services', 'strengths', 'audience'] as const
const fileKeys = ['llms', 'full'] as const
const fileNames = { llms: 'llms.txt', full: 'llms-full.txt' }
const sources = ['brand', 'docs', 'quickstart', 'models', 'capabilities', 'protocols', 'faq', 'prices']
const { t: localText } = useI18n({
  useScope: 'local',
  messages: {
    zh: {
      brand: '品牌信息',
      brandHint: '使用可公开的品牌资料，帮助读者和 AI 工具了解网站。',
      name: '品牌名称',
      inherit: '继承站点名称',
      aliases: '品牌别名',
      positioning: '品牌定位',
      docsUrl: '官方文档地址',
      auto: '自动生成',
      intro: '品牌介绍',
      subtitle: '继承站点副标题',
      services: '核心服务',
      strengths: '核心优势',
      audience: '目标用户',
      files: 'AI 可读文件',
      filesHint: '启用后可从公开网址访问。保存后在优化概览中查看文件。',
      llms: '简明介绍和重要页面索引。',
      full: '提供更详细的公开资料。',
      sources: '内容来源',
      docs: '接口文档',
      quickstart: '快速接入',
      models: '公开模型列表',
      capabilities: '模型能力',
      protocols: '支持协议',
      faq: '常见问答',
      prices: '公开模型价格',
      sourceHint:
        '仅同步匿名访客可见的资料和价格。完整文件还会列出接口路径。模型能力与协议按模型分类推断，实际支持情况以分组为准。',
      needModels: '如需同步模型能力或价格，请同时勾选「公开模型列表」。'
    },
    en: {
      brand: 'Brand information',
      brandHint: 'Use public facts to help readers and AI tools understand your site.',
      name: 'Brand name',
      inherit: 'From site name',
      aliases: 'Aliases',
      positioning: 'Brand positioning',
      docsUrl: 'Documentation URL',
      auto: 'Automatic',
      intro: 'Brand description',
      subtitle: 'From site subtitle',
      services: 'Services',
      strengths: 'Strengths',
      audience: 'Audience',
      files: 'AI-readable files',
      filesHint: 'Enabled files are public. View them in Overview after saving.',
      llms: 'Short introduction and links to key pages.',
      full: 'Detailed public information.',
      sources: 'Content sources',
      docs: 'API docs',
      quickstart: 'Quickstart',
      models: 'Public models',
      capabilities: 'Model capabilities',
      protocols: 'Supported protocols',
      faq: 'FAQ',
      prices: 'Public model prices',
      sourceHint:
        'Only publicly visible data and prices are included. The full file also lists endpoints. Model capabilities and protocols are inferred and may vary by group.',
      needModels: 'Select Public models to include model capabilities or prices.'
    }
  }
})
</script>
