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

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'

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
const loading = ref(true)
const containerRef = ref<HTMLElement | null>(null)
const widgetId = ref<string | null>(null)
const scriptLoaded = ref(false)
const isCompact = ref(false)
let observer: ResizeObserver | undefined
let renderedSize: TurnstileRenderOptions['size']

function resolvedTheme(): 'light' | 'dark' | 'auto' {
  if (props.theme !== 'auto') return props.theme
  if (typeof document !== 'undefined') {
    return document.documentElement.classList.contains('dark') ? 'dark' : 'light'
  }
  return 'auto'
}

function widgetSize() {
  const width = containerRef.value?.clientWidth ?? 0
  return width > 0 && width < 300 ? 'compact' : props.size
}

const loadScript = (): Promise<void> => {
  return new Promise((resolve, reject) => {
    if (window.turnstile) {
      scriptLoaded.value = true
      resolve()
      return
    }

    // Check if script is already loading
    const existingScript = document.querySelector('script[src*="turnstile"]')
    if (existingScript) {
      window.onTurnstileLoad = () => {
        scriptLoaded.value = true
        resolve()
      }
      return
    }

    const script = document.createElement('script')
    script.src = 'https://challenges.cloudflare.com/turnstile/v0/api.js?onload=onTurnstileLoad'
    script.async = true
    script.defer = true

    window.onTurnstileLoad = () => {
      scriptLoaded.value = true
      resolve()
    }

    script.onerror = () => {
      reject(new Error('Failed to load Turnstile script'))
    }

    document.head.appendChild(script)
  })
}

const renderWidget = () => {
  if (!window.turnstile || !containerRef.value || !props.siteKey) {
    return
  }

  // Remove existing widget if any
  if (widgetId.value) {
    try {
      window.turnstile.remove(widgetId.value)
    } catch {
      // Ignore errors when removing
    }
    widgetId.value = null
    emit('expire')
  }

  // Clear container
  containerRef.value.innerHTML = ''

  renderedSize = widgetSize()
  isCompact.value = renderedSize === 'compact'
  widgetId.value = window.turnstile.render(containerRef.value, {
    sitekey: props.siteKey,
    callback: (token: string) => {
      emit('verify', token)
    },
    'expired-callback': () => {
      emit('expire')
    },
    'error-callback': () => {
      emit('error')
    },
    theme: resolvedTheme(),
    size: renderedSize
  })
}

const reset = () => {
  if (window.turnstile && widgetId.value) {
    window.turnstile.reset(widgetId.value)
  }
}

// Expose reset method to parent
defineExpose({ reset })

onMounted(async () => {
  if (!props.siteKey) {
    return
  }

  try {
    await loadScript()
    if (!containerRef.value) return
    renderWidget()
    if (typeof ResizeObserver !== 'undefined') {
      observer = new ResizeObserver(() => {
        if (containerRef.value?.clientWidth && widgetSize() !== renderedSize) renderWidget()
      })
      observer.observe(containerRef.value)
    }
  } catch (error) {
    console.error('Failed to initialize Turnstile:', error)
    emit('error')
  } finally {
    loading.value = false
  }
})

onUnmounted(() => {
  observer?.disconnect()
  if (window.turnstile && widgetId.value) {
    try {
      window.turnstile.remove(widgetId.value)
    } catch {
      // Ignore errors when removing
    }
  }
})

// Re-render when siteKey changes
watch(
  () => props.siteKey,
  (newKey) => {
    if (newKey && scriptLoaded.value) {
      renderWidget()
    }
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
