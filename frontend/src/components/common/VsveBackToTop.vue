<template>
  <Transition name="vsve-fab-pop">
    <button
      v-if="visible"
      type="button"
      class="vsve-glass-popover group fixed right-5 z-40 flex h-11 w-11 items-center justify-center rounded-full border border-gray-200/90 text-gray-800 shadow-lg shadow-black/10 transition-all duration-200 hover:-translate-y-0.5 hover:border-gray-300 hover:text-gray-950 hover:shadow-xl dark:border-dark-700/90 dark:text-dark-100 dark:shadow-black/40 dark:hover:border-dark-500 dark:hover:text-white"
      :style="{ bottom: `${bottomOffset}px` }"
      :title="label"
      :aria-label="label"
      @click="scrollToTop"
    >
      <!-- Subtle Circular Scroll Progress Ring -->
      <svg
        class="pointer-events-none absolute inset-0 h-full w-full -rotate-90"
        viewBox="0 0 44 44"
        aria-hidden="true"
      >
        <circle
          cx="22"
          cy="22"
          r="20"
          fill="none"
          stroke="currentColor"
          stroke-opacity="0.1"
          stroke-width="1.5"
        />
        <circle
          cx="22"
          cy="22"
          r="20"
          fill="none"
          stroke="currentColor"
          stroke-opacity="0.72"
          stroke-width="1.5"
          stroke-linecap="round"
          :stroke-dasharray="ringCircumference"
          :stroke-dashoffset="ringDashOffset"
          class="transition-[stroke-dashoffset] duration-150 ease-out"
        />
      </svg>

      <!-- Upward Arrow -->
      <svg
        class="relative h-4 w-4 transition-transform duration-200 group-hover:-translate-y-0.5"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
        stroke-width="2"
      >
        <path stroke-linecap="round" stroke-linejoin="round" d="M5 10l7-7m0 0l7 7m-7-7v18" />
      </svg>
    </button>
  </Transition>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(
  defineProps<{
    /** Optional scrollable container element (defaults to window scrolling) */
    target?: HTMLElement | null
    /** Scroll threshold in px before showing button */
    threshold?: number
    /** Bottom offset in px (e.g. 76 when stacking above a support FAB) */
    bottomOffset?: number
  }>(),
  {
    target: null,
    threshold: 280,
    bottomOffset: 24,
  }
)

const { locale } = useI18n()
const visible = ref(false)
const progress = ref(0)

const ringCircumference = 2 * Math.PI * 20
const ringDashOffset = computed(() => ringCircumference * (1 - Math.min(1, Math.max(0, progress.value))))
const label = computed(() =>
  String(locale.value || '').toLowerCase().startsWith('zh') ? '返回顶部' : 'Back to top'
)

let boundEl: HTMLElement | Window | null = null

function updateScrollState(): void {
  if (props.target) {
    const scrollTop = props.target.scrollTop
    const maxScroll = Math.max(1, props.target.scrollHeight - props.target.clientHeight)
    visible.value = scrollTop > props.threshold
    progress.value = scrollTop / maxScroll
    return
  }
  const scrollTop = window.scrollY || document.documentElement.scrollTop || 0
  const maxScroll = Math.max(1, document.documentElement.scrollHeight - window.innerHeight)
  visible.value = scrollTop > props.threshold
  progress.value = scrollTop / maxScroll
}

function scrollToTop(): void {
  if (props.target) {
    props.target.scrollTo({ top: 0, behavior: 'smooth' })
  } else {
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

function bindListener(el: HTMLElement | null): void {
  if (boundEl) {
    boundEl.removeEventListener('scroll', updateScrollState)
    boundEl = null
  }
  const nextTarget: HTMLElement | Window = el ?? window
  nextTarget.addEventListener('scroll', updateScrollState, { passive: true })
  boundEl = nextTarget
  updateScrollState()
}

watch(
  () => props.target,
  (next) => {
    bindListener(next ?? null)
  }
)

onMounted(() => {
  bindListener(props.target ?? null)
})

onBeforeUnmount(() => {
  if (boundEl) {
    boundEl.removeEventListener('scroll', updateScrollState)
    boundEl = null
  }
})
</script>

<style scoped>
.vsve-fab-pop-enter-active {
  transition:
    opacity 220ms var(--vsve-ease-apple-glass),
    transform 240ms var(--vsve-ease-apple-spring);
}
.vsve-fab-pop-leave-active {
  transition:
    opacity 150ms ease-in,
    transform 160ms ease-in;
}
.vsve-fab-pop-enter-from,
.vsve-fab-pop-leave-to {
  opacity: 0;
  transform: scale(0.82) translateY(10px);
}

@media (prefers-reduced-motion: reduce) {
  .vsve-fab-pop-enter-active,
  .vsve-fab-pop-leave-active {
    transition-duration: 1ms !important;
  }
  .vsve-fab-pop-enter-from,
  .vsve-fab-pop-leave-to {
    transform: none !important;
  }
}
</style>
