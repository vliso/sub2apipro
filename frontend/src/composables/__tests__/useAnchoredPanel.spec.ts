import { mount } from '@vue/test-utils'
import { defineComponent, h, nextTick, ref } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import { positionPanel, useAnchoredPanel } from '../useAnchoredPanel'
import { registerDialog } from '@/utils/dialogStack'

describe('anchored panel placement', () => {
  const viewport = { left: 0, top: 64, right: 360, bottom: 800 }
  const trigger = { left: 104, top: 356, right: 140, bottom: 394 }
  it.each([140, 166, 347])('keeps the entire column menu visible at x=%i', right => {
    const panel = positionPanel({ ...trigger, right }, viewport, 192, 275, 'end')
    expect(panel.left).toBe(Math.max(8, right - 192))
    expect(panel.top).toBe(398)
    expect(panel.width).toBe(192)
  })
  it('constrains a date picker to the intersection of a sidebar and zoomed viewport', () => {
    const panel = positionPanel(
      { left: 403, top: 195, right: 503, bottom: 230 },
      { left: 216, top: 104, right: 534, bottom: 486 }, 368, 360, 'start'
    )
    expect(panel).toEqual({ left: 224, top: 234, width: 302, maxHeight: 244 })
  })
  it('prefers the top when there is more room above a low anchor', () => {
    expect(positionPanel({ ...trigger, top: 690, bottom: 734 }, viewport, 192, 275, 'end').top).toBe(411)
  })
  it('uses the visible area as a scrollable panel if neither side fits a control', () => {
    expect(positionPanel({ ...trigger, top: 90, bottom: 120 }, { ...viewport, bottom: 151 }, 192, 300, 'end'))
      .toEqual({ left: 8, top: 72, width: 192, maxHeight: 71 })
  })
})

describe('anchored panel lifecycle', () => {
  it('positions relative to the anchor, tracks the visible area and releases listeners', async () => {
    const viewport = Object.assign(new EventTarget(), { width: 360, height: 800, offsetLeft: 0, offsetTop: 0 })
    vi.stubGlobal('visualViewport', viewport)
    vi.useFakeTimers()
    const open = ref(false)
    const wrapper = mount(defineComponent({
      setup() {
        const panel = useAnchoredPanel(open)
        return () => h('div', [h('button'), open.value ? h('div', { ref: panel }) : null])
      }
    }))
    try {
      vi.spyOn(wrapper.element, 'getBoundingClientRect').mockReturnValue(new DOMRect(104, 356, 36, 38))
      vi.spyOn(wrapper.get('button').element, 'getBoundingClientRect').mockReturnValue(new DOMRect(104, 356, 36, 38))
      open.value = true
      await nextTick()
      const panel = wrapper.element.lastElementChild as HTMLElement
      expect(panel.style.left).toBe('-96px')
      expect(panel.style.top).toBe('42px')
      viewport.offsetLeft = 70
      viewport.dispatchEvent(new Event('scroll'))
      await vi.advanceTimersByTimeAsync(30)
      expect(panel.style.left).toBe('-26px')
      viewport.offsetTop = 400
      viewport.dispatchEvent(new Event('resize'))
      await vi.advanceTimersByTimeAsync(30)
      expect(open.value).toBe(false)
      const raf = vi.spyOn(window, 'requestAnimationFrame')
      viewport.dispatchEvent(new Event('scroll'))
      window.dispatchEvent(new Event('resize'))
      expect(raf).not.toHaveBeenCalled()
    } finally {
      wrapper.unmount()
      vi.restoreAllMocks()
      vi.useRealTimers()
      vi.unstubAllGlobals()
    }
  })

  it('ignores nested scroll inside panel and yields Escape to a higher dialog outside panel', async () => {
    const open = ref(true)
    const wrapper = mount(defineComponent({
      setup() {
        const panel = useAnchoredPanel(open)
        return () => h('div', [
          h('button', 'Trigger'),
          open.value ? h('div', { ref: panel }, [h('div', { class: 'inner-scroll' })]) : null,
        ])
      }
    }), { attachTo: document.body })

    const modalEl = document.createElement('div')
    document.body.append(modalEl)
    const onModalEscape = vi.fn()
    const releaseModal = registerDialog({ element: () => modalEl, zIndex: 120, onEscape: onModalEscape })

    try {
      await nextTick()
      const inner = wrapper.get('.inner-scroll').element
      const raf = vi.spyOn(window, 'requestAnimationFrame')
      inner.dispatchEvent(new Event('scroll', { bubbles: false }))
      expect(raf).not.toHaveBeenCalled()

      // Escape must go to the top modal instead of being swallowed by the background anchored panel
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', cancelable: true }))
      expect(onModalEscape).toHaveBeenCalledOnce()
      expect(open.value).toBe(true)

      // Once modal is closed, Escape closes the anchored panel normally
      releaseModal()
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', cancelable: true }))
      expect(open.value).toBe(false)
    } finally {
      releaseModal()
      modalEl.remove()
      wrapper.unmount()
      vi.restoreAllMocks()
    }
  })
})
