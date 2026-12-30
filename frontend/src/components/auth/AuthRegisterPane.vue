<template>
  <div class="space-y-3.5">
    <!-- Header -->
    <div class="text-center">
      <h2 class="text-lg font-semibold tracking-tight text-gray-900 dark:text-white">
        {{ t('auth.modal.registerTitle') }}
      </h2>
      <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
        {{ t('auth.modal.registerSubtitle') }}
      </p>
    </div>

    <!-- Registration Disabled Notice -->
    <div
      v-if="settingsLoaded && !registrationEnabled"
      class="rounded-lg border border-gray-200 bg-gray-50 p-3.5 text-xs text-gray-700 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200"
    >
      {{ t('auth.registrationDisabled') }}
    </div>

    <template v-else>
      <!-- Top Square OAuth Icon Row (auto-hidden when none enabled) -->
      <AuthOAuthIconRow
        :settings="settings"
        :disabled="registrationActionDisabled"
        :aff-code="formData.aff_code"
        :promo-code="formData.promo_code"
        @start="handleOAuthStart"
        @onelogin="handleGeetestOneLogin"
      />

      <!-- Compact Responsive Registration Form -->
      <form class="space-y-2.5" @submit.prevent="handleRegister">
        <!-- Row 1: Username + Email -->
        <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
          <!-- 1. Username -->
          <div class="min-w-0">
            <label for="vsve-reg-username" class="mb-1 block text-xs font-medium text-gray-700 dark:text-dark-200">
              {{ t('auth.modal.usernameLabel') }}
            </label>
            <input
              id="vsve-reg-username"
              v-model="formData.username"
              type="text"
              required
              autocomplete="username"
              maxlength="32"
              :disabled="registrationActionDisabled"
              class="input h-[38px] text-sm"
              :class="{ 'input-error': Boolean(errors.username) }"
              :placeholder="t('auth.modal.usernamePlaceholder')"
            />
            <p v-if="errors.username" class="mt-1 text-[11px] text-red-600 dark:text-red-400">
              {{ errors.username }}
            </p>
          </div>

          <!-- 2. Email -->
          <div class="min-w-0">
            <label for="vsve-reg-email" class="mb-1 block text-xs font-medium text-gray-700 dark:text-dark-200">
              {{ t('auth.emailLabel') }}
            </label>
            <input
              id="vsve-reg-email"
              v-model="formData.email"
              type="email"
              required
              autocomplete="email"
              :disabled="registrationActionDisabled"
              class="input h-[38px] text-sm"
              :class="{ 'input-error': Boolean(errors.email) }"
              :placeholder="t('auth.emailPlaceholder')"
            />
            <p v-if="errors.email" class="mt-1 text-[11px] text-red-600 dark:text-red-400">
              {{ errors.email }}
            </p>
          </div>
        </div>

        <!-- Row 2: Email Verification Code + Inline "获取验证码" Button -->
        <div v-if="emailVerifyEnabled">
          <label for="vsve-reg-verify-code" class="mb-1 block text-xs font-medium text-gray-700 dark:text-dark-200">
            {{ t('auth.verificationCode') }}
          </label>
          <div class="flex items-center gap-2">
            <input
              id="vsve-reg-verify-code"
              v-model="formData.verify_code"
              type="text"
              required
              inputmode="numeric"
              autocomplete="one-time-code"
              maxlength="6"
              :disabled="registrationActionDisabled"
              class="input h-[38px] flex-1 font-mono text-sm tracking-wider"
              :class="{ 'input-error': Boolean(errors.verifyCode) }"
              :placeholder="t('auth.modal.verifyCodePlaceholder')"
            />
            <button
              type="button"
              :disabled="sendCodeButtonDisabled"
              class="inline-flex h-[38px] shrink-0 items-center justify-center whitespace-nowrap rounded-lg border border-gray-200 bg-white px-3 text-xs font-medium text-gray-900 transition-colors hover:border-gray-400 hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-50 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-100 dark:hover:border-dark-500 dark:hover:bg-dark-700"
              @click="handleSendVerifyCode"
            >
              <span v-if="isSendingCode">{{ t('auth.sendingCode') }}</span>
              <span v-else-if="countdown > 0">
                {{ t('auth.modal.resendInSeconds', { seconds: countdown }) }}
              </span>
              <span v-else>{{ t('auth.modal.getVerifyCode') }}</span>
            </button>
          </div>
          <p v-if="errors.verifyCode" class="mt-1 text-[11px] text-red-600 dark:text-red-400">
            {{ errors.verifyCode }}
          </p>
        </div>

        <!-- Row 3: Password + Confirm Password -->
        <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
          <!-- 3. Password -->
          <div class="min-w-0">
            <label for="vsve-reg-password" class="mb-1 block text-xs font-medium text-gray-700 dark:text-dark-200">
              {{ t('auth.passwordLabel') }}
            </label>
            <div class="relative">
              <input
                id="vsve-reg-password"
                v-model="formData.password"
                :type="showPassword ? 'text' : 'password'"
                required
                autocomplete="new-password"
                :disabled="registrationActionDisabled"
                class="input h-11 pr-12 text-sm"
                :class="{ 'input-error': Boolean(errors.password) }"
                :placeholder="
                  t('auth.modal.passwordRangePlaceholder', {
                    min: passwordMinLength,
                    max: passwordMaxLength,
                  })
                "
              />
              <button
                type="button"
                :disabled="registrationActionDisabled"
                class="absolute inset-y-0 right-0 flex w-11 items-center justify-center text-gray-400 transition-colors hover:text-gray-700 dark:hover:text-dark-200"
                :aria-label="t('auth.modal.showPassword')"
                aria-controls="vsve-reg-password"
                :aria-pressed="showPassword"
                @click="showPassword = !showPassword"
              >
                <Icon :name="showPassword ? 'eyeOff' : 'eye'" size="sm" aria-hidden="true" />
              </button>
            </div>
            <p v-if="errors.password" class="mt-1 text-[11px] text-red-600 dark:text-red-400">
              {{ errors.password }}
            </p>
          </div>

          <!-- 4. Confirm Password -->
          <div class="min-w-0">
            <label for="vsve-reg-confirm-password" class="mb-1 block text-xs font-medium text-gray-700 dark:text-dark-200">
              {{ t('auth.confirmPassword') }}
            </label>
            <div class="relative">
              <input
                id="vsve-reg-confirm-password"
                v-model="formData.confirm_password"
                :type="showConfirmPassword ? 'text' : 'password'"
                required
                autocomplete="new-password"
                :disabled="registrationActionDisabled"
                class="input h-11 pr-12 text-sm"
                :class="{ 'input-error': Boolean(errors.confirmPassword) }"
                :placeholder="t('auth.modal.confirmPasswordPlaceholder')"
              />
              <button
                type="button"
                :disabled="registrationActionDisabled"
                class="absolute inset-y-0 right-0 flex w-11 items-center justify-center text-gray-400 transition-colors hover:text-gray-700 dark:hover:text-dark-200"
                :aria-label="t('auth.modal.showConfirmationPassword')"
                aria-controls="vsve-reg-confirm-password"
                :aria-pressed="showConfirmPassword"
                @click="showConfirmPassword = !showConfirmPassword"
              >
                <Icon :name="showConfirmPassword ? 'eyeOff' : 'eye'" size="sm" aria-hidden="true" />
              </button>
            </div>
            <p v-if="errors.confirmPassword" class="mt-1 text-[11px] text-red-600 dark:text-red-400">
              {{ errors.confirmPassword }}
            </p>
          </div>
        </div>

        <!-- Row 4: Optional Invitation / Affiliate Code + Promo Code (paired in 2 columns when both shown) -->
        <div
          v-if="invitationCodeEnabled || affiliateEnabled || promoCodeEnabled"
          class="grid grid-cols-1 gap-2.5"
          :class="
            (invitationCodeEnabled || affiliateEnabled) && promoCodeEnabled
              ? 'sm:grid-cols-2'
              : ''
          "
        >
          <!-- Optional Invitation Code (Required when invitation_code_enabled) -->
          <div v-if="invitationCodeEnabled" class="min-w-0">
            <label for="vsve-reg-invitation" class="mb-1 block text-xs font-medium text-gray-700 dark:text-dark-200">
              {{ t('auth.invitationCodeLabel') }}
            </label>
            <input
              id="vsve-reg-invitation"
              v-model="formData.invitation_code"
              type="text"
              :disabled="registrationActionDisabled"
              class="input h-[38px] text-sm"
              :class="{
                'input-error': invitationValidation.invalid || Boolean(errors.invitationCode),
              }"
              :placeholder="t('auth.invitationCodePlaceholder')"
              @input="handleInvitationCodeInput"
            />
            <p
              v-if="invitationValidation.invalid || errors.invitationCode"
              class="mt-1 text-[11px] text-red-600 dark:text-red-400"
            >
              {{ invitationValidation.message || errors.invitationCode }}
            </p>
          </div>

          <!-- Optional Affiliate Code -->
          <div v-else-if="affiliateEnabled" class="min-w-0">
            <label for="vsve-reg-affiliate" class="mb-1 block text-xs font-medium text-gray-700 dark:text-dark-200">
              {{ t('auth.invitationCodeLabel') }}
              <span class="ml-1 font-normal text-gray-400 dark:text-dark-400">({{ t('common.optional') }})</span>
            </label>
            <input
              id="vsve-reg-affiliate"
              v-model="formData.aff_code"
              type="text"
              :disabled="registrationActionDisabled"
              class="input h-[38px] text-sm"
              :placeholder="t('auth.invitationCodePlaceholder')"
            />
          </div>

          <!-- Optional Promo Code -->
          <div v-if="promoCodeEnabled" class="min-w-0">
            <label for="vsve-reg-promo" class="mb-1 block text-xs font-medium text-gray-700 dark:text-dark-200">
              {{ t('auth.promoCodeLabel') }}
              <span class="ml-1 font-normal text-gray-400 dark:text-dark-400">({{ t('common.optional') }})</span>
            </label>
            <input
              id="vsve-reg-promo"
              v-model="formData.promo_code"
              type="text"
              :disabled="registrationActionDisabled"
              class="input h-[38px] text-sm"
              :class="{ 'input-error': promoValidation.invalid }"
              :placeholder="t('auth.promoCodePlaceholder')"
              @input="handlePromoCodeInput"
            />
            <p v-if="promoValidation.valid" class="mt-1 text-[11px] text-gray-700 dark:text-dark-200">
              {{ t('auth.promoCodeValid', { amount: promoValidation.bonusAmount?.toFixed(2) }) }}
            </p>
            <p v-else-if="promoValidation.invalid" class="mt-1 text-[11px] text-red-600 dark:text-red-400">
              {{ promoValidation.message }}
            </p>
          </div>
        </div>

        <!-- Embedded Human Verification (flush, zero extra outer padding/border) -->
        <div v-if="showCaptchaMount" class="space-y-1">
          <span
            v-if="hasInlineCaptchaWidget"
            class="block text-xs font-medium text-gray-600 dark:text-dark-300"
          >
            {{ t('auth.modal.humanVerification') }}
          </span>
          <div class="w-full">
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
          <p v-if="errors.captcha" class="text-[11px] text-red-600 dark:text-red-400">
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

        <!-- Primary Submit Button: "注册 ->" (Star Border) -->
        <button
          type="submit"
          :disabled="
            registrationActionDisabled ||
            (registerCaptchaEnabled && inlineProofMissing)
          "
          class="vsve-star-btn vsve-star-btn--rect mt-1 w-full"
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
            <span>{{ isLoading ? t('auth.processing') : t('auth.modal.registerAction') }}</span>
            <span v-if="!isLoading" aria-hidden="true" class="text-xs leading-none">&rarr;</span>
          </span>
        </button>
      </form>
    </template>

    <!-- Bottom Mode Switch -->
    <p
      class="border-t border-gray-100 pt-3 text-center text-xs text-gray-500 dark:border-dark-800 dark:text-dark-400"
    >
      {{ t('auth.alreadyHaveAccount') }}
      <button
        type="button"
        class="ml-1 font-semibold text-gray-900 underline-offset-4 hover:underline dark:text-white"
        @click="emit('switch-mode', 'login')"
      >
        {{ t('auth.signIn') }}
      </button>
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AuthOAuthIconRow from './AuthOAuthIconRow.vue'
import LoginAgreementPrompt from './LoginAgreementPrompt.vue'
import CaptchaChallenge from '@/components/CaptchaChallenge.vue'
import type { GeetestValidateResult } from '@/components/GeetestCaptchaWidget.vue'
import { triggerGeetestOneLogin } from '@/utils/geetestOneLogin'
import Icon from '@/components/icons/Icon.vue'
import { useAuthStore, useAppStore } from '@/stores'
import {
  buildOAuthLoginStartURL,
  sendVerifyCode,
  startOAuthLogin,
  validateInvitationCode,
  validatePromoCode,
  type OAuthLoginStart,
} from '@/api/auth'
import type { LoginAgreementDocument, PublicSettings } from '@/types'
import type { AuthModalMode } from '@/composables/useAuthModal'
import { buildAuthErrorMessage } from '@/utils/authError'
import { extractApiErrorCode, extractI18nErrorMessage } from '@/utils/apiError'
import {
  formatRegistrationEmailSuffixWhitelistForMessage,
  isRegistrationEmailSuffixAllowed,
  normalizeRegistrationEmailSuffixWhitelist,
} from '@/utils/registrationEmailPolicy'
import {
  clearAllAffiliateReferralCodes,
  resolveAffiliateReferralCode,
} from '@/utils/oauthAffiliate'

