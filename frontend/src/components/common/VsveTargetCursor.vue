<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

/**
 * VSVE Target Cursor (Variant B — Lock-Only 4-Corner Magnetic Reticle).
 * Designed to pair seamlessly with the global SpongeBob hardware cursor theme:
 * - Idle / text / disabled / help / drag states use native hardware SpongeBob cursors
 *   with zero rAF overhead and zero cursor: none hiding risk.
 * - Hovering interactive buttons/links/components reveals the 4 independent L-shaped
 *   corners wrapping the target edges with ±3px parallax and 3px inward press recoil,
 *   while SpongeBob's pointing hand (link.png) remains cleanly visible inside.
 * - Automatically disabled on touch / coarse pointers and prefers-reduced-motion.
 */

const TARGET_SELECTOR =
  'a[href], button:not(:disabled), [role="button"]:not([aria-disabled="true"]), .cursor-target'

const PAD = 5
const ENTRY_EXPAND = 12
const CORNER_SIZE = 10
const LERP = 0.28
const MAX_TARGET_WIDTH = 460
const MAX_TARGET_HEIGHT = 160

const enabled = ref(false)
const isVisible = ref(false)
const isLocked = ref(false)

const tlRef = ref<HTMLElement | null>(null)
const trRef = ref<HTMLElement | null>(null)
const brRef = ref<HTMLElement | null>(null)
const blRef = ref<HTMLElement | null>(null)

let rafId = 0
let scrollIdleTimer: ReturnType<typeof setTimeout> | null = null
let domObserver: MutationObserver | null = null
let mx = 0
let my = 0
let hasPointerPosition = false
let lockedEl: HTMLElement | null = null
let isPressed = false
let cur = [
  { x: 0, y: 0 },
  { x: 0, y: 0 },
  { x: 0, y: 0 },
  { x: 0, y: 0 },
]

function isElementDisabled(el: HTMLElement): boolean {
  if (el.hasAttribute('disabled') || el.getAttribute('aria-disabled') === 'true') {
    return true
  }
  if (typeof el.matches === 'function' && el.matches(':disabled')) {
    return true
  }
  return Boolean(el.closest('[aria-disabled="true"], fieldset:disabled'))
}

function findInteractiveTarget(target: EventTarget | null): HTMLElement | null {
  if (!(target instanceof Element)) return null
  const hit = target.closest(TARGET_SELECTOR)
  if (!(hit instanceof HTMLElement)) return null
  if (isElementDisabled(hit)) {
    return null
  }
  const rect = hit.getBoundingClientRect()
  if (rect.width < 4 || rect.height < 4) return null
  if (
    !hit.classList.contains('cursor-target') &&
    (rect.width > MAX_TARGET_WIDTH || rect.height > MAX_TARGET_HEIGHT)
  ) {
    return null
  }
  return hit
}

function clearScrollIdleTimer(): void {
  if (scrollIdleTimer !== null) {
    clearTimeout(scrollIdleTimer)
    scrollIdleTimer = null
  }
}

function cancelTick(): void {
  if (rafId) {
    window.cancelAnimationFrame(rafId)
    rafId = 0
  }
}

function unwatchLockedElement(): void {
  if (domObserver) {
    domObserver.disconnect()
    domObserver = null
  }
}

function watchLockedElement(): void {
  if (domObserver || typeof MutationObserver === 'undefined' || !document.body) {
    return
  }
  domObserver = new MutationObserver(() => {
    if (
      lockedEl &&
      (!document.contains(lockedEl) ||
        isElementDisabled(lockedEl) ||
        lockedEl.getClientRects().length === 0)
    ) {
      releaseLock()
    }
  })
  domObserver.observe(document.body, {
    childList: true,
    subtree: true,
    attributes: true,
    attributeFilter: ['disabled', 'aria-disabled', 'style', 'class', 'hidden'],
  })
}

function releaseLock(): void {
  lockedEl = null
  isLocked.value = false
  isVisible.value = false
  unwatchLockedElement()
  cancelTick()
}

