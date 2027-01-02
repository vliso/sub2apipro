import { mount } from '@vue/test-utils'
import { defineComponent, h, nextTick } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Config, Driver, PopoverDOM } from 'driver.js'
import { useOnboardingTour } from '../useOnboardingTour'

const driverMock = vi.hoisted(() => ({
  config: {} as Config,
  refresh: vi.fn(),
  moveNext: vi.fn(),
  movePrevious: vi.fn(),
  drive: vi.fn(),
  destroy: vi.fn(),
}))
vi.mock('driver.js', () => ({
  driver: (config: Config) => {
    driverMock.config = config
    return driverMock
  }
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ user: { role: 'admin', id: 17 }, isSimpleMode: false })
}))
const storeMock = vi.hoisted(() => ({
  destroyActiveTour: vi.fn(),
  setDriverInstance: vi.fn(),
  setControlMethods: vi.fn(),
  clearControlMethods: vi.fn(),
}))
vi.mock('@/stores/onboarding', () => ({
  useOnboardingStore: () => ({
    getDriverInstance: () => null,
    isDriverActive: () => false,
    destroyActiveTour: storeMock.destroyActiveTour,
    setDriverInstance: storeMock.setDriverInstance,
    setControlMethods: storeMock.setControlMethods,
    clearControlMethods: storeMock.clearControlMethods,
  })
}))

describe('onboarding controls on narrow screens', () => {
  afterEach(() => {
    vi.useRealTimers()
    vi.clearAllMocks()
    localStorage.removeItem('onboarding_tour_17_admin_v4_interactive')
  })

  it('resizes the same step, enables Skip, and clears resize listeners on exit', async () => {
    vi.useFakeTimers()
    const wrapper = mount(defineComponent({
      setup() {
        useOnboardingTour({ autoStart: true })
        return () => h('div')
      }
    }))
    await vi.advanceTimersByTimeAsync(1000)
    await nextTick()
    const config = driverMock.config
    const previousButton = document.createElement('button')
    previousButton.disabled = true
    previousButton.classList.add('driver-popover-btn-disabled')
    const popover: PopoverDOM = {
      arrow: document.createElement('div'), description: document.createElement('div'),
      progress: document.createElement('span'), closeButton: document.createElement('button'),
      footerButtons: document.createElement('div'),
      previousButton, wrapper: document.createElement('div'), title: document.createElement('div'),
      footer: document.createElement('div'), nextButton: document.createElement('button')
    }
    const step = { state: { activeIndex: 0 }, config, driver: driverMock as unknown as Driver }
    config.onPopoverRender!(popover, step)
    expect(previousButton.disabled).toBe(false)
    expect(previousButton.classList.contains('driver-popover-btn-disabled')).toBe(false)
    window.dispatchEvent(new Event('resize'))
    expect(driverMock.refresh).toHaveBeenCalledTimes(1)
    expect(driverMock.drive).toHaveBeenCalledTimes(1)
    config.onNextClick!(undefined, {}, step)
    expect(driverMock.moveNext).toHaveBeenCalledTimes(1)
    config.onPrevClick!(undefined, {}, step)
    expect(driverMock.destroy).toHaveBeenCalledTimes(1)
    expect(localStorage.getItem('onboarding_tour_17_admin_v4_interactive')).toBe('true')
    config.onDestroyed!(undefined, {}, step)
    window.dispatchEvent(new Event('resize'))
    expect(driverMock.refresh).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('aborts pending startTour when unmounted during async await and destroys active store tour before restarting', async () => {
    vi.useFakeTimers()
    let startFn!: () => Promise<void>
    const wrapper = mount(defineComponent({
      setup() {
        const { startTour } = useOnboardingTour({ autoStart: false })
        startFn = () => startTour(0)
        return () => h('div')
      }
    }))
    const pendingStart = startFn()
    wrapper.unmount()
    await pendingStart
    expect(driverMock.drive).not.toHaveBeenCalled()

    // Mounted instance destroys any previous store-owned tour before starting a fresh one
    let startFn2!: () => Promise<void>
    const wrapper2 = mount(defineComponent({
      setup() {
        const { startTour } = useOnboardingTour({ autoStart: false })
        startFn2 = () => startTour(0)
        return () => h('div')
      }
    }))
    await startFn2()
    expect(storeMock.destroyActiveTour).toHaveBeenCalledTimes(1)
    expect(driverMock.drive).toHaveBeenCalledTimes(1)
    wrapper2.unmount()
  })

  it('keeps tour controls usable when browser storage is unavailable', () => {
    const getItem = vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new DOMException('Storage is disabled', 'SecurityError')
    })
    const setItem = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new DOMException('Storage is disabled', 'SecurityError')
    })
    const removeItem = vi.spyOn(Storage.prototype, 'removeItem').mockImplementation(() => {
      throw new DOMException('Storage is disabled', 'SecurityError')
    })

    let controls!: ReturnType<typeof useOnboardingTour>
    const wrapper = mount(defineComponent({
      setup() {
        controls = useOnboardingTour({ autoStart: false })
        return () => h('div')
      },
    }))

    expect(() => controls.hasSeen()).not.toThrow()
    expect(controls.hasSeen()).toBe(false)
    expect(() => controls.markAsSeen()).not.toThrow()
    expect(() => controls.clearSeen()).not.toThrow()
    expect(getItem).toHaveBeenCalled()
    expect(setItem).toHaveBeenCalled()
    expect(removeItem).toHaveBeenCalled()

    wrapper.unmount()
    vi.restoreAllMocks()
  })
})
