<template>
  <div
    ref="containerRef"
    class="vsve-true-focus relative inline-flex flex-wrap items-center gap-x-2.5 gap-y-2"
    @mouseleave="handleContainerLeave"
  >
    <span
      v-for="(segment, idx) in segments"
      :key="`${idx}-${segment}`"
      :ref="(el) => setWordRef(el, idx)"
      class="relative inline-block select-none px-1 py-0.5 transition-[filter,opacity] will-change-[filter,opacity]"
      :style="wordStyle(idx)"
      @mouseenter="handleWordEnter(idx)"
    >
      {{ segment }}
    </span>

    <!-- 4-Corner Gliding Focus Frame -->
    <div
      v-if="!reducedMotion && frameReady"
      class="pointer-events-none absolute left-0 top-0 will-change-transform"
      :style="frameStyle"
      aria-hidden="true"
    >
      <span
        class="absolute -left-1.5 -top-1.5 h-3 w-3 rounded-tl-[3px] border-l-2 border-t-2"
        :style="cornerStyle"
      />
      <span
        class="absolute -right-1.5 -top-1.5 h-3 w-3 rounded-tr-[3px] border-r-2 border-t-2"
        :style="cornerStyle"
      />
      <span
        class="absolute -bottom-1.5 -right-1.5 h-3 w-3 rounded-br-[3px] border-b-2 border-r-2"
        :style="cornerStyle"
      />
      <span
        class="absolute -bottom-1.5 -left-1.5 h-3 w-3 rounded-bl-[3px] border-b-2 border-l-2"
        :style="cornerStyle"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
  type ComponentPublicInstance,
  type CSSProperties,
} from 'vue'

/**
 * VSVE True Focus — Vue 3 port of ReactBits TrueFocus adapted for VSVE monochrome Hero.
 * - Auto-cycles focus across semantic segments with smooth 4-corner L-bracket frame
 * - Instant hover manual takeover; resumes cycling on pointer leave
 * - Zero drift on resize / locale switch via ResizeObserver
 */

const props = withDefaults(
  defineProps<{
    segments: string[]
    blurAmount?: number
    animationDuration?: number
    pauseBetweenAnimations?: number
    borderColor?: string
    glowColor?: string
  }>(),
  {
    blurAmount: 4,
    animationDuration: 0.45,
    pauseBetweenAnimations: 1.4,
    borderColor: '#fafafa',
    glowColor: 'rgba(250, 250, 250, 0.34)',
  }
)

const containerRef = ref<HTMLElement | null>(null)
const wordRefs = ref<Array<HTMLElement | null>>([])
const currentIndex = ref(0)
const isManualHover = ref(false)
const reducedMotion = ref(false)
const frameReady = ref(false)

const frameRect = ref({
  x: 0,
  y: 0,
  width: 0,
  height: 0,
})

let cycleTimer: ReturnType<typeof setInterval> | null = null
let resizeObserver: ResizeObserver | null = null

function setWordRef(el: Element | ComponentPublicInstance | null, idx: number): void {
  wordRefs.value[idx] = el instanceof HTMLElement ? el : null
}

function measureActiveSegment(): void {
  const container = containerRef.value
  const target = wordRefs.value[currentIndex.value]
  if (!container || !target) return

  const cRect = container.getBoundingClientRect()
  const tRect = target.getBoundingClientRect()
  if (tRect.width <= 0 || tRect.height <= 0) return

  frameRect.value = {
    x: tRect.left - cRect.left,
    y: tRect.top - cRect.top,
    width: tRect.width,
    height: tRect.height,
  }
  frameReady.value = true
}

function stopCycle(): void {
  if (cycleTimer) {
    clearInterval(cycleTimer)
    cycleTimer = null
  }
}

function startCycle(): void {
  stopCycle()
  if (reducedMotion.value || props.segments.length <= 1) return

  const intervalMs = Math.max(
    600,
    Math.round((props.animationDuration + props.pauseBetweenAnimations) * 1000)
  )
  cycleTimer = setInterval(() => {
    if (isManualHover.value || document.hidden || props.segments.length <= 1) return
    currentIndex.value = (currentIndex.value + 1) % props.segments.length
  }, intervalMs)
}

function handleWordEnter(idx: number): void {
  if (reducedMotion.value) return
  isManualHover.value = true
  currentIndex.value = idx
}

function handleContainerLeave(): void {
  if (reducedMotion.value) return
  isManualHover.value = false
}

function wordStyle(idx: number): CSSProperties {
  if (reducedMotion.value) {
    return { filter: 'blur(0px)', opacity: 1 }
  }
  const active = idx === currentIndex.value
  return {
    filter: active ? 'blur(0px)' : `blur(${props.blurAmount}px)`,
    opacity: active ? 1 : 0.56,
    transitionDuration: `${props.animationDuration}s`,
    transitionTimingFunction: 'cubic-bezier(0.22, 1, 0.36, 1)',
  }
}

const frameStyle = computed<CSSProperties>(() => ({
  transform: `translate3d(${frameRect.value.x.toFixed(1)}px, ${frameRect.value.y.toFixed(1)}px, 0)`,
  width: `${frameRect.value.width.toFixed(1)}px`,
  height: `${frameRect.value.height.toFixed(1)}px`,
  transition: `transform ${props.animationDuration}s cubic-bezier(0.22, 1, 0.36, 1), width ${props.animationDuration}s cubic-bezier(0.22, 1, 0.36, 1), height ${props.animationDuration}s cubic-bezier(0.22, 1, 0.36, 1)`,
}))

const cornerStyle = computed<CSSProperties>(() => ({
  borderColor: props.borderColor,
  filter: `drop-shadow(0 0 5px ${props.glowColor})`,
}))

watch(currentIndex, () => {
  void nextTick(measureActiveSegment)
})

watch(
  () => props.segments,
  () => {
    currentIndex.value = 0
    wordRefs.value = []
    void nextTick(() => {
      measureActiveSegment()
      startCycle()
    })
  }
)

onMounted(() => {
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    reducedMotion.value = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  }

  void nextTick(() => {
    measureActiveSegment()
    startCycle()
  })

  if (typeof ResizeObserver !== 'undefined' && containerRef.value) {
    resizeObserver = new ResizeObserver(() => {
      measureActiveSegment()
    })
    resizeObserver.observe(containerRef.value)
  }
  window.addEventListener('resize', measureActiveSegment, { passive: true })
})

onBeforeUnmount(() => {
  stopCycle()
  resizeObserver?.disconnect()
  resizeObserver = null
  if (typeof window !== 'undefined') {
    window.removeEventListener('resize', measureActiveSegment)
  }
})
</script>
