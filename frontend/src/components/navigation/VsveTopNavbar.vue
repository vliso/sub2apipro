<template>
  <header class="vsve-glass-header fixed inset-x-0 top-0 z-50 h-16">
    <div
      class="relative mx-auto flex h-full max-w-7xl items-center justify-between gap-2 px-4 sm:px-6 lg:grid lg:grid-cols-[minmax(max-content,1fr)_minmax(0,auto)_minmax(max-content,1fr)] lg:gap-3 lg:px-8"
    >
      <!-- Left: Cropped Square V Emblem + VSVE Text Brand -->
      <div class="flex min-w-0 items-center justify-start">
        <router-link
          to="/"
          class="flex min-w-0 items-center gap-2.5 rounded-lg py-1 pr-2 focus:outline-none"
        >
          <img
            :src="brandLogoSrc"
            :alt="siteName"
            class="h-7 w-7 shrink-0 rounded-md object-contain"
          />
          <span class="truncate text-sm font-semibold tracking-tight text-gray-900 lg:max-w-28 dark:text-white">
            {{ siteName }}
          </span>
        </router-link>
      </div>

      <!-- Equal side tracks center the links while space permits. Reserve the real utility width. -->
      <nav
        class="hidden min-w-0 items-center gap-0.5 overflow-x-auto overscroll-x-contain lg:flex xl:gap-1"
        aria-label="Main Navigation"
      >
        <button
          v-for="item in navItems"
          :key="item.key"
          type="button"
          class="vsve-ghost-pill shrink-0 whitespace-nowrap rounded-md px-2 py-1.5 text-[13.5px] font-medium xl:px-3 xl:text-sm"
          :class="
            item.active
              ? 'bg-gray-100/90 text-gray-900 dark:bg-dark-800 dark:text-white'
              : 'text-gray-500 hover:bg-gray-100/60 hover:text-gray-900 dark:text-dark-400 dark:hover:bg-dark-800/60 dark:hover:text-white'
          "
          @click="handleNavClick(item.key)"
        >
          {{ item.label }}
        </button>
      </nav>

      <!-- Right Utility Controls (Single mount across desktop & mobile to avoid duplicate fetches/listeners) -->
      <div class="flex shrink-0 items-center justify-end gap-1.5">
        <!-- Keep the notification entry available in both layouts. -->
        <div class="flex h-8 w-8 items-center justify-center">
          <AnnouncementBell v-if="isAuthenticated" :key="authStore.user?.id" />
          <button
            v-else
            type="button"
            :title="t('portal.nav.notifications')"
            :aria-label="t('portal.nav.notifications')"
            class="vsve-icon-btn inline-flex h-8 w-8 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 hover:text-gray-900 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
            @click="handleBellLoggedOut"
          >
            <Icon name="bell" size="md" />
          </button>
        </div>

        <!-- Shared Utility Controls (mounted once across breakpoints) -->
        <SiteChangesPopover />
        <CurrencySwitcher />
        <VsveThemeSwitcher />

        <!-- Desktop-only Locale Switcher + Hairline Divider + Primary Pill CTA -->
        <div class="hidden items-center lg:flex">
          <LocaleSwitcher />
          <div class="mx-3 h-4 w-px bg-gray-200 dark:bg-dark-700" aria-hidden="true" />
          <button
            type="button"
            class="vsve-star-btn"
            @click="handlePrimaryCta"
          >
            <span class="vsve-star-inner h-9 whitespace-nowrap px-4 text-xs">
              <span>
                {{
                  isAuthenticated
                    ? t('portal.nav.enterConsole')
                    : t('portal.nav.loginOrRegister')
                }}
              </span>
              <span aria-hidden="true" class="text-[11px] leading-none">&rarr;</span>
            </span>
          </button>
        </div>

        <!-- Mobile-only Menu Trigger (< lg) -->
        <button
          type="button"
          :aria-label="t('portal.nav.openMenu')"
          class="inline-flex h-9 w-9 items-center justify-center rounded-lg text-gray-600 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:text-dark-300 dark:hover:bg-dark-800 dark:hover:text-white lg:hidden"
          @click="mobileDrawerOpen = true"
        >
          <Icon name="menu" size="md" />
        </button>
      </div>
    </div>

    <!-- Mobile Navigation Drawer -->
    <VsveMobileDrawer
      :open="mobileDrawerOpen"
      :site-name="siteName"
      :brand-logo-src="brandLogoSrc"
      :is-authenticated="isAuthenticated"
      :nav-items="navItems"
      @close="mobileDrawerOpen = false"
      @navigate="handleMobileNavigate"
      @primary-cta="handleMobilePrimaryCta"
    />
  </header>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AnnouncementBell from '@/components/common/AnnouncementBell.vue'
