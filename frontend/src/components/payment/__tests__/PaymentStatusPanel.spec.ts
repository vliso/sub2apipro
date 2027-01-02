import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const pollOrderStatus = vi.hoisted(() => vi.fn())
const cancelOrder = vi.hoisted(() => vi.fn())
const verifyOrder = vi.hoisted(() => vi.fn())
const showError = vi.hoisted(() => vi.fn())
const toCanvas = vi.hoisted(() => vi.fn())

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
    }),
  }
})

vi.mock('@/stores/payment', () => ({
  usePaymentStore: () => ({
    pollOrderStatus,
  }),
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    showError,
  }),
}))

vi.mock('@/api/payment', () => ({
  paymentAPI: {
    cancelOrder,
    verifyOrder,
  },
}))

vi.mock('qrcode', () => ({
  default: {
    toCanvas,
  },
}))

import PaymentStatusPanel from '../PaymentStatusPanel.vue'

const orderFactory = (status: string) => ({
  id: 42,
  user_id: 9,
  amount: 88,
  pay_amount: 88,
  fee_rate: 0,
  payment_type: 'alipay',
  out_trade_no: 'sub2_20260420abcd1234',
  status,
  order_type: 'balance',
  created_at: '2026-04-20T12:00:00Z',
  expires_at: '2099-01-01T12:30:00Z',
  refund_amount: 0,
})

