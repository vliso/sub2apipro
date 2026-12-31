<template>
  <div class="space-y-6">
    <section class="card">
      <header class="opt-head">
        <h2>{{ l('全局收录策略', 'Indexing policy') }}</h2>
        <p>
          {{
            l(
              '索引指令随页面输出。爬虫访问规则通过 robots.txt 发布，是否遵守由访问方决定。',
              'Indexing directives travel with the page. Crawlers choose whether to respect robots.txt.'
            )
          }}
        </p>
      </header>
      <div class="divide-y divide-gray-100 px-6 dark:divide-dark-700">
        <div
          v-for="item in switches"
          :id="'opt-' + item.key"
          :key="item.key"
          class="flex items-center justify-between gap-4 py-4"
        >
          <div class="min-w-0">
            <h3 class="font-medium">{{ item.name }}</h3>
            <p class="opt-hint">{{ item.hint }}</p>
            <p v-if="item.key === 'sitemap' && rules.sitemap" class="opt-hint [overflow-wrap:anywhere]" aria-live="polite">
              {{ sitemapStatus }}
              <button
                v-if="!backendOnly && rules.index && !origin"
                type="button"
                class="opt-action min-h-11"
                @click="$emit('jump', 'seo', 'opt-canonical')"
              >
                {{ l('填写规范域名', 'Set canonical domain') }}
              </button>
            </p>
          </div>
          <Toggle
            v-model="rules[item.key]"
            :aria-label="item.name"
            :disabled="!rules.robots && (item.key === 'search' || item.key === 'training')"
          />
        </div>
      </div>
    </section>
    <section id="opt-pages" class="card">
      <header class="opt-head">
        <h2>{{ l('页面收录规则', 'Page visibility') }}</h2>
        <p>
          {{
            l(
              '仅对已公开的页面生效。登录、用户控制台、管理后台和支付回调始终排除。',
              'Only public pages qualify. Authentication, dashboards, administration and payment callbacks are excluded.'
            )
          }}
        </p>
      </header>
      <div class="divide-y divide-gray-100 px-6 dark:divide-dark-700">
        <div
          class="hidden grid-cols-[2fr_repeat(4,1fr)] py-3 text-center text-xs text-gray-500 dark:text-dark-400 sm:grid"
        >
          <span class="text-left">{{ l('页面', 'Page') }}</span
          ><span v-for="f in flags" :key="f.key">{{ f.label }}</span>
        </div>
        <div
          v-for="path in publicPaths"
          :key="path"
          class="grid grid-cols-2 items-center gap-y-3 py-4 sm:grid-cols-[2fr_repeat(4,1fr)]"
        >
          <span class="col-span-2 flex flex-wrap items-center gap-x-2 sm:col-span-1"
            >{{ labels[path] }}<span class="text-xs text-gray-500 dark:text-dark-400">{{ path }}</span></span
          >
          <div v-for="flag in flags" :key="flag.key" class="flex items-center gap-2 sm:justify-center">
            <Toggle
              :model-value="!locked(path, flag.key) && rules.pages[path][flag.key]"
              size="sm"
              :aria-label="labels[path] + ' · ' + flag.label"
              :disabled="locked(path, flag.key)"
              @update:model-value="rules.pages[path][flag.key] = $event"
            />
            <span class="text-xs sm:hidden">{{ flag.label }}</span>
          </div>
        </div>
      </div>
    </section>
    <section id="opt-bots" class="card">
      <header class="opt-head">
        <h2>{{ l('爬虫访问规则', 'Crawler access') }}</h2>
        <p>
          {{
            rules.robots
              ? l(
                  '单独设置优先于全局规则。禁止抓取可能导致爬虫无法读取页面的 noindex 指令。',
                  'Overrides take priority. Blocking a crawler may prevent it from reading noindex.'
                )
              : l('开启 robots.txt 后才会发布以下规则。', 'Enable robots.txt to publish these rules.')
          }}
        </p>
      </header>
      <details
        v-for="group in groups"
        :key="group.label"
        class="border-b border-gray-100 last:border-0 dark:border-dark-700"
      >
        <summary class="cursor-pointer px-6 py-4 font-medium">{{ group.label }}</summary>
        <div class="grid gap-x-8 px-6 pb-4 lg:grid-cols-2">
          <div
            v-for="ua in group.agents"
            :key="ua"
            class="flex flex-wrap items-center justify-between gap-2 py-2"
          >
            <span class="break-all">{{ ua }}</span>
            <div class="w-44 max-w-full">
              <Select
                :aria-label="ua"
                :disabled="!rules.robots"
                :model-value="rules.bots[ua] || 'inherit'"
                :options="options(group.allow)"
                @update:model-value="setAgent(ua, $event)"
              />
            </div>
          </div>
        </div>
      </details>
      <p class="px-6 py-4 text-xs leading-5 text-gray-500 dark:text-dark-400">
        {{
          l(
            'Google-Extended 控制扩展 AI 用途。ChatGPT-User、Claude-User 和 Perplexity-User 代表用户主动访问，单独遵循各平台规则。',
            'Google-Extended controls additional AI uses. ChatGPT-User, Claude-User and Perplexity-User represent user requests subject to platform rules.'
          )
        }}
      </p>
    </section>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import Toggle from '@/components/common/Toggle.vue'