import SiteChangesPopover from '@/components/common/SiteChangesPopover.vue'
import CurrencySwitcher from '@/components/common/CurrencySwitcher.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import VsveThemeSwitcher from './VsveThemeSwitcher.vue'
import VsveMobileDrawer, { type PortalNavItem } from './VsveMobileDrawer.vue'
import { useAuthModal } from '@/composables/useAuthModal'
import { useThemeMode } from '@/composables/useThemeMode'
import { useAppStore, useAuthStore } from '@/stores'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { openAuthModal } = useAuthModal()
const { resolveBrandLogo } = useThemeMode()

const mobileDrawerOpen = ref(false)

const siteName = computed(() => appStore.siteName || 'VSVE')
const isAuthenticated = computed(() => authStore.isAuthenticated)
const dashboardPath = computed(() => (authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))

const brandLogoSrc = computed(() =>
  resolveBrandLogo(
    appStore.siteLogoLight || appStore.cachedPublicSettings?.site_logo_light,
    appStore.siteLogoDark || appStore.cachedPublicSettings?.site_logo_dark,
    appStore.siteLogo || appStore.cachedPublicSettings?.site_logo
  )
)

const modelPlazaEnabled = computed(
  () => appStore.cachedPublicSettings?.model_plaza_enabled !== false
)
const modelPlazaRequiresAuth = computed(
  () => appStore.cachedPublicSettings?.model_plaza_require_auth === true
)

const navItems = computed<PortalNavItem[]>(() => {
  const path = route.path
  const items: PortalNavItem[] = [
    {
      key: 'home',
      label: t('portal.nav.home'),
      active: path === '/' || path === '/home',
    },
    {
      key: 'console',
      label: t('portal.nav.console'),
      active: path.startsWith('/dashboard') || path.startsWith('/admin'),
    },
  ]

  if (modelPlazaEnabled.value) {
    items.push({
      key: 'pricing',
      label: t('portal.nav.pricing'),
      active: path === '/pricing' || path === '/model-plaza',
    })
  }

  items.push(
    {
      key: 'quickstart',
      label: t('portal.nav.quickstart'),
      active: path === '/quickstart' || path === '/agent-setup',
    },
    {
      key: 'docs',
      label: t('portal.nav.docs'),
      active: path === '/docs',
    },
    {
      key: 'status',
      label: t('portal.nav.status'),
      active: path === '/status',
    }
  )

  return items
})

async function handleNavClick(key: PortalNavItem['key']): Promise<void> {
  switch (key) {
    case 'home':
      await router.push('/')
      break
    case 'console':
      if (isAuthenticated.value) {
        await router.push(dashboardPath.value)
      } else {
        await openAuthModal('login', '/dashboard')
      }
      break
    case 'pricing':
      if (modelPlazaRequiresAuth.value && !isAuthenticated.value) {
        await openAuthModal('login', '/pricing')
      } else {
        await router.push('/pricing')
      }
      break
    case 'quickstart':
      await router.push('/quickstart')
      break
    case 'docs':
      await router.push('/docs')
      break
    case 'status':
      await router.push('/status')
      break
  }
}

async function handlePrimaryCta(): Promise<void> {
  if (isAuthenticated.value) {
    await router.push(dashboardPath.value)
  } else {
    await openAuthModal('login', '/dashboard')
  }
}

async function handleBellLoggedOut(): Promise<void> {
  await openAuthModal('login', '/dashboard')
}

async function handleMobileNavigate(key: PortalNavItem['key']): Promise<void> {
  mobileDrawerOpen.value = false
  await handleNavClick(key)
}

async function handleMobilePrimaryCta(): Promise<void> {
  mobileDrawerOpen.value = false
  await handlePrimaryCta()
}
</script>
