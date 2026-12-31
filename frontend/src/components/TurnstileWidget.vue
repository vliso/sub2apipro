<template>
  <div v-if="siteKey" class="turnstile-wrapper relative">
    <div
      v-if="loading"
      role="status"
      class="absolute inset-0 z-10 flex items-center justify-center rounded-lg border border-gray-200/90 bg-gray-50/90 text-xs text-gray-500 dark:border-dark-700 dark:bg-dark-800/90 dark:text-dark-400"
    >
      {{ t('auth.captchaLoading') }}
    </div>
    <div
      ref="containerRef"
      class="turnstile-container"
      :class="{
        'turnstile-container--compact': isCompact,
        'turnstile-container--loading': loading,
      }"
    ></div>
  </div>
</template>

<script lang="ts">
interface TurnstileRenderOptions {
  sitekey: string
  callback: (token: string) => void
  'expired-callback'?: () => void
  'error-callback'?: () => void
  theme?: 'light' | 'dark' | 'auto'
  size?: 'normal' | 'compact' | 'flexible'
}

interface TurnstileAPI {
  render: (container: HTMLElement, options: TurnstileRenderOptions) => string
  reset: (widgetId?: string) => void
  remove: (widgetId?: string) => void
}

declare global {
  interface Window {
    turnstile?: TurnstileAPI
    onTurnstileLoad?: () => void
  }
}

const TURNSTILE_SCRIPT_SRC =
  'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit&onload=onTurnstileLoad'
const TURNSTILE_RESIZE_DEBOUNCE_MS = 180

let sharedScriptPromise: Promise<void> | null = null

export function resetTurnstileScriptLoaderForTests(): void {
  sharedScriptPromise = null
}
</script>

