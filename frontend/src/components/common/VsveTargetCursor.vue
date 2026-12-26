<template>
  <Teleport to="body">
    <div
      v-if="enabled"
      class="vsve-target-cursor"
      :class="{ visible: isVisible, locked: isLocked }"
      aria-hidden="true"
    >
      <div ref="dotRef" class="vsve-tc-dot" />
      <div ref="tlRef" class="vsve-tc-corner vsve-tc-tl" />
      <div ref="trRef" class="vsve-tc-corner vsve-tc-tr" />
      <div ref="brRef" class="vsve-tc-corner vsve-tc-br" />
      <div ref="blRef" class="vsve-tc-corner vsve-tc-bl" />
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

/**
 * VSVE Target Cursor — 4-corner independently lerped magnetic reticle.
 * Adapted from x_videonice's Target Cursor engine in VSVE monochrome styling:
 * - Zero-lag 5x5 center dot
 * - 4 independent 10x10 L-shaped corners (lerp 0.28, upright non-spinning)
 * - Magnetic lock + ±3px parallax on interactive controls (a, button, [role="button"], .cursor-target)
 * - 3px inward press recoil on pointerdown
 * - Automatically disabled on touch / coarse pointers and prefers-reduced-motion
 */

const TARGET_SELECTOR =
  'a[href], button:not(:disabled), [role="button"]:not([aria-disabled="true"]), .cursor-target'

const PAD = 5
const IDLE_HALF = 13
const CORNER_SIZE = 10
const LERP = 0.28

const enabled = ref(false)
const isVisible = ref(false)
const isLocked = ref(false)

const dotRef = ref<HTMLElement | null>(null)
const tlRef = ref<HTMLElement | null>(null)
const trRef = ref<HTMLElement | null>(null)
const brRef = ref<HTMLElement | null>(null)
const blRef = ref<HTMLElement | null>(null)

let rafId = 0
let scrollIdleTimer: ReturnType<typeof setTimeout> | null = null
let mx = 0
let my = 0
let lockedEl: HTMLElement | null = null
let isPressed = false
let cur = [
  { x: 0, y: 0 },
  { x: 0, y: 0 },
  { x: 0, y: 0 },
  { x: 0, y: 0 },
]

function findInteractiveTarget(target: EventTarget | null): HTMLElement | null {
  if (!(target instanceof Element)) return null
  const hit = target.closest(TARGET_SELECTOR)
  if (!(hit instanceof HTMLElement)) return null
  if (hit.hasAttribute('disabled') || hit.getAttribute('aria-disabled') === 'true') {
    return null
  }
  const rect = hit.getBoundingClientRect()
  if (rect.width < 4 || rect.height < 4) return null
  return hit
}

function clearScrollIdleTimer(): void {
  if (scrollIdleTimer !== null) {
    clearTimeout(scrollIdleTimer)
    scrollIdleTimer = null
  }
}

function handlePointerMove(e: PointerEvent): void {
  if (e.pointerType && e.pointerType !== 'mouse' && e.pointerType !== 'pen') {
    return
  }
  clearScrollIdleTimer()
  mx = e.clientX
  my = e.clientY

  if (!isVisible.value) {
    isVisible.value = true
    cur = [
      { x: mx - IDLE_HALF, y: my - IDLE_HALF },
      { x: mx + IDLE_HALF - CORNER_SIZE, y: my - IDLE_HALF },
      { x: mx + IDLE_HALF - CORNER_SIZE, y: my + IDLE_HALF - CORNER_SIZE },
      { x: mx - IDLE_HALF, y: my + IDLE_HALF - CORNER_SIZE },
    ]
  }

  if (dotRef.value) {
    dotRef.value.style.transform = `translate3d(${mx}px, ${my}px, 0)`
  }

  const hit = findInteractiveTarget(e.target)
  lockedEl = hit
  isLocked.value = Boolean(hit)
  requestTick()
}

function handlePointerDown(): void {
  isPressed = true
  requestTick()
}

function handlePointerUp(): void {
  isPressed = false
  requestTick()
}

function handlePointerLeave(): void {
  clearScrollIdleTimer()
  isVisible.value = false
  isLocked.value = false
  lockedEl = null
  isPressed = false
}

function requestTick(): void {
  if (!rafId && isVisible.value && !document.hidden) rafId = window.requestAnimationFrame(tick)
}

function refreshTarget(): void {
  if (!isVisible.value || document.hidden) return
  lockedEl = findInteractiveTarget(document.elementFromPoint(mx, my))
  isLocked.value = Boolean(lockedEl)
  requestTick()
}

