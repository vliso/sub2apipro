import { defineComponent, h, nextTick, ref } from 'vue'
import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { marked } from 'marked'

import { useDialogViewport } from '@/composables/useDialogViewport'
import { renderSafeMarkdown } from '@/utils/safeMarkdown'
import AnnouncementPopup from '@/components/common/AnnouncementPopup.vue'
import { useAnnouncementStore } from '@/stores/announcements'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

afterEach(() => {
  document.body.innerHTML = ''
  document.body.classList.remove('modal-open')
  document.body.style.overflow = ''
  vi.restoreAllMocks()
})

describe('Batch 6 Round 2 Medium regressions', () => {
  it('F-10: does not enable dialog-scroll-all for short dialogs on 1080p desktops', async () => {
    const originalVV = window.visualViewport
    Object.defineProperty(window, 'visualViewport', {
      configurable: true,
      value: {
        width: 1920,
        height: 1080,
        offsetLeft: 0,
        offsetTop: 0,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      },
    })

    const Harness = defineComponent({
      setup() {
        const viewport = ref<HTMLElement | null>(null)
        const panel = ref<HTMLElement | null>(null)
        useDialogViewport(viewport, panel)
        return () =>
          h('div', { ref: viewport, class: 'dialog-viewport' }, [
            h('div', { ref: panel, class: 'modal-content' }, [
              h('div', { class: 'modal-header' }),
              h('div', { class: 'modal-body' }),
              h('div', { class: 'modal-footer' }),
            ]),
          ])
      },
    })

    const wrapper = mount(Harness, { attachTo: document.body })
    await nextTick()

    const viewport = wrapper.find('.dialog-viewport').element as HTMLElement
    const panel = wrapper.find('.modal-content').element as HTMLElement
    const header = wrapper.find('.modal-header').element as HTMLElement
    const body = wrapper.find('.modal-body').element as HTMLElement
    const footer = wrapper.find('.modal-footer').element as HTMLElement

    Object.defineProperty(viewport, 'clientHeight', { configurable: true, value: 1080 })
    Object.defineProperty(panel, 'clientHeight', { configurable: true, value: 140 })
    Object.defineProperty(header, 'offsetHeight', { configurable: true, value: 44 })
    Object.defineProperty(footer, 'offsetHeight', { configurable: true, value: 48 })
    Object.defineProperty(body, 'clientHeight', { configurable: true, value: 48 })
    Object.defineProperty(body, 'scrollHeight', { configurable: true, value: 48 })

    window.dispatchEvent(new Event('resize'))
    await new Promise((resolve) => requestAnimationFrame(resolve))

    expect(panel.classList.contains('dialog-scroll-all')).toBe(false)

    wrapper.unmount()
    Object.defineProperty(window, 'visualViewport', {
      configurable: true,
      value: originalVV,
    })
  })

  it('F-12: AnnouncementPopup releases scroll lock via dialogStack without AnnouncementBell mounted', async () => {
    setActivePinia(createPinia())
    const store = useAnnouncementStore()
    store.currentPopup = {
      id: 99,
      title: 'Portal Notice',
      content: 'Hello **portal**',
      notify_mode: 'popup',
      created_at: new Date().toISOString(),
    } as never
    store.dismissPopup = vi.fn(() => {
      store.currentPopup = null
    })

    const wrapper = mount(AnnouncementPopup, { attachTo: document.body })
    await nextTick()

    expect(document.body.classList.contains('modal-open')).toBe(true)
    expect(document.body.style.overflow).toBe('')

    const dismissBtn = document.body.querySelector<HTMLButtonElement>('[data-testid="announcement-popup-dismiss"]')
    expect(dismissBtn).not.toBeNull()
    dismissBtn!.click()
    await nextTick()

    expect(document.body.classList.contains('modal-open')).toBe(false)
    expect(document.body.style.overflow).toBe('')

    wrapper.unmount()
  })

  it('F-14: renderSafeMarkdown strips style/form tags without mutating global marked defaults', () => {
    const beforeBreaks = marked.defaults.breaks
    const html = renderSafeMarkdown(
      'Line1\nLine2\n<style>body{display:none}</style><form><input name="x"></form>',
      { breaks: true },
    )
    expect(html).not.toContain('<style')
    expect(html).not.toContain('<form')
    expect(html).not.toContain('<input')
    expect(html).toContain('<br')
    expect(marked.defaults.breaks).toBe(beforeBreaks)
  })
})
