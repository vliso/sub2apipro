<template>
  <div class="isolate flex h-[100dvh] flex-col overflow-hidden bg-[var(--vsve-kumo-canvas)]">
    <!-- Full-Width Unified Top Navbar -->
    <AppHeader />

    <!-- Console Body: Fixed Left Sidebar + Internally Scrolling Main Canvas -->
    <div class="relative flex min-h-0 flex-1 overflow-hidden">
      <AppSidebar />

      <main
        ref="mainScrollRef"
        data-app-scroll
        class="min-w-0 flex-1 scrollbar-hide transition-all duration-200"
        :class="fullBleed ? 'flex flex-col overflow-hidden' : 'overflow-y-auto'"
      >
        <div
          v-if="fullBleed"
          class="vsve-view-enter flex min-h-0 flex-1 flex-col"
        >
          <slot />
        </div>
        <div
          v-else
          class="vsve-view-enter mx-auto w-full max-w-[1440px]"
          :class="
            compactTop
              ? 'px-4 pb-6 pt-3 sm:px-6 xl:px-8 xl:pb-7 xl:pt-4'
              : 'px-4 py-4 sm:px-6 xl:px-8 xl:py-5'
          "
        >
          <VsvePageHeader
            v-if="!hidePageHeader && pageTitle"
            :title="pageTitle"
            :subtitle="pageDescription"
            class="mb-4"
          />
          <slot />
        </div>
      </main>
    </div>

    <!-- Bottom-Right Floating Support FAB (only shown when contact_info is configured) -->
    <div v-if="contactInfo" ref="supportFabRef" class="fixed right-5 z-30" :style="{ bottom: (20 + footerClearance) + 'px' }">
      <transition name="fade">
        <div
          v-if="supportOpen"
          class="mb-2.5 w-64 rounded-xl bg-[var(--vsve-kumo-base)] p-4 text-xs shadow-xl ring-1 ring-[var(--vsve-kumo-hairline)]"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="font-semibold text-gray-900 dark:text-white">
              {{ t('common.contactSupport') }}
            </span>
            <button
              type="button"
              class="rounded p-0.5 text-gray-400 hover:text-gray-700 dark:hover:text-gray-200"
              @click="supportOpen = false"
            >
              <Icon name="x" size="xs" />
            </button>
          </div>
          <p class="mt-2 break-all font-mono text-gray-700 dark:text-dark-200">
            {{ contactInfo }}
          </p>
        </div>
      </transition>

      <button
        type="button"
        class="ml-auto flex h-11 w-11 items-center justify-center rounded-full bg-gray-950 text-white shadow-lg ring-1 ring-black/10 transition-transform duration-150 hover:scale-105 dark:bg-white dark:text-gray-950 dark:ring-white/15"
        :title="t('common.contactSupport')"
        :aria-label="t('common.contactSupport')"
        @click="supportOpen = !supportOpen"
      >
        <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            d="M4 12a8 8 0 0116 0v3a2 2 0 01-2 2h-1.5a1.5 1.5 0 01-1.5-1.5v-3a1.5 1.5 0 011.5-1.5H20M4 12v3a2 2 0 002 2h1.5A1.5 1.5 0 009 15.5v-3A1.5 1.5 0 007.5 11H4m14 6v1a3 3 0 01-3 3h-3"
          />
        </svg>
      </button>
    </div>
    <!-- Floating Back-to-Top Button for Console Scrollable Canvas -->
    <VsveBackToTop
      v-if="!fullBleed"
      :target="mainScrollRef"
      :bottom-offset="footerClearance + (contactInfo ? 76 : 24)"
    />
  </div>
</template>

<script setup lang="ts">
import '@/styles/onboarding.css'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAdminSettingsStore, useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { useOnboardingStore } from '@/stores/onboarding'
import { resolveRouteMetaKeys } from '@/router/title'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import Icon from '@/components/icons/Icon.vue'
import VsvePageHeader from '@/components/console/VsvePageHeader.vue'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'
import VsveBackToTop from '@/components/common/VsveBackToTop.vue'

withDefaults(
  defineProps<{
    hidePageHeader?: boolean
    fullBleed?: boolean
    compactTop?: boolean
  }>(),
  {
    hidePageHeader: false,
    fullBleed: false,
    compactTop: false
  }
)

const { t } = useI18n()
const route = useRoute()
const footerClearance = computed(() => route.path === '/admin/settings' ? 88 : 0)
const appStore = useAppStore()
const authStore = useAuthStore()
const adminSettingsStore = useAdminSettingsStore()
const isAdmin = computed(() => authStore.user?.role === 'admin')
const contactInfo = computed(() => appStore.contactInfo)

const routeMetaKeys = computed(() =>
  resolveRouteMetaKeys(route, {
    billingMode: resolveSiteBillingMode(appStore.cachedPublicSettings)
  })
)

const pageTitle = computed(() => {
  if (route.name === 'CustomPage' && typeof route.params.id === 'string') {
    const publicItems = appStore.cachedPublicSettings?.custom_menu_items ?? []
    const adminItems = isAdmin.value ? adminSettingsStore.customMenuItems : []
    const found = [...publicItems, ...adminItems].find((item) => item.id === route.params.id)
    if (found?.label?.trim()) return found.label.trim()
  }
  if (routeMetaKeys.value.titleKey) {
    const translated = t(routeMetaKeys.value.titleKey)
    if (translated && translated !== routeMetaKeys.value.titleKey) return translated
  }
  return typeof route.meta.title === 'string' ? route.meta.title : ''
})

const pageDescription = computed(() => {
  if (routeMetaKeys.value.descriptionKey) {
    const translated = t(routeMetaKeys.value.descriptionKey)
    if (translated && translated !== routeMetaKeys.value.descriptionKey) return translated
  }
  return typeof route.meta.description === 'string' ? route.meta.description : ''
})

const mainScrollRef = ref<HTMLElement | null>(null)
const supportOpen = ref(false)
const supportFabRef = ref<HTMLElement | null>(null)

function handleDocClick(event: MouseEvent): void {
  if (supportFabRef.value && !supportFabRef.value.contains(event.target as Node)) {
    supportOpen.value = false
  }
}

const { replayTour } = useOnboardingTour({
  storageKey: isAdmin.value ? 'admin_guide' : 'user_guide',
  autoStart: true
})

const onboardingStore = useOnboardingStore()

onMounted(() => {
  onboardingStore.setReplayCallback(replayTour)
  document.addEventListener('click', handleDocClick)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleDocClick)
})

defineExpose({ replayTour })
</script>
