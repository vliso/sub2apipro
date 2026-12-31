<template>
  <AppLayout hide-page-header>
    <div data-testid="profile-shell" class="mx-auto max-w-[1040px] space-y-8">
      <!-- Page Header -->
      <VsvePageHeader
        :title="t('nav.personalSettings')"
        :subtitle="t('profileSettings.intro')"
      />

      <!-- Two-Column Layout: Sticky Left TOC (180px on xl+) + Stacked LayerCards -->
      <div class="grid grid-cols-1 gap-8 xl:grid-cols-[176px_minmax(0,1fr)]">
        <!-- Sticky TOC -->
        <aside class="hidden xl:block">
          <div class="sticky top-6 space-y-2">
            <p class="px-3 text-xs font-medium text-gray-400 dark:text-dark-500">
              {{ t('profileSettings.toc') }}
            </p>
            <nav class="border-l border-[var(--vsve-kumo-hairline)]" aria-label="Section navigation">
              <button
                v-for="item in tocItems"
                :key="item.id"
                type="button"
                class="-ml-px block w-full border-l-2 px-3 py-1.5 text-left text-[13px] transition-colors"
                :class="
                  activeSection === item.id
                    ? 'border-gray-950 font-semibold text-gray-950 dark:border-white dark:text-white'
                    : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-900 dark:text-dark-400 dark:hover:border-dark-600 dark:hover:text-gray-200'
                "
                @click="scrollToSection(item.id)"
              >
                {{ item.label }}
              </button>
            </nav>
          </div>
        </aside>

        <!-- Right Stacked LayerCards -->
        <div class="min-w-0 space-y-6">
          <!-- 1. Account -->
          <VsveLayerCard
            id="pf-account"
            :title="t('profileSettings.account')"
            :description="t('profileSettings.accountDesc')"
          >
            <template #icon>
              <Icon name="user" size="sm" />
            </template>
            <div class="vsve-profile-embed">
              <ProfileInfoCard
                :user="user"
                :linuxdo-enabled="linuxdoOAuthEnabled"
                :dingtalk-enabled="dingtalkOAuthEnabled"
                :oidc-enabled="oidcOAuthEnabled"
                :oidc-provider-name="oidcOAuthProviderName"
                :wechat-enabled="wechatOAuthEnabled"
                :wechat-open-enabled="wechatOAuthOpenEnabled"
                :wechat-mp-enabled="wechatOAuthMPEnabled"
              />
            </div>
          </VsveLayerCard>

          <!-- 2. Security -->
          <VsveLayerCard
            id="pf-security"
            :title="t('profileSettings.security')"
            :description="t('profileSettings.securityDesc')"
          >
            <template #icon>
              <Icon name="shield" size="sm" />
            </template>
            <div class="vsve-profile-embed divide-y divide-[var(--vsve-kumo-hairline)]">
              <ProfilePasswordForm />
              <ProfilePasskeyCard :enabled="passkeyEnabled" />
              <ProfileTotpCard />
            </div>
          </VsveLayerCard>

          <!-- 3. Usage & Balance Overview -->
          <VsveLayerCard
            id="pf-usage"
            :title="t('profileSettings.usage')"
            :description="t('profileSettings.usageDesc')"
          >
            <template #icon>
              <Icon name="chart" size="sm" />
            </template>
            <template #header-extra>
              <router-link
                v-if="!authStore.isSimpleMode"
                to="/wallet"
                class="inline-flex h-7 items-center rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2.5 text-xs font-medium text-gray-800 transition-colors hover:bg-[var(--vsve-kumo-recessed)] dark:text-gray-200"
              >
                {{ t('profileSettings.wallet') }}
              </router-link>
            </template>
            <div class="p-4">
              <VsveMetricStrip :items="accountMetrics" :cols="3" />
            </div>
          </VsveLayerCard>

          <!-- 4. Notifications & Preferences -->
          <VsveLayerCard
            id="pf-preferences"
            :title="t('profileSettings.preferences')"
            :description="t('profileSettings.preferencesDesc')"
          >
            <template #icon>
              <Icon name="cog" size="sm" />
            </template>
            <div class="divide-y divide-[var(--vsve-kumo-hairline)]">
              <div v-if="user && balanceLowNotifyEnabled" class="vsve-profile-embed">
                <ProfileBalanceNotifyCard
                  :enabled="user.balance_notify_enabled ?? true"
                  :threshold="user.balance_notify_threshold"
                  :extra-emails="user.balance_notify_extra_emails ?? []"
                  :system-default-threshold="systemDefaultThreshold"
                  :user-email="user.email"
                />
              </div>

              <!-- Appearance Theme Row -->
              <div class="flex flex-wrap items-center justify-between gap-4 px-5 py-4">
                <div>
                  <div class="text-sm font-medium text-gray-900 dark:text-white">
                    {{ t('profileSettings.appearance') }}
                  </div>
                  <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                    {{ t('profileSettings.appearanceDesc') }}
                  </p>
                </div>
                <VsveSegmentedTabs
                  :model-value="themeMode"
                  :options="themeOptions"
                  size="sm"
                  @update:model-value="setThemeMode($event as ThemeMode)"
                />
              </div>

              <!-- Language Row -->
              <div class="flex flex-wrap items-center justify-between gap-4 px-5 py-4">
                <div>
                  <div class="text-sm font-medium text-gray-900 dark:text-white">
                    {{ t('profileSettings.language') }}
                  </div>
                  <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                    {{ t('profileSettings.languageDesc') }}
                  </p>
                </div>
                <select
                  class="input w-auto max-w-full"
                  :aria-label="t('portal.nav.languageLabel')"
                  :value="locale"
                  :disabled="changingLocale"
                  @change="changeLanguage"
                >
                  <option v-for="item in availableLocales" :key="item.code" :value="item.code">{{ item.name }}</option>
                </select>
              </div>
            </div>
          </VsveLayerCard>

          <!-- 5. Contact Support (only if configured) -->
          <VsveLayerCard
            v-if="contactInfo"
            id="pf-support"
            :title="t('common.contactSupport')"
            :description="t('profileSettings.supportDesc')"
          >
            <template #icon>
              <Icon name="chat" size="sm" />
            </template>
            <div class="flex items-center justify-between gap-4 px-5 py-4">
              <span class="font-mono text-sm font-medium text-gray-900 dark:text-white">
                {{ contactInfo }}
              </span>
              <button
                type="button"
                class="inline-flex h-8 items-center rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3 text-xs font-medium text-gray-700 transition-colors hover:bg-[var(--vsve-kumo-recessed)] dark:text-gray-200"
                @click="copyContact"
              >
                {{ contactCopied ? t('profileSettings.copied') : t('profileSettings.copyContact') }}
              </button>
            </div>
          </VsveLayerCard>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Icon } from '@/components/icons'
