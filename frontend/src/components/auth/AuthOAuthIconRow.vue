<template>
  <div v-if="visibleProviders.length > 0" class="space-y-4">
    <!-- Centered minimalist square OAuth icon row (llmoxy.com style) -->
    <div class="flex flex-wrap items-center justify-center gap-2.5">
      <button
        v-for="item in visibleProviders"
        :key="item.provider"
        type="button"
        :disabled="disabled || item.unavailable"
        :title="item.tooltip"
        :aria-label="item.label"
        class="inline-flex h-10 w-10 items-center justify-center rounded-lg border border-gray-200 bg-white text-gray-800 transition-colors hover:border-gray-400 hover:bg-gray-50 focus:outline-none focus:ring-1 focus:ring-gray-900 disabled:cursor-not-allowed disabled:opacity-45 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-100 dark:hover:border-dark-500 dark:hover:bg-dark-800 dark:focus:ring-dark-200"
        @click="handleStart(item.provider)"
      >
        <!-- GitHub -->
        <GitHubMark v-if="item.provider === 'github'" class="h-[18px] w-[18px]" />

        <!-- Google -->
        <GoogleMark v-else-if="item.provider === 'google'" class="h-[18px] w-[18px]" />

        <!-- Linux.do -->
        <svg
          v-else-if="item.provider === 'linuxdo'"
          class="h-[18px] w-[18px]"
          viewBox="0 0 16 16"
          aria-hidden="true"
        >
          <path
            d="m7.44,0s.09,0,.13,0c.09,0,.19,0,.28,0,.14,0,.29,0,.43,0,.09,0,.18,0,.27,0q.12,0,.25,0t.26.08c.15.03.29.06.44.08,1.97.38,3.78,1.47,4.95,3.11.04.06.09.12.13.18.67.96,1.15,2.11,1.3,3.28q0,.19.09.26c0,.15,0,.29,0,.44,0,.04,0,.09,0,.13,0,.09,0,.19,0,.28,0,.14,0,.29,0,.43,0,.09,0,.18,0,.27,0,.08,0,.17,0,.25q0,.19-.08.26c-.03.15-.06.29-.08.44-.38,1.97-1.47,3.78-3.11,4.95-.06.04-.12.09-.18.13-.96.67-2.11,1.15-3.28,1.3q-.19,0-.26.09c-.15,0-.29,0-.44,0-.04,0-.09,0-.13,0-.09,0-.19,0-.28,0-.14,0-.29,0,.43,0-.09,0-.18,0-.27,0-.08,0-.17,0-.25,0q-.19,0-.26-.08c-.15-.03-.29-.06-.44-.08-1.97-.38-3.78-1.47-4.95-3.11q-.07-.09-.13-.18c-.67-.96-1.15-2.11-1.3-3.28q0-.19-.09-.26c0-.15,0-.29,0-.44,0-.04,0-.09,0-.13,0-.09,0-.19,0-.28,0-.14,0-.29,0-.43,0-.09,0-.18,0-.27,0-.08,0-.17,0-.25q0-.19.08-.26c.03-.15.06-.29.08-.44.38-1.97,1.47-3.78,3.11-4.95.06-.04.12-.09.18-.13C4.42.73,5.57.26,6.74.1,7,.07,7.15,0,7.44,0Z"
            fill="#EFEFEF"
          />
          <path
            d="m1.27,11.33h13.45c-.94,1.89-2.51,3.21-4.51,3.88-1.99.59-3.96.37-5.8-.57-1.25-.7-2.67-1.9-3.14-3.3Z"
            fill="#FEB005"
          />
          <path
            d="m12.54,1.99c.87.7,1.82,1.59,2.18,2.68H1.27c.87-1.74,2.33-3.13,4.2-3.78,2.44-.79,5-.47,7.07,1.1Z"
            fill="#1D1D1F"
          />
        </svg>

        <!-- WeChat -->
        <svg
          v-else-if="item.provider === 'wechat'"
          class="h-[18px] w-[18px]"
          viewBox="0 0 24 24"
          fill="currentColor"
          aria-hidden="true"
        >
          <path
            d="M8.69 4C4.99 4 2 6.53 2 9.65c0 1.79.99 3.39 2.54 4.44l-.64 1.93 2.23-1.12c.8.24 1.66.39 2.56.39.28 0 .56-.02.83-.05-.18-.57-.28-1.17-.28-1.8 0-3.36 3.19-6.09 7.12-6.09.26 0 .52.02.77.04C16.41 5.38 12.88 4 8.69 4zm-2.2 2.95c.51 0 .92.41.92.92s-.41.92-.92.92-.92-.41-.92-.92.41-.92.92-.92zm4.45 0c.51 0 .92.41.92.92s-.41.92-.92.92-.92-.41-.92-.92.41-.92.92-.92zm5.42 1.8c-3.31 0-6 2.26-6 5.05s2.69 5.05 6 5.05c.72 0 1.42-.11 2.06-.31l1.88.94-.54-1.62c1.59-.9 2.6-2.38 2.6-4.06 0-2.79-2.69-5.05-6-5.05zm-1.99 2.48c.43 0 .78.35.78.78s-.35.78-.78.78-.78-.35-.78-.78.35-.78.78-.78zm3.98 0c.43 0 .78.35.78.78s-.35.78-.78.78-.78-.35-.78-.78.35-.78.78-.78z"
          />
        </svg>

        <!-- DingTalk -->
        <svg
          v-else-if="item.provider === 'dingtalk'"
          class="h-[18px] w-[18px]"
          viewBox="0 0 24 24"
          fill="currentColor"
          aria-hidden="true"
        >
          <path
            d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm4.32 10.76c-.18.43-.78 1.54-1.74 2.86l.74.02-1.88 2.92.43-1.98h-.98l.85-2.33c-.76.14-1.66.05-2.39-.34-.74-.39-1.15-1.02-1.26-1.48.55.28 1.41.48 2.29.36-.97-.49-1.78-1.27-2.15-2.16-.17-.42-.14-.72-.14-.72s1.25.63 2.63.84c-.88-.68-1.69-1.66-1.91-2.67-.11-.51.03-.83.03-.83s1.96 1.25 4.21 2.09c1.25.47 1.65 1.13 1.27 2.02z"
          />
        </svg>

        <!-- GeeTest OneLogin (本机号码一键登录) -->
        <svg
          v-else-if="item.provider === 'geetest_onelogin'"
          class="h-[18px] w-[18px]"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <rect x="6" y="2.5" width="12" height="19" rx="2.5" />
          <path d="M10.5 18h3" />
          <path d="M9.5 8.5l2 2 3.5-3.5" />
        </svg>

        <!-- OIDC -->
        <span
          v-else
          class="text-xs font-semibold uppercase tracking-tight"
        >
          {{ oidcInitial }}
        </span>
      </button>
    </div>

    <!-- Centered hairline OR divider -->
    <div class="flex items-center gap-3">
      <div class="h-px flex-1 bg-gray-200 dark:bg-dark-700" />
      <span class="text-xs font-medium text-gray-400 dark:text-dark-400">
        {{ t('auth.modal.orDivider') }}
      </span>
      <div class="h-px flex-1 bg-gray-200 dark:bg-dark-700" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import GitHubMark from './GitHubMark.vue'