import Select from '@/components/common/Select.vue'
import { publicPaths, type Optimization, type PagePath } from '@/types/optimization'
import { pageLabels } from './contentPreview'
import type { Text, Section } from './config'
const props = defineProps<{ l: Text; privatePlaza: boolean; backendOnly: boolean; origin: string; hasDraft: boolean }>()
defineEmits<{ jump: [section: Section, id: string] }>()
const model = defineModel<Optimization>({ required: true })
const rules = computed(() => model.value.indexing)
const sitemapStatus = computed(() => {
  if (props.backendOnly) return props.l('仅后台模式下不发布网站地图。', 'Backend-only mode prevents sitemap publication.')
  if (!rules.value.index) return props.l('请先允许公开页面被索引。', 'Enable public page indexing first.')
  if (!props.origin) return props.l('已开启，缺少公开域名，无法发布。', 'Enabled, but publication requires a public domain.')
  const label = props.hasDraft
    ? props.l('保存后的网站地图地址', 'Sitemap address after saving')
    : props.l('已配置的网站地图地址', 'Configured sitemap address')
  return label + ' · ' + props.origin + '/sitemap.xml'
})
const labels = computed(() => pageLabels[props.l('zh', 'en') as 'zh' | 'en'])
const switches = computed(() => {
  const l = props.l
  return [
    {
      key: 'index',
      name: l('允许公开页面被索引', 'Index public pages'),
      hint: l(
        '关闭后向公开页面添加 noindex，已收录内容不会立即消失。',
        'When off, public pages request noindex. Removal is not immediate.'
      )
    },
    {
      key: 'search',
      name: l('允许 AI 搜索抓取', 'Allow AI search crawlers'),
      hint: l('适用于 AI 搜索服务的自动抓取。', 'Applies to automated retrieval for AI search.')
    },
    {
      key: 'training',
      name: l('允许模型训练抓取', 'Allow training crawlers'),
      hint: l('适用于声明训练用途的爬虫。', 'Applies to identified model training crawlers.')
    },
    {
      key: 'robots',
      name: l('生成 robots.txt', 'Publish robots.txt'),
      hint: l(
        '关闭后将停止发布所有爬虫访问规则。',
        'Turning this off stops publication of all crawler rules.'
      )
    },
    {
      key: 'sitemap',
      name: l('生成 sitemap.xml', 'Publish sitemap.xml'),
      hint: l(
        '仅列出允许索引且已加入网站地图的公开网址。',
        'Lists only indexable public pages selected below.'
      )
    }
  ] as const
})
const flags = computed(
  () =>
    [
      { key: 'index', label: props.l('允许索引', 'Index') },
      { key: 'follow', label: props.l('跟随链接', 'Follow') },
      { key: 'sitemap', label: props.l('网站地图', 'Sitemap') },
      { key: 'ai', label: props.l('AI 文件', 'AI files') }
    ] as const
)
function locked(path: PagePath, key: string) {
  const r = rules.value
  if (props.backendOnly || (path === '/pricing' && props.privatePlaza)) return true
  return (
    (key === 'index' && !r.index) ||
    (key === 'sitemap' && (!r.index || !r.sitemap || !r.pages[path].index)) ||
    (key === 'ai' && !model.value.geo.full && !model.value.geo.llms)
  )
}
const groups = computed(() => [
  {
    label: props.l('搜索引擎', 'Search engines'),
    allow: true,
    agents: ['Googlebot', 'Baiduspider', 'Bingbot', 'Sogou Spider', '360Spider', 'YandexBot']
  },
  {
    label: props.l('AI 搜索', 'AI search'),
    allow: rules.value.search,
    agents: ['OAI-SearchBot', 'Claude-SearchBot', 'PerplexityBot']
  },
  {
    label: props.l('模型训练与扩展用途', 'Training and extended uses'),
    allow: rules.value.training,
    agents: ['GPTBot', 'ClaudeBot', 'Google-Extended']
  }
])
function options(allow: boolean) {
  const yes = props.l('允许', 'Allow'),
    no = props.l('禁止', 'Block')
  return [
    { value: 'inherit', label: props.l('继承', 'Inherit') + ' · ' + (allow ? yes : no) },
    { value: 'allow', label: yes },
    { value: 'deny', label: no }
  ]
}
function setAgent(ua: string, value: unknown) {
  if (value === 'allow' || value === 'deny') rules.value.bots[ua] = value
  else delete rules.value.bots[ua]
}
</script>
