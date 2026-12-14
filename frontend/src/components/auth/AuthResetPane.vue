<template>
  <div class="space-y-5">
    <!-- Header -->
    <div class="text-center">
      <h2 class="text-xl font-semibold tracking-tight text-gray-900 dark:text-white">
        {{ t('auth.modal.resetTitle') }}
      </h2>
      <p class="mt-1.5 text-sm text-gray-500 dark:text-dark-400">
        {{ t('auth.modal.resetSubtitle') }}
      </p>
    </div>

    <!-- Submitted Confirmation State -->
    <div
      v-if="isSubmitted"
      class="space-y-4 rounded-xl border border-gray-200 bg-gray-50 p-4 text-center dark:border-dark-700 dark:bg-dark-800"
    >
      <div class="mx-auto flex h-10 w-10 items-center justify-center rounded-full border border-gray-200 bg-white dark:border-dark-600 dark:bg-dark-900">
        <Icon name="checkCircle" size="md" class="text-gray-900 dark:text-white" />
      </div>
      <div>
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
          {{ t('auth.resetEmailSent') }}
        </h3>
        <p class="mt-1 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
          {{ t('auth.resetEmailSentHint') }}
        </p>
      </div>
      <button
        type="button"
        class="inline-flex h-9 w-full items-center justify-center rounded-lg bg-[#09090b] px-4 text-xs font-medium text-white transition-colors hover:bg-[#27272a] dark:bg-[#fafafa] dark:text-[#09090b] dark:hover:bg-[#e4e4e7]"
        @click="emit('switch-mode', 'login')"
      >
        {{ t('auth.backToLogin') }}
      </button>
    </div>

    <!-- Reset Form -->
    <form v-else class="space-y-4" @submit.prevent="handleSubmit">
      <div>
        <label for="vsve-reset-email" class="mb-1.5 block text-xs font-medium text-gray-700 dark:text-dark-200">
          {{ t('auth.emailLabel') }}
        </label>
        <input
          id="vsve-reset-email"
          v-model="email"
          type="email"
          required
          autofocus
          autocomplete="email"
          :disabled="isLoading || !settingsLoaded"
          class="input h-10 text-sm"
          :class="{ 'input-error': Boolean(errors.email) }"
          :placeholder="t('auth.emailPlaceholder')"
        />
        <p v-if="errors.email" class="mt-1 text-xs text-red-600 dark:text-red-400">
          {{ errors.email }}
        </p>
      </div>

      <!-- Embedded Human Verification -->
      <div v-if="resetCaptchaEnabled" class="space-y-1.5">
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

      <!-- Submit Button (Star Border) -->
      <button
        type="submit"
        :disabled="
          isLoading ||
          !settingsLoaded ||
          (resetCaptchaEnabled && inlineProofMissing)
        "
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
          <span>{{ isLoading ? t('auth.sendingResetLink') : t('auth.modal.resetSubmit') }}</span>
        </span>
      </button>
    </form>

    <!-- Bottom Mode Switch -->
    <p
      v-if="!isSubmitted"
      class="border-t border-gray-100 pt-4 text-center text-xs text-gray-500 dark:border-dark-800 dark:text-dark-400"
    >
      {{ t('auth.modal.rememberedPrompt') }}
      <button
        type="button"
        class="ml-1 font-semibold text-gray-900 underline-offset-4 hover:underline dark:text-white"
        @click="emit('switch-mode', 'login')"
      >
        {{ t('auth.backToLogin') }}
      </button>
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import CaptchaChallenge from '@/components/CaptchaChallenge.vue'
import type { GeetestValidateResult } from '@/components/GeetestCaptchaWidget.vue'
import Icon from '@/components/icons/Icon.vue'
import { forgotPassword } from '@/api/auth'
import { useAppStore } from '@/stores'
import type { PublicSettings } from '@/types'
import type { AuthModalMode } from '@/composables/useAuthModal'

const props = defineProps<{
  settings: PublicSettings | null
  settingsLoaded: boolean
}>()

const emit = defineEmits<{
  'switch-mode': [mode: AuthModalMode]
}>()

const { t } = useI18n()
const appStore = useAppStore()

const email = ref('')
const isLoading = ref(false)
const isSubmitted = ref(false)

const errors = reactive({
  email: '',
  captcha: '',
})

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

const actionCaptchaProviderActive = computed(
  () => tencentCaptchaEnabled.value || aliyunCaptchaEnabled.value || geetestBindActive.value
)
const anyCaptchaProviderActive = computed(
  () => turnstileEnabled.value || geetestInlineActive.value || actionCaptchaProviderActive.value
)
const resetCaptchaEnabled = computed(
  () => anyCaptchaProviderActive.value && props.settings?.captcha_on_reset_password !== false
)
const hasInlineCaptchaWidget = computed(
  () => turnstileEnabled.value || aliyunCaptchaEnabled.value || geetestInlineActive.value
)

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

async function acquireActionProof(): Promise<boolean> {
  if (!resetCaptchaEnabled.value || !actionCaptchaProviderActive.value) {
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

function validateForm(): boolean {
  errors.email = ''
  errors.captcha = ''

  let valid = true
  const trimmed = email.value.trim()
  if (!trimmed) {
    errors.email = t('auth.emailRequired')
    valid = false
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(trimmed)) {
    errors.email = t('auth.invalidEmail')
    valid = false
  }

  if (resetCaptchaEnabled.value && inlineProofMissing.value) {
    errors.captcha = t('auth.completeVerification')
    valid = false
  }

  return valid
}

async function handleSubmit(): Promise<void> {
  if (!validateForm()) return
  if (!(await acquireActionProof())) return

  isLoading.value = true
  try {
    await forgotPassword({
      email: email.value.trim(),
      turnstile_token:
        resetCaptchaEnabled.value && (turnstileEnabled.value || aliyunCaptchaEnabled.value)
          ? captchaToken.value || undefined
          : undefined,
      tencent_captcha_ticket:
        resetCaptchaEnabled.value && tencentCaptchaEnabled.value
          ? captchaToken.value || undefined
          : undefined,
      tencent_captcha_randstr:
        resetCaptchaEnabled.value && tencentCaptchaEnabled.value
          ? tencentRandstr.value || undefined
          : undefined,
      geetest_lot_number:
        resetCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.lot_number
          : undefined,
      geetest_captcha_output:
        resetCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.captcha_output
          : undefined,
      geetest_pass_token:
        resetCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.pass_token
          : undefined,
      geetest_gen_time:
        resetCaptchaEnabled.value && geetestCaptchaEnabled.value
          ? geetestProof.value?.gen_time
          : undefined,
    })

    isSubmitted.value = true
    appStore.showSuccess(t('auth.resetEmailSent'))
  } catch (error: unknown) {
    const err = error as { message?: string; response?: { data?: { detail?: string } } }
    const message =
      err.response?.data?.detail || err.message || t('auth.sendResetLinkFailed')
    appStore.showError(message)
  } finally {
    if (resetCaptchaEnabled.value) {
      resetCaptchaProof()
    }
    isLoading.value = false
  }
}
</script>