describe('PaymentStatusPanel', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    pollOrderStatus.mockReset()
    cancelOrder.mockReset()
    verifyOrder.mockReset()
    showError.mockReset()
    toCanvas.mockReset().mockResolvedValue(undefined)
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  async function mountActivePayment(expiresAt = '2099-01-01T12:30:00Z') {
    const wrapper = mount(PaymentStatusPanel, {
      props: {
        orderId: 42,
        qrCode: 'https://pay.example.com/qr/42',
        expiresAt,
        paymentType: 'alipay',
        orderType: 'balance',
      },
      global: {
        stubs: {
          Icon: true,
        },
      },
    })
    await flushPromises()
    return wrapper
  }

  it.each([3500, 4000, 4100])('accepts server confirmation at %i ms exactly once', async delay => {
    let finish!: () => void
    pollOrderStatus.mockReturnValueOnce(new Promise(resolve => {
      finish = () => resolve(orderFactory('COMPLETED'))
    }))
    const wrapper = await mountActivePayment(new Date(Date.now() + 4000).toISOString())
    await vi.advanceTimersByTimeAsync(delay)
    expect(wrapper.emitted('settled')).toBeUndefined()
    finish()
    await flushPromises()
    expect(wrapper.emitted('settled')).toEqual([['success']])
    expect(wrapper.emitted('success')).toHaveLength(1)
    expect(pollOrderStatus).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('stops payment entry exactly at a fractional deadline and ignores another order', async () => {
    pollOrderStatus.mockResolvedValueOnce({ ...orderFactory('COMPLETED'), id: 43 })
    const wrapper = await mountActivePayment(new Date(Date.now() + 1350).toISOString())
    await vi.advanceTimersByTimeAsync(1349)
    expect(wrapper.find('canvas').exists()).toBe(true)
    await vi.advanceTimersByTimeAsync(1)
    expect(wrapper.find('canvas').exists()).toBe(false)
    expect(wrapper.emitted('settled')).toBeUndefined()
    expect(wrapper.text()).toContain('payment.qr.awaitingConfirmation')
    wrapper.unmount()
  })

  it('hides the QR and offers status retry when local expiry is unconfirmed', async () => {
    pollOrderStatus.mockResolvedValueOnce(null).mockResolvedValueOnce(orderFactory('CANCELLED'))
    const wrapper = await mountActivePayment(new Date(Date.now() + 1000).toISOString())
    await vi.advanceTimersByTimeAsync(1000)
    expect(wrapper.find('canvas').exists()).toBe(false)
    expect(wrapper.emitted('settled')).toBeUndefined()
    expect(wrapper.text()).toContain('payment.qr.awaitingConfirmation')
    await wrapper.get('button.btn-primary').trigger('click')
    await flushPromises()
    expect(wrapper.emitted('settled')).toEqual([['cancelled']])
    wrapper.unmount()
  })

  it('ignores confirmation after unmount', async () => {
    let finish!: () => void
    pollOrderStatus.mockReturnValueOnce(new Promise(resolve => {
      finish = () => resolve(orderFactory('COMPLETED'))
    }))
    const wrapper = await mountActivePayment(new Date(Date.now() + 1000).toISOString())
    await vi.advanceTimersByTimeAsync(1000)
    wrapper.unmount()
    finish()
    await flushPromises()
    expect(wrapper.emitted('settled')).toBeUndefined()
  })

  it('shows payment instead of cancellation when the webhook wins', async () => {
    cancelOrder.mockResolvedValue({ data: { message: 'already_paid' } })
    const wrapper = await mountActivePayment()
    const cancel = wrapper.findAll('button').find(button => button.text() === 'payment.qr.cancelOrder')
    expect(cancel).toBeDefined()
    await cancel!.trigger('click')
    await vi.advanceTimersByTimeAsync(6000)
    expect(wrapper.emitted('success')).toHaveLength(1)
    expect(wrapper.emitted('close')).toBeUndefined()
    expect(pollOrderStatus).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('payment.result.success')
  })

  it.each(['bad-date', '2000-01-01T00:00:00Z'])('does not start timers on invalid or expired deadline %s', async expiresAt => {
    const wrapper = await mountActivePayment(expiresAt)
    await vi.advanceTimersByTimeAsync(6000)
    expect(wrapper.text()).not.toContain('NaN')
    expect(pollOrderStatus).not.toHaveBeenCalled()
    expect(toCanvas).not.toHaveBeenCalled()
    expect(vi.getTimerCount()).toBe(0)
  })

  it('treats RECHARGING as a successful terminal state', async () => {
    pollOrderStatus.mockResolvedValue(orderFactory('RECHARGING'))

    const wrapper = mount(PaymentStatusPanel, {
      props: {
        orderId: 42,
        qrCode: 'https://pay.example.com/qr/42',
        expiresAt: '2099-01-01T12:30:00Z',
        paymentType: 'alipay',
        orderType: 'balance',
      },
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    await flushPromises()
    await vi.advanceTimersByTimeAsync(3000)
    await flushPromises()

    expect(pollOrderStatus).toHaveBeenCalledWith(42)
    expect(wrapper.text()).toContain('payment.result.success')
    expect(wrapper.emitted('success')).toHaveLength(1)
  })

  it('shows reopen button in QR mode when payUrl is also available', async () => {
    const openSpy = vi.spyOn(window, 'open').mockReturnValue({ closed: false } as Window)

    const wrapper = mount(PaymentStatusPanel, {
      props: {
        orderId: 42,
        qrCode: 'https://pay.example.com/qr/42',
        payUrl: 'https://pay.example.com/session/42',
        expiresAt: '2099-01-01T12:30:00Z',
        paymentType: 'alipay',
        orderType: 'balance',
      },
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    await flushPromises()
    expect(wrapper.text()).toContain('payment.qr.openPayWindow')

    await wrapper.get('button.btn.btn-secondary.text-sm').trigger('click')
    expect(openSpy).toHaveBeenCalledWith(
      'https://pay.example.com/session/42',
      'paymentPopup',
      expect.any(String),
    )

    openSpy.mockRestore()
  })

  it('uses generic QR copy for custom methods that contain built-in names', async () => {
    const wrapper = mount(PaymentStatusPanel, {
      props: {
        orderId: 42,
        qrCode: 'https://pay.example.com/qr/42',
        expiresAt: '2099-01-01T12:30:00Z',
        paymentType: 'card_alipay',
        orderType: 'balance',
      },
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    await flushPromises()

    expect(wrapper.text()).toContain('payment.qr.scanToPay')
    expect(wrapper.text()).not.toContain('payment.qr.scanAlipay')
  })

  it('actively verifies a stuck pending order and settles it when upstream confirms payment', async () => {
    pollOrderStatus.mockResolvedValue(orderFactory('PENDING'))
    verifyOrder.mockResolvedValue({
      data: orderFactory('COMPLETED'),
    })

    const wrapper = mount(PaymentStatusPanel, {
      props: {
        orderId: 42,
        qrCode: 'https://pay.example.com/qr/42',
        expiresAt: '2099-01-01T12:30:00Z',
        paymentType: 'wxpay',
        orderType: 'balance',
      },
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    await flushPromises()
    await vi.advanceTimersByTimeAsync(3000)
    await flushPromises()

    expect(pollOrderStatus).toHaveBeenCalledWith(42)
    expect(verifyOrder).toHaveBeenCalledWith('sub2_20260420abcd1234')
    expect(wrapper.text()).toContain('payment.result.success')
    expect(wrapper.emitted('success')).toHaveLength(1)
  })

  it('actively verifies a pending mobile Alipay precreate order', async () => {
    const originalLocation = window.location
    const originalHidden = Object.getOwnPropertyDescriptor(document, 'hidden')
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { assign: vi.fn() },
    })
    Object.defineProperty(document, 'hidden', {
      configurable: true,
      get: () => false,
    })
    pollOrderStatus.mockResolvedValue(orderFactory('PENDING'))
    verifyOrder.mockResolvedValue({ data: orderFactory('COMPLETED') })

    const wrapper = mount(PaymentStatusPanel, {
      props: {
        orderId: 42,
        amount: 88,
        payAmount: 88,
        qrCode: 'https://qr.alipay.com/dynamic-order-42',
        expiresAt: '2099-01-01T12:30:00Z',
        paymentType: 'alipay',
        orderType: 'balance',
        outTradeNo: 'sub2_20260420abcd1234',
        mobileAlipayDeepLink: true,
      },
      global: { stubs: { Icon: true } },
    })

    await flushPromises()
    await vi.advanceTimersByTimeAsync(3000)
    await flushPromises()

    expect(verifyOrder).toHaveBeenCalledWith('sub2_20260420abcd1234')
    expect(wrapper.emitted('success')).toHaveLength(1)

    wrapper.unmount()
    Object.defineProperty(window, 'location', { configurable: true, value: originalLocation })
    if (originalHidden) Object.defineProperty(document, 'hidden', originalHidden)
  })

  it('actively verifies a pending desktop Alipay order', async () => {
    pollOrderStatus.mockResolvedValue(orderFactory('PENDING'))
    verifyOrder.mockResolvedValue({ data: orderFactory('COMPLETED') })

    const wrapper = mount(PaymentStatusPanel, {
      props: {
        orderId: 42,
        amount: 88,
        payAmount: 88,
        qrCode: 'https://qr.alipay.com/desktop-order-42',
        expiresAt: '2099-01-01T12:30:00Z',
        paymentType: 'alipay',
        orderType: 'balance',
        outTradeNo: 'sub2_20260420abcd1234',
      },
      global: { stubs: { Icon: true } },
    })

    await flushPromises()
    await vi.advanceTimersByTimeAsync(3000)
    await flushPromises()

    expect(verifyOrder).toHaveBeenCalledWith('sub2_20260420abcd1234')
    expect(wrapper.emitted('success')).toHaveLength(1)

    wrapper.unmount()
  })

  it('keeps the QR fallback hidden until the Alipay app launch times out', async () => {
    const originalLocation = window.location
    const originalHidden = Object.getOwnPropertyDescriptor(document, 'hidden')
    const assign = vi.fn()
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { assign },
    })
    Object.defineProperty(document, 'hidden', {
      configurable: true,
      get: () => false,
    })

    const wrapper = mount(PaymentStatusPanel, {
      props: {
        orderId: 42,
        amount: 88,
        payAmount: 88,
        qrCode: 'https://qr.alipay.com/dynamic-order-42',
        expiresAt: '2099-01-01T12:30:00Z',
        paymentType: 'alipay',
        orderType: 'balance',
        outTradeNo: 'sub2_20260420abcd1234',
        mobileAlipayDeepLink: true,
      },
      global: { stubs: { Icon: true } },
    })

    await flushPromises()
    expect(assign).toHaveBeenCalledWith(expect.stringContaining('alipays://platformapi/startapp?saId=10000007&qrcode='))
    expect(wrapper.find('[data-test="alipay-qr-fallback"]').exists()).toBe(false)

    await vi.advanceTimersByTimeAsync(2200)
    await flushPromises()

    expect(wrapper.find('[data-test="alipay-qr-fallback"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('payment.qr.saveQRCode')
    expect(wrapper.text()).toContain('sub2_20260420abcd1234')
    expect(toCanvas).toHaveBeenCalledWith(expect.any(HTMLCanvasElement), 'https://qr.alipay.com/dynamic-order-42', expect.any(Object))

    wrapper.unmount()
    Object.defineProperty(window, 'location', { configurable: true, value: originalLocation })
    if (originalHidden) Object.defineProperty(document, 'hidden', originalHidden)
  })

  it('does not show the QR fallback after the page enters the background', async () => {
    const originalLocation = window.location
    const originalHidden = Object.getOwnPropertyDescriptor(document, 'hidden')
    let hidden = false
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { assign: vi.fn() },
    })
    Object.defineProperty(document, 'hidden', {
      configurable: true,
      get: () => hidden,
    })

    const wrapper = mount(PaymentStatusPanel, {
      props: {
        orderId: 42,
        amount: 88,
        payAmount: 88,
        qrCode: 'https://qr.alipay.com/dynamic-order-42',
        expiresAt: '2099-01-01T12:30:00Z',
        paymentType: 'alipay',
        orderType: 'balance',
        outTradeNo: 'sub2_20260420abcd1234',
        mobileAlipayDeepLink: true,
      },
      global: { stubs: { Icon: true } },
    })

    await flushPromises()
    hidden = true
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.advanceTimersByTimeAsync(2200)
    await flushPromises()

    expect(wrapper.find('[data-test="alipay-qr-fallback"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('payment.qr.alipayContinueInApp')

    wrapper.unmount()
    Object.defineProperty(window, 'location', { configurable: true, value: originalLocation })
    if (originalHidden) Object.defineProperty(document, 'hidden', originalHidden)
  })

  it('opens an in-page modal for embeddable checkout payUrl, returns to status on close, and reopens cleanly', async () => {
    const openSpy = vi.spyOn(window, 'open').mockReturnValue({ closed: false } as Window)
    pollOrderStatus.mockResolvedValue(orderFactory('PENDING'))

    const wrapper = mount(PaymentStatusPanel, {
      props: {
        orderId: 42,
        amount: 10,
        payAmount: 10,
        qrCode: '',
        payUrl: 'https://pay.papamii.cn/pay/qrcode/2027010217101617249/',
        expiresAt: '2099-01-01T12:30:00Z',
        paymentType: 'alipay',
        paymentMode: 'popup',
        autoOpenModal: true,
        orderType: 'balance',
        outTradeNo: 'sub2_20270102h56GNcRV',
      },
      global: {
        stubs: {
          Icon: true,
          Teleport: true,
        },
      },
    })

    await flushPromises()
    // Must stay in-page (iframe inside BaseDialog) instead of opening an external browser window.
    expect(openSpy).not.toHaveBeenCalled()
    expect(wrapper.find('iframe[data-test="payment-modal-iframe"]').exists()).toBe(true)
    expect(wrapper.get('iframe[data-test="payment-modal-iframe"]').attributes('src')).toBe(
      'https://pay.papamii.cn/pay/qrcode/2027010217101617249/',
    )

    // Closing the modal returns cleanly to the status panel and polls order status immediately.
    const collapseBtn = wrapper.findAll('button').find(b => b.text() === 'payment.qr.collapseModal')
    expect(collapseBtn).toBeDefined()
    await collapseBtn!.trigger('click')
    await flushPromises()

    expect(wrapper.find('iframe[data-test="payment-modal-iframe"]').exists()).toBe(false)
    expect(pollOrderStatus).toHaveBeenCalledWith(42)

    // Reopening from the status panel reopens the in-page modal cleanly (zero window.open calls).
    await wrapper.get('button[data-test="reopen-payment-modal"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('iframe[data-test="payment-modal-iframe"]').exists()).toBe(true)
    expect(openSpy).not.toHaveBeenCalled()

    wrapper.unmount()
    openSpy.mockRestore()
  })

  it('opens an in-page QR modal in popup mode when qrCode is returned and reopens after close', async () => {
    pollOrderStatus.mockResolvedValue(orderFactory('PENDING'))

    const wrapper = mount(PaymentStatusPanel, {
      props: {
        orderId: 42,
        amount: 10,
        payAmount: 10,
        qrCode: 'https://qr.alipay.com/bax0001',
        expiresAt: '2099-01-01T12:30:00Z',
        paymentType: 'alipay',
        paymentMode: 'popup',
        autoOpenModal: true,
        orderType: 'balance',
        outTradeNo: 'sub2_popup_qr_1',
      },
      global: {
        stubs: {
          Icon: true,
          Teleport: true,
        },
      },
    })

    await flushPromises()
    expect(wrapper.find('canvas').exists()).toBe(true)
    expect(toCanvas).toHaveBeenCalledWith(expect.any(HTMLCanvasElement), 'https://qr.alipay.com/bax0001', expect.any(Object))

    const collapseBtn = wrapper.findAll('button').find(b => b.text() === 'payment.qr.collapseModal')
    await collapseBtn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('canvas').exists()).toBe(false)

    await wrapper.get('button[data-test="reopen-payment-modal"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('canvas').exists()).toBe(true)

    wrapper.unmount()
  })
})