const LOGIN_AGREEMENT_STORAGE_KEY = 'sub2api_login_agreement_consent'
const USERNAME_PATTERN = /^[A-Za-z0-9_-]{3,32}$/

const props = defineProps<{
  settings: PublicSettings | null
  settingsLoaded: boolean
  siteName: string
}>()

const emit = defineEmits<{
  'switch-mode': [mode: AuthModalMode]
  authenticated: []
}>()

const route = useRoute()
const { t, locale } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()

const isLoading = ref(false)
const isSendingCode = ref(false)
const showPassword = ref(false)
const showConfirmPassword = ref(false)
const countdown = ref(0)
let countdownTimer: ReturnType<typeof setInterval> | null = null

const formData = reactive({
  username: '',
  password: '',
  confirm_password: '',
  email: '',
  verify_code: '',
  invitation_code: '',
  promo_code: '',
  aff_code: '',
})

const errors = reactive({
  username: '',
  password: '',
  confirmPassword: '',
  email: '',
  verifyCode: '',
  invitationCode: '',
  captcha: '',
})

// ==================== Derived Settings ====================

const registrationEnabled = computed(() => props.settings?.registration_enabled !== false)
const emailVerifyEnabled = computed(() => props.settings?.email_verify_enabled === true)
const invitationCodeEnabled = computed(() => props.settings?.invitation_code_enabled === true)
const affiliateEnabled = computed(() => props.settings?.affiliate_enabled === true)
const promoCodeEnabled = computed(() => props.settings?.promo_code_enabled === true)

