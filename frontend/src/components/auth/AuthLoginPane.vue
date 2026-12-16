<template>
  <div class="space-y-5">
    <!-- Header -->
    <div class="text-center">
      <h2 class="text-xl font-semibold tracking-tight text-gray-900 dark:text-white">
        {{ t('auth.modal.loginTitle', { siteName }) }}
      </h2>
      <p class="mt-1.5 text-sm text-gray-500 dark:text-dark-400">
        {{ t('auth.modal.loginSubtitle') }}
      </p>
    </div>

    <!-- Top Square OAuth Icon Row (auto-hidden when none enabled) -->
    <AuthOAuthIconRow
      :settings="settings"
      :disabled="authActionDisabled"
      @start="handleOAuthStart"
      @onelogin="handleGeetestOneLogin"
    />

    <!-- Login Form -->
    <form class="space-y-4" @submit.prevent="handleLogin">
      <p v-if="errors.login" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ errors.login }}</p>
      <!-- Username or Email -->
      <div>
        <label for="vsve-login-identifier" class="mb-1.5 block text-xs font-medium text-gray-700 dark:text-dark-200">
          {{ loginAllowUsername ? t('auth.modal.identifierLabel') : t('auth.emailLabel') }}
        </label>
        <input
          id="vsve-login-identifier"
          v-model="formData.identifier"
          :type="loginAllowUsername ? 'text' : 'email'"
          required
          autofocus
          :autocomplete="loginAllowUsername ? 'username' : 'email'"
          :disabled="authActionDisabled"
          class="input h-10 text-sm"
          :class="{ 'input-error': Boolean(errors.identifier) }"
          :placeholder="loginAllowUsername ? t('auth.modal.identifierPlaceholder') : t('auth.emailPlaceholder')"
        />
        <p v-if="errors.identifier" class="mt-1 text-xs text-red-600 dark:text-red-400">
          {{ errors.identifier }}
        </p>
      </div>

      <!-- Password -->
      <div>
        <div class="mb-1.5 flex items-center justify-between">
          <label for="vsve-login-password" class="block text-xs font-medium text-gray-700 dark:text-dark-200">
            {{ t('auth.passwordLabel') }}
          </label>
          <button
            v-if="passwordResetEnabled && !backendModeEnabled"
            type="button"
            class="text-xs font-medium text-gray-500 transition-colors hover:text-gray-900 dark:text-dark-400 dark:hover:text-white"
            @click="emit('switch-mode', 'reset')"
          >
            {{ t('auth.forgotPassword') }}
          </button>
        </div>
        <div class="relative">
          <input
            id="vsve-login-password"
            v-model="formData.password"
            :type="showPassword ? 'text' : 'password'"
            required
            autocomplete="current-password"
            :disabled="authActionDisabled"
            class="input h-10 pr-10 text-sm"
            :class="{ 'input-error': Boolean(errors.password) }"
            :placeholder="t('auth.passwordPlaceholder')"
          />
          <button
            type="button"
            :disabled="authActionDisabled"
            class="absolute inset-y-0 right-0 flex items-center pr-3 text-gray-400 transition-colors hover:text-gray-700 dark:hover:text-dark-200"
            @click="showPassword = !showPassword"
          >
            <Icon :name="showPassword ? 'eyeOff' : 'eye'" size="sm" />
          </button>
        </div>
        <p v-if="errors.password" class="mt-1 text-xs text-red-600 dark:text-red-400">
          {{ errors.password }}
        </p>
      </div>

      <!-- Embedded Human Verification (when enabled & captcha_on_login !== false) -->
      <div v-if="loginCaptchaEnabled" class="space-y-1.5">
        <span
          v-if="hasInlineCaptchaWidget"
          class="block text-xs font-medium text-gray-600 dark:text-dark-300"
        >
          {{ t('auth.modal.humanVerification') }}
        </span>
        <div
          :class="
            hasInlineCaptchaWidget
              ? 'rounded-lg border border-gray-200 bg-gray-50/70 p-2.5 dark:border-dark-700 dark:bg-dark-800/60'
              : ''
          "
        >
          <CaptchaChallenge
            ref="captchaRef"
            :turnstile-enabled="turnstileEnabled"
            :turnstile-site-key="turnstileSiteKey"
            :geetest-enabled="geetestCaptchaEnabled"
            :geetest-captcha-id="geetestCaptchaId"
            :geetest-product="geetestCaptchaProduct"
            :tencent-enabled="tencentCaptchaEnabled"
            :tencent-app-id="tencentCaptchaAppId"
            :tencent-region="tencentCaptchaRegion"
            :aliyun-enabled="aliyunCaptchaEnabled"
            :aliyun-scene-id="aliyunCaptchaSceneId"
            :aliyun-prefix="aliyunCaptchaPrefix"
            :aliyun-region="aliyunCaptchaRegion"
            @verify="onCaptchaVerify"
            @geetest-verify="onGeetestVerify"
            @expire="onCaptchaExpire"
            @error="onCaptchaError"
          />
        </div>
        <p v-if="errors.captcha" class="text-xs text-red-600 dark:text-red-400">
          {{ errors.captcha }}
        </p>
      </div>

      <!-- Login Agreement Prompt -->
      <LoginAgreementPrompt
        v-if="loginAgreementEnabled"
        :accepted="agreementAccepted"
        :documents="loginAgreementDocuments"
        :mode="loginAgreementMode"
        :updated-at="loginAgreementUpdatedAt"
        :visible="showAgreementModal"
        @accept="acceptLoginAgreement"
        @reject="rejectLoginAgreement"
        @open="showAgreementModal = true"
      />

      <!-- Primary Submit Button: "继续 ->" (Star Border) -->
      <button
        type="submit"
        :disabled="authActionDisabled || (loginCaptchaEnabled && inlineProofMissing)"
        class="vsve-star-btn vsve-star-btn--rect w-full"
      >
        <span class="vsve-star-inner h-10 px-4 text-sm">
          <svg
            v-if="isLoading"
            class="h-4 w-4 animate-spin"
            fill="none"
            viewBox="0 0 24 24"
          >
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
            <path
              class="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
            />
          </svg>
          <span>{{ isLoading ? t('auth.signingIn') : t('auth.modal.continueAction') }}</span>
          <span v-if="!isLoading" aria-hidden="true" class="text-xs leading-none">&rarr;</span>
        </span>
      </button>

      <!-- Optional Passkey Login -->
      <button
        v-if="showPasskeyLogin"
        type="button"
        :disabled="authActionDisabled"
        class="btn btn-secondary h-9 w-full text-xs"
        @click="handlePasskeyLogin"
      >
        <Icon name="key" size="sm" class="mr-1.5" />
        {{ passkeyLoading ? t('auth.passkeySigningIn') : t('auth.passkeySignIn') }}
      </button>
    </form>

    <!-- Bottom Mode Switch -->
    <p
      v-if="!backendModeEnabled && settingsLoaded && registrationEnabled"
      class="border-t border-gray-100 pt-4 text-center text-xs text-gray-500 dark:border-dark-800 dark:text-dark-400"
    >
      {{ t('auth.dontHaveAccount') }}
      <button
        type="button"
        class="ml-1 font-semibold text-gray-900 underline-offset-4 hover:underline dark:text-white"
        @click="emit('switch-mode', 'register')"
      >
        {{ t('auth.signUp') }}
      </button>
    </p>

    <!-- TOTP 2FA Modal -->
    <TotpLoginModal
      v-if="show2FAModal"
      ref="totpModalRef"
      :temp-token="totpTempToken"
      :user-email-masked="totpUserEmailMasked"
      @verify="handle2FAVerify"
      @cancel="handle2FACancel"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import AuthOAuthIconRow from './AuthOAuthIconRow.vue'