function applyCornerTransforms(): void {
  const corners = [tlRef.value, trRef.value, brRef.value, blRef.value]
  for (let i = 0; i < 4; i++) {
    const corner = corners[i]
    if (corner) {
      corner.style.transform = `translate3d(${cur[i].x.toFixed(1)}px, ${cur[i].y.toFixed(1)}px, 0)`
    }
  }
}

function seedCornersAroundTarget(el: HTMLElement): void {
  const r = el.getBoundingClientRect()
  const pad = PAD + ENTRY_EXPAND
  cur = [
    { x: r.left - pad, y: r.top - pad },
    { x: r.right + pad - CORNER_SIZE, y: r.top - pad },
    { x: r.right + pad - CORNER_SIZE, y: r.bottom + pad - CORNER_SIZE },
    { x: r.left - pad, y: r.bottom + pad - CORNER_SIZE },
  ]
  applyCornerTransforms()
}

function lockOntoTarget(hit: HTMLElement | null): void {
  if (!hit) {
    if (lockedEl || isLocked.value || isVisible.value) {
      releaseLock()
    }
    return
  }

  const wasLocked = isLocked.value && lockedEl !== null
  lockedEl = hit
  isLocked.value = true
  isVisible.value = true
  watchLockedElement()

  // Freshly locking from idle: seed slightly outside the target so corners snap inward
  // cleanly instead of flying across the viewport from a distant prior button.
  if (!wasLocked) {
    seedCornersAroundTarget(hit)
  }
  requestTick()
}

function handlePointerMove(e: PointerEvent): void {
  if (e.pointerType && e.pointerType !== 'mouse' && e.pointerType !== 'pen') {
    return
  }
  clearScrollIdleTimer()
  mx = e.clientX
  my = e.clientY
  hasPointerPosition = true

  // Fast path: staying inside an already-locked enabled target avoids redundant
  // closest() + getBoundingClientRect() forced reflows on every mouse pixel.
  if (
    lockedEl &&
    e.target instanceof Node &&
    lockedEl.contains(e.target) &&
    document.contains(lockedEl) &&
    !isElementDisabled(lockedEl)
  ) {
    const innerHit = findInteractiveTarget(e.target)
    if (innerHit === lockedEl) {
      requestTick()
      return
    }
  }

  lockOntoTarget(findInteractiveTarget(e.target))
}

function handlePointerDown(e: PointerEvent): void {
  if (e.pointerType && e.pointerType !== 'mouse' && e.pointerType !== 'pen') {
    return
  }
  if (typeof e.button === 'number' && e.button !== 0) {
    return
  }
  isPressed = true
  if (isLocked.value && lockedEl) {
    requestTick()
  }
}

function handlePointerRelease(): void {
  if (!isPressed) return
  isPressed = false
  if (isLocked.value && lockedEl) {
    requestTick()
  }
}

function handlePointerLeave(): void {
  clearScrollIdleTimer()
  hasPointerPosition = false
  isPressed = false
  releaseLock()
}

function requestTick(): void {
  if (!rafId && isVisible.value && isLocked.value && !document.hidden) {
    rafId = window.requestAnimationFrame(tick)
  }
}

function refreshTarget(): void {
  if (document.hidden || !hasPointerPosition) {
    releaseLock()
    return
  }
  if (typeof document.elementFromPoint !== 'function') {
    return
  }
  lockOntoTarget(findInteractiveTarget(document.elementFromPoint(mx, my)))
}

