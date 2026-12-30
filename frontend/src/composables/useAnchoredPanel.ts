import { ref, watch, type Ref } from 'vue'
import { getTopDialogElement } from '@/utils/dialogStack'

type Rect = Pick<DOMRect, 'left' | 'top' | 'right' | 'bottom'>
type Alignment = 'start' | 'end'

const padding = 8
const gap = 4

// All input and output coordinates are CSS pixels in the layout viewport.
export function positionPanel(anchor: Rect, bounds: Rect, targetWidth: number, height: number, align: Alignment) {
  const width = Math.max(0, Math.min(targetWidth, bounds.right - bounds.left - 2 * padding))
  const desiredLeft = align === 'end' ? anchor.right - width : anchor.left
  const left = Math.max(bounds.left + padding, Math.min(desiredLeft, bounds.right - padding - width))
  const below = bounds.bottom - padding - anchor.bottom - gap
  const above = anchor.top - gap - bounds.top - padding
  if (Math.max(above, below) < 44) {
    // Neither side fits a usable control, e.g. landscape with the keyboard open.
    return { left, width, top: bounds.top + padding, maxHeight: Math.max(0, bounds.bottom - bounds.top - 2 * padding) }
  }
  const flip = height > below && above > below
  const maxHeight = flip ? above : below
  const top = flip ? anchor.top - gap - Math.min(height, maxHeight) : anchor.bottom + gap
  return { left, width, top, maxHeight }
}

function visibleBounds(scroller: HTMLElement | null) {
  const viewport = window.visualViewport
  const left = viewport?.offsetLeft ?? 0
  const top = viewport?.offsetTop ?? 0
  const right = left + (viewport?.width ?? window.innerWidth)
  const bottom = top + (viewport?.height ?? window.innerHeight)
  if (!scroller) return { left, top, right, bottom }
  const rect = scroller.getBoundingClientRect()
  return {
    left: Math.max(left, rect.left + scroller.clientLeft),
    top: Math.max(top, rect.top + scroller.clientTop),
    right: Math.min(right, rect.left + scroller.clientLeft + scroller.clientWidth),
    bottom: Math.min(bottom, rect.top + scroller.clientTop + scroller.clientHeight)
  }
}

// The trigger and absolute panel share a relative parent. Keeping both in the
// same DOM subtree preserves tab order and the host's click-outside handling.
export function useAnchoredPanel(open: Ref<boolean>, align: Alignment = 'end', targetWidth = 192) {
  const panelRef = ref<HTMLElement | null>(null)
  watch([open, panelRef], ([shown, panel], _, onCleanup) => {
    if (!shown || !panel) return
    const parent = panel.parentElement
    const trigger = parent?.querySelector('button')
    if (!parent || !trigger) return
    const scroller = parent.closest<HTMLElement>('[data-app-scroll]')
    const viewport = window.visualViewport
    let frame: number | undefined

    const update = () => {
      frame = undefined
      const rect = trigger.getBoundingClientRect()
      if (!rect.width || !rect.height) return
      const bounds = visibleBounds(scroller)
      if (rect.right <= bounds.left || rect.left >= bounds.right ||
          rect.bottom <= bounds.top || rect.top >= bounds.bottom) {
        open.value = false
        return
      }
      const base = parent.getBoundingClientRect()
      const naturalHeight = panel.scrollHeight + panel.offsetHeight - panel.clientHeight
      const placement = positionPanel(rect, bounds, targetWidth, naturalHeight, align)
      Object.assign(panel.style, {
        width: placement.width + 'px',
        maxHeight: placement.maxHeight + 'px',
        left: placement.left - base.left - parent.clientLeft + parent.scrollLeft + 'px',
        top: placement.top - base.top - parent.clientTop + parent.scrollTop + 'px'
      })
    }
    const schedule = (event?: Event) => {
      if (event?.target instanceof Node && panel.contains(event.target)) return
      if (frame === undefined) frame = window.requestAnimationFrame(update)
    }
    const escape = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || event.isComposing || !open.value) return
      if (panel.closest('[inert]')) return
      const topDialog = getTopDialogElement()
      if (topDialog && !topDialog.contains(panel)) return
      event.preventDefault()
      event.stopPropagation()
      open.value = false
      trigger.focus({ preventScroll: true })
    }
    update()
    const observer = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(() => schedule())
    observer?.observe(parent)
    observer?.observe(panel)
    if (scroller) observer?.observe(scroller)
    document.addEventListener('keydown', escape, true)
    window.addEventListener('scroll', schedule, { passive: true, capture: true })
    window.addEventListener('resize', schedule)
    viewport?.addEventListener('resize', schedule)
    viewport?.addEventListener('scroll', schedule)
    onCleanup(() => {
      observer?.disconnect()
      if (frame !== undefined) window.cancelAnimationFrame(frame)
      document.removeEventListener('keydown', escape, true)
      window.removeEventListener('scroll', schedule, true)
      window.removeEventListener('resize', schedule)
      viewport?.removeEventListener('resize', schedule)
      viewport?.removeEventListener('scroll', schedule)
    })
  }, { flush: 'post' })
  return panelRef
}