import LoginAgreementPrompt from './LoginAgreementPrompt.vue'
import TotpLoginModal from './TotpLoginModal.vue'
import CaptchaChallenge from '@/components/CaptchaChallenge.vue'
import type { GeetestValidateResult } from '@/components/GeetestCaptchaWidget.vue'
import { triggerGeetestOneLogin } from '@/utils/geetestOneLogin'
import Icon from '@/components/icons/Icon.vue'
import { useAuthStore, useAppStore } from '@/stores'
import {
  buildOAuthLoginStartURL,
  isTotp2FARequired,
  startOAuthLogin,
  type OAuthLoginStart,
} from '@/api/auth'
import type {
  ActionCaptchaRequestProof,
  LoginAgreementDocument,
  PublicSettings,
  TotpLoginResponse,
} from '@/types'
import type { AuthModalMode } from '@/composables/useAuthModal'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { clearAllAffiliateReferralCodes } from '@/utils/oauthAffiliate'

const LOGIN_AGREEMENT_STORAGE_KEY = 'sub2api_login_agreement_consent'

const props = defineProps<{
  settings: PublicSettings | null
  settingsLoaded: boolean
  siteName: string
}>()

const emit = defineEmits<{
  'switch-mode': [mode: AuthModalMode]
  authenticated: []
}>()