import AppLayout from '@/components/layout/AppLayout.vue'
import VsvePageHeader from '@/components/console/VsvePageHeader.vue'
import VsveLayerCard from '@/components/console/VsveLayerCard.vue'
import VsveMetricStrip, { type VsveMetricItem } from '@/components/console/VsveMetricStrip.vue'
import VsveSegmentedTabs from '@/components/console/VsveSegmentedTabs.vue'
import ProfileBalanceNotifyCard from '@/components/user/profile/ProfileBalanceNotifyCard.vue'
import ProfileInfoCard from '@/components/user/profile/ProfileInfoCard.vue'
import ProfilePasswordForm from '@/components/user/profile/ProfilePasswordForm.vue'
import ProfileTotpCard from '@/components/user/profile/ProfileTotpCard.vue'
import ProfilePasskeyCard from '@/components/user/profile/ProfilePasskeyCard.vue'
import { isWeChatWebOAuthEnabled } from '@/api/auth'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useThemeMode, type ThemeMode } from '@/composables/useThemeMode'
import { formatSiteMoney } from '@/composables/useSiteCurrency'
import { availableLocales, setLocale } from '@/i18n'

const { t, locale } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { themeMode, setThemeMode } = useThemeMode()

const user = computed(() => authStore.user)
const changingLocale = ref(false)

async function changeLanguage(event: Event) {
  const select = event.target as HTMLSelectElement
  if (select.value === locale.value || changingLocale.value) return
  changingLocale.value = true
  try {
    const result = await setLocale(select.value)
    // Match the header switcher so server-localized data is also refreshed.
    if (result === 'saved') window.location.reload()
  } catch {
    appStore.showError(t('portal.nav.languageError'))
  } finally {
    select.value = locale.value
    changingLocale.value = false
  }
}

const contactInfo = ref('')
const contactCopied = ref(false)
const balanceLowNotifyEnabled = ref(false)
const systemDefaultThreshold = ref(0)
const linuxdoOAuthEnabled = ref(false)
const dingtalkOAuthEnabled = ref(false)
const wechatOAuthEnabled = ref(false)
const wechatOAuthOpenEnabled = ref<boolean | undefined>(undefined)
const wechatOAuthMPEnabled = ref<boolean | undefined>(undefined)
const oidcOAuthEnabled = ref(false)
const oidcOAuthProviderName = ref('OIDC')
const passkeyEnabled = ref(false)
const activeSection = ref('pf-account')

