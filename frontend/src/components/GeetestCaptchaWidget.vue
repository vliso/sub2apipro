<template>
  <div v-if="product !== 'bind'" class="geetest-captcha-container relative min-h-[42px] w-full">
    <div ref="containerRef" class="w-full" />
    <div
      v-if="isLoading"
      class="flex h-[42px] w-full items-center justify-center gap-2 rounded-lg border border-gray-200/90 bg-gray-50/80 text-xs text-gray-500 dark:border-dark-700 dark:bg-dark-800/80 dark:text-dark-400"
    >
      <svg class="h-4 w-4 animate-spin text-gray-500" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
        <path
          class="opacity-75"
          fill="currentColor"
          d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
        />
      </svg>
      <span>{{ t('auth.geetest.loading') }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'

export interface GeetestValidateResult {
  lot_number: string
  captcha_output: string
  pass_token: string
  gen_time: string
}

interface GeetestCaptchaInstance {
  appendTo?: (target: HTMLElement | string) => void
  onReady?: (cb: () => void) => void
  onSuccess?: (cb: () => void) => void
  onError?: (cb: (err: unknown) => void) => void
  onClose?: (cb: () => void) => void
  getValidate?: () => GeetestValidateResult | false | undefined
  showCaptcha?: () => void
  reset?: () => void
  destroy?: () => void
}

declare global {
  interface Window {
    initGeetest4?: (
      config: Record<string, unknown>,
      callback: (captcha: GeetestCaptchaInstance) => void
    ) => void
  }
}

const GT4_SCRIPT_SRC = 'https://static.geetest.com/v4/gt4.js'
let gt4ScriptPromise: Promise<void> | null = null

function loadGeetestScript(): Promise<void> {
  if (typeof window !== 'undefined' && typeof window.initGeetest4 === 'function') {
    return Promise.resolve()
  }
  if (gt4ScriptPromise) {
    return gt4ScriptPromise
  }
  gt4ScriptPromise = new Promise<void>((resolve, reject) => {
    const existing = document.querySelector<HTMLScriptElement>(`script[src="${GT4_SCRIPT_SRC}"]`)
    if (existing) {
      if (typeof window.initGeetest4 === 'function') {
        resolve()
        return
      }
      existing.addEventListener('load', () => resolve(), { once: true })
      existing.addEventListener('error', () => {
        gt4ScriptPromise = null
        reject(new Error('Failed to load GeeTest GT4 script'))
      }, { once: true })
      return
    }
    const script = document.createElement('script')
    script.src = GT4_SCRIPT_SRC
    script.async = true
    script.onload = () => resolve()
    script.onerror = () => {
      gt4ScriptPromise = null
      reject(new Error('Failed to load GeeTest GT4 script'))
    }
    document.head.appendChild(script)
  })
  return gt4ScriptPromise
}

const props = withDefaults(
  defineProps<{
    captchaId: string
    product?: 'float' | 'popup' | 'bind' | string
  }>(),
  {
    product: 'float',
  }
)

const emit = defineEmits<{
  verify: [proof: GeetestValidateResult]
  expire: []
  error: []
}>()

const { t, locale } = useI18n()
const containerRef = ref<HTMLElement | null>(null)
const isLoading = ref(false)
let instance: GeetestCaptchaInstance | null = null
let pendingBindResolve: ((proof: GeetestValidateResult | null) => void) | null = null
let initGeneration = 0

function resolvePendingBind(result: GeetestValidateResult | null): void {
  if (pendingBindResolve) {
    const fn = pendingBindResolve
    pendingBindResolve = null
    fn(result)
  }
}

function cleanup(): void {
  resolvePendingBind(null)
  if (instance) {
    try {
      instance.destroy?.()
    } catch {
      // ignore destroy errors
    }
    instance = null
  }
  if (containerRef.value) {
    containerRef.value.innerHTML = ''
  }
}

async function initWidget(): Promise<void> {
  const captchaId = props.captchaId?.trim()
  if (!captchaId) return

  const gen = ++initGeneration
  cleanup()
  isLoading.value = props.product !== 'bind'

  try {
    await loadGeetestScript()
    if (gen !== initGeneration) return
    if (typeof window.initGeetest4 !== 'function') {
      isLoading.value = false
      emit('error')
      return
    }

    const mode = props.product === 'popup' || props.product === 'bind' ? props.product : 'float'
    const lang = locale.value.toLowerCase().startsWith('zh') ? 'zho' : 'eng'

    window.initGeetest4(
      {
        captchaId,
        product: mode,
        language: lang,
        nativeButton: { width: '100%', height: '42px' },
      },
      (captcha: GeetestCaptchaInstance) => {
        if (gen !== initGeneration) {
          captcha.destroy?.()
          return
        }
        instance = captcha
        if (mode !== 'bind' && containerRef.value) {
          captcha.appendTo?.(containerRef.value)
        }
        captcha.onReady?.(() => {
          if (gen === initGeneration) {
            isLoading.value = false
          }
        })
        captcha.onSuccess?.(() => {
          const result = captcha.getValidate?.()
          if (result && result.lot_number && result.captcha_output && result.pass_token && result.gen_time) {
            const proof: GeetestValidateResult = {
              lot_number: String(result.lot_number),
              captcha_output: String(result.captcha_output),
              pass_token: String(result.pass_token),
              gen_time: String(result.gen_time),
            }
            emit('verify', proof)
            resolvePendingBind(proof)
          } else {
            emit('error')
            resolvePendingBind(null)
          }
        })
        captcha.onError?.(() => {
          isLoading.value = false
          emit('error')
          resolvePendingBind(null)
        })
        captcha.onClose?.(() => {
          resolvePendingBind(null)
        })
      }
    )
  } catch {
    if (gen === initGeneration) {
      isLoading.value = false
      emit('error')
    }
  }
}

function reset(): void {
  resolvePendingBind(null)
  if (instance) {
    try {
      instance.reset?.()
      emit('expire')
    } catch {
      void initWidget()
    }
  }
}

async function verify(): Promise<GeetestValidateResult | null> {
  if (!instance) {
    await initWidget()
  }
  if (!instance) {
    emit('error')
    return null
  }
  return new Promise<GeetestValidateResult | null>((resolve) => {
    resolvePendingBind(null)
    pendingBindResolve = resolve
    try {
      instance?.showCaptcha?.()
    } catch {
      resolvePendingBind(null)
      emit('error')
    }
  })
}

watch(
  () => [props.captchaId, props.product, locale.value],
  () => {
    void initWidget()
  }
)

onMounted(() => {
  void initWidget()
})

onUnmounted(() => {
  initGeneration++
  cleanup()
})

defineExpose({ reset, verify })
</script>

<style scoped>
.geetest-captcha-container :deep(.geetest_captcha),
.geetest-captcha-container :deep(.geetest_holder) {
  width: 100% !important;
  min-width: 0 !important;
}
</style>
