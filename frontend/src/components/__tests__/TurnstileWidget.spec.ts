import { mount, flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'

import TurnstileWidget, { resetTurnstileScriptLoaderForTests } from '../TurnstileWidget.vue'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

type ResizeCb = ResizeObserverCallback

class FakeResizeObserver {
  static instances: FakeResizeObserver[] = []
  cb: ResizeCb
  observed: Element[] = []
  disconnected = false

  constructor(cb: ResizeCb) {
    this.cb = cb
    FakeResizeObserver.instances.push(this)
  }

  observe(el: Element) {
    this.observed.push(el)
  }

  unobserve() {}

  disconnect() {
    this.disconnected = true
  }

  trigger() {
    if (!this.disconnected) {
      this.cb([], this as unknown as ResizeObserver)
    }
  }
}

const originalResizeObserver = globalThis.ResizeObserver

beforeEach(() => {
  FakeResizeObserver.instances = []
  globalThis.ResizeObserver = FakeResizeObserver as unknown as typeof ResizeObserver
  resetTurnstileScriptLoaderForTests()
  document.head.innerHTML = ''
  document.body.innerHTML = ''
  delete window.turnstile
  delete window.onTurnstileLoad
})

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
  globalThis.ResizeObserver = originalResizeObserver
  resetTurnstileScriptLoaderForTests()
  document.head.innerHTML = ''
  document.body.innerHTML = ''
  delete window.turnstile
  delete window.onTurnstileLoad
})

describe('TurnstileWidget', () => {
  it('loads Turnstile with render=explicit and shares one script loader across concurrent instances', async () => {
    const render = vi.fn().mockReturnValueOnce('w-1').mockReturnValueOnce('w-2')
    const remove = vi.fn()
    const reset = vi.fn()

    const w1 = mount(TurnstileWidget, { props: { siteKey: 'site-a' } })
    const w2 = mount(TurnstileWidget, { props: { siteKey: 'site-b' } })

    const scripts = document.head.querySelectorAll<HTMLScriptElement>('script[src*="turnstile"]')
    expect(scripts).toHaveLength(1)
    expect(scripts[0].src).toContain('render=explicit')
    expect(scripts[0].src).toContain('onload=onTurnstileLoad')

    window.turnstile = { render, remove, reset }
    window.onTurnstileLoad?.()
    await flushPromises()

    expect(render).toHaveBeenCalledTimes(2)
    expect(render.mock.calls[0][1].sitekey).toBe('site-a')
    expect(render.mock.calls[1][1].sitekey).toBe('site-b')

    w1.unmount()
    w2.unmount()
    expect(remove).toHaveBeenCalledWith('w-1')
    expect(remove).toHaveBeenCalledWith('w-2')
  })

  it('debounces transient ResizeObserver jitter and ignores stale widget callbacks', async () => {
    vi.useFakeTimers()
    const callbacks: Array<Record<string, (...args: any[]) => void>> = []
    let seq = 0
    const render = vi.fn((_el: HTMLElement, opts: Record<string, any>) => {
      callbacks.push(opts)
      return `w-${++seq}`
    })
    const remove = vi.fn()
    window.turnstile = { render, remove, reset: vi.fn() }

    const wrapper = mount(TurnstileWidget, { props: { siteKey: 'site-a' } })
    const container = wrapper.get('.turnstile-container').element as HTMLElement
    let width = 360
    Object.defineProperty(container, 'clientWidth', {
      configurable: true,
      get: () => width,
    })

    await flushPromises()
    expect(render).toHaveBeenCalledTimes(1)
    expect(render.mock.calls[0][1].size).toBe('flexible')

    const ro = FakeResizeObserver.instances[0]
    expect(ro).toBeDefined()

    // Brief animation dip <300px that recovers before debounce settles must not re-render
    width = 240
    ro.trigger()
    vi.advanceTimersByTime(100)
    width = 360
    ro.trigger()
    vi.advanceTimersByTime(300)
    expect(render).toHaveBeenCalledTimes(1)
    expect(wrapper.emitted('expire')).toBeUndefined()

    // Settled narrow viewport (<300px) triggers exactly one compact re-render without bogus expire when unverified
    width = 260
    ro.trigger()
    vi.advanceTimersByTime(180)
    await nextTick()
    expect(render).toHaveBeenCalledTimes(2)
    expect(render.mock.calls[1][1].size).toBe('compact')
    expect(remove).toHaveBeenCalledWith('w-1')
    expect(wrapper.emitted('expire')).toBeUndefined()

    // Stale callback from removed w-1 must be ignored
    callbacks[0]['error-callback']()
    callbacks[0].callback('stale-token')
    expect(wrapper.emitted('error')).toBeUndefined()
    expect(wrapper.emitted('verify')).toBeUndefined()

    // Active callback from w-2 emits normally
    callbacks[1].callback('fresh-token')
    expect(wrapper.emitted('verify')).toEqual([['fresh-token']])

    // Re-rendering after verification notifies expire so parent clears old token
    width = 380
    ro.trigger()
    vi.advanceTimersByTime(180)
    await nextTick()
    expect(render).toHaveBeenCalledTimes(3)
    expect(wrapper.emitted('expire')).toHaveLength(1)

    wrapper.unmount()
  })

  it('does not render when unmounted before script finishes loading', async () => {
    const render = vi.fn().mockReturnValue('w-1')
    const wrapper = mount(TurnstileWidget, { props: { siteKey: 'site-a' } })
    wrapper.unmount()

    window.turnstile = { render, remove: vi.fn(), reset: vi.fn() }
    window.onTurnstileLoad?.()
    await flushPromises()

    expect(render).not.toHaveBeenCalled()
  })

  it('resets shared script loader after script load error so a retry can succeed', async () => {
    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
    const w1 = mount(TurnstileWidget, { props: { siteKey: 'site-a' } })

    const firstScript = document.head.querySelector<HTMLScriptElement>('script[src*="turnstile"]')
    expect(firstScript).not.toBeNull()
    firstScript!.onerror?.(new Event('error'))
    await flushPromises()

    expect(w1.emitted('error')).toHaveLength(1)
    expect(document.head.querySelector('script[src*="turnstile"]')).toBeNull()
    w1.unmount()

    const render = vi.fn().mockReturnValue('w-retry')
    const w2 = mount(TurnstileWidget, { props: { siteKey: 'site-a' } })
    const secondScript = document.head.querySelector<HTMLScriptElement>('script[src*="turnstile"]')
    expect(secondScript).not.toBeNull()

    window.turnstile = { render, remove: vi.fn(), reset: vi.fn() }
    window.onTurnstileLoad?.()
    await flushPromises()

    expect(render).toHaveBeenCalledTimes(1)
    w2.unmount()
    errorSpy.mockRestore()
  })
})
