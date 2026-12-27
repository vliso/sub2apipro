import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import BusinessOverviewPanel from '../BusinessOverviewPanel.vue'

const { getBusinessOverviewMock, pushMock } = vi.hoisted(() => ({
  getBusinessOverviewMock: vi.fn(),
  pushMock: vi.fn()
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}:${JSON.stringify(params)}` : key
    })
  }
})

vi.mock('vue-router', () => ({
  useRouter: () => ({
    push: pushMock
  })
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    dashboard: {
      getBusinessOverview: getBusinessOverviewMock
    }
  }
}))

describe('BusinessOverviewPanel', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  it('renders separated recharge, consumption, cost, and gross margin metrics', async () => {
    getBusinessOverviewMock.mockResolvedValue({
      today_recharge_usd: 500,
      today_recharge_orders: 10,
      today_actual_consumption_usd: 200,
      today_account_stats_cost_usd: 120,
      estimated_gross_profit_usd: 80,
      estimated_gross_margin_pct: 40,
      today_free_usage_subsidy_usd: 5,
      today_recharge_bonus_usd: 10,
      today_free_subsidy_cost_usd: 15,
      today_zero_billed_anomaly_count: 1,
      today_cost_inverted_loss_usd: 0.5,
      pending_fulfillment_amount_usd: 25,
      pending_fulfillment_order_count: 2,
      today_new_paying_users: 4,
      cost_basis_note: 'account_stats_cost_estimate',
      generated_at: '2026-12-27T15:00:00Z'
    })

    const wrapper = mount(BusinessOverviewPanel)
    await flushPromises()

    expect(wrapper.find('[data-testid="business-metric-recharge"]').text()).toContain('$500.00')
    expect(wrapper.find('[data-testid="business-metric-consumption"]').text()).toContain('$200.0000')
    expect(wrapper.find('[data-testid="business-metric-gross_profit"]').text()).toContain('40.0%')
    expect(wrapper.find('[data-testid="business-metric-new_paying_users"]').text()).toContain('4')
  })

  it('shows unavailable margin badge when consumption is zero and supports error retry', async () => {
    getBusinessOverviewMock.mockRejectedValueOnce(new Error('timeout'))

    const wrapper = mount(BusinessOverviewPanel)
    await flushPromises()
    expect(wrapper.text()).toContain('timeout')

    getBusinessOverviewMock.mockResolvedValueOnce({
      today_recharge_usd: 100,
      today_recharge_orders: 2,
      today_actual_consumption_usd: 0,
      today_account_stats_cost_usd: 0,
      estimated_gross_profit_usd: 0,
      estimated_gross_margin_pct: null,
      today_free_usage_subsidy_usd: 0,
      today_recharge_bonus_usd: 0,
      today_free_subsidy_cost_usd: 0,
      today_zero_billed_anomaly_count: 0,
      today_cost_inverted_loss_usd: 0,
      pending_fulfillment_amount_usd: 0,
      pending_fulfillment_order_count: 0,
      today_new_paying_users: 1,
      cost_basis_note: 'account_stats_cost_estimate',
      generated_at: '2026-12-27T15:01:00Z'
    })

    const retryBtn = wrapper.findAll('button').find(b => b.text().includes('admin.dashboard.business.retry'))
    await retryBtn!.trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="business-metric-gross_profit"]').text()).toContain('--')
  })
})
