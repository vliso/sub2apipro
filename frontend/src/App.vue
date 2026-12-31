<script setup lang="ts">
import { RouterView, useRouter, useRoute } from 'vue-router'
import { computed, onMounted, watch } from 'vue'
import { useEventListener } from '@vueuse/core'
import { createHomeVerification } from '@/utils/homeVerification'
import { isPublicSettingsUpdate } from '@/utils/publicSettingsSync'
import Toast from '@/components/common/Toast.vue'
import NavigationProgress from '@/components/common/NavigationProgress.vue'
import VsveRouteLoader from '@/components/common/VsveRouteLoader.vue'
import AuthModalHost from '@/components/auth/AuthModalHost.vue'
import VsveTargetCursor from '@/components/common/VsveTargetCursor.vue'
import { resolveRouteDocumentTitle } from '@/router/title'
import { i18n } from '@/i18n'
import AnnouncementPopup from '@/components/common/AnnouncementPopup.vue'
import { useAppStore, useAuthStore, useSubscriptionStore, useAdminSettingsStore } from '@/stores'
import { useAnnouncementSync } from '@/composables/useAnnouncementSync'
import { getSetupStatus } from '@/api/setup'
import { updateFavicon } from '@/utils/branding'
import { applyOptimizationHead, defaultHomeTitle } from '@/utils/optimizationHead'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'

const router = useRouter()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()
const subscriptionStore = useSubscriptionStore()
useAnnouncementSync(() => authStore.isAuthenticated ? authStore.user?.id : undefined)
const adminSettingsStore = useAdminSettingsStore()

const verification = createHomeVerification()
watch(() => route.name, (name) => {
  verification.showHome(name === 'Home')
}, { immediate: true })

useEventListener(window, 'vsve:public-settings-saved', verification.invalidate)
useEventListener(window, 'storage', (event) => {
  if (!isPublicSettingsUpdate(event)) return
  verification.invalidate()
  void appStore.fetchPublicSettings('after-save')
})

function updateDocumentTitle() {
  const settings = appStore.cachedPublicSettings
  const customMenuItems = [
    ...(settings?.custom_menu_items ?? []),
    ...(authStore.isAdmin ? adminSettingsStore.customMenuItems : []),
  ]
  const fallbackTitle = route.name === 'Home'
    ? defaultHomeTitle(appStore.siteName, settings?.site_subtitle)
    : resolveRouteDocumentTitle(route, appStore.siteName, customMenuItems, {
        billingMode: resolveSiteBillingMode(settings),
      })
  const restricted = route.query.embedded === '1' || (route.name === 'Home' && !!route.query.auth)
  applyOptimizationHead(settings?.optimization_pages, route.path, restricted, fallbackTitle)
}

// Watch for site settings changes and update favicon/title
watch(
  () => appStore.siteFavicon || appStore.siteLogo,
  (newIcon) => {
    if (newIcon) {
      updateFavicon(newIcon)
    }
  },
  { immediate: true }
)

watch(
  [
    () => i18n.global.locale.value,
    () => route.fullPath,
    () => route.meta.title,
    () => route.meta.titleKey,
    () => appStore.siteName,
    () => appStore.cachedPublicSettings?.site_subtitle,
    () => appStore.cachedPublicSettings?.custom_menu_items,
    () => appStore.cachedPublicSettings?.optimization_pages,
    () => appStore.cachedPublicSettings?.subscription_enabled,
    () => appStore.cachedPublicSettings?.payment_balance_disabled,
    () => authStore.isAdmin,
    () => adminSettingsStore.customMenuItems,
  ],
  updateDocumentTitle,
  { immediate: true, deep: true }
)

// 订阅功能开关（opt-out）。关闭后不再预加载/轮询订阅接口；开关在登录后才到达时补启动，反向则清空。
const subscriptionFeatureEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.subscription))

function startSubscriptionSync() {
  subscriptionStore.fetchActiveSubscriptions().catch((error) => {
    console.error('Failed to preload subscriptions:', error)
  })
  subscriptionStore.startPolling()
}

watch(subscriptionFeatureEnabled, (enabled) => {
  if (!authStore.isAuthenticated) return
  if (enabled) {
    startSubscriptionSync()
  } else {
    subscriptionStore.clear()
  }
})

watch(
  () => authStore.isAuthenticated,
  (isAuthenticated) => {
    if (!isAuthenticated) {
      subscriptionStore.clear()
    } else if (subscriptionFeatureEnabled.value) {
      startSubscriptionSync()
    }
  },
  { immediate: true }
)

onMounted(async () => {
  // Check if setup is needed
  try {
    const status = await getSetupStatus()
    if (status.needs_setup && route.path !== '/setup') {
      router.replace('/setup')
      return
    }
  } catch {
    // If setup endpoint fails, assume normal mode and continue
  }

  // Load public settings into appStore (will be cached for other components)
  await appStore.fetchPublicSettings()
})
</script>

<template>
  <NavigationProgress />
  <VsveRouteLoader />
  <RouterView />
  <AuthModalHost />
  <VsveTargetCursor />
  <Toast />
  <AnnouncementPopup />
</template>
