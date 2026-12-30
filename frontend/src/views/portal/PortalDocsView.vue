<template>
  <PortalLayout>
    <!-- Header -->
    <section class="border-b border-gray-200/75 px-4 py-8 dark:border-dark-800/80 sm:px-8 lg:px-10">
      <div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <h1 class="text-2xl font-semibold tracking-tight text-gray-900 dark:text-white sm:text-3xl">
            {{ t('portal.docsPage.title') }}
          </h1>
          <p class="mt-1.5 text-xs text-gray-500 dark:text-dark-400 sm:text-sm">
            {{ t('portal.docsPage.subtitle') }}
          </p>
        </div>

        <a
          v-if="externalDocUrl"
          :href="externalDocUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex h-9 shrink-0 items-center gap-1.5 self-start rounded-full border border-gray-200 bg-white px-4 text-xs font-medium text-gray-900 transition-colors hover:border-gray-400 hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-900 dark:text-white dark:hover:border-dark-500 sm:self-auto"
        >
          <span>{{ t('portal.docsPage.openExternalDocs') }}</span>
          <span aria-hidden="true">&nearr;</span>
        </a>
      </div>
    </section>

    <!-- Two-Column Technical Documentation -->
    <section class="grid grid-cols-1 lg:grid-cols-12">
      <!-- Left Sticky TOC -->
      <aside class="hidden border-r border-gray-200/75 p-6 dark:border-dark-800/80 lg:col-span-3 lg:block">
        <div class="sticky top-20 space-y-2">
          <p class="text-[11px] font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-500">
            {{ t('portal.docsPage.tocTitle') }}
          </p>
          <nav class="space-y-1 pt-1">
            <a
              v-for="sec in sections"
              :key="sec.id"
              :href="`#${sec.id}`"
              class="block rounded-lg px-2.5 py-1.5 text-xs font-medium text-gray-600 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:text-dark-300 dark:hover:bg-dark-800 dark:hover:text-white"
            >
              {{ sec.label }}
            </a>
          </nav>
        </div>
      </aside>

      <!-- Main Reference Body -->
      <div class="divide-y divide-gray-200/75 dark:divide-dark-800/80 lg:col-span-9">
        <!-- External Docs Notice if configured -->
        <div
          v-if="externalDocUrl"
          class="flex flex-wrap items-center justify-between gap-3 bg-gray-50/70 px-6 py-4 text-xs text-gray-600 dark:bg-dark-900/60 dark:text-dark-300 lg:px-8"
        >
          <span>{{ t('portal.docsPage.externalDocsBanner') }}</span>
          <a
            :href="externalDocUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="font-semibold text-gray-900 underline-offset-4 hover:underline dark:text-white"
          >
            {{ externalDocUrl }} &nearr;
          </a>
        </div>

        <!-- 1. Endpoints -->
        <article id="endpoints" class="space-y-4 p-6 lg:p-8">
          <h2 class="text-lg font-semibold tracking-tight text-gray-900 dark:text-white">
            {{ t('portal.docsPage.secEndpoints') }}
          </h2>
          <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-400 sm:text-sm">
            {{ t('portal.docsPage.endpointsDesc') }}
          </p>

          <div class="divide-y divide-gray-100 overflow-hidden rounded-xl border border-gray-200 dark:divide-dark-800 dark:border-dark-800">
            <div
              v-for="ep in endpoints"
              :key="ep.path"
              class="flex flex-col gap-1.5 p-4 sm:flex-row sm:items-center sm:justify-between"
            >
              <div class="flex items-center gap-2.5">
                <span
                  class="inline-flex w-12 items-center justify-center rounded border border-gray-200 bg-gray-50 py-0.5 font-mono text-[11px] font-semibold text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-white"
                >
                  {{ ep.method }}
                </span>
                <code class="font-mono text-xs font-semibold text-gray-900 dark:text-white">
                  {{ ep.path }}
                </code>
              </div>
              <span class="text-xs text-gray-500 dark:text-dark-400">
                {{ ep.desc }}
              </span>
            </div>
          </div>
        </article>

        <!-- 2. Authentication -->
        <article id="authentication" class="space-y-4 p-6 lg:p-8">
          <h2 class="text-lg font-semibold tracking-tight text-gray-900 dark:text-white">
            {{ t('portal.docsPage.secAuth') }}
          </h2>
          <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-400 sm:text-sm">
            {{ t('portal.docsPage.authDesc') }}
          </p>
          <div class="overflow-hidden rounded-xl border border-gray-200 bg-[#09090b] p-4 font-mono text-xs leading-relaxed text-[#e4e4e7] dark:border-dark-700">
            <PortalCode :code="authenticationExample" />
          </div>
        </article>

        <!-- 3. Request & Response Example -->
        <article id="request-example" class="space-y-4 p-6 lg:p-8">
          <h2 class="text-lg font-semibold tracking-tight text-gray-900 dark:text-white">
            {{ t('portal.docsPage.secChat') }}
          </h2>
          <div class="overflow-hidden rounded-xl border border-gray-200 bg-[#09090b] p-4 font-mono text-xs leading-relaxed text-[#e4e4e7] dark:border-dark-700">
            <PortalCode :code="requestExample" />
          </div>
        </article>

        <!-- 4. SSE Streaming -->
        <article id="streaming" class="space-y-4 p-6 lg:p-8">
          <h2 class="text-lg font-semibold tracking-tight text-gray-900 dark:text-white">
            {{ t('portal.docsPage.secStream') }}
          </h2>
          <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-400 sm:text-sm">
            {{ t('portal.docsPage.streamDesc') }}
          </p>
          <div class="overflow-hidden rounded-xl border border-gray-200 bg-[#09090b] p-4 font-mono text-xs leading-relaxed text-[#e4e4e7] dark:border-dark-700">
            <PortalCode :code="streamExample" />
          </div>
        </article>

        <!-- 5. Status & Error Codes -->
        <article id="errors" class="space-y-4 p-6 lg:p-8">
          <h2 class="text-lg font-semibold tracking-tight text-gray-900 dark:text-white">
            {{ t('portal.docsPage.secErrors') }}
          </h2>
          <div class="overflow-x-auto rounded-xl border border-gray-200 dark:border-dark-800">
            <table class="w-full border-collapse text-left text-xs">
              <thead>
                <tr class="border-b border-gray-200 bg-gray-50 dark:border-dark-800 dark:bg-dark-900">
                  <th class="px-4 py-2.5 font-semibold text-gray-900 dark:text-white">
                    {{ t('portal.docsPage.errColCode') }}
                  </th>
                  <th class="px-4 py-2.5 font-semibold text-gray-900 dark:text-white">
                    {{ t('portal.docsPage.errColMeaning') }}
                  </th>
                  <th class="px-4 py-2.5 font-semibold text-gray-900 dark:text-white">
                    {{ t('portal.docsPage.errColAction') }}
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                <tr v-for="err in errorRows" :key="err.code">
                  <td class="vsve-mono-num whitespace-nowrap px-4 py-3 font-mono font-semibold text-gray-900 dark:text-white">
                    {{ err.code }}
                  </td>
                  <td class="px-4 py-3 text-gray-600 dark:text-dark-300">
                    {{ err.meaning }}
                  </td>
                  <td class="px-4 py-3 text-gray-500 dark:text-dark-400">
                    {{ err.action }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </article>
      </div>
    </section>
  </PortalLayout>
</template>

<script setup lang="ts">
import PortalCode from '@/components/portal/PortalCode.vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import PortalLayout from '@/components/layout/PortalLayout.vue'
import { buildGatewayUrl } from '@/api/url'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'

const { t } = useI18n()
const appStore = useAppStore()

const openaiBaseUrl = computed(() => buildGatewayUrl('/v1'))

const authenticationExample = `# OpenAI / Gemini / General Bearer Header
Authorization: Bearer sk-your-vsve-api-key

# Anthropic Native Header
x-api-key: sk-your-vsve-api-key
anthropic-version: 2023-06-01`

const requestExample = computed(() => `POST ${openaiBaseUrl.value}/chat/completions
Content-Type: application/json
Authorization: Bearer sk-your-vsve-api-key

{
  "model": "claude-sonnet-5-5",
  "messages": [
    { "role": "system", "content": "You are a concise systems architect." },
    { "role": "user", "content": "Summarize Raft leader election in 3 bullets." }
  ],
  "temperature": 0.2
}`)

const streamExample = `data: {"id":"chatcmpl-01","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"Hello"}}]}

data: [DONE]`

const externalDocUrl = computed(
  () => sanitizeUrl(appStore.docUrl || appStore.cachedPublicSettings?.doc_url || '')
)

const sections = computed(() => [
  { id: 'endpoints', label: t('portal.docsPage.secEndpoints') },
  { id: 'authentication', label: t('portal.docsPage.secAuth') },
  { id: 'request-example', label: t('portal.docsPage.secChat') },
  { id: 'streaming', label: t('portal.docsPage.secStream') },
  { id: 'errors', label: t('portal.docsPage.secErrors') },
])

const endpoints = computed(() => [
  {
    method: t('portal.docsPage.methodPost'),
    path: '/v1/chat/completions',
    desc: t('portal.docsPage.epOpenaiChat'),
  },
  {
    method: t('portal.docsPage.methodPost'),
    path: '/v1/responses',
    desc: t('portal.docsPage.epOpenaiResponses'),
  },
  {
    method: t('portal.docsPage.methodPost'),
    path: '/v1/messages',
    desc: t('portal.docsPage.epAnthropicMessages'),
  },
  {
    method: t('portal.docsPage.methodGet'),
    path: '/v1/models',
    desc: t('portal.docsPage.epModels'),
  },
])

const errorRows = computed(() => [
  {
    code: '401 Unauthorized',
    meaning: t('portal.docsPage.err401Meaning'),
    action: t('portal.docsPage.err401Action'),
  },
  {
    code: '402 Payment Required',
    meaning: t('portal.docsPage.err402Meaning'),
    action: t('portal.docsPage.err402Action'),
  },
  {
    code: '403 Forbidden',
    meaning: t('portal.docsPage.err403Meaning'),
    action: t('portal.docsPage.err403Action'),
  },
  {
    code: '429 Too Many Requests',
    meaning: t('portal.docsPage.err429Meaning'),
    action: t('portal.docsPage.err429Action'),
  },
  {
    code: '502 / 503 Upstream',
    meaning: t('portal.docsPage.err502Meaning'),
    action: t('portal.docsPage.err502Action'),
  },
])
</script>
