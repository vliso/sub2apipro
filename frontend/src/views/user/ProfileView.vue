<template>
  <AppLayout hide-page-header>
    <div data-testid="profile-shell" class="mx-auto max-w-[1040px] space-y-8">
      <!-- Page Header -->
      <VsvePageHeader
        :title="isZh ? '个人设置' : 'Personal Settings'"
        :subtitle="isZh ? '管理你的账户身份、安全策略、用量限额与界面偏好。' : 'Manage your account identity, security, usage limits, and preferences.'"
      />

      <!-- Two-Column Layout: Sticky Left TOC (180px on xl+) + Stacked LayerCards -->
      <div class="grid grid-cols-1 gap-8 xl:grid-cols-[176px_minmax(0,1fr)]">
        <!-- Sticky TOC -->
        <aside class="hidden xl:block">
          <div class="sticky top-6 space-y-2">
            <p class="px-3 text-xs font-medium text-gray-400 dark:text-dark-500">
              {{ isZh ? '本页目录' : 'On this page' }}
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
            :title="isZh ? '账户' : 'Account'"
            :description="isZh ? '你的身份信息与第三方登录绑定。' : 'Your account identity and linked sign-in providers.'"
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
            :title="isZh ? '安全' : 'Security'"
            :description="isZh ? '登录密码、Passkey 无密码凭证与两步验证保护。' : 'Password management, Passkeys, and two-factor authentication.'"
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
            :title="isZh ? '用量与限额' : 'Usage & Balance'"
            :description="isZh ? '实时账户可用余额、冻结金额与并发配额。' : 'Live available balance, reserved funds, and concurrency limit.'"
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
                {{ isZh ? '进入钱包管理' : 'Open Wallet' }}
              </router-link>
            </template>
            <div class="p-4">
              <VsveMetricStrip :items="accountMetrics" :cols="3" />
            </div>
          </VsveLayerCard>

          <!-- 4. Notifications & Preferences -->
          <VsveLayerCard
            id="pf-preferences"
            :title="isZh ? '通知与偏好' : 'Notifications & Preferences'"
            :description="isZh ? '配置余额预警提醒以及外观主题与界面语言。' : 'Configure low-balance alerts, appearance theme, and language.'"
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
                    {{ isZh ? '外观主题' : 'Appearance Theme' }}
                  </div>
                  <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                    {{ isZh ? '在浅色、深色或跟随系统自动切换之间选择。' : 'Choose light, dark, or match your system preference.' }}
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
                    {{ isZh ? '界面语言' : 'Interface Language' }}
                  </div>
                  <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                    {{ isZh ? '切换控制台显示语言。' : 'Switch console display language.' }}
                  </p>
                </div>
                <VsveSegmentedTabs
                  :model-value="currentLang"
                  :options="languageOptions"
                  size="sm"
                  @update:model-value="handleLocaleChange"
                />
              </div>
            </div>
          </VsveLayerCard>

          <!-- 5. Contact Support (only if configured) -->
          <VsveLayerCard
            v-if="contactInfo"
            id="pf-support"
            :title="t('common.contactSupport')"
            :description="isZh ? '遇到接入、计费或配额问题时可通过以下方式联系支持。' : 'Reach out for API integration, billing, or quota assistance.'"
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
                {{ contactCopied ? (isZh ? '已复制' : 'Copied') : (isZh ? '复制联系方式' : 'Copy') }}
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
import { setLocale } from '@/i18n'

const { t, locale } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { themeMode, setThemeMode } = useThemeMode()

const user = computed(() => authStore.user)
const isZh = computed(() => locale.value.toLowerCase().startsWith('zh'))
const currentLang = computed(() => (isZh.value ? 'zh' : 'en'))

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
    { id: 'pf-account', label: isZh.value ? '账户' : 'Account' },
    { id: 'pf-security', label: isZh.value ? '安全' : 'Security' },
    { id: 'pf-usage', label: isZh.value ? '用量与限额' : 'Usage & Balance' },
    { id: 'pf-preferences', label: isZh.value ? '通知与偏好' : 'Preferences' },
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
      label: isZh.value ? '当前可用余额' : 'Available Balance',
      value: formatSiteMoney(available, 2),
      subtext: isZh.value ? '按实际 Token 消耗扣除' : 'Deducted by actual token usage',
      dot: 'success',
    },
    {
      key: 'frozen',
      label: isZh.value ? '冻结金额' : 'Reserved Balance',
      value: formatSiteMoney(frozen, 2),
      subtext: isZh.value ? '未结算预占或待审核额度' : 'Pending settlement or hold',
      dot: frozen > 0 ? 'warning' : 'neutral',
    },
    {
      key: 'concurrency',
      label: isZh.value ? '并发上限' : 'Concurrency Limit',
      value: concurrency > 0 ? String(concurrency) : '—',
      subtext: isZh.value ? '单账户同时处理请求数' : 'Max in-flight requests',
    },
  ]
})

const themeOptions = computed(() => [
  { value: 'light', label: isZh.value ? '浅色' : 'Light' },
  { value: 'dark', label: isZh.value ? '深色' : 'Dark' },
  { value: 'system', label: isZh.value ? '自动' : 'System' },
])

const languageOptions = [
  { value: 'zh', label: '简体中文' },
  { value: 'en', label: 'English' },
]

function handleLocaleChange(next: string): void {
  setLocale(next === 'en' ? 'en' : 'zh')
}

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