const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()

const isLoading = ref(false)
const passkeyLoading = ref(false)
const showPassword = ref(false)

const formData = reactive({
  identifier: '',
  password: '',
})

const errors = reactive({
  login: '',
  identifier: '',
  password: '',
  captcha: '',
})

// ==================== Derived Settings ====================

const loginAllowUsername = computed(() => props.settings?.login_allow_username !== false)
const registrationEnabled = computed(() => props.settings?.registration_enabled === true)
const passwordResetEnabled = computed(() => props.settings?.password_reset_enabled === true)
const backendModeEnabled = computed(() => props.settings?.backend_mode_enabled === true)
const passkeyEnabled = computed(() => props.settings?.passkey_enabled === true)

const turnstileEnabled = computed(
  () => props.settings?.turnstile_enabled === true && Boolean(props.settings?.turnstile_site_key)
)
const turnstileSiteKey = computed(() => props.settings?.turnstile_site_key || '')
const tencentCaptchaEnabled = computed(
  () =>
    props.settings?.tencent_captcha_enabled === true &&
    Boolean(props.settings?.tencent_captcha_app_id)
)
const tencentCaptchaAppId = computed(() => props.settings?.tencent_captcha_app_id || '')
const tencentCaptchaRegion = computed(() => props.settings?.tencent_captcha_region || 'cn')
const aliyunCaptchaEnabled = computed(
  () =>
    props.settings?.aliyun_captcha_enabled === true &&
    Boolean(props.settings?.aliyun_captcha_scene_id) &&
    Boolean(props.settings?.aliyun_captcha_prefix)
)
const aliyunCaptchaSceneId = computed(() => props.settings?.aliyun_captcha_scene_id || '')
const aliyunCaptchaPrefix = computed(() => props.settings?.aliyun_captcha_prefix || '')
const aliyunCaptchaRegion = computed(() => props.settings?.aliyun_captcha_region || 'cn')
const geetestCaptchaEnabled = computed(
  () =>
    props.settings?.geetest_captcha_enabled === true &&
    Boolean(props.settings?.geetest_captcha_id)
)
const geetestCaptchaId = computed(() => props.settings?.geetest_captcha_id || '')
const geetestCaptchaProduct = computed(() => props.settings?.geetest_captcha_product || 'float')
const geetestInlineActive = computed(
  () => geetestCaptchaEnabled.value && geetestCaptchaProduct.value !== 'bind'
)
const geetestBindActive = computed(
  () => geetestCaptchaEnabled.value && geetestCaptchaProduct.value === 'bind'
)

const oauthActionCaptchaActive = computed(
  () => tencentCaptchaEnabled.value || aliyunCaptchaEnabled.value
)
const actionCaptchaProviderActive = computed(
  () => oauthActionCaptchaActive.value || geetestBindActive.value
)
const anyCaptchaProviderActive = computed(
  () => turnstileEnabled.value || geetestInlineActive.value || actionCaptchaProviderActive.value
)
const loginCaptchaEnabled = computed(
  () => anyCaptchaProviderActive.value && props.settings?.captcha_on_login !== false
)
const hasInlineCaptchaWidget = computed(
  () => turnstileEnabled.value || aliyunCaptchaEnabled.value || geetestInlineActive.value
)

// ==================== Captcha State ====================

const captchaRef = ref<InstanceType<typeof CaptchaChallenge> | null>(null)
const captchaToken = ref('')
const tencentRandstr = ref('')
const geetestProof = ref<GeetestValidateResult | null>(null)

const inlineProofMissing = computed(
  () =>
    (turnstileEnabled.value && !captchaToken.value) ||
    (geetestInlineActive.value && !geetestProof.value)
)

function onCaptchaVerify(token: string, randstr = ''): void {
  captchaToken.value = token
  tencentRandstr.value = randstr
  errors.captcha = ''
}

function onGeetestVerify(proof: GeetestValidateResult): void {
  geetestProof.value = proof
  errors.captcha = ''
}

