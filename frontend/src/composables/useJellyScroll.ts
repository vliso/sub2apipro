/**
 * VSVE Apple-Style Jelly Scroll Physics Composable
 *
 * Layer 1 (Scroll Spring Reveal):
 *   IntersectionObserver reveals `[data-jelly-reveal]` elements once as they enter
 *   the viewport using an Apple-inspired spring overshoot animation.
 *
 * Layer 2 (Scroll-Velocity Jelly Inertia):
 *   A lightweight damped spring (`stiffness` + `damping`) tracks vertical scroll
 *   velocity and applies subtle, clamped GPU-only stretch/shift CSS variables
 *   (`--jelly-scale-y`, `--jelly-shift-y`) to `[data-jelly-surface]` containers,
 *   automatically pausing RAF once settled at rest (0% idle CPU).
 */

import { onBeforeUnmount, onMounted, type Ref } from 'vue'

export function useJellyScroll(containerRef: Ref<HTMLElement | null>): void {
  let observer: IntersectionObserver | null = null
  let rafId = 0
  let lastScrollY = 0
  let springPos = 0
  let springVel = 0
  let running = false

  const STIFFNESS = 0.14
  const DAMPING = 0.74
  const MAX_DISPLACEMENT = 12

  function applyJellyVars(value: number): void {
    const el = containerRef.value
    if (!el) return
    const clamped = Math.max(-MAX_DISPLACEMENT, Math.min(MAX_DISPLACEMENT, value))
    const scaleY = 1 + Math.abs(clamped) * 0.0012
    const shiftY = clamped * 0.55
    el.style.setProperty('--jelly-scale-y', scaleY.toFixed(4))
    el.style.setProperty('--jelly-shift-y', `${shiftY.toFixed(2)}px`)
  }

  function stepSpring(): void {
    const force = -STIFFNESS * springPos
    springVel = (springVel + force) * DAMPING
    springPos += springVel

    if (Math.abs(springPos) < 0.04 && Math.abs(springVel) < 0.04) {
      springPos = 0
      springVel = 0
      applyJellyVars(0)
      running = false
      rafId = 0
      return
    }

    applyJellyVars(springPos)
    rafId = window.requestAnimationFrame(stepSpring)
  }

  function handleScroll(): void {
    const currentY = window.scrollY || 0
    const delta = currentY - lastScrollY
    lastScrollY = currentY

    // Feed bounded scroll impulse into the spring velocity
    const impulse = Math.max(-18, Math.min(18, delta * 0.22))
    springVel += impulse

    if (!running) {
      running = true
      rafId = window.requestAnimationFrame(stepSpring)
    }
  }

  function setupRevealObserver(root: HTMLElement, reducedMotion: boolean): void {
    const targets = Array.from(root.querySelectorAll<HTMLElement>('[data-jelly-reveal]'))
    if (targets.length === 0) return

    if (reducedMotion || typeof IntersectionObserver === 'undefined') {
      targets.forEach((el) => el.classList.add('vsve-jelly-in'))
      return
    }

    observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            entry.target.classList.add('vsve-jelly-in')
            observer?.unobserve(entry.target)
          }
        }
      },
      {
        rootMargin: '0px 0px -6% 0px',
        threshold: 0.08,
      }
    )

    targets.forEach((el) => {
      const rect = el.getBoundingClientRect()
      if (rect.top < window.innerHeight * 0.96) {
        el.classList.add('vsve-jelly-in')
      } else {
        observer?.observe(el)
      }
    })
  }

  onMounted(() => {
    if (typeof window === 'undefined') return
    const root = containerRef.value
    if (!root) return

    const reducedMotion =
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches

    setupRevealObserver(root, reducedMotion)

    if (!reducedMotion) {
      lastScrollY = window.scrollY || 0
      applyJellyVars(0)
      window.addEventListener('scroll', handleScroll, { passive: true })
    }
  })

  onBeforeUnmount(() => {
    observer?.disconnect()
    observer = null
    if (rafId) {
      window.cancelAnimationFrame(rafId)
      rafId = 0
    }
    running = false
    if (typeof window !== 'undefined') {
      window.removeEventListener('scroll', handleScroll)
    }
  })
}