import GoogleMark from './GoogleMark.vue'
import {
  isWeChatWebOAuthEnabled,
  resolveWeChatOAuthStart,
  type OAuthLoginProvider,
  type OAuthLoginStart,
} from '@/api/auth'
import type { PublicSettings } from '@/types'
import { sanitizeAuthRedirect } from '@/composables/useAuthModal'
import { resolveAffiliateReferralCode, storeOAuthAffiliateCode } from '@/utils/oauthAffiliate'

const EMAIL_OAUTH_PENDING_PROVIDER_KEY = 'email_oauth_pending_provider'

const props = defineProps<{
  settings: PublicSettings | null
  disabled?: boolean
  affCode?: string
  promoCode?: string
}>()

const emit = defineEmits<{
  start: [request: OAuthLoginStart]
  onelogin: []
}>()

const route = useRoute()
const { t } = useI18n()

type QuickAuthProvider = OAuthLoginProvider | 'geetest_onelogin'

interface ProviderButtonItem {
  provider: QuickAuthProvider
  label: string
  tooltip: string
  unavailable?: boolean
}

const wechatResolved = computed(() => resolveWeChatOAuthStart(props.settings))

const oidcProviderName = computed(() => {
  const raw = props.settings?.oidc_oauth_provider_name?.trim()
  return raw || 'OIDC'
})

const oidcInitial = computed(() => oidcProviderName.value.charAt(0).toUpperCase() || 'O')

const visibleProviders = computed<ProviderButtonItem[]>(() => {
  const s = props.settings
  if (!s || s.backend_mode_enabled) {
    return []
  }

  const list: ProviderButtonItem[] = []
  if (s.github_oauth_enabled) {
    const label = t('auth.emailOAuth.signIn', { providerName: 'GitHub' })
    list.push({ provider: 'github', label, tooltip: label })
  }
  if (s.google_oauth_enabled) {
    const label = t('auth.emailOAuth.signIn', { providerName: 'Google' })
    list.push({ provider: 'google', label, tooltip: label })
  }
  if (s.linuxdo_oauth_enabled) {
    const label = t('auth.linuxdo.signIn')
    list.push({ provider: 'linuxdo', label, tooltip: label })
  }
  if (isWeChatWebOAuthEnabled(s)) {
    const label = t('auth.oidc.signIn', { providerName: t('auth.wechatProviderName') })
    const unavailable = wechatResolved.value.mode === null
    list.push({ provider: 'wechat', label, tooltip: label, unavailable })
  }
  if (s.dingtalk_oauth_enabled) {
    const label = t('auth.dingtalk.signIn')
    list.push({ provider: 'dingtalk', label, tooltip: label })
  }
  if (s.oidc_oauth_enabled) {
    const label = t('auth.oidc.signIn', { providerName: oidcProviderName.value })
    list.push({ provider: 'oidc', label, tooltip: label })
  }
  if (s.geetest_onelogin_enabled && s.geetest_onelogin_app_id?.trim()) {
    const label = t('auth.geetestOneLogin.signIn')
    list.push({ provider: 'geetest_onelogin', label, tooltip: label })
  }
  return list
})

function handleStart(provider: QuickAuthProvider): void {
  if (props.disabled) return
  if (provider === 'geetest_onelogin') {
    emit('onelogin')
    return
  }

  const redirectTo = sanitizeAuthRedirect(route.query.redirect) || '/dashboard'
  const affiliateCode = resolveAffiliateReferralCode(
    props.affCode,
    route.query.aff,
    route.query.aff_code
  )
  storeOAuthAffiliateCode(affiliateCode)

  const params: Record<string, string> = { redirect: redirectTo }
  if (affiliateCode) {
    params.aff_code = affiliateCode
  }
  const promo = props.promoCode?.trim()
  if (promo && (provider === 'github' || provider === 'google' || provider === 'linuxdo')) {
    params.promo_code = promo
  }

  if (provider === 'github' || provider === 'google') {
    window.sessionStorage.setItem(EMAIL_OAUTH_PENDING_PROVIDER_KEY, provider)
  }

  if (provider === 'wechat') {
    if (!wechatResolved.value.mode) return
    params.mode = wechatResolved.value.mode
  }

  emit('start', { provider, params })
}
</script>
