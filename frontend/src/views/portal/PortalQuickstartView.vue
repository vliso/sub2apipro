<template>
  <PortalLayout>
    <!-- Header -->
    <section class="border-b border-gray-200/75 px-4 py-8 dark:border-dark-800/80 sm:px-8 lg:px-10">
      <div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <h1 class="text-2xl font-semibold tracking-tight text-gray-900 dark:text-white sm:text-3xl">
            {{ t('portal.quickstartPage.title') }}
          </h1>
          <p class="mt-1.5 text-xs text-gray-500 dark:text-dark-400 sm:text-sm">
            {{ t('portal.quickstartPage.subtitle') }}
          </p>
        </div>

        <button
          type="button"
          class="inline-flex h-9 shrink-0 items-center gap-1.5 self-start rounded-full bg-[#09090b] px-4 text-xs font-medium text-white transition-colors hover:bg-[#27272a] dark:bg-[#fafafa] dark:text-[#09090b] dark:hover:bg-[#e4e4e7] sm:self-auto"
          @click="handleOpenKeys"
        >
          <span>{{ t('portal.quickstartPage.manageKeysBtn') }}</span>
          <span aria-hidden="true">&rarr;</span>
        </button>
      </div>
    </section>

    <!-- 3-Step Onboarding Strip -->
    <section class="grid grid-cols-1 divide-y divide-gray-200/75 border-b border-gray-200/75 dark:divide-dark-800/80 dark:border-dark-800/80 md:grid-cols-3 md:divide-x md:divide-y-0">
      <div class="p-6 lg:p-8">
        <span class="font-mono text-xs text-gray-400 dark:text-dark-500">STEP 01</span>
        <h2 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">
          {{ t('portal.quickstartPage.step1Title') }}
        </h2>
        <p class="mt-1.5 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
          {{ t('portal.quickstartPage.step1Desc') }}
        </p>
      </div>
      <div class="p-6 lg:p-8">
        <span class="font-mono text-xs text-gray-400 dark:text-dark-500">STEP 02</span>
        <h2 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">
          {{ t('portal.quickstartPage.step2Title') }}
        </h2>
        <p class="mt-1.5 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
          {{ t('portal.quickstartPage.step2Desc') }}
        </p>
      </div>
      <div class="p-6 lg:p-8">
        <span class="font-mono text-xs text-gray-400 dark:text-dark-500">STEP 03</span>
        <h2 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">
          {{ t('portal.quickstartPage.step3Title') }}
        </h2>
        <p class="mt-1.5 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
          {{ t('portal.quickstartPage.step3Desc') }}
        </p>
      </div>
    </section>

    <!-- Copyable Base URL Reference Strip -->
    <section class="border-b border-gray-200/75 px-4 py-6 dark:border-dark-800/80 sm:px-8 lg:px-10">
      <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
        <div
          class="flex items-center justify-between gap-3 rounded-xl border border-gray-200 bg-gray-50/70 px-4 py-3 dark:border-dark-800 dark:bg-dark-900"
        >
          <div class="min-w-0">
            <span class="block text-[11px] font-medium uppercase tracking-wider text-gray-400 dark:text-dark-500">
              {{ t('portal.quickstartPage.openaiBaseLabel') }}
            </span>
            <span class="vsve-mono-num mt-0.5 block truncate font-mono text-xs font-semibold text-gray-900 dark:text-white">
              {{ openaiBaseUrl }}
            </span>
          </div>
          <button
            type="button"
            class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-gray-200 bg-white text-gray-600 transition-colors hover:border-gray-400 hover:text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-300 dark:hover:text-white"
            @click="copyText(openaiBaseUrl)"
          >
            <Icon :name="copiedTarget === openaiBaseUrl ? 'check' : 'copy'" size="xs" />
          </button>
        </div>

        <div
          class="flex items-center justify-between gap-3 rounded-xl border border-gray-200 bg-gray-50/70 px-4 py-3 dark:border-dark-800 dark:bg-dark-900"
        >
          <div class="min-w-0">
            <span class="block text-[11px] font-medium uppercase tracking-wider text-gray-400 dark:text-dark-500">
              {{ t('portal.quickstartPage.anthropicBaseLabel') }}
            </span>
            <span class="vsve-mono-num mt-0.5 block truncate font-mono text-xs font-semibold text-gray-900 dark:text-white">
              {{ gatewayOrigin }}
            </span>
          </div>
          <button
            type="button"
            class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-gray-200 bg-white text-gray-600 transition-colors hover:border-gray-400 hover:text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-300 dark:hover:text-white"
            @click="copyText(gatewayOrigin)"
          >
            <Icon :name="copiedTarget === gatewayOrigin ? 'check' : 'copy'" size="xs" />
          </button>
        </div>
      </div>
    </section>

    <!-- Two-Column Client & SDK Selector -->
    <section class="grid grid-cols-1 lg:grid-cols-12">
      <!-- Left Tool Selector -->
      <aside class="border-b border-gray-200/75 p-5 dark:border-dark-800/80 lg:col-span-3 lg:border-b-0 lg:border-r lg:p-6">
        <div class="space-y-5">
          <div>
            <p class="mb-2 text-[11px] font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
              {{ t('portal.quickstartPage.clientCategoryCli') }}
            </p>
            <div class="space-y-1">
              <button
                v-for="item in cliGuides"
                :key="item.id"
                type="button"
                class="flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-xs font-medium transition-colors"
                :class="
                  selectedGuideId === item.id
                    ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-900'
                    : 'text-gray-600 hover:bg-gray-100 dark:text-dark-300 dark:hover:bg-dark-800'
                "
                @click="selectedGuideId = item.id"
              >
                <span>{{ item.name }}</span>
                <span class="font-mono text-[10px] opacity-70">{{ item.protocol }}</span>
              </button>
            </div>
          </div>

          <div>
            <p class="mb-2 text-[11px] font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
              {{ t('portal.quickstartPage.clientCategorySdk') }}
            </p>
            <div class="space-y-1">
              <button
                v-for="item in sdkGuides"
                :key="item.id"
                type="button"
                class="flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-xs font-medium transition-colors"
                :class="
                  selectedGuideId === item.id
                    ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-900'
                    : 'text-gray-600 hover:bg-gray-100 dark:text-dark-300 dark:hover:bg-dark-800'
                "
                @click="selectedGuideId = item.id"
              >
                <span>{{ item.name }}</span>
                <span class="font-mono text-[10px] opacity-70">{{ item.protocol }}</span>
              </button>
            </div>
          </div>
        </div>
      </aside>

      <!-- Right Selected Guide Panel -->
      <div class="p-5 sm:p-6 lg:col-span-9 lg:p-8">
        <div v-if="activeGuide" class="space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
                {{ activeGuide.name }}
              </h2>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                {{ activeGuide.summary }}
              </p>
            </div>
            <span class="rounded-md border border-gray-200 bg-gray-50 px-2.5 py-1 font-mono text-xs text-gray-700 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200">
              {{ activeGuide.protocol }}
            </span>
          </div>

          <div class="overflow-hidden rounded-xl border border-gray-200 bg-[#09090b] text-[#fafafa] dark:border-dark-700">
            <div class="flex items-center justify-between border-b border-[#1f1f23] px-4 py-2.5">
              <span class="font-mono text-xs text-[#a1a1aa]">{{ activeGuide.filename }}</span>
              <button
                type="button"
                class="inline-flex items-center gap-1.5 rounded-md border border-[#27272a] bg-[#18181b] px-2.5 py-1 text-xs text-[#d4d4d8] transition-colors hover:border-[#3f3f46] hover:text-white"
                @click="copyText(activeGuide.code)"
              >
                <Icon :name="copiedTarget === activeGuide.code ? 'check' : 'copy'" size="xs" />
                <span>
                  {{
                    copiedTarget === activeGuide.code
                      ? t('common.copied')
                      : t('portal.showcase.copyCode')
                  }}
                </span>
              </button>
            </div>
            <pre class="overflow-x-auto p-5 font-mono text-xs leading-relaxed text-[#e4e4e7]"><code>{{ activeGuide.code }}</code></pre>
          </div>
        </div>
      </div>
    </section>
  </PortalLayout>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import PortalLayout from '@/components/layout/PortalLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { buildGatewayUrl } from '@/api/url'