function onCaptchaExpire(): void {
  captchaToken.value = ''
  tencentRandstr.value = ''
  geetestProof.value = null
  errors.captcha = t('auth.turnstileExpired')
}

function onCaptchaError(): void {
  captchaToken.value = ''
  tencentRandstr.value = ''
  geetestProof.value = null
  errors.captcha = t('auth.turnstileFailed')
}

function resetCaptchaProof(): void {
  captchaRef.value?.reset()
  captchaToken.value = ''
  tencentRandstr.value = ''
  geetestProof.value = null
  errors.captcha = ''
}

async function acquireLoginActionProof(): Promise<boolean> {
  if (!loginCaptchaEnabled.value || !actionCaptchaProviderActive.value) {
    return true
  }
  const proof = await captchaRef.value?.verifyAction()
  if (!proof) return false
  captchaToken.value = proof.token
  tencentRandstr.value = proof.randstr
  if (proof.geetest) {
    geetestProof.value = proof.geetest
  }
  return true
}

// ==================== Login Agreement ====================

const loginAgreementEnabled = ref(false)
const loginAgreementMode = ref<'modal' | 'checkbox' | string>('modal')
const loginAgreementUpdatedAt = ref('')
const loginAgreementRevision = ref('')
const loginAgreementDocuments = ref<LoginAgreementDocument[]>([])
const agreementAccepted = ref(true)
const showAgreementModal = ref(false)

function hasAcceptedLoginAgreement(revision: string): boolean {
  if (!revision) return false
  try {
    const raw = localStorage.getItem(LOGIN_AGREEMENT_STORAGE_KEY)
    if (!raw) return false
    const parsed = JSON.parse(raw) as { revision?: string }
    return parsed.revision === revision
  } catch {
    return false
  }
}

function syncLoginAgreement(s: PublicSettings | null): void {
  if (!s) {
    loginAgreementEnabled.value = false
    agreementAccepted.value = true
    return
  }
  const docs = Array.isArray(s.login_agreement_documents)
    ? s.login_agreement_documents.filter((doc) => doc.title?.trim())
    : []
  loginAgreementDocuments.value = docs
  loginAgreementEnabled.value = s.login_agreement_enabled === true && docs.length > 0
  loginAgreementMode.value = s.login_agreement_mode === 'checkbox' ? 'checkbox' : 'modal'
  loginAgreementUpdatedAt.value = s.login_agreement_updated_at || ''
  loginAgreementRevision.value =
    s.login_agreement_revision ||
    `${loginAgreementUpdatedAt.value}:${docs.map((d) => `${d.id}:${d.title}`).join('|')}`

  agreementAccepted.value =
    !loginAgreementEnabled.value || hasAcceptedLoginAgreement(loginAgreementRevision.value)
  showAgreementModal.value =
    loginAgreementEnabled.value &&
    !agreementAccepted.value &&
    loginAgreementMode.value !== 'checkbox'
}

watch(
  () => props.settings,
  (s) => syncLoginAgreement(s),
  { immediate: true }
)

function acceptLoginAgreement(): void {
  if (loginAgreementRevision.value) {
    localStorage.setItem(
      LOGIN_AGREEMENT_STORAGE_KEY,
      JSON.stringify({
        revision: loginAgreementRevision.value,
        accepted_at: new Date().toISOString(),
      })
    )
  }
  agreementAccepted.value = true
  showAgreementModal.value = false
}

function rejectLoginAgreement(): void {
  localStorage.removeItem(LOGIN_AGREEMENT_STORAGE_KEY)
  agreementAccepted.value = false
  showAgreementModal.value = false
  appStore.showWarning(t('legal.loginAgreementPrompt.loginRejectedWarning'))
}

const agreementGateActive = computed(
  () => loginAgreementEnabled.value && !agreementAccepted.value
)

const authActionDisabled = computed(
  () =>
    isLoading.value ||
    passkeyLoading.value ||
    !props.settingsLoaded ||
    agreementGateActive.value
)

const showPasskeyLogin = computed(
  () =>
    passkeyEnabled.value &&
    typeof window !== 'undefined' &&
    typeof window.PublicKeyCredential !== 'undefined'
)

// ==================== 2FA State ====================

const show2FAModal = ref(false)
const totpTempToken = ref('')
const totpUserEmailMasked = ref('')
const totpModalRef = ref<InstanceType<typeof TotpLoginModal> | null>(null)

