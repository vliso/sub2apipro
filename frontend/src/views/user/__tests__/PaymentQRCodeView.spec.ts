import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, shallowMount } from '@vue/test-utils'
import PaymentQRCodeView from '../PaymentQRCodeView.vue'

const { query, poll, draw, push, cancelOrder } = vi.hoisted(() => ({
  query: {} as Record<string, string | undefined>,
  poll: vi.fn(),
  draw: vi.fn(),
  push: vi.fn(),
  cancelOrder: vi.fn(),
}))
vi.mock('qrcode', () => ({ default: { toCanvas: draw } }))
vi.mock('vue-router', () => ({ useRoute: () => ({ query }), useRouter: () => ({ push }) }))
vi.mock('vue-i18n', async (original) => ({
  ...await original<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/stores/payment', () => ({ usePaymentStore: () => ({ pollOrderStatus: poll }) }))
vi.mock('@/stores', () => ({ useAppStore: () => ({ showError: vi.fn() }) }))
vi.mock('@/api/payment', () => ({ paymentAPI: { cancelOrder } }))

function mountView() {
  return shallowMount(PaymentQRCodeView, {
    global: { stubs: { AppLayout: { template: '<div><slot/></div>' } } },
  })
}

enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.useFakeTimers()
  query.order_id = '42'
  query.qr = 'test-qr'
  query.expires_at = undefined
  poll.mockReset().mockResolvedValue({ status: 'PENDING' })
  draw.mockReset().mockResolvedValue(undefined)
  push.mockReset()
  cancelOrder.mockReset()
})
afterEach(() => {
  vi.clearAllTimers()
  vi.useRealTimers()
})

it.each([
  ['42', 'bad-date', 'payment.qr.invalidLink'],
  ['0', '', 'payment.qr.invalidLink'],
  ['2.5', '', 'payment.qr.invalidLink'],
  ['42', 'past', 'payment.qr.expired'],
  ['42', 'now', 'payment.qr.expired'],
])('does not poll or render when order %s has deadline %s', async (id, deadline, reason) => {
  query.order_id = id
  query.expires_at = deadline === 'past' || deadline === 'now'
    ? new Date(Date.now() - (deadline === 'past' ? 1 : 0)).toISOString()
    : deadline
  const view = mountView()
  await vi.advanceTimersByTimeAsync(9000)
  expect(view.get('[role="alert"]').text()).toBe(reason)
  expect(view.text()).not.toContain('NaN')
  expect(view.find('canvas').exists()).toBe(false)
  expect(draw).not.toHaveBeenCalled()
  expect(poll).not.toHaveBeenCalled()
})

it('draws once and ignores an in-flight success after expiry', async () => {
  query.expires_at = new Date(Date.now() + 5000).toISOString()
  let finish!: (result: unknown) => void
  poll.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  const view = mountView()
  await vi.advanceTimersByTimeAsync(4999)
  expect(draw).toHaveBeenCalledTimes(1)
  expect(view.find('canvas').exists()).toBe(true)
  await vi.advanceTimersByTimeAsync(1)
  finish({ status: 'PAID' })
  await vi.advanceTimersByTimeAsync(6000)
  expect(poll).toHaveBeenCalledTimes(1)
  expect(view.find('canvas').exists()).toBe(false)
  expect(view.text()).toContain('payment.qr.expired')
  expect(push).not.toHaveBeenCalled()
})

it('uses the default deadline, skips overlapping calls and resumes after a transient error', async () => {
  let finish!: (result: unknown) => void
  poll.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    .mockResolvedValueOnce({ status: 'COMPLETED' })
  const view = mountView()
  await flushPromises()
  expect(view.text()).toContain('30:00')
  await vi.advanceTimersByTimeAsync(9000)
  expect(poll).toHaveBeenCalledTimes(1)
  finish(null)
  await vi.advanceTimersByTimeAsync(9000)
  expect(poll).toHaveBeenCalledTimes(2)
  expect(push).toHaveBeenCalledTimes(1)
  expect(push).toHaveBeenCalledWith({ path: '/payment/result', query: { order_id: '42', status: 'success' } })
})

it.each([
  ['FAILED', 'payment.result.failed'],
  ['CANCELLED', 'payment.status.cancelled'],
  ['EXPIRED', 'payment.qr.expired'],
])('stops polling and removes payment actions after %s', async (status, reason) => {
  poll.mockResolvedValueOnce({ status })
  const view = mountView()
  await vi.advanceTimersByTimeAsync(9000)
  expect(poll).toHaveBeenCalledTimes(1)
  expect(view.find('canvas').exists()).toBe(false)
  expect(view.get('[role="alert"]').text()).toBe(reason)
  expect(view.text()).not.toContain('payment.qr.waitingPayment')
})

it('shows a recoverable error when drawing fails', async () => {
  draw.mockRejectedValueOnce(new Error('unavailable'))
  const view = mountView()
  await vi.advanceTimersByTimeAsync(9000)
  expect(view.get('[role="alert"]').text()).toBe('payment.qr.renderFailed')
  expect(poll).not.toHaveBeenCalled()
  await view.get('button').trigger('click')
  expect(push).toHaveBeenCalledWith('/purchase')
})

it('ignores a late cancellation after leaving the page', async () => {
  let finish!: () => void
  cancelOrder.mockReturnValueOnce(new Promise<void>(resolve => { finish = resolve }))
  const view = mountView()
  await flushPromises()
  await view.get('button').trigger('click')
  view.unmount()
  finish()
  await vi.advanceTimersByTimeAsync(9000)
  expect(cancelOrder).toHaveBeenCalledWith(42)
  expect(push).not.toHaveBeenCalled()
  expect(poll).not.toHaveBeenCalled()
})

it.each(['already_paid', 'cancelled'])('routes a cancellation result of %s exactly once', async message => {
  cancelOrder.mockResolvedValue({ data: { message } })
  const view = mountView()
  await flushPromises()
  await view.get('button').trigger('click')
  await vi.advanceTimersByTimeAsync(6000)
  expect(push).toHaveBeenCalledTimes(1)
  expect(push).toHaveBeenCalledWith(message === 'already_paid'
    ? { path: '/payment/result', query: { order_id: '42', status: 'success' } }
    : '/purchase')
  expect(poll).not.toHaveBeenCalled()
})