const passwordMinLength = computed(() => {
  const min = props.settings?.password_min_length
  return typeof min === 'number' && min >= 6 ? min : 8
})
const passwordMaxLength = computed(() => {
  const max = props.settings?.password_max_length
  return typeof max === 'number' && max >= passwordMinLength.value ? max : 20
})
const defaultCooldownSeconds = computed(() => {
  const cd = props.settings?.verify_code_cooldown_seconds
  return typeof cd === 'number' && cd >= 10 ? cd : 60
})

const registrationEmailSuffixWhitelist = computed(() =>
  normalizeRegistrationEmailSuffixWhitelist(
    props.settings?.registration_email_suffix_whitelist || []
  )
)
const emailDomainQuotaEnabled = computed(
  () => props.settings?.registration_email_domain_quota_enabled === true
)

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
const sendCodeCaptchaEnabled = computed(
  () =>
    emailVerifyEnabled.value &&
    anyCaptchaProviderActive.value &&
    props.settings?.captcha_on_send_code !== false
)
const registerCaptchaEnabled = computed(
  () => anyCaptchaProviderActive.value && props.settings?.captcha_on_register !== false
)
const showCaptchaMount = computed(
  () => sendCodeCaptchaEnabled.value || registerCaptchaEnabled.value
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

async function acquireActionProof(required: boolean): Promise<boolean> {
  if (!required || !actionCaptchaProviderActive.value) {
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
  appStore.showWarning(t('legal.loginAgreementPrompt.registerRejectedWarning'))
}

const agreementGateActive = computed(
  () => loginAgreementEnabled.value && !agreementAccepted.value
)

const registrationActionDisabled = computed(
  () => isLoading.value || !props.settingsLoaded || agreementGateActive.value
)

const sendCodeButtonDisabled = computed(
  () =>
    registrationActionDisabled.value ||
    isSendingCode.value ||
    countdown.value > 0 ||
    (sendCodeCaptchaEnabled.value && inlineProofMissing.value)
)

// ==================== Promo & Invitation Code Validation ====================

const promoValidation = reactive({
  valid: false,
  invalid: false,
  bonusAmount: null as number | null,
  message: '',
})
let promoValidateTimeout: ReturnType<typeof setTimeout> | null = null
let promoValidateSeq = 0

const invitationValidation = reactive({
  valid: false,
  invalid: false,
  message: '',
})
let invitationValidateTimeout: ReturnType<typeof setTimeout> | null = null
let invitationValidateSeq = 0

function handlePromoCodeInput(): void {
  if (promoValidateTimeout) {
    clearTimeout(promoValidateTimeout)
    promoValidateTimeout = null
  }
  promoValidateSeq++
  const code = formData.promo_code.trim()
  promoValidation.valid = false
  promoValidation.invalid = false
  promoValidation.bonusAmount = null
  promoValidation.message = ''
  if (!code) return
  promoValidateTimeout = setTimeout(() => {
    promoValidateTimeout = null
    void validatePromoCodeNow(code)
  }, 450)
}

async function validatePromoCodeNow(code: string): Promise<void> {
  const trimmed = code.trim()
  if (!trimmed) return
  const seq = ++promoValidateSeq
  try {
    const result = await validatePromoCode(trimmed)
    if (seq !== promoValidateSeq || formData.promo_code.trim() !== trimmed) return
    if (result.valid) {
      promoValidation.valid = true
      promoValidation.invalid = false
      promoValidation.bonusAmount = result.bonus_amount || 0
    } else {
      promoValidation.valid = false
      promoValidation.invalid = true
      promoValidation.message = t('auth.promoCodeInvalid')
    }
  } catch {
    if (seq !== promoValidateSeq || formData.promo_code.trim() !== trimmed) return
    promoValidation.valid = false
    promoValidation.invalid = true
    promoValidation.message = t('auth.promoCodeInvalid')
  }
}

function handleInvitationCodeInput(): void {
  if (invitationValidateTimeout) {
    clearTimeout(invitationValidateTimeout)
    invitationValidateTimeout = null
  }
  invitationValidateSeq++
  const code = formData.invitation_code.trim()
  invitationValidation.valid = false
  invitationValidation.invalid = false
  invitationValidation.message = ''
  errors.invitationCode = ''
  if (!code) return
  invitationValidateTimeout = setTimeout(() => {
    invitationValidateTimeout = null
    void validateInvitationCodeNow(code)
  }, 450)
}

async function validateInvitationCodeNow(code: string): Promise<void> {
  const trimmed = code.trim()
  if (!trimmed) return
  const seq = ++invitationValidateSeq
  try {
    const result = await validateInvitationCode(trimmed)
    if (seq !== invitationValidateSeq || formData.invitation_code.trim() !== trimmed) return
    if (result.valid) {
      invitationValidation.valid = true
      invitationValidation.invalid = false
    } else {
      invitationValidation.valid = false
      invitationValidation.invalid = true
      invitationValidation.message = t('auth.invitationCodeInvalid')
    }
  } catch {
    if (seq !== invitationValidateSeq || formData.invitation_code.trim() !== trimmed) return
    invitationValidation.valid = false
    invitationValidation.invalid = true
    invitationValidation.message = t('auth.invitationCodeInvalid')
  }
}

// ==================== Lifecycle & Countdown ====================

function syncAffiliateCode(): void {
  const code = resolveAffiliateReferralCode(route.query.aff, route.query.aff_code)
  if (code) {
    formData.aff_code = code
  }
}

onMounted(() => {
  syncAffiliateCode()
  if (promoCodeEnabled.value && typeof route.query.promo === 'string' && route.query.promo.trim()) {
    formData.promo_code = route.query.promo.trim()
    void validatePromoCodeNow(formData.promo_code)
  }
})

onUnmounted(() => {
  if (countdownTimer) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }
  if (promoValidateTimeout) {
    clearTimeout(promoValidateTimeout)
    promoValidateTimeout = null
  }
  if (invitationValidateTimeout) {
    clearTimeout(invitationValidateTimeout)
    invitationValidateTimeout = null
  }
  promoValidateSeq++
  invitationValidateSeq++
})

function startCountdown(seconds: number): void {
  countdown.value = seconds > 0 ? seconds : defaultCooldownSeconds.value
  if (countdownTimer) clearInterval(countdownTimer)
  countdownTimer = setInterval(() => {
    if (countdown.value > 0) {
      countdown.value--
    } else if (countdownTimer) {
      clearInterval(countdownTimer)
      countdownTimer = null
    }
  }, 1000)
}

// ==================== Helpers ====================

function buildEmailSuffixNotAllowedMessage(): string {
  const whitelist = registrationEmailSuffixWhitelist.value
  if (whitelist.length === 0) {
    return t('auth.emailSuffixNotAllowed')
  }
  const separator = String(locale.value || '').toLowerCase().startsWith('zh') ? '、' : ', '
  return t('auth.emailSuffixNotAllowedWithAllowed', {
    suffixes: formatRegistrationEmailSuffixWhitelistForMessage(whitelist, {
      separator,
      more: (count) => t('auth.emailSuffixAllowedMore', { count }),
    }),
  })
}

function buildRegistrationErrorMessage(error: unknown, fallback: string): string {
  const code = extractApiErrorCode(error)
  if (code === 'EMAIL_DOMAIN_REGISTRATION_LIMIT') {
    return t('auth.emailDomainRegistrationLimit')
  }
  if (code === 'EMAIL_BLOCKED') {
    return t('auth.errors.EMAIL_BLOCKED')
  }
  return buildAuthErrorMessage(error, { fallback })
}

function validateEmailField(): boolean {
  errors.email = ''
  const trimmedEmail = formData.email.trim()
  if (!trimmedEmail) {
    errors.email = t('auth.emailRequired')
    return false
  }
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(trimmedEmail)) {
    errors.email = t('auth.invalidEmail')
    return false
  }
  if (
    !emailDomainQuotaEnabled.value &&
    !isRegistrationEmailSuffixAllowed(trimmedEmail, registrationEmailSuffixWhitelist.value)
  ) {
    errors.email = buildEmailSuffixNotAllowedMessage()
    return false
  }
  return true
}