const tocItems = computed(() => {
  const list = [
    { id: 'pf-account', label: t('profileSettings.account') },
    { id: 'pf-security', label: t('profileSettings.security') },
    { id: 'pf-usage', label: t('profileSettings.usage') },
    { id: 'pf-preferences', label: t('profileSettings.preferenceShort') },
  ]
  if (contactInfo.value) {
    list.push({ id: 'pf-support', label: t('common.contactSupport') })
  }
  return list
})

const accountMetrics = computed<VsveMetricItem[]>(() => {
  const available = Number(user.value?.balance || 0)
  const frozen = Number(user.value?.frozen_balance || 0)
  const concurrency = Number(user.value?.concurrency || 0)
  return [
    {
      key: 'balance',
      label: t('profileSettings.balance'),
      value: formatSiteMoney(available, 2),
      subtext: t('profileSettings.balanceDesc'),
      dot: 'success',
    },
    {
      key: 'frozen',
      label: t('profileSettings.frozen'),
      value: formatSiteMoney(frozen, 2),
      subtext: t('profileSettings.frozenDesc'),
      dot: frozen > 0 ? 'warning' : 'neutral',
    },
    {
      key: 'concurrency',
      label: t('profileSettings.concurrency'),
      value: concurrency > 0 ? String(concurrency) : '—',
      subtext: t('profileSettings.concurrencyDesc'),
    },
  ]
})

const themeOptions = computed(() => [
  { value: 'light', label: t('profileSettings.light') },
  { value: 'dark', label: t('profileSettings.dark') },
  { value: 'system', label: t('profileSettings.system') },
])

function scrollToSection(id: string): void {
  activeSection.value = id
  const el = document.getElementById(id)
  el?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

async function copyContact(): Promise<void> {
  if (!contactInfo.value) return
  try {
    await navigator.clipboard.writeText(contactInfo.value)
    contactCopied.value = true
    setTimeout(() => {
      contactCopied.value = false
    }, 1800)
  } catch {
    // ignore clipboard errors
  }
}

let scrollContainerEl: HTMLElement | null = null

function updateActiveSectionOnScroll(): void {
  const ids = tocItems.value.map((item) => item.id)
  if (!ids.length) return
  const rootTop = scrollContainerEl ? scrollContainerEl.getBoundingClientRect().top : 0
  let current = ids[0]
  for (const id of ids) {
    const el = document.getElementById(id)
    if (!el) continue
    const offset = el.getBoundingClientRect().top - rootTop
    if (offset <= 140) {
      current = id
    }
  }
  activeSection.value = current
}

onMounted(async () => {
  scrollContainerEl = document.querySelector('main')
  scrollContainerEl?.addEventListener('scroll', updateActiveSectionOnScroll, { passive: true })

  const profileRefresh = authStore.refreshUser().catch((error) => {
    console.error('Failed to refresh profile:', error)
  })

  const settingsLoad = appStore.fetchPublicSettings()
    .then((settings) => {
      if (!settings) {
        return
      }
      contactInfo.value = settings.contact_info || ''
      balanceLowNotifyEnabled.value = settings.balance_low_notify_enabled ?? false
      systemDefaultThreshold.value = settings.balance_low_notify_threshold ?? 0
      linuxdoOAuthEnabled.value = settings.linuxdo_oauth_enabled ?? false
      dingtalkOAuthEnabled.value = settings.dingtalk_oauth_enabled ?? false
      wechatOAuthEnabled.value = isWeChatWebOAuthEnabled(settings)
      wechatOAuthOpenEnabled.value = typeof settings.wechat_oauth_open_enabled === 'boolean'
        ? settings.wechat_oauth_open_enabled
        : undefined
      wechatOAuthMPEnabled.value = typeof settings.wechat_oauth_mp_enabled === 'boolean'
        ? settings.wechat_oauth_mp_enabled
        : undefined
      oidcOAuthEnabled.value = settings.oidc_oauth_enabled ?? false
      oidcOAuthProviderName.value = settings.oidc_oauth_provider_name || 'OIDC'
      passkeyEnabled.value = settings.passkey_enabled === true
    })
    .catch((error) => {
      console.error('Failed to load settings:', error)
    })

  await Promise.all([profileRefresh, settingsLoad])
  updateActiveSectionOnScroll()
})

onBeforeUnmount(() => {
  scrollContainerEl?.removeEventListener('scroll', updateActiveSectionOnScroll)
  scrollContainerEl = null
})
</script>

<style scoped>
/* Flatten inner legacy .card borders inside VsveLayerCard so there are no triple-nested boxes */
.vsve-profile-embed :deep(.card) {
  border: 0 !important;
  border-radius: 0 !important;
  box-shadow: none !important;
  background: transparent !important;
}
</style>
