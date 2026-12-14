<template>
  <div
    class="relative flex min-h-screen w-full flex-col items-center justify-center overflow-hidden bg-transparent px-4 py-12"
  >
    <!-- Full-viewport transparent interactive Meta Balls layer -->
    <div class="pointer-events-none fixed inset-0 z-0">
      <VsveMetaBalls
        class="h-full w-full"
        :ball-count="14"
        :animation-size="34"
        :speed="0.32"
        :clump-factor="1.15"
        :cursor-ball-size="2.4"
        :enable-mouse-interaction="true"
        :global-pointer="true"
      />
    </div>

    <!-- Full-screen translucent Apple frosted-glass veil (no boxy card borders) -->
    <div
      class="pointer-events-none fixed inset-0 z-[1] bg-white/45 backdrop-blur-[10px] dark:bg-[#09090b]/45"
      aria-hidden="true"
    />

    <!-- Soft feathered radial glass highlight behind typography for effortless legibility without any card edge -->
    <div
      class="pointer-events-none fixed left-1/2 top-1/2 z-[2] h-[440px] w-[580px] max-w-[96vw] -translate-x-1/2 -translate-y-1/2 bg-white/65 backdrop-blur-2xl dark:bg-[#09090b]/60"
      style="
        mask-image: radial-gradient(ellipse 56% 54% at 50% 50%, black 32%, transparent 100%);
        -webkit-mask-image: radial-gradient(ellipse 56% 54% at 50% 50%, black 32%, transparent 100%);
      "
      aria-hidden="true"
    />

    <!-- Pure floating typography & frosted-glass controls (zero card container) -->
    <main class="relative z-10 flex w-full max-w-md flex-col items-center text-center">
      <div class="mb-7">
        <VsveBrandMark to="/" size="md" />
      </div>

      <!-- Frosted glass HTTP status pill -->
      <div
        class="inline-flex items-center gap-2 rounded-full border border-black/[0.08] bg-white/60 px-3.5 py-1 font-mono text-[11px] font-medium tracking-wider text-gray-700 shadow-[0_2px_12px_rgba(0,0,0,0.04)] backdrop-blur-xl dark:border-white/15 dark:bg-white/10 dark:text-white/85"
      >
        <span class="h-1.5 w-1.5 rounded-full" :class="statusDotClass" />
        HTTP {{ resolvedCode }}
      </div>

      <p
        class="vsve-mono-num mt-5 font-mono text-7xl font-bold leading-none tracking-tighter text-gray-950 dark:text-white sm:text-8xl"
      >
        {{ resolvedCode }}
      </p>

      <h1 class="mt-4 text-2xl font-semibold tracking-tight text-gray-950 dark:text-white">
        {{ statusCopy.title }}
      </h1>
      <p class="mt-2.5 max-w-sm text-sm leading-relaxed text-gray-600 dark:text-dark-300">
        {{ statusCopy.description }}
      </p>

      <!-- Requested path frosted glass pill (404) -->
      <div
        v-if="showRequestedPath"
        class="mt-5 inline-flex max-w-full items-center gap-2 rounded-full border border-black/[0.08] bg-white/60 px-3.5 py-1.5 text-xs text-gray-600 backdrop-blur-xl dark:border-white/12 dark:bg-white/[0.08] dark:text-dark-200"
      >
        <span class="shrink-0 text-[11px] text-gray-400 dark:text-dark-400">
          {{ t('errors.requestedPath') }}
        </span>
        <code class="truncate font-mono text-gray-800 dark:text-white">
          {{ currentPath }}
        </code>
      </div>

      <div class="mt-8 flex flex-wrap items-center justify-center gap-3">
        <button
          type="button"
          class="inline-flex h-10 items-center justify-center gap-2 rounded-full border border-black/10 bg-white/65 px-5 text-sm font-medium text-gray-900 shadow-[0_2px_12px_rgba(0,0,0,0.05)] backdrop-blur-xl transition-all hover:bg-white/85 dark:border-white/15 dark:bg-white/10 dark:text-white dark:hover:bg-white/18"
          @click="goBack"
        >
          <Icon name="arrowLeft" size="sm" />
          {{ t('common.back') }}
        </button>

        <button
          v-if="isRetryable"
          type="button"
          class="inline-flex h-10 items-center justify-center gap-2 rounded-full bg-gray-950/90 px-5 text-sm font-medium text-white shadow-[0_6px_20px_-6px_rgba(0,0,0,0.35)] backdrop-blur-xl transition-all hover:bg-gray-950 dark:bg-white/90 dark:text-gray-950 dark:hover:bg-white"
          @click="reloadPage"
        >
          <Icon name="refresh" size="sm" />
          {{ t('errors.retryLoad') }}
        </button>

        <router-link
          :to="primaryDestination"
          :class="
            isRetryable
              ? 'inline-flex h-10 items-center justify-center gap-2 rounded-full border border-black/10 bg-white/65 px-5 text-sm font-medium text-gray-900 shadow-[0_2px_12px_rgba(0,0,0,0.05)] backdrop-blur-xl transition-all hover:bg-white/85 dark:border-white/15 dark:bg-white/10 dark:text-white dark:hover:bg-white/18'
              : 'inline-flex h-10 items-center justify-center gap-2 rounded-full bg-gray-950/90 px-5 text-sm font-medium text-white shadow-[0_6px_20px_-6px_rgba(0,0,0,0.35)] backdrop-blur-xl transition-all hover:bg-gray-950 dark:bg-white/90 dark:text-gray-950 dark:hover:bg-white'
          "
        >
          <Icon name="home" size="sm" />
          {{ primaryLabel }}
        </router-link>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import VsveBrandMark from '@/components/common/VsveBrandMark.vue'
import VsveMetaBalls from '@/components/common/VsveMetaBalls.vue'
import { useAuthStore } from '@/stores/auth'

const props = withDefaults(
  defineProps<{
    code?: number | string
  }>(),
  {
    code: undefined
  }
)

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const resolvedCode = computed<number>(() => {
  const raw = props.code ?? route.params.code ?? 404
  const parsed = Number(raw)
  if ([403, 404, 500, 503].includes(parsed)) return parsed
  return 404
})

const statusCopy = computed(() => {
  switch (resolvedCode.value) {
    case 403:
      return {
        title: t('errors.forbidden'),
        description: t('errors.forbiddenDesc')
      }
    case 500:
      return {
        title: t('errors.serverError'),
        description: t('errors.serverErrorDesc')
      }
    case 503:
      return {
        title: t('errors.serviceUnavailable'),
        description: t('errors.serviceUnavailableDesc')
      }
    default:
      return {
        title: t('errors.pageNotFound'),
        description: t('errors.pageNotFoundDesc')
      }
  }
})

const statusDotClass = computed(() => {
  if (resolvedCode.value >= 500) return 'bg-red-500'
  if (resolvedCode.value === 403) return 'bg-amber-500'
  return 'bg-gray-900 dark:bg-white'
})

const isRetryable = computed(() => resolvedCode.value >= 500)

const currentPath = computed(() => route.fullPath || route.path)
const showRequestedPath = computed(
  () => resolvedCode.value === 404 && !route.path.startsWith('/error/')
)

const primaryDestination = computed(() => {
  if (!authStore.isAuthenticated) return '/'
  return authStore.isAdmin ? '/admin/dashboard' : '/dashboard'
})

const primaryLabel = computed(() =>
  authStore.isAuthenticated ? t('nav.dashboard') : t('errors.backHome')
)

function goBack(): void {
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push('/')
  }
}

function reloadPage(): void {
  window.location.reload()
}
</script>