// ==================== Send Verification Code ====================

async function handleSendVerifyCode(): Promise<void> {
  errors.captcha = ''
  if (!validateEmailField()) return

  if (sendCodeCaptchaEnabled.value && inlineProofMissing.value) {
    errors.captcha = t('auth.completeVerification')
    return
  }

  if (!(await acquireActionProof(sendCodeCaptchaEnabled.value))) {
    return
  }

  isSendingCode.value = true
  let proofConsumed = false
  try {
    const payload = {
      email: formData.email.trim(),
      turnstile_token:
        sendCodeCaptchaEnabled.value && (turnstileEnabled.value || aliyunCaptchaEnabled.value)
          ? captchaToken.value || undefined
          : undefined,
      tencent_captcha_ticket:
        sendCodeCaptchaEnabled.value && tencentCaptchaEnabled.value
          ? captchaToken.value || undefined
          : undefined,
      tencent_captcha_randstr:
        sendCodeCaptchaEnabled.value && tencentCaptchaEnabled.value
          ? tencentRandstr.value || undefined
          : undefined,
      geetest_lot_number:
        sendCodeCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.lot_number
          : undefined,
      geetest_captcha_output:
        sendCodeCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.captcha_output
          : undefined,
      geetest_pass_token:
        sendCodeCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.pass_token
          : undefined,
      geetest_gen_time:
        sendCodeCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.gen_time
          : undefined,
    }
    proofConsumed = Boolean(
      payload.turnstile_token || payload.tencent_captcha_ticket || payload.geetest_lot_number
    )

    const response = await sendVerifyCode(payload)
    startCountdown(response.countdown || defaultCooldownSeconds.value)
    appStore.showSuccess(t('auth.codeSentSuccess'))
  } catch (error: unknown) {
    const message = buildRegistrationErrorMessage(error, t('auth.sendCodeFailed'))
    appStore.showError(message)
  } finally {
    // Always reset consumed single-use captcha token so final registration can obtain a fresh token
    if (proofConsumed) {
      resetCaptchaProof()
    }
    isSendingCode.value = false
  }
}

