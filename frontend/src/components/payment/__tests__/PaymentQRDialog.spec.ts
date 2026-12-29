import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import PaymentQRDialog from '../PaymentQRDialog.vue'
import type { PaymentOrder } from '@/types/payment'

enableAutoUnmount(afterEach)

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

const paidOrder: PaymentOrder = {
  id: 42,
  user_id: 9,
  amount: 100,
  pay_amount: 108,
  currency: 'CNY',
  fee_rate: 8,
  payment_type: 'alipay',
  out_trade_no: 'sub2_202606250001',
  status: 'COMPLETED',
  order_type: 'subscription',
  created_at: '2026-06-25T10:00:00Z',
  expires_at: '2099-01-01T10:30:00Z',
  refund_amount: 0,
}

describe('PaymentQRDialog currency display & polling guards', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    pollOrderStatus.mockReset().mockResolvedValue(paidOrder)
    cancelOrder.mockReset()
    verifyOrder.mockReset()
    showError.mockReset()
    toCanvas.mockReset().mockResolvedValue(undefined)
  })

  afterEach(() => {
    vi.clearAllTimers()
    vi.useRealTimers()
  })

  async function mountActivePayment(expiresAt = '2099-01-01T12:30:00Z') {
    const wrapper = mount(PaymentQRDialog, {
      props: {
        show: false,
        orderId: 42,
        qrCode: '',
        expiresAt,
        paymentType: 'alipay',
      },
      global: {
        stubs: {
          BaseDialog: {
            props: ['show'],
            template: '<div v-if="show"><slot /><slot name="footer" /></div>',
          },
          Icon: true,
        },
      },
    })

    await wrapper.setProps({ show: true })
    await flushPromises()
    return wrapper
  }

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

  it('uses order currency for pay_amount and USD for credited amount', async () => {
    const wrapper = mount(PaymentQRDialog, {
      props: {
        show: false,
        orderId: 42,
        qrCode: '',
        expiresAt: '2099-01-01T10:30:00Z',
        paymentType: 'alipay',
      },
      global: {
        stubs: {
          BaseDialog: {
            props: ['show'],
            template: '<div v-if="show"><slot /><slot name="footer" /></div>',
          },
          Icon: true,
        },
      },
    })

    await wrapper.setProps({ show: true })
    await flushPromises()
    await vi.advanceTimersByTimeAsync(3000)
    await flushPromises()

    expect(pollOrderStatus).toHaveBeenCalledWith(42)
    expect(wrapper.text()).toContain('$100.00')
    expect(wrapper.text()).toContain('¥108.00')
  })

  it('prevents concurrent overlapping pollOrderStatus calls when a request takes longer than 3s', async () => {
    let resolveFirst!: (value: PaymentOrder) => void
    pollOrderStatus
      .mockReset()
      .mockReturnValueOnce(new Promise((resolve) => { resolveFirst = resolve }))
      .mockResolvedValueOnce(paidOrder)

    const wrapper = mount(PaymentQRDialog, {
      props: {
        show: false,
        orderId: 42,
        qrCode: '',
        expiresAt: '2099-01-01T10:30:00Z',
        paymentType: 'alipay',
      },
      global: {
        stubs: {
          BaseDialog: {
            props: ['show'],
            template: '<div v-if="show"><slot /><slot name="footer" /></div>',
          },
          Icon: true,
        },
      },
    })

    await wrapper.setProps({ show: true })
    await flushPromises()

    // 经过 9 秒（3 个 3s 周期），慢请求未返回时不得并发发起第 2 次请求
    await vi.advanceTimersByTimeAsync(9000)
    expect(pollOrderStatus).toHaveBeenCalledTimes(1)

    // 首次返回 PENDING，下一个周期查到 COMPLETED 后停止
    resolveFirst({ ...paidOrder, status: 'PENDING' })
    await flushPromises()
    await vi.advanceTimersByTimeAsync(3000)
    await flushPromises()

    expect(pollOrderStatus).toHaveBeenCalledTimes(2)
    expect(wrapper.emitted('success')).toHaveLength(1)

    await vi.advanceTimersByTimeAsync(9000)
    expect(pollOrderStatus).toHaveBeenCalledTimes(2)
  })

  it('ignores late poll responses after closing the dialog and leaves zero active timers', async () => {
    let resolveSlow!: (value: PaymentOrder) => void
    pollOrderStatus
      .mockReset()
      .mockReturnValueOnce(new Promise((resolve) => { resolveSlow = resolve }))

    const wrapper = mount(PaymentQRDialog, {
      props: {
        show: false,
        orderId: 42,
        qrCode: '',
        expiresAt: '2099-01-01T10:30:00Z',
        paymentType: 'alipay',
      },
      global: {
        stubs: {
          BaseDialog: {
            props: ['show'],
            template: '<div v-if="show"><slot /><slot name="footer" /></div>',
          },
          Icon: true,
        },
      },
    })

    await wrapper.setProps({ show: true })
    await flushPromises()
    await vi.advanceTimersByTimeAsync(3000)
    expect(pollOrderStatus).toHaveBeenCalledTimes(1)

    await wrapper.setProps({ show: false })
    await flushPromises()

    resolveSlow(paidOrder)
    await flushPromises()

    expect(wrapper.emitted('success')).toBeFalsy()
    expect(vi.getTimerCount()).toBe(0)
  })
})