import { useAuthModal } from '@/composables/useAuthModal'
import { useAppStore, useAuthStore } from '@/stores'

const router = useRouter()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { openAuthModal } = useAuthModal()

const gatewayOrigin = computed(() => buildGatewayUrl('').replace(/\/+$/, ''))
const openaiBaseUrl = computed(() => buildGatewayUrl('/v1'))
const siteName = computed(() => appStore.siteName || 'VSVE')

type GuideId =
  | 'claude-code'
  | 'codex-cli'
  | 'cursor'
  | 'cherry-studio'
  | 'openai-python'
  | 'openai-node'
  | 'anthropic-sdk'
  | 'curl'

const selectedGuideId = ref<GuideId>('claude-code')
const copiedTarget = ref('')

interface GuideEntry {
  id: GuideId
  category: 'cli' | 'sdk'
  name: string
  protocol: string
  filename: string
  summary: string
  code: string
}

const allGuides = computed<GuideEntry[]>(() => [
  {
    id: 'claude-code',
    category: 'cli',
    name: 'Claude Code CLI',
    protocol: 'Anthropic Native',
    filename: '~/.claude/settings.json',
    summary: 'Anthropic 官方终端编程代理，原生支持 /v1/messages、Extended Thinking 与 Prompt Caching。',
    code: `# 方式一：环境变量快速启动
export ANTHROPIC_BASE_URL="${gatewayOrigin.value}"
export ANTHROPIC_AUTH_TOKEN="sk-your-vsve-api-key"
claude

# 方式二：写入 ~/.claude/settings.json 持久化配置
{
  "env": {
    "ANTHROPIC_BASE_URL": "${gatewayOrigin.value}",
    "ANTHROPIC_AUTH_TOKEN": "sk-your-vsve-api-key"
  }
}`,
  },
  {
    id: 'codex-cli',
    category: 'cli',
    name: 'OpenAI Codex CLI',
    protocol: 'Responses API',
    filename: '~/.codex/config.toml',
    summary: 'OpenAI 终端编程代理，原生兼容 /v1/responses 协议。',
    code: `# ~/.codex/config.toml
model_provider = "vsve"
model = "gpt-5"

[model_providers.vsve]
name = "${siteName.value}"
base_url = "${openaiBaseUrl.value}"
env_key = "VSVE_API_KEY"
wire_api = "responses"

# 终端设置密钥并启动
export VSVE_API_KEY="sk-your-vsve-api-key"
codex`,
  },
  {
    id: 'cursor',
    category: 'cli',
    name: 'Cursor / Windsurf',
    protocol: 'OpenAI /v1',
    filename: 'Cursor Settings -> Models',
    summary: '在编辑器 Models 设置中开启 Override OpenAI Base URL 并填入网关 /v1 地址。',
    code: `OpenAI API Key:         sk-your-vsve-api-key
Override OpenAI Base URL: ${openaiBaseUrl.value}
Custom Model Name:        claude-sonnet-5-5 / gpt-4.1 / deepseek-r1`,
  },
  {
    id: 'cherry-studio',
    category: 'cli',
    name: 'Cherry Studio / NextChat',
    protocol: 'Multi-Protocol',
    filename: 'Provider Configuration',
    summary: '桌面多模型对话客户端，选择 OpenAI 或 Anthropic 类型供应商填入网关地址即可自动拉取模型列表。',
    code: `提供商类型:  OpenAI (或 Anthropic)
API 地址:    ${gatewayOrigin.value}
API 密钥:    sk-your-vsve-api-key
模型列表:    点击「获取模型列表」自动同步当前密钥可用模型`,
  },
  {
    id: 'openai-python',
    category: 'sdk',
    name: 'Python (openai)',
    protocol: 'OpenAI SDK',
    filename: 'quickstart.py',
    summary: '官方 openai>=1.0 Python SDK，支持同步、异步与流式调用。',
    code: `from openai import OpenAI

client = OpenAI(
    base_url="${openaiBaseUrl.value}",
    api_key="sk-your-vsve-api-key",
)

stream = client.chat.completions.create(
    model="gpt-4.1",
    messages=[{"role": "user", "content": "Write a minimal HTTP server in Go"}],
    stream=True,
)

for chunk in stream:
    delta = chunk.choices[0].delta.content
    if delta:
        print(delta, end="", flush=True)`,
  },
  {
    id: 'openai-node',
    category: 'sdk',
    name: 'Node.js / TypeScript',
    protocol: 'OpenAI SDK',
    filename: 'quickstart.ts',
    summary: '官方 openai Node.js / TypeScript SDK，适用于服务端与 Edge Runtime。',
    code: `import OpenAI from 'openai'

const client = new OpenAI({
  baseURL: '${openaiBaseUrl.value}',
  apiKey: process.env.VSVE_API_KEY,
})

const response = await client.chat.completions.create({
  model: 'claude-sonnet-5-5',
  messages: [{ role: 'user', content: 'Explain consistent hashing concisely.' }],
})

console.log(response.choices[0]?.message?.content)`,
  },
  {
    id: 'anthropic-sdk',
    category: 'sdk',
    name: 'Anthropic SDK',
    protocol: 'Messages API',
    filename: 'messages.ts',
    summary: '官方 @anthropic-ai/sdk，直接使用网关根地址（无需追加 /v1）。',
    code: `import Anthropic from '@anthropic-ai/sdk'

const client = new Anthropic({
  baseURL: '${gatewayOrigin.value}',
  apiKey: process.env.VSVE_API_KEY,
})

const message = await client.messages.create({
  model: 'claude-sonnet-5-5',
  max_tokens: 1024,
  messages: [{ role: 'user', content: 'Design a minimal rate limiter.' }],
})

console.log(message.content)`,
  },
  {
    id: 'curl',
    category: 'sdk',
    name: 'HTTP / cURL',
    protocol: 'REST JSON',
    filename: 'request.sh',
    summary: '无需任何第三方依赖，在终端一行命令测试连通性。',
    code: `curl -sS ${openaiBaseUrl.value}/chat/completions \\
  -H "Content-Type: application/json" \\
  -H "Authorization: Bearer sk-your-vsve-api-key" \\
  -d '{
    "model": "gpt-4.1",
    "messages": [
      {"role": "user", "content": "Hello!"}
    ]
  }'`,
  },
])

const cliGuides = computed(() => allGuides.value.filter((g) => g.category === 'cli'))
const sdkGuides = computed(() => allGuides.value.filter((g) => g.category === 'sdk'))
const activeGuide = computed(
  () => allGuides.value.find((g) => g.id === selectedGuideId.value) || allGuides.value[0]
)

async function copyText(text: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(text)
    copiedTarget.value = text
    appStore.showSuccess(t('common.copiedToClipboard'))
    setTimeout(() => {
      if (copiedTarget.value === text) copiedTarget.value = ''
    }, 1600)
  } catch {
    appStore.showError(t('common.copyFailed'))
  }
}

async function handleOpenKeys(): Promise<void> {
  if (authStore.isAuthenticated) {
    await router.push('/keys')
  } else {
    await openAuthModal('login', '/keys')
  }
}
</script>