// During active scrolling, release any locked button immediately instead of calling
// elementFromPoint/getBoundingClientRect on every scroll pixel (prevents forced reflow
// stalls inside large modals), then re-acquire the target once scrolling settles.
function handleScroll(e: Event): void {
  if (document.hidden || !hasPointerPosition) return
  const scrollTarget = e.target
  // Ignore scroll events from unrelated containers (e.g. streaming chat output)
  // that do not contain the currently locked target.
  if (
    lockedEl &&
    scrollTarget instanceof Node &&
    scrollTarget !== document &&
    scrollTarget !== document.documentElement &&
    !scrollTarget.contains(lockedEl)
  ) {
    return
  }
  if (lockedEl || isLocked.value || isVisible.value) {
    releaseLock()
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
  if (!document.hidden && isVisible.value && isLocked.value) {
    if (
      !lockedEl ||
      !document.contains(lockedEl) ||
      isElementDisabled(lockedEl) ||
      lockedEl.getClientRects().length === 0
    ) {
      releaseLock()
      return
    }

    const corners = [tlRef.value, trRef.value, brRef.value, blRef.value]
    if (corners.every(Boolean)) {
      const pressInset = isPressed ? 3 : 0
      const r = lockedEl.getBoundingClientRect()
      const relX = r.width > 0 ? (mx - (r.left + r.width / 2)) / (r.width / 2) : 0
      const relY = r.height > 0 ? (my - (r.top + r.height / 2)) / (r.height / 2) : 0
      const px = Math.max(-1, Math.min(1, relX)) * 3
      const py = Math.max(-1, Math.min(1, relY)) * 3
      const pad = PAD - pressInset

      const targets = [
        { x: r.left - pad + px, y: r.top - pad + py },
        { x: r.right + pad - CORNER_SIZE + px, y: r.top - pad + py },
        { x: r.right + pad - CORNER_SIZE + px, y: r.bottom + pad - CORNER_SIZE + py },
        { x: r.left - pad + px, y: r.bottom + pad - CORNER_SIZE + py },
      ]

      for (let i = 0; i < 4; i++) {
        cur[i].x += (targets[i].x - cur[i].x) * LERP
        cur[i].y += (targets[i].y - cur[i].y) * LERP
        if (Math.abs(targets[i].x - cur[i].x) > 0.05 || Math.abs(targets[i].y - cur[i].y) > 0.05) {
          moving = true
        }
      }
      applyCornerTransforms()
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

  window.addEventListener('pointermove', handlePointerMove, { passive: true })
  window.addEventListener('pointerdown', handlePointerDown, { passive: true })
  window.addEventListener('pointerup', handlePointerRelease, { passive: true })
  window.addEventListener('pointercancel', handlePointerRelease, { passive: true })
  window.addEventListener('dragstart', handlePointerRelease, { passive: true })
  document.addEventListener('mouseleave', handlePointerLeave)
  window.addEventListener('blur', handlePointerLeave)
  window.addEventListener('resize', refreshTarget, { passive: true })
  document.addEventListener('scroll', handleScroll, { capture: true, passive: true })
  document.addEventListener('visibilitychange', refreshTarget)
})

onBeforeUnmount(() => {
  clearScrollIdleTimer()
  unwatchLockedElement()
  cancelTick()
  if (typeof document !== 'undefined') {
    document.removeEventListener('mouseleave', handlePointerLeave)
    document.removeEventListener('scroll', handleScroll, true)
    document.removeEventListener('visibilitychange', refreshTarget)
  }
  if (typeof window !== 'undefined') {
    window.removeEventListener('pointermove', handlePointerMove)
    window.removeEventListener('pointerdown', handlePointerDown)
    window.removeEventListener('pointerup', handlePointerRelease)
    window.removeEventListener('pointercancel', handlePointerRelease)
    window.removeEventListener('dragstart', handlePointerRelease)
    window.removeEventListener('blur', handlePointerLeave)
    window.removeEventListener('resize', refreshTarget)
  }
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="enabled"
      class="vsve-target-cursor"
      :class="{ visible: isVisible, locked: isLocked }"
      aria-hidden="true"
    >
      <div ref="tlRef" class="vsve-tc-corner vsve-tc-tl" />
      <div ref="trRef" class="vsve-tc-corner vsve-tc-tr" />
      <div ref="brRef" class="vsve-tc-corner vsve-tc-br" />
      <div ref="blRef" class="vsve-tc-corner vsve-tc-bl" />
    </div>
  </Teleport>
</template>
