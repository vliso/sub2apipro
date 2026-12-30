import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, shallowMount } from '@vue/test-utils'
import StripePopupView from '../StripePopupView.vue'

const { query, pollOrderStatus, loadStripeMock, confirmWechatPayMock, confirmAlipayMock } = vi.hoisted(() => ({
  query: {} as Record<string, string | undefined>,
  pollOrderStatus: vi.fn(),
  loadStripeMock: vi.fn(),
  confirmWechatPayMock: vi.fn(),
  confirmAlipayMock: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ query }),
}))
vi.mock('vue-i18n', async (original) => ({
  ...await original<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/stores/payment', () => ({
  usePaymentStore: () => ({ pollOrderStatus }),
}))
vi.mock('@stripe/stripe-js/pure', () => ({
  loadStripe: loadStripeMock,
}))

enableAutoUnmount(afterEach)

describe('StripePopupView', () => {
  let closeSpy: ReturnType<typeof vi.spyOn>
  let postMessageMock: ReturnType<typeof vi.fn>

  beforeEach(() => {
    vi.useFakeTimers()
    Object.keys(query).forEach((k) => { delete query[k] })
    query.order_id = '88'
    query.method = 'wechat_pay'
    query.amount = '50.00'
    pollOrderStatus.mockReset()
    confirmWechatPayMock.mockReset().mockResolvedValue({ paymentIntent: { status: 'requires_action' } })
    confirmAlipayMock.mockReset().mockResolvedValue({})
    loadStripeMock.mockReset().mockResolvedValue({
      confirmWechatPayPayment: confirmWechatPayMock,
      confirmAlipayPayment: confirmAlipayMock,
    })
    closeSpy = vi.spyOn(window, 'close').mockImplementation(() => {})
    postMessageMock = vi.fn()
    Object.defineProperty(window, 'opener', {
      configurable: true,
      value: { postMessage: postMessageMock },
    })
  })

  afterEach(() => {
    vi.clearAllTimers()
    vi.useRealTimers()
    closeSpy.mockRestore()
  })

  it.each(['', '0', '-3', '88&evil=1'])('rejects invalid order_id %s before posting ready message', async (badId) => {
    query.order_id = badId
    const wrapper = shallowMount(StripePopupView)
    await flushPromises()
    expect(wrapper.text()).toContain('payment.stripeMissingParams')
    expect(postMessageMock).not.toHaveBeenCalled()
  })

  it('polls via paymentStore, recognizes RECHARGING as confirmed, and cancels closeTimer on unmount', async () => {
    pollOrderStatus.mockResolvedValueOnce({ status: 'RECHARGING' })
    const wrapper = shallowMount(StripePopupView)
    await flushPromises()
    expect(postMessageMock).toHaveBeenCalledWith({ type: 'STRIPE_POPUP_READY' }, window.location.origin)

    window.dispatchEvent(new MessageEvent('message', {
      origin: window.location.origin,
      data: { type: 'STRIPE_POPUP_INIT', clientSecret: 'pi_secret', publishableKey: 'pk_test' },
    }))
    await flushPromises()
    await vi.advanceTimersByTimeAsync(3000)

    expect(pollOrderStatus).toHaveBeenCalledWith(88)
    expect(wrapper.text()).toContain('payment.result.success')
    expect(closeSpy).not.toHaveBeenCalled()

    // Unmount before 2000ms closeTimer expires -> window.close() must NOT fire
    wrapper.unmount()
    await vi.advanceTimersByTimeAsync(3000)
    expect(closeSpy).not.toHaveBeenCalled()
  })

  it.each([
    ['EXPIRED', 'payment.qr.expired'],
    ['FAILED', 'payment.result.failed'],
    ['CANCELLED', 'payment.status.cancelled'],
  ])('stops polling and shows terminal error when order becomes %s', async (status, expectedKey) => {
    pollOrderStatus.mockResolvedValueOnce({ status })
    const wrapper = shallowMount(StripePopupView)
    await flushPromises()

    window.dispatchEvent(new MessageEvent('message', {
      origin: window.location.origin,
      data: { type: 'STRIPE_POPUP_INIT', clientSecret: 'pi_secret', publishableKey: 'pk_test' },
    }))
    await flushPromises()
    await vi.advanceTimersByTimeAsync(3000)

    expect(wrapper.text()).toContain(expectedKey)
    await vi.advanceTimersByTimeAsync(9000)
    expect(pollOrderStatus).toHaveBeenCalledTimes(1)
  })
})
