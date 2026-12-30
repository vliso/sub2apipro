import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import BaseDialog from '../BaseDialog.vue'

enableAutoUnmount(afterEach)
afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('BaseDialog visual viewport', () => {
  it('follows keyboard and zoom offsets without resetting the form or leaking frames', async () => {
    const viewport = Object.assign(new EventTarget(), {
      width: 430, height: 744, offsetLeft: 0, offsetTop: 0
    })
    vi.stubGlobal('visualViewport', viewport)
    const request = vi.fn(() => 42)
    const cancel = vi.fn()
    vi.stubGlobal('requestAnimationFrame', request)
    vi.stubGlobal('cancelAnimationFrame', cancel)
    const wrapper = mount(BaseDialog, {
      props: { show: true, title: 'Edit' },
      slots: { default: '<input value="draft">', footer: '<button>Update</button>' }
    })
    await nextTick()
    const area = document.querySelector<HTMLElement>('.dialog-viewport')!
    const body = area.querySelector<HTMLElement>('.modal-body')!
    const panel = area.querySelector<HTMLElement>('.modal-content')!
    expect(area.style.height).toBe('744px')
    body.scrollTop = 120
    Object.assign(viewport, { width: 300, height: 165, offsetLeft: 21, offsetTop: 32 })
    Object.defineProperty(panel, 'clientHeight', { value: 148, configurable: true })
    for (const bar of area.querySelectorAll('.modal-header,.modal-footer')) {
      Object.defineProperty(bar, 'offsetHeight', { value: 60 })
    }
    viewport.dispatchEvent(new Event('resize'))
    viewport.dispatchEvent(new Event('scroll'))
    expect(request).toHaveBeenCalledTimes(1)
    const update = vi.mocked(window.requestAnimationFrame).mock.calls[0][0]
    update(0)
    expect([area.style.left, area.style.top, area.style.width, area.style.height])
      .toEqual(['21px', '32px', '300px', '165px'])
    expect(panel.classList.contains('dialog-scroll-all')).toBe(true)
    expect(panel.scrollTop).toBe(180)
    expect(body.scrollTop).toBe(120)
    expect(body.querySelector('input')?.value).toBe('draft')
    Object.defineProperty(panel, 'clientHeight', { value: 600 })
    Object.defineProperty(panel, 'scrollHeight', { value: 3000 })
    Object.defineProperty(body, 'scrollHeight', { value: 2870 })
    panel.scrollTop = 2400
    panel.dispatchEvent(new Event('scroll'))
    viewport.height = 744
    viewport.dispatchEvent(new Event('resize'))
    update(1)
    expect(panel.classList.contains('dialog-scroll-all')).toBe(false)
    expect(body.scrollTop).toBe(2870)
    viewport.dispatchEvent(new Event('scroll'))
    await wrapper.setProps({ show: false })
    expect(cancel).toHaveBeenCalledWith(42)
    request.mockClear()
    viewport.dispatchEvent(new Event('resize'))
    viewport.dispatchEvent(new Event('scroll'))
    expect(request).not.toHaveBeenCalled()
  })
})
