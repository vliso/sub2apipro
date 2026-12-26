<template>
  <header
    class="vsve-glass-header sticky top-0 z-50 h-16 shrink-0 border-b border-[var(--vsve-kumo-hairline)]"
  >
    <div
      class="relative flex h-full items-center justify-between gap-1 px-3 sm:gap-3 sm:px-5"
      :class="{ 'lg:grid lg:grid-cols-[minmax(max-content,1fr)_minmax(0,auto)_minmax(max-content,1fr)]': !appStore.backendModeEnabled }"
    >
      <!-- Left: Mobile Sidebar Toggle + Square V Logo + VSVE + Static Version -->
      <div class="flex min-w-0 items-center gap-1.5 sm:gap-2.5">
        <button
          type="button"
          class="inline-flex h-8 w-8 items-center justify-center rounded-lg text-gray-600 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-300 dark:hover:text-white sm:hidden"
          :aria-label="t('common.toggleMenu')"
          @click="toggleMobileSidebar"
        >
          <Icon :name="appStore.mobileOpen ? 'x' : 'menu'" size="md" />
        </button>

        <VsveBrandMark
          class="max-w-full overflow-hidden max-sm:hidden"
          :to="brandHomePath"
          size="md"
          :badge="isAdminRoute ? 'ADMIN' : ''"
        />

        <VersionBadge v-if="siteVersion" :version="siteVersion" class="hidden sm:block" />
      </div>

      <!-- Reserve space for the account controls before centering the links. -->
      <nav
        v-if="!appStore.backendModeEnabled"
        class="hidden min-w-0 items-center gap-0.5 overflow-x-auto overscroll-x-contain lg:flex xl:gap-1"
        aria-label="Primary"
      >
        <router-link
          v-for="link in centerNavLinks"
          :key="link.key"
          :to="link.to"
          class="shrink-0 whitespace-nowrap rounded-md px-2 py-1.5 text-[13.5px] font-medium transition-colors xl:px-3"
          :class="
            link.active
              ? 'bg-[var(--vsve-kumo-accent)] text-gray-950 font-semibold dark:text-white'
              : 'text-gray-500 hover:bg-[var(--vsve-kumo-recessed)]/70 hover:text-gray-950 dark:text-dark-400 dark:hover:text-white'
          "
        >
          {{ link.label }}
        </router-link>
      </nav>

      <!-- Right: Announcements + Site Changes + Currency + Theme + Language + Recharge CTA + User Pill -->
      <div class="flex shrink-0 items-center justify-end gap-0.5 sm:gap-2">
        <AnnouncementBell v-if="user" :key="user.id" />

        <SiteChangesPopover />

        <CurrencySwitcher />

        <VsveThemeSwitcher />

        <LocaleSwitcher />

        <SubscriptionProgressMini v-if="user && subscriptionFeatureEnabled" class="hidden 2xl:flex" />

        <!-- Solid Monochrome Recharge CTA -->
        <router-link
          v-if="user && !appStore.backendModeEnabled && !authStore.isSimpleMode"
          to="/wallet?tab=recharge"
          class="hidden h-7 items-center justify-center rounded-md bg-gray-950 px-3 text-xs font-medium text-white shadow-xs transition-colors hover:bg-gray-800 dark:bg-white dark:text-gray-950 dark:hover:bg-gray-200 sm:inline-flex"
        >
          {{ t('nav.recharge') }}
        </router-link>

        <!-- Compact User Pill & Dropdown -->
        <div v-if="user" ref="dropdownRef" class="relative">
          <button
            type="button"
            class="flex items-center gap-2 rounded-lg px-1.5 py-1 transition-colors hover:bg-[var(--vsve-kumo-recessed)]"
            :aria-label="t('common.userMenu')"
            @click="toggleDropdown"
          >
            <div class="flex h-7 w-7 items-center justify-center overflow-hidden rounded-md bg-gray-950 text-[11px] font-semibold text-white dark:bg-white dark:text-gray-950">
              <img
                v-if="avatarUrl"
                :src="avatarUrl"
                :alt="displayName"
                class="h-full w-full object-cover"
              />
              <span v-else>{{ userInitials }}</span>
            </div>
            <span class="hidden max-w-[110px] truncate text-[13px] font-medium text-gray-800 dark:text-dark-100 md:inline">
              {{ displayName }}
            </span>
            <Icon name="chevronDown" size="xs" class="hidden text-gray-400 md:block" />
          </button>

          <transition name="dropdown">
            <div v-if="dropdownOpen" class="dropdown right-0 mt-2 w-56">
              <!-- Account Summary + Balance -->
              <div class="border-b border-[var(--vsve-kumo-hairline)] px-3.5 py-3">
                <div class="flex items-center justify-between gap-2">
                  <span class="truncate text-sm font-semibold text-gray-900 dark:text-white">
                    {{ displayName }}
                  </span>
                  <span class="rounded bg-[var(--vsve-kumo-recessed)] px-1.5 py-0.5 text-[10px] font-medium text-gray-600 dark:text-dark-300">
                    {{ t('admin.users.roles.' + user.role) }}
                  </span>
                </div>
                <div class="mt-0.5 truncate text-xs text-gray-500 dark:text-dark-400">
                  {{ user.email }}
                </div>
                <div class="mt-2 flex items-center justify-between rounded-md bg-[var(--vsve-kumo-elevated)] px-2.5 py-1.5 text-xs ring-1 ring-[var(--vsve-kumo-hairline)]">
                  <span class="text-gray-500 dark:text-dark-400">{{ balanceAvailableText }}</span>
                  <span class="vsve-mono-num font-mono font-semibold text-gray-950 dark:text-white">
                    {{ formatHeaderMoney(availableBalance) }}
                  </span>
                </div>
                <div
                  v-if="frozenBalance > 0"
                  class="mt-1 flex items-center justify-between px-1 text-[11px] text-amber-600 dark:text-amber-300"
                >
                  <span>{{ balanceFrozenText }}</span>
                  <span class="vsve-mono-num font-mono">{{ formatHeaderMoney(frozenBalance) }}</span>
                </div>
              </div>

              <div class="py-1">
                <router-link
                  v-if="authStore.isAdmin"
                  :to="isAdminRoute ? '/dashboard' : '/admin/dashboard'"
                  class="dropdown-item"
                  @click="closeDropdown"
                >
                  <Icon :name="isAdminRoute ? 'home' : 'shield'" size="sm" />
                  {{ isAdminRoute ? t('nav.userWorkspace') : t('nav.adminConsole') }}
                </router-link>

                <router-link to="/profile" class="dropdown-item" @click="closeDropdown">
                  <Icon name="user" size="sm" />
                  {{ t('nav.personalSettings') }}
                </router-link>

                <router-link to="/keys" class="dropdown-item" @click="closeDropdown">
                  <Icon name="key" size="sm" />
                  {{ t('nav.apiKeysManage') }}
                </router-link>

                <router-link
                  v-if="!authStore.isSimpleMode"
                  to="/wallet"
                  class="dropdown-item"
                  @click="closeDropdown"
                >
                  <Icon name="creditCard" size="sm" />
                  {{ t('nav.wallet') }}
                </router-link>
              </div>

              <div v-if="showOnboardingButton" class="border-t border-[var(--vsve-kumo-hairline)] py-1">
                <button type="button" class="dropdown-item w-full" @click="handleReplayGuide">
                  <svg class="h-4 w-4" fill="currentColor" viewBox="0 0 24 24">
                    <path
                      d="M12 2a10 10 0 100 20 10 10 0 000-20zm0 14a1 1 0 110 2 1 1 0 010-2zm1.07-7.75c0-.6-.49-1.25-1.32-1.25-.7 0-1.22.4-1.43 1.02a1 1 0 11-1.9-.62A3.41 3.41 0 0111.8 5c2.02 0 3.25 1.4 3.25 2.9 0 2-1.83 2.55-2.43 3.12-.43.4-.47.75-.47 1.23a1 1 0 01-2 0c0-1 .16-1.82 1.1-2.7.69-.64 1.82-1.05 1.82-2.06z"
                    />
                  </svg>
                  {{ $t('onboarding.restartTour') }}
                </button>
              </div>

              <div class="border-t border-[var(--vsve-kumo-hairline)] py-1">
                <button
                  type="button"
                  class="dropdown-item w-full text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20"
                  @click="handleLogout"
                >
                  <svg
                    class="h-4 w-4"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="1.5"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M15.75 9V5.25A2.25 2.25 0 0013.5 3h-6a2.25 2.25 0 00-2.25 2.25v13.5A2.25 2.25 0 007.5 21h6a2.25 2.25 0 002.25-2.25V15M12 9l-3 3m0 0l3 3m-3-3h12.75"
                    />
                  </svg>
                  {{ t('nav.logout') }}
                </button>
              </div>
            </div>
          </transition>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore, useOnboardingStore } from '@/stores'
