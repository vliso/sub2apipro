import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import PricingHealthPanel from '../PricingHealthPanel.vue'

const { getPricingHealthMock, triggerPricingAuditSyncMock, showSuccessMock, showErrorMock } = vi.hoisted(() => ({
  getPricingHealthMock: vi.fn(),
  triggerPricingAuditSyncMock: vi.fn(),
  showSuccessMock: vi.fn(),
  showErrorMock: vi.fn()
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

vi.mock('@/api/admin', () => ({
  adminAPI: {
    channels: {
      getPricingHealth: getPricingHealthMock,
      triggerPricingAuditSync: triggerPricingAuditSyncMock
    }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess: showSuccessMock,
    showError: showErrorMock
  })
}))

const sampleHealth = {
  summary: {
    discovered_models: 12,
    catalog_model_count: 100,
    healthy_models: 9,
    missing_pricing_models: 1,
    price_increased_models: 1,
    expired_pricing_models: 0,
    cost_inverted_models: 1,
    invalid_pricing_models: 0,
    disabled_models: 1
  },
  sync_health: {
    last_sync_at: '2026-12-27T01:00:00Z',
    last_weekly_audit_at: '2026-12-27T01:00:00Z',
    weekly_audit_due_at: '2027-01-03T01:00:00Z',
    weekly_audit_overdue: false,
    consecutive_sync_failures: 0,
    model_count: 100
  },
  anomalies: [
    {
      model: 'gpt-5.4',
      channel_id: 7,
      channel_name: 'Primary OpenAI',
      platform: 'openai',
      issue_type: 'cost_inverted',
      severity: 'P0',
      detail: 'channel rate below cost rule'
    }
  ],
  price_changes: [
    {
      model: 'gpt-5.4',
      old_input_price: 0.000002,
      new_input_price: 0.000004,
      old_output_price: 0.00001,
      new_output_price: 0.00002,
      direction: 'increased'
    }
  ],
  checked_at: '2026-12-27T02:00:00Z'
}

describe('PricingHealthPanel', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getPricingHealthMock.mockResolvedValue(sampleHealth)
  })

  it('counts unverified rules and catalog discounts separately from healthy pricing', async () => {
    getPricingHealthMock.mockResolvedValueOnce({
      ...sampleHealth,
      summary: { ...sampleHealth.summary, unverified_models: 2, below_catalog_models: 3, healthy_models: 4 }
    })
    const wrapper = mount(PricingHealthPanel, { global: { stubs: { Icon: true, BaseDialog: true } } })
    await flushPromises()
    const cells = wrapper.findAll('button').map(button => button.text())
    expect(cells).toContain('admin.channels.health.missing3')
    expect(cells).toContain('admin.channels.health.costInverted4')
    wrapper.unmount()
  })

  it('loads pricing health metrics and triggers manual audit sync', async () => {
    triggerPricingAuditSyncMock.mockResolvedValue({
      health: sampleHealth,
      audit_result: {
        synced: true,
        remote_sync_skipped: false,
        model_count: 100,
        price_increase_count: 1
      }
    })

    const wrapper = mount(PricingHealthPanel, {
      global: {
        stubs: {
          Icon: true,
          BaseDialog: {
            props: ['show', 'title'],
            template: '<div v-if="show" class="mock-dialog"><slot /></div>'
          }
        }
      }
    })

    await flushPromises()

    expect(getPricingHealthMock).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('2026-12-27')
    expect(wrapper.text()).toContain('2027-01-03')

    await wrapper.find('[data-testid="pricing-health-audit-btn"]').trigger('click')
    await flushPromises()

    expect(triggerPricingAuditSyncMock).toHaveBeenCalledTimes(1)
    expect(showSuccessMock).toHaveBeenCalledTimes(1)
  })

  it('shows cache and image deltas with the correct units alongside legacy token rows', async () => {
    getPricingHealthMock.mockResolvedValueOnce({
      ...sampleHealth,
      price_changes: [
        ...sampleHealth.price_changes,
        {
          model: 'new-model',
          direction: 'increased',
          rate_changes: [
            { field: 'cache_read', old: 1e-7, new: 3e-7, direction: 'increased' },
            { field: 'per_image', old: 0.04, new: 0.03, direction: 'decreased' }
          ]
        }
      ]
    })
    const wrapper = mount(PricingHealthPanel, {
      global: {
        stubs: {
          Icon: true,
          BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' }
        }
      }
    })
    await flushPromises()
    await wrapper.get('[data-testid="pricing-health-diffs-btn"]').trigger('click')
    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(3)
    expect(rows[0].text()).toContain('gpt-5.4')
    expect(rows[1].text()).toContain('rates.cache_read')
    expect(rows[1].text()).toContain('$0.1/1M')
    expect(rows[1].text()).toContain('$0.3/1M')
    expect(rows[2].text()).toContain('$0.03')
    expect(rows[2].text()).not.toContain('/1M')
    expect(rows[2].text()).toContain('dirDecreased')
    wrapper.unmount()
  })

  it('opens anomaly modal and emits edit-channel when clicking edit action', async () => {
    const wrapper = mount(PricingHealthPanel, {
      global: {
        stubs: {
          Icon: true,
          BaseDialog: {
            props: ['show', 'title'],
            template: '<div v-if="show" class="mock-dialog"><slot /></div>'
          }
        }
      }
    })

    await flushPromises()
    await wrapper.find('[data-testid="pricing-health-anomalies-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('Primary OpenAI')
    const editBtn = wrapper.find('.mock-dialog button')
    await editBtn.trigger('click')

    expect(wrapper.emitted('edit-channel')).toEqual([[7]])
  })

  it('renders inline error and retries on failure', async () => {
    getPricingHealthMock.mockRejectedValueOnce(new Error('network down'))

    const wrapper = mount(PricingHealthPanel, {
      global: {
        stubs: {
          Icon: true,
          BaseDialog: true
        }
      }
    })

    await flushPromises()
    expect(wrapper.text()).toContain('network down')

    getPricingHealthMock.mockResolvedValueOnce(sampleHealth)
    const retryBtn = wrapper.findAll('button').find(b => b.text().includes('admin.channels.health.retry'))
    expect(retryBtn).toBeDefined()
    await retryBtn!.trigger('click')
    await flushPromises()

    expect(getPricingHealthMock).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('2026-12-27')
  })

  it('ignores stale slow loadHealth response that resolves after a newer loadHealth refresh', async () => {
    const wrapper = mount(PricingHealthPanel, {
      global: { stubs: { Icon: true, BaseDialog: true } }
    })
    await flushPromises()

    let resolveSlowRefresh!: (value: typeof sampleHealth) => void
    getPricingHealthMock.mockReturnValueOnce(new Promise((resolve) => { resolveSlowRefresh = resolve }))
    const slowRefresh = (wrapper.vm as unknown as { loadHealth: () => Promise<void> }).loadHealth()
    await flushPromises()

    const newerHealth = {
      ...sampleHealth,
      summary: { ...sampleHealth.summary, discovered_models: 88, healthy_models: 88 }
    }
    getPricingHealthMock.mockResolvedValueOnce(newerHealth)
    await (wrapper.vm as unknown as { loadHealth: () => Promise<void> }).loadHealth()
    await flushPromises()
    expect(wrapper.text()).toContain('88')

    // Now the older slowRefresh resolves with discovered_models: 12 and MUST be ignored
    resolveSlowRefresh(sampleHealth)
    await slowRefresh
    await flushPromises()
    expect(wrapper.text()).toContain('admin.channels.health.discovered88')
    expect(wrapper.text()).not.toContain('admin.channels.health.discovered12')
    wrapper.unmount()
  })

  it('falls back to raw issue_type when an unknown anomaly code arrives from backend', async () => {
    getPricingHealthMock.mockResolvedValueOnce({
      ...sampleHealth,
      anomalies: [
        {
          model: 'future-model',
          channel_id: 9,
          channel_name: 'Beta',
          platform: 'openai',
          issue_type: 'future_unmapped_issue',
          severity: 'P1',
          detail: 'future check'
        }
      ]
    })

    const wrapper = mount(PricingHealthPanel, {
      global: {
        stubs: {
          Icon: true,
          BaseDialog: {
            props: ['show', 'title'],
            template: '<div v-if="show" class="mock-dialog"><slot /></div>'
          }
        }
      }
    })

    await flushPromises()
    await wrapper.find('[data-testid="pricing-health-anomalies-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('future_unmapped_issue')
    expect(wrapper.text()).not.toContain('admin.channels.health.issueTypes.future_unmapped_issue')
    wrapper.unmount()
  })
})