// ==================== Final Registration Submit ====================

function validateRegistrationForm(): boolean {
  errors.username = ''
  errors.password = ''
  errors.confirmPassword = ''
  errors.email = ''
  errors.verifyCode = ''
  errors.invitationCode = ''
  errors.captcha = ''

  if (agreementGateActive.value) {
    appStore.showWarning(t('legal.loginAgreementPrompt.registerRequiredWarning'))
    if (loginAgreementMode.value !== 'checkbox') {
      showAgreementModal.value = true
    }
    return false
  }

  let valid = true
  const trimmedUsername = formData.username.trim()
  if (!trimmedUsername) {
    errors.username = t('auth.modal.usernameRequired')
    valid = false
  } else if (trimmedUsername.includes('@') || !USERNAME_PATTERN.test(trimmedUsername)) {
    errors.username = t('auth.modal.usernameInvalid')
    valid = false
  }

  const pwdLen = Array.from(formData.password).length
  if (!formData.password) {
    errors.password = t('auth.passwordRequired')
    valid = false
  } else if (pwdLen < passwordMinLength.value || pwdLen > passwordMaxLength.value) {
    errors.password = t('auth.modal.passwordRangeError', {
      min: passwordMinLength.value,
      max: passwordMaxLength.value,
    })
    valid = false
  }

  if (!formData.confirm_password) {
    errors.confirmPassword = t('auth.confirmPasswordRequired')
    valid = false
  } else if (formData.confirm_password !== formData.password) {
    errors.confirmPassword = t('auth.passwordsDoNotMatch')
    valid = false
  }

  if (!validateEmailField()) {
    valid = false
  }

  if (emailVerifyEnabled.value) {
    const code = formData.verify_code.trim()
    if (!code) {
      errors.verifyCode = t('auth.codeRequired')
      valid = false
    } else if (!/^\d{6}$/.test(code)) {
      errors.verifyCode = t('auth.invalidCode')
      valid = false
    }
  }

  if (invitationCodeEnabled.value) {
    if (!formData.invitation_code.trim()) {
      errors.invitationCode = t('auth.invitationCodeRequired')
      valid = false
    } else if (invitationValidation.invalid) {
      errors.invitationCode = t('auth.invitationCodeInvalidCannotRegister')
      valid = false
    }
  }

  if (promoCodeEnabled.value && formData.promo_code.trim() && promoValidation.invalid) {
    appStore.showError(t('auth.promoCodeInvalidCannotRegister'))
    valid = false
  }

  if (registerCaptchaEnabled.value && inlineProofMissing.value) {
    errors.captcha = t('auth.completeVerification')
    valid = false
  }

  return valid
}