import CurrencySwitcher from '@/components/common/CurrencySwitcher.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import { formatSiteMoney } from '@/composables/useSiteCurrency'
import SubscriptionProgressMini from '@/components/common/SubscriptionProgressMini.vue'
import AnnouncementBell from '@/components/common/AnnouncementBell.vue'
import SiteChangesPopover from '@/components/common/SiteChangesPopover.vue'
import VersionBadge from '@/components/common/VersionBadge.vue'
import VsveBrandMark from '@/components/common/VsveBrandMark.vue'
import VsveThemeSwitcher from '@/components/navigation/VsveThemeSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const onboardingStore = useOnboardingStore()

const user = computed(() => authStore.user)
const dropdownOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const subscriptionFeatureEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.subscription))

const siteVersion = computed(() => appStore.siteVersion)
const isAdminRoute = computed(() => route.path.startsWith('/admin'))
const brandHomePath = computed(() =>
  appStore.backendModeEnabled ? (authStore.isAdmin ? '/admin/dashboard' : '/dashboard') : '/'
)
const consoleHomePath = computed(() => (authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))

const centerNavLinks = computed(() => {
  const path = route.path
  const isPortalOnly =
    path === '/' ||
    path === '/home' ||
    path.startsWith('/pricing') ||
    path.startsWith('/quickstart') ||
    path.startsWith('/docs') ||
    path.startsWith('/status')

  const links = [
    { key: 'home', label: t('portal.nav.home'), to: '/', active: path === '/' || path === '/home' },
    { key: 'console', label: t('portal.nav.console'), to: consoleHomePath.value, active: !isPortalOnly },
  ]
  if (modelPlazaEnabled.value) {
    links.push({
      key: 'pricing',
      label: t('portal.nav.models'),
      to: '/pricing?embedded=1',
      active: path.startsWith('/pricing'),
    })
  }
  links.push(
    { key: 'quickstart', label: t('portal.nav.quickstart'), to: '/quickstart', active: path.startsWith('/quickstart') },
    { key: 'docs', label: t('portal.nav.docs'), to: '/docs', active: path.startsWith('/docs') },
    { key: 'status', label: t('portal.nav.status'), to: '/status', active: path.startsWith('/status') }
  )
  return links
})