onMounted(() => {
  const expiredFlag = sessionStorage.getItem('auth_expired')
  if (expiredFlag) {
    sessionStorage.removeItem('auth_expired')
    appStore.showWarning(t('auth.reloginRequired'))
  }
})

// ==================== Form Validation & Handlers ====================

function validateForm(): boolean {
  errors.login = ''
  errors.identifier = ''
  errors.password = ''
  errors.captcha = ''

  if (agreementGateActive.value) {
    appStore.showWarning(t('legal.loginAgreementPrompt.loginRequiredWarning'))
    if (loginAgreementMode.value !== 'checkbox') {
      showAgreementModal.value = true
    }
    return false
  }

  let valid = true
  const rawIdentifier = formData.identifier.trim()
  if (!rawIdentifier) {
    errors.identifier = loginAllowUsername.value
      ? t('auth.modal.identifierRequired')
      : t('auth.emailRequired')
    valid = false
  } else if (!loginAllowUsername.value && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(rawIdentifier)) {
    errors.identifier = t('auth.invalidEmail')
    valid = false
  } else if (
    loginAllowUsername.value &&
    rawIdentifier.includes('@') &&
    !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(rawIdentifier)
  ) {
    errors.identifier = t('auth.invalidEmail')
    valid = false
  }

  if (!formData.password) {
    errors.password = t('auth.passwordRequired')
    valid = false
  }

  if (loginCaptchaEnabled.value && inlineProofMissing.value) {
    errors.captcha = t('auth.completeVerification')
    valid = false
  }

  return valid
}

async function handleLogin(): Promise<void> {
  if (!validateForm()) return
  if (!(await acquireLoginActionProof())) return

  isLoading.value = true
  const trimmedIdentifier = formData.identifier.trim()

  try {
    const response = await authStore.login({
      identifier: trimmedIdentifier,
      email: trimmedIdentifier.includes('@') ? trimmedIdentifier : undefined,
      password: formData.password,
      turnstile_token:
        loginCaptchaEnabled.value && (turnstileEnabled.value || aliyunCaptchaEnabled.value)
          ? captchaToken.value || undefined
          : undefined,
      tencent_captcha_ticket:
        loginCaptchaEnabled.value && tencentCaptchaEnabled.value
          ? captchaToken.value || undefined
          : undefined,
      tencent_captcha_randstr:
        loginCaptchaEnabled.value && tencentCaptchaEnabled.value
          ? tencentRandstr.value || undefined
          : undefined,
      geetest_lot_number:
        loginCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.lot_number
          : undefined,
      geetest_captcha_output:
        loginCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.captcha_output
          : undefined,
      geetest_pass_token:
        loginCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.pass_token
          : undefined,
      geetest_gen_time:
        loginCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.gen_time
          : undefined,
    })

    if (isTotp2FARequired(response)) {
      const totpResp = response as TotpLoginResponse
      totpTempToken.value = totpResp.temp_token || ''
      totpUserEmailMasked.value = totpResp.user_email_masked || ''
      show2FAModal.value = true
      return
    }

    clearAllAffiliateReferralCodes()
    appStore.showSuccess(t('auth.loginSuccess'))
    emit('authenticated')
  } catch (error: unknown) {
    const message = extractI18nErrorMessage(error, t, 'auth.errors', t('auth.loginFailed'))
    errors.login = message
  } finally {
    if (loginCaptchaEnabled.value) {
      resetCaptchaProof()
    }
    isLoading.value = false
  }
}

async function handlePasskeyLogin(): Promise<void> {
  if (agreementGateActive.value) {
    appStore.showWarning(t('legal.loginAgreementPrompt.loginRequiredWarning'))
    if (loginAgreementMode.value !== 'checkbox') {
      showAgreementModal.value = true
    }
    return
  }

  passkeyLoading.value = true
  try {
    let proof: ActionCaptchaRequestProof | undefined
    if (loginCaptchaEnabled.value && oauthActionCaptchaActive.value) {
      const result = await captchaRef.value?.verifyAction()
      if (!result) return
      proof = tencentCaptchaEnabled.value
        ? {
            tencent_captcha_ticket: result.token,
            tencent_captcha_randstr: result.randstr,
          }
        : { turnstile_token: result.token }
    }

    await authStore.loginWithPasskey(proof)
    clearAllAffiliateReferralCodes()
    appStore.showSuccess(t('auth.loginSuccess'))
    emit('authenticated')
  } catch (error: unknown) {
    const fallback =
      error instanceof DOMException && error.name === 'NotAllowedError'
        ? t('auth.passkeyCancelled')
        : t('auth.passkeyFailed')
    const message = extractI18nErrorMessage(error, t, 'auth.errors', fallback)
    appStore.showError(message)
  } finally {
    if (loginCaptchaEnabled.value && oauthActionCaptchaActive.value) {
      resetCaptchaProof()
    }
    passkeyLoading.value = false
  }
}

