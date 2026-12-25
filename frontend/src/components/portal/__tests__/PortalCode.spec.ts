import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import PortalCode from '../PortalCode.vue'

interface MockIOInstance {
  callback: IntersectionObserverCallback
  options?: IntersectionObserverInit
  observe: ReturnType<typeof vi.fn>
  disconnect: ReturnType<typeof vi.fn>
  trigger: (isIntersecting: boolean, ratio?: number) => void
}

let ioInstances: MockIOInstance[] = []

class MockIntersectionObserver implements IntersectionObserver {
  readonly root: Element | Document | null = null
  readonly rootMargin: string
  readonly thresholds: ReadonlyArray<number>
  private instance: MockIOInstance

  constructor(callback: IntersectionObserverCallback, options?: IntersectionObserverInit) {
    this.rootMargin = options?.rootMargin ?? '0px'
    this.thresholds = Array.isArray(options?.threshold)
      ? options.threshold
      : [options?.threshold ?? 0]

    const observe = vi.fn()
    const disconnect = vi.fn()
    this.instance = {
      callback,
      options,
      observe,
      disconnect,
      trigger: (isIntersecting: boolean, ratio = 0.5) => {
        callback(
          [
            {
              isIntersecting,
              intersectionRatio: ratio,
              boundingClientRect: {
                top: 0,
                left: 0,
                right: 0,
                bottom: 0,
                width: 0,
                height: 0,
                x: 0,
                y: 0,
                toJSON: () => ({}),
              } as DOMRectReadOnly,
              intersectionRect: {} as DOMRectReadOnly,
              rootBounds: null,
              target: document.createElement('pre'),
              time: Date.now(),
            },
          ],
          this
        )
      },
    }
    ioInstances.push(this.instance)
  }

  observe(target: Element): void {
    this.instance.observe(target)
  }

  unobserve(): void {}

  disconnect(): void {
    this.instance.disconnect()
  }

  takeRecords(): IntersectionObserverEntry[] {
    return []
  }
}

const SAMPLE_PYTHON = `from openai import OpenAI

client = OpenAI(
    base_url="https://open.vsve.cn/v1",
)`

function mockReducedMotion(matches: boolean): void {
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    configurable: true,
    value: vi.fn().mockImplementation((query: string) => ({
      matches: query === '(prefers-reduced-motion: reduce)' ? matches : false,
      media: query,
      onchange: null,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
      dispatchEvent: vi.fn(),
    })),
  })
}

describe('PortalCode', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    ioInstances = []
    vi.stubGlobal('IntersectionObserver', MockIntersectionObserver)
    mockReducedMotion(false)
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('renders static highlighted code immediately when typewriter is false (default)', () => {
    const wrapper = mount(PortalCode, {
      props: { code: SAMPLE_PYTHON },
    })

    expect(wrapper.find('[data-testid="portal-code-cursor"]').exists()).toBe(false)
    expect(wrapper.text()).toBe(SAMPLE_PYTHON)
    expect(wrapper.find('.text-violet-300').text()).toBe('from')
    expect(wrapper.find('.text-emerald-300').text()).toBe('"https://open.vsve.cn/v1"')
    expect(ioInstances).toHaveLength(0)
  })

  it('waits until centered in viewport before typing, keeps ghost height layer, and preserves syntax highlight colors while typing', async () => {
    const wrapper = mount(PortalCode, {
      props: {
        code: SAMPLE_PYTHON,
        typewriter: true,
        snippetKey: 'python',
        cursorStyle: 'bar',
        minSpeed: 10,
        maxSpeed: 10,
        indentSpeed: 2,
        newlinePause: 20,
        blankLinePause: 30,
        initialDelay: 50,
      },
    })

    expect(ioInstances).toHaveLength(1)
    expect(ioInstances[0].options?.rootMargin).toBe('-25% 0px -25% 0px')

    // Ghost layer reserves full dimensions, typing layer starts empty with idle bar cursor
    const codes = wrapper.findAll('code')
    expect(codes).toHaveLength(2)
    expect(codes[0].classes()).toContain('invisible')
    expect(codes[0].text()).toBe(SAMPLE_PYTHON)
    expect(codes[1].text().replace(/\u200B/g, '')).toBe('')

    const cursor = wrapper.get('[data-testid="portal-code-cursor"]')
    expect(cursor.classes()).toContain('portal-code-cursor--bar')
    expect(cursor.classes()).toContain('portal-code-cursor--idle')

    // Trigger center intersection
    ioInstances[0].trigger(true, 0.5)
    await nextTick()
    expect(ioInstances[0].disconnect).toHaveBeenCalledTimes(1)
    expect(cursor.classes()).toContain('portal-code-cursor--typing')

    // Advance initialDelay + first 2 chars ("fr") -> keyword already has violet syntax color!
    vi.advanceTimersByTime(65)
    await nextTick()
    expect(codes[1].text().replace(/\u200B/g, '')).toBe('fr')
    expect(codes[1].find('.text-violet-300').text()).toBe('fr')

    // Finish entire snippet
    vi.advanceTimersByTime(5000)
    await nextTick()
    expect(codes[1].text().replace(/\u200B/g, '')).toBe(SAMPLE_PYTHON)
    expect(cursor.classes()).toContain('portal-code-cursor--idle')
  })

  it('restarts typing when snippetKey changes after reveal, but updates seamlessly without restart when only code hydrates', async () => {
    const wrapper = mount(PortalCode, {
      props: {
        code: 'const x = "A"',
        typewriter: true,
        snippetKey: 'node',
        minSpeed: 10,
        maxSpeed: 10,
        initialDelay: 0,
      },
    })

    ioInstances[0].trigger(true, 0.5)
    vi.advanceTimersByTime(1000)
    await nextTick()

    const typingLayer = () => wrapper.findAll('code')[1]
    expect(typingLayer().text().replace(/\u200B/g, '')).toBe('const x = "A"')

    // Async siteName hydration on same snippetKey -> updates in place without resetting to empty
    await wrapper.setProps({ code: 'const x = "VSVE"' })
    await nextTick()
    expect(typingLayer().text().replace(/\u200B/g, '')).toBe('const x = "VSVE"')

    // Switching language tab (snippetKey changes) -> restarts typing from 0
    await wrapper.setProps({
      snippetKey: 'curl',
      code: 'curl https://open.vsve.cn/v1',
    })
    await nextTick()
    expect(typingLayer().text().replace(/\u200B/g, '')).toBe('')

    vi.advanceTimersByTime(1000)
    await nextTick()
    expect(typingLayer().text().replace(/\u200B/g, '')).toBe('curl https://open.vsve.cn/v1')
  })

  it('reveals full code immediately when prefers-reduced-motion is enabled', async () => {
    mockReducedMotion(true)
    const wrapper = mount(PortalCode, {
      props: {
        code: SAMPLE_PYTHON,
        typewriter: true,
        snippetKey: 'python',
      },
    })
    await nextTick()

    const typingLayer = wrapper.findAll('code')[1]
    expect(typingLayer.text().replace(/\u200B/g, '')).toBe(SAMPLE_PYTHON)
    expect(ioInstances).toHaveLength(0)
  })
})