const avatarUrl = computed(() => user.value?.avatar_url?.trim() || '')
const availableBalance = computed(() => Number(user.value?.balance || 0))
const frozenBalance = computed(() => Number(user.value?.frozen_balance || 0))
const balanceAvailableText = computed(() =>
  t('common.availableBalance') === 'common.availableBalance' ? '可用余额' : t('common.availableBalance')
)
const balanceFrozenText = computed(() =>
  t('common.frozenBalance') === 'common.frozenBalance' ? '冻结金额' : t('common.frozenBalance')
)

const showOnboardingButton = computed(() => {
  return !authStore.isSimpleMode && user.value?.role === 'admin'
})

const userInitials = computed(() => {
  if (!user.value) return ''
  if (user.value.username) {
    return user.value.username.substring(0, 2).toUpperCase()
  }
  if (user.value.email) {
    return user.value.email.split('@')[0].substring(0, 2).toUpperCase()
  }
  return ''
})

const displayName = computed(() => {
  if (!user.value) return ''
  return user.value.username || user.value.email?.split('@')[0] || ''
})

function toggleMobileSidebar() {
  appStore.toggleMobileSidebar()
}

function toggleDropdown() {
  dropdownOpen.value = !dropdownOpen.value
}

function closeDropdown() {
  dropdownOpen.value = false
}

async function handleLogout() {
  closeDropdown()
  try {
    await authStore.logout()
  } catch (error) {
    console.error('Logout error:', error)
  }
  await router.push('/login')
}

function handleReplayGuide() {
  closeDropdown()
  onboardingStore.replay()
}

function formatHeaderMoney(value: number) {
  return formatSiteMoney(value, 2)
}

function handleClickOutside(event: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    closeDropdown()
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>