async function handleRegister(): Promise<void> {
  if (!validateRegistrationForm()) return
  if (!(await acquireActionProof(registerCaptchaEnabled.value))) return

  isLoading.value = true
  try {
    await authStore.register({
      username: formData.username.trim(),
      email: formData.email.trim(),
      password: formData.password,
      confirm_password: formData.confirm_password,
      verify_code: emailVerifyEnabled.value ? formData.verify_code.trim() : undefined,
      turnstile_token:
        registerCaptchaEnabled.value && (turnstileEnabled.value || aliyunCaptchaEnabled.value)
          ? captchaToken.value || undefined
          : undefined,
      tencent_captcha_ticket:
        registerCaptchaEnabled.value && tencentCaptchaEnabled.value
          ? captchaToken.value || undefined
          : undefined,
      tencent_captcha_randstr:
        registerCaptchaEnabled.value && tencentCaptchaEnabled.value
          ? tencentRandstr.value || undefined
          : undefined,
      geetest_lot_number:
        registerCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.lot_number
          : undefined,
      geetest_captcha_output:
        registerCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.captcha_output
          : undefined,
      geetest_pass_token:
        registerCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.pass_token
          : undefined,
      geetest_gen_time:
        registerCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.gen_time
          : undefined,
      promo_code:
        promoCodeEnabled.value && formData.promo_code.trim()
          ? formData.promo_code.trim()
          : undefined,
      invitation_code:
        invitationCodeEnabled.value && formData.invitation_code.trim()
          ? formData.invitation_code.trim()
          : undefined,
      aff_code: formData.aff_code.trim() || undefined,
    })

    clearAllAffiliateReferralCodes()
    appStore.showSuccess(t('auth.accountCreatedSuccess', { siteName: props.siteName }))
    emit('authenticated')
  } catch (error: unknown) {
    const message = buildRegistrationErrorMessage(error, t('auth.registrationFailed'))
    appStore.showError(message)
  } finally {
    if (registerCaptchaEnabled.value) {
      resetCaptchaProof()
    }
    isLoading.value = false
  }
}

async function handleGeetestOneLogin(): Promise<void> {
  if (registrationActionDisabled.value) return
  if (agreementGateActive.value) {
    appStore.showWarning(t('legal.loginAgreementPrompt.registerRequiredWarning'))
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
      invitation_code:
        invitationCodeEnabled.value && formData.invitation_code.trim()
          ? formData.invitation_code.trim()
          : undefined,
      promo_code:
        promoCodeEnabled.value && formData.promo_code.trim()
          ? formData.promo_code.trim()
          : undefined,
      aff_code: formData.aff_code.trim() || undefined,
    })
    if ('requires_2fa' in response && response.requires_2fa) {
      emit('switch-mode', 'login')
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
      const message = buildRegistrationErrorMessage(error, t('auth.geetestOneLogin.failed'))
      appStore.showError(message)
    }
  } finally {
    isLoading.value = false
  }
}

async function handleOAuthStart(request: OAuthLoginStart): Promise<void> {
  if (registrationActionDisabled.value) return

  if (!registerCaptchaEnabled.value || !oauthActionCaptchaActive.value) {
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
</script>