// During active scrolling, release any locked button immediately instead of calling
// elementFromPoint/getBoundingClientRect on every scroll pixel (prevents forced reflow
// stalls inside large modals), then re-acquire the target once scrolling settles.
function handleScroll(): void {
  if (!isVisible.value || document.hidden) return
  if (lockedEl || isLocked.value) {
    lockedEl = null
    isLocked.value = false
    requestTick()
  }
  clearScrollIdleTimer()
  scrollIdleTimer = setTimeout(() => {
    scrollIdleTimer = null
    refreshTarget()
  }, 120)
}

function tick(): void {
  rafId = 0
  let moving = false
  if (!document.hidden && isVisible.value) {
    const corners = [tlRef.value, trRef.value, brRef.value, blRef.value]
    if (corners.every(Boolean)) {
      const pressInset = isPressed ? 3 : 0
      let targets: Array<{ x: number; y: number }>

      if (lockedEl && document.contains(lockedEl) && lockedEl.getClientRects().length > 0) {
        const r = lockedEl.getBoundingClientRect()
        const relX = r.width > 0 ? (mx - (r.left + r.width / 2)) / (r.width / 2) : 0
        const relY = r.height > 0 ? (my - (r.top + r.height / 2)) / (r.height / 2) : 0
        const px = Math.max(-1, Math.min(1, relX)) * 3
        const py = Math.max(-1, Math.min(1, relY)) * 3
        const pad = PAD - pressInset

        targets = [
          { x: r.left - pad + px, y: r.top - pad + py },
          { x: r.right + pad - CORNER_SIZE + px, y: r.top - pad + py },
          { x: r.right + pad - CORNER_SIZE + px, y: r.bottom + pad - CORNER_SIZE + py },
          { x: r.left - pad + px, y: r.bottom + pad - CORNER_SIZE + py },
        ]
      } else {
        if (lockedEl) {
          lockedEl = null
          isLocked.value = false
        }
        const half = IDLE_HALF - pressInset
        targets = [
          { x: mx - half, y: my - half },
          { x: mx + half - CORNER_SIZE, y: my - half },
          { x: mx + half - CORNER_SIZE, y: my + half - CORNER_SIZE },
          { x: mx - half, y: my + half - CORNER_SIZE },
        ]
      }

      for (let i = 0; i < 4; i++) {
        cur[i].x += (targets[i].x - cur[i].x) * LERP
        cur[i].y += (targets[i].y - cur[i].y) * LERP
        if (Math.abs(targets[i].x - cur[i].x) > 0.05 || Math.abs(targets[i].y - cur[i].y) > 0.05) moving = true
        const corner = corners[i]
        if (corner) {
          corner.style.transform = `translate3d(${cur[i].x.toFixed(1)}px, ${cur[i].y.toFixed(1)}px, 0)`
        }
      }
    }
  }

  if (moving) requestTick()
}

onMounted(() => {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return
  }
  const prefersReduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  const isFinePointer = window.matchMedia('(hover: hover) and (pointer: fine)').matches
  if (prefersReduced || !isFinePointer) {
    return
  }

  enabled.value = true
  mx = window.innerWidth / 2
  my = window.innerHeight / 2
  document.body.classList.add('vsve-has-target-cursor')

  window.addEventListener('pointermove', handlePointerMove, { passive: true })
  window.addEventListener('pointerdown', handlePointerDown, { passive: true })
  window.addEventListener('pointerup', handlePointerUp, { passive: true })
  document.addEventListener('mouseleave', handlePointerLeave)
  window.addEventListener('blur', handlePointerLeave)
  window.addEventListener('resize', refreshTarget, { passive: true })
  document.addEventListener('scroll', handleScroll, { capture: true, passive: true })
  document.addEventListener('visibilitychange', refreshTarget)
})

onBeforeUnmount(() => {
  clearScrollIdleTimer()
  if (rafId) {
    window.cancelAnimationFrame(rafId)
    rafId = 0
  }
  if (typeof document !== 'undefined') {
    document.body.classList.remove('vsve-has-target-cursor')
    document.removeEventListener('mouseleave', handlePointerLeave)
    document.removeEventListener('scroll', handleScroll, true)
    document.removeEventListener('visibilitychange', refreshTarget)
  }
  if (typeof window !== 'undefined') {
    window.removeEventListener('pointermove', handlePointerMove)
    window.removeEventListener('pointerdown', handlePointerDown)
    window.removeEventListener('pointerup', handlePointerUp)
    window.removeEventListener('blur', handlePointerLeave)
    window.removeEventListener('resize', refreshTarget)
  }
})
</script>
