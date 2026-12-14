<template>
  <div
    class="relative flex min-h-screen items-center justify-center bg-white p-4 text-gray-900 dark:bg-dark-950 dark:text-dark-50"
  >
    <!-- Content Container -->
    <div class="relative z-10 w-full max-w-[420px]">
      <!-- Brand Mark -->
      <div class="mb-6 text-center">
        <router-link to="/" class="inline-flex flex-col items-center">
          <div class="mb-3 inline-flex h-11 w-11 items-center justify-center overflow-hidden rounded-xl border border-gray-200 bg-white p-1.5 dark:border-dark-700 dark:bg-dark-900">
            <img :src="brandLogoSrc" :alt="siteName" class="h-full w-full object-contain" />
          </div>
          <h1 class="text-xl font-semibold tracking-tight text-gray-900 dark:text-white">
            {{ siteName }}
          </h1>
        </router-link>
        <p v-if="siteSubtitle" class="mt-1 text-xs text-gray-500 dark:text-dark-400">
          {{ siteSubtitle }}
        </p>
      </div>

      <!-- Minimalist Hairline Card Container -->
      <div class="rounded-2xl border border-gray-200 bg-white p-6 shadow-sm dark:border-dark-800 dark:bg-dark-900 sm:p-7">
        <slot />
      </div>

      <!-- Footer Links -->
      <div class="mt-5 text-center text-xs">
        <slot name="footer" />
      </div>

      <!-- Copyright -->
      <div class="mt-6 text-center text-xs text-gray-400 dark:text-dark-500">
        &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { useThemeMode } from '@/composables/useThemeMode'
import { sanitizeUrl } from '@/utils/url'

const appStore = useAppStore()
const { resolveBrandLogo } = useThemeMode()

const siteName = computed(() => appStore.siteName || 'VSVE')
const siteLogo = computed(() =>
  sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true })
)
const brandLogoSrc = computed(() =>
  resolveBrandLogo(
    appStore.siteLogoLight || appStore.cachedPublicSettings?.site_logo_light,
    appStore.siteLogoDark || appStore.cachedPublicSettings?.site_logo_dark,
    siteLogo.value
  )
)
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle?.trim() || '')
const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
})
</script>
