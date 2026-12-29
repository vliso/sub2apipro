import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import UserOrdersView from '../UserOrdersView.vue'
import Select from '@/components/common/Select.vue'
import Pagination from '@/components/common/Pagination.vue'
import OrderTable from '@/components/payment/OrderTable.vue'

const api = vi.hoisted(() => ({ getMyOrders: vi.fn(), getRefundEligibleProviders: vi.fn() }))
vi.mock('@/api/payment', () => ({ paymentAPI: api }))
const showError = vi.hoisted(() => vi.fn())
vi.mock('@/stores', () => ({ useAppStore: () => ({ showError }) }))
vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }) }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key })
}))
enableAutoUnmount(afterEach)

beforeEach(() => {
  vi.clearAllMocks()
  api.getMyOrders.mockResolvedValue({ data: { items: [], total: 100 } })
  api.getRefundEligibleProviders.mockResolvedValue({ data: { provider_instance_ids: [] } })
})

async function openOrders() {
  const wrapper = mount(UserOrdersView, {
    global: { stubs: {
      AppLayout: { template: '<div><slot /></div>' },
      OrderTable: true, BaseDialog: true, Icon: true, Pagination: true, teleport: true
    } }
  })
  await flushPromises()
  wrapper.getComponent(Pagination).vm.$emit('update:page', 4)
  await flushPromises()
  return wrapper
}

describe('order status filtering', () => {
  it.each(['success', 'error'])('ignores a late refresh %s after changing filters', async (result) => {
    const wrapper = await openOrders()
    let finish!: () => void
    api.getMyOrders.mockReturnValueOnce(new Promise((resolve, reject) => {
      finish = () => result === 'error'
        ? reject(new Error('stale'))
        : resolve({ data: { items: [{ id: 1, status: 'COMPLETED' }], total: 100 } })
    })).mockResolvedValueOnce({ data: { items: [{ id: 2, status: 'PENDING' }], total: 1 } })
    await wrapper.get('[title="common.refresh"]').trigger('click')
    const select = wrapper.getComponent(Select)
    await select.get('button').trigger('click')
    await select.findAll('[role="option"]').find(option => option.text() === 'payment.status.pending')!.trigger('click')
    await flushPromises()
    finish()
    await flushPromises()
    expect(wrapper.getComponent(OrderTable).props('orders')).toEqual([{ id: 2, status: 'PENDING' }])
    expect(wrapper.getComponent(Pagination).props()).toMatchObject({ page: 1, total: 1 })
    expect(showError).not.toHaveBeenCalled()
  })

  it('removes obsolete results on failure and allows retry', async () => {
    const wrapper = await openOrders()
    api.getMyOrders.mockRejectedValueOnce(new Error('offline'))
    await wrapper.get('[title="common.refresh"]').trigger('click')
    await flushPromises()
    expect(showError).toHaveBeenCalledOnce()
    expect(wrapper.findComponent(Pagination).exists()).toBe(false)
    expect(wrapper.getComponent(OrderTable).props('loading')).toBe(false)
    await wrapper.get('[title="common.refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.getComponent(Pagination).props('total')).toBe(100)
  })

  it('loads the first page with the selected status', async () => {
    const wrapper = await openOrders()
    const select = wrapper.getComponent(Select)
    await select.get('button').trigger('click')
    await select.findAll('[role="option"]').find(option => option.text() === 'payment.status.pending')!.trigger('click')
    await flushPromises()
    expect(api.getMyOrders).toHaveBeenLastCalledWith({ page: 1, page_size: 20, status: 'PENDING' })
    expect(wrapper.getComponent(Pagination).props('page')).toBe(1)
    expect(api.getMyOrders).toHaveBeenCalledTimes(3)
  })

  it('keeps the current page on manual refresh', async () => {
    const wrapper = await openOrders()
    await wrapper.get('[title="common.refresh"]').trigger('click')
    await flushPromises()
    expect(api.getMyOrders).toHaveBeenLastCalledWith({ page: 4, page_size: 20, status: undefined })
  })
})