<script setup lang="ts">
import { shallowRef, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(
  defineProps<{
    siteKey: string
    theme?: 'light' | 'dark' | 'auto'
    size?: 'normal' | 'compact' | 'flexible'
  }>(),
  {
    theme: 'auto',
    size: 'flexible'
  }
)

const emit = defineEmits<{
  (e: 'verify', token: string): void
  (e: 'expire'): void
  (e: 'error'): void
}>()

const { t } = useI18n()
const loading = shallowRef(true)
const containerRef = shallowRef<HTMLElement | null>(null)
const widgetId = shallowRef<string | null>(null)
const isCompact = shallowRef(false)

let observer: ResizeObserver | undefined
let resizeTimer: ReturnType<typeof setTimeout> | null = null
let renderedSize: TurnstileRenderOptions['size']
let disposed = false
let initSeq = 0
let renderSeq = 0
let hasVerifiedToken = false

function resolvedTheme(): 'light' | 'dark' | 'auto' {
  if (props.theme !== 'auto') return props.theme
  if (typeof document !== 'undefined') {
    return document.documentElement.classList.contains('dark') ? 'dark' : 'light'
  }
  return 'auto'
}

function widgetSize(): TurnstileRenderOptions['size'] {
  const width = containerRef.value?.clientWidth ?? 0
  return width > 0 && width < 300 ? 'compact' : props.size
}

function clearResizeTimer(): void {
  if (resizeTimer !== null) {
    clearTimeout(resizeTimer)
    resizeTimer = null
  }
}

const loadScript = (): Promise<void> => {
  if (window.turnstile) {
    return Promise.resolve()
  }
  if (sharedScriptPromise) {
    return sharedScriptPromise
  }

  sharedScriptPromise = new Promise<void>((resolve, reject) => {
    const existingScript = document.querySelector<HTMLScriptElement>(
      'script[src*="challenges.cloudflare.com/turnstile/v0/api.js"]'
    )
    const previousOnLoad = window.onTurnstileLoad
    let settled = false

    const finish = () => {
      if (settled) return
      settled = true
      resolve()
    }

    const fail = (err: Error, scriptEl?: HTMLScriptElement | null) => {
      if (settled) return
      settled = true
      sharedScriptPromise = null
      scriptEl?.remove()
      reject(err)
    }

    window.onTurnstileLoad = () => {
      try {
        previousOnLoad?.()
      } finally {
        finish()
      }
    }

    if (existingScript) {
      if (window.turnstile) {
        finish()
        return
      }
      existingScript.addEventListener(
        'load',
        () => {
          if (window.turnstile) finish()
        },
        { once: true }
      )
      existingScript.addEventListener(
        'error',
        () => fail(new Error('Failed to load Turnstile script'), existingScript),
        { once: true }
      )
      return
    }

    const script = document.createElement('script')
    script.src = TURNSTILE_SCRIPT_SRC
    script.async = true
    script.defer = true
    script.onerror = () => {
      fail(new Error('Failed to load Turnstile script'), script)
    }

    document.head.appendChild(script)
  })

  return sharedScriptPromise
}

function removeExistingWidget(notifyExpireIfVerified: boolean): void {
  const previousId = widgetId.value
  widgetId.value = null
  const wasVerified = hasVerifiedToken
  hasVerifiedToken = false

  if (previousId && window.turnstile) {
    try {
      window.turnstile.remove(previousId)
    } catch {
      // Ignore errors when removing stale widgets
    }
  }

  if (notifyExpireIfVerified && wasVerified) {
    emit('expire')
  }
}

const renderWidget = () => {
  if (disposed || !window.turnstile || !containerRef.value || !props.siteKey) {
    return
  }

  removeExistingWidget(true)

  // Clear container before explicit render
  containerRef.value.innerHTML = ''

  const currentRenderSeq = ++renderSeq
  renderedSize = widgetSize()
  isCompact.value = renderedSize === 'compact'
  widgetId.value = window.turnstile.render(containerRef.value, {
    sitekey: props.siteKey,
    callback: (token: string) => {
      if (disposed || currentRenderSeq !== renderSeq) return
      hasVerifiedToken = true
      emit('verify', token)
    },
    'expired-callback': () => {
      if (disposed || currentRenderSeq !== renderSeq) return
      hasVerifiedToken = false
      emit('expire')
    },
    'error-callback': () => {
      if (disposed || currentRenderSeq !== renderSeq) return
      hasVerifiedToken = false
      emit('error')
    },
    theme: resolvedTheme(),
    size: renderedSize
  })
}

function ensureResizeObserver(): void {
  if (observer || disposed || !containerRef.value || typeof ResizeObserver === 'undefined') {
    return
  }
  observer = new ResizeObserver(() => {
    if (disposed || !containerRef.value) return
    const width = containerRef.value.clientWidth
    if (!width || widgetSize() === renderedSize) {
      clearResizeTimer()
      return
    }
    clearResizeTimer()
    resizeTimer = setTimeout(() => {
      resizeTimer = null
      if (disposed || !containerRef.value) return
      const settledWidth = containerRef.value.clientWidth
      if (settledWidth > 0 && widgetSize() !== renderedSize) {
        renderWidget()
      }
    }, TURNSTILE_RESIZE_DEBOUNCE_MS)
  })
  observer.observe(containerRef.value)
}

async function initializeWidget(): Promise<void> {
  if (disposed || !props.siteKey) {
    loading.value = false
    return
  }
  const currentInitSeq = ++initSeq
  loading.value = true
  try {
    await loadScript()
    if (disposed || currentInitSeq !== initSeq || !containerRef.value || !props.siteKey) {
      return
    }
    renderWidget()
    ensureResizeObserver()
  } catch (error) {
    if (!disposed && currentInitSeq === initSeq) {
      console.error('Failed to initialize Turnstile:', error)
      emit('error')
    }
  } finally {
    if (!disposed && currentInitSeq === initSeq) {
      loading.value = false
    }
  }
}

const reset = () => {
  hasVerifiedToken = false
  if (window.turnstile && widgetId.value) {
    window.turnstile.reset(widgetId.value)
  }
}

// Expose reset method to parent
defineExpose({ reset })

onMounted(() => {
  void initializeWidget()
})

onUnmounted(() => {
  disposed = true
  initSeq++
  renderSeq++
  clearResizeTimer()
  observer?.disconnect()
  observer = undefined
  removeExistingWidget(false)
})

// Re-initialize when siteKey changes (including late async settings load)
watch(
  () => props.siteKey,
  (newKey, oldKey) => {
    if (newKey === oldKey) return
    if (!newKey) {
      removeExistingWidget(true)
      loading.value = false
      return
    }
    void initializeWidget()
  }
)
</script>

<style scoped>
.turnstile-wrapper {
  min-width: 0;
  width: 100%;
}

.turnstile-container {
  display: block;
  width: 100%;
  min-height: 65px;
  line-height: 0;
  border-radius: 0.5rem;
  overflow: hidden;
}

.turnstile-container--loading {
  opacity: 0;
  pointer-events: none;
}

.turnstile-container:not(.turnstile-container--compact) :deep(> div),
.turnstile-container:not(.turnstile-container--compact) :deep(iframe) {
  width: 100% !important;
  max-width: 100% !important;
  display: block !important;
}

.turnstile-container--compact {
  display: flex;
  justify-content: center;
  min-height: 140px;
}
</style>
