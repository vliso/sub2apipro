import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import OpsBusinessAnomaliesCard from '../OpsBusinessAnomaliesCard.vue'

const { getBusinessAnomaliesMock, pushMock } = vi.hoisted(() => ({
  getBusinessAnomaliesMock: vi.fn(),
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

vi.mock('@/api/admin/ops', () => ({
  opsAPI: {
    getBusinessAnomalies: getBusinessAnomaliesMock
  }
}))

describe('OpsBusinessAnomaliesCard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders P0/P1 anomalies and navigates to drilldown route on click', async () => {
    getBusinessAnomaliesMock.mockResolvedValue({
      checked_at: '2026-12-27T14:00:00Z',
      window_hours: 24,
      p0_count: 1,
      p1_count: 1,
      items: [
        {
          code: 'unpriced_usage',
          severity: 'P0',
          active: true,
          count: 3,
          sample_model: 'gemini-4-neon',
          detail: '3 paid requests billed at $0',
          drilldown_route: '/admin/usage',
          drilldown_query: { model: 'gemini-4-neon' }
        },
        {
          code: 'pricing_audit_overdue',
          severity: 'P1',
          active: true,
          count: 1,
          detail: 'Last audit > 7 days ago',
          drilldown_route: '/admin/channels/pricing'
        }
      ]
    })

    const wrapper = mount(OpsBusinessAnomaliesCard, {
      global: {
        stubs: { Icon: true }
      }
    })

    await flushPromises()
    expect(wrapper.text()).toContain('3 paid requests billed at $0')

    await wrapper.find('[data-testid="ops-business-anomaly-go-unpriced_usage"]').trigger('click')
    expect(pushMock).toHaveBeenCalledWith({
      path: '/admin/usage',
      query: { model: 'gemini-4-neon' }
    })
  })

  it('ignores a stale refresh even when the old request ignores cancellation', async () => {
    let finish!: (result: unknown) => void
    getBusinessAnomaliesMock.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
      .mockRejectedValueOnce(new Error('latest error'))
    const wrapper = mount(OpsBusinessAnomaliesCard, { global: { stubs: { Icon: true } } })
    await wrapper.setProps({ refreshToken: 2 })
    await flushPromises()
    expect(wrapper.text()).toContain('latest error')
    finish({ p0_count: 1, p1_count: 0, items: [{ code: 'old', active: true, severity: 'P0', detail: 'stale result' }] })
    await flushPromises()
    expect(wrapper.text()).not.toContain('stale result')
    expect(wrapper.text()).toContain('latest error')
    wrapper.unmount()
  })

  it('shows error state and retries successfully', async () => {
    getBusinessAnomaliesMock.mockRejectedValueOnce(new Error('db timeout'))

    const wrapper = mount(OpsBusinessAnomaliesCard, {
      global: {
        stubs: { Icon: true }
      }
    })

    await flushPromises()
    expect(wrapper.text()).toContain('db timeout')

    getBusinessAnomaliesMock.mockResolvedValueOnce({
      checked_at: '2026-12-27T14:01:00Z',
      window_hours: 24,
      p0_count: 0,
      p1_count: 0,
      items: []
    })

    const retryBtn = wrapper.findAll('button').find(b => b.text().includes('admin.ops.businessAnomalies.retry'))
    await retryBtn!.trigger('click')
    await flushPromises()

    expect(getBusinessAnomaliesMock).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('admin.ops.businessAnomalies.allClear')
  })
})