async function handleOAuthStart(request: OAuthLoginStart): Promise<void> {
  if (authActionDisabled.value) return

  if (!loginCaptchaEnabled.value || !oauthActionCaptchaActive.value) {
    window.location.href = buildOAuthLoginStartURL(request)
    return
  }

  isLoading.value = true
  try {
    const proof = await captchaRef.value?.verifyAction()
    if (!proof) return

    const result = await startOAuthLogin(
      request,
      tencentCaptchaEnabled.value
        ? {
            tencent_captcha_ticket: proof.token,
            tencent_captcha_randstr: proof.randstr,
          }
        : { turnstile_token: proof.token }
    )
    window.location.href = result.authorize_url
  } catch (error: unknown) {
    const message = extractI18nErrorMessage(error, t, 'auth.errors', t('auth.turnstileFailed'))
    appStore.showError(message)
  } finally {
    resetCaptchaProof()
    isLoading.value = false
  }
}

async function handleGeetestOneLogin(): Promise<void> {
  if (authActionDisabled.value) return
  if (agreementGateActive.value) {
    appStore.showWarning(t('legal.loginAgreementPrompt.loginRequiredWarning'))
    if (loginAgreementMode.value !== 'checkbox') {
      showAgreementModal.value = true
    }
    return
  }
  const appId = props.settings?.geetest_onelogin_app_id?.trim() || ''
  if (!appId) {
    appStore.showError(t('auth.geetestOneLogin.notConfigured'))
    return
  }

  isLoading.value = true
  try {
    const tokenRes = await triggerGeetestOneLogin({
      appId,
      appName: props.settings?.geetest_onelogin_app_name || props.siteName,
      sdkUrl: props.settings?.geetest_onelogin_sdk_url,
    })
    const response = await authStore.loginWithGeetestOneLogin({
      process_id: tokenRes.process_id,
      token: tokenRes.token,
      phone: tokenRes.phone,
      auth_code: tokenRes.auth_code,
    })
    if (isTotp2FARequired(response)) {
      const totpResp = response as TotpLoginResponse
      totpTempToken.value = totpResp.temp_token || ''
      totpUserEmailMasked.value = totpResp.user_email_masked || ''
      show2FAModal.value = true
      return
    }
    clearAllAffiliateReferralCodes()
    appStore.showSuccess(t('auth.loginSuccess'))
    emit('authenticated')
  } catch (error: unknown) {
    const code = error instanceof Error ? error.message : ''
    if (code === 'ONELOGIN_SDK_LOAD_FAILED') {
      appStore.showError(t('auth.geetestOneLogin.sdkLoadFailed'))
    } else if (code === 'ONELOGIN_TIMEOUT' || code === 'ONELOGIN_GATEWAY_FAILED') {
      appStore.showWarning(t('auth.geetestOneLogin.mobileNetworkHint'))
    } else {
      const message = extractI18nErrorMessage(error, t, 'auth.errors', t('auth.geetestOneLogin.failed'))
      appStore.showError(message)
    }
  } finally {
    isLoading.value = false
  }
}

async function handle2FAVerify(code: string): Promise<void> {
  totpModalRef.value?.setVerifying(true)
  try {
    await authStore.login2FA(totpTempToken.value, code)
    show2FAModal.value = false
    clearAllAffiliateReferralCodes()
    appStore.showSuccess(t('auth.loginSuccess'))
    emit('authenticated')
  } catch (error: unknown) {
    const err = error as { message?: string; response?: { data?: { message?: string } } }
    const message = err.response?.data?.message || err.message || t('profile.totp.loginFailed')
    totpModalRef.value?.setError(message)
    totpModalRef.value?.setVerifying(false)
  }
}

function handle2FACancel(): void {
  show2FAModal.value = false
  totpTempToken.value = ''
  totpUserEmailMasked.value = ''
}
</script>
