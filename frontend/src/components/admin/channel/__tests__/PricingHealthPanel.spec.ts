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
})
