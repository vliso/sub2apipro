import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import ApiKeyFormModal, { type ApiKeyFormSubmitPayload } from '../ApiKeyFormModal.vue'
import {
  clearUserDisplayCurrencyOverride,
  setUserDisplayCurrency,
  syncServerSiteCurrency,
} from '@/composables/useSiteCurrency'
import zhMessages from '@/i18n/locales/zh'
import type { ApiKey, Group } from '@/types'

const i18n = createI18n({
  legacy: false,
  locale: 'zh',
  messages: { zh: zhMessages },
})

const sampleGroups: Group[] = [
  {
    id: 1,
    name: 'Anthropic Main',
    description: null,
    platform: 'anthropic',
    rate_multiplier: 1,
    is_exclusive: false,
    status: 'active',
    subscription_type: 'standard',
    daily_limit_usd: null,
    weekly_limit_usd: null,
    monthly_limit_usd: null,
    image_price_1k: null,
    image_price_2k: null,
    image_price_4k: null,
    claude_code_only: false,
    fallback_group_id: null,
    fallback_group_id_on_invalid_request: null,
    model_routing: null,
    model_routing_enabled: false,
    mcp_xml_inject: false,
    supported_model_scopes: null,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  },
]

function buildKey(overrides: Partial<ApiKey> = {}): ApiKey {
  return {
    id: 7,
    user_id: 1,
    key: 'sk-test-123456',
    name: 'Existing Key',
    notes: 'Original note',
    group_id: 1,
    status: 'active',
    ip_whitelist: [],
    ip_blacklist: [],
    last_used_at: null,
    last_used_ip: null,
    quota: 10,
    quota_used: 0,
    expires_at: null,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    current_concurrency: 0,
    rate_limit_5h: 0,
    rate_limit_1d: 0,
    rate_limit_7d: 0,
    usage_5h: 0,
    usage_1d: 0,
    usage_7d: 0,
    window_5h_start: null,
    window_1d_start: null,
    window_7d_start: null,
    reset_5h_at: null,
    reset_1d_at: null,
    reset_7d_at: null,
    ...overrides,
  }
}

const mountModal = (props: { editingKey: ApiKey | null; groups?: Group[] }) =>
  mount(ApiKeyFormModal, {
    props: {
      show: true,
      editingKey: props.editingKey,
      groups: props.groups ?? sampleGroups,
      userGroupRates: {},
      submitting: false,
    },
    global: {
      plugins: [i18n],
      stubs: {
        BaseDialog: {
          props: ['show', 'title'],
          template: '<div v-if="show"><slot name="header" title-id="t" /><slot /><slot name="footer" /></div>',
        },
        PlatformIcon: true,
      },
    },
  })

describe('ApiKeyFormModal QA regressions', () => {
  beforeEach(() => {
    syncServerSiteCurrency('USD', 7.2)
    clearUserDisplayCurrencyOverride()
  })

  afterEach(() => {
    clearUserDisplayCurrencyOverride()
    syncServerSiteCurrency('USD', 7.2)
  })

  it('rejects past custom expiration timestamps on create', async () => {
    const wrapper = mountModal({ editingKey: null })
    await wrapper.get('[data-tour="key-form-name"]').setValue('Past Expiry Key')
    await wrapper.get('[data-test="expiry-mode-custom"]').trigger('click')
    await wrapper.get('[data-test="expiry-custom-input"]').setValue('2020-01-01T00:00')
    await nextTick()

    expect(wrapper.find('[data-test="expiry-error"]').exists()).toBe(true)
    expect((wrapper.get('[data-tour="key-form-submit"]').element as HTMLButtonElement).disabled).toBe(true)

    await wrapper.get('#key-form').trigger('submit')
    expect(wrapper.emitted('submit')).toBeUndefined()
  })

  it('preserves exact USD micro-quota in zero-decimal currency (JPY) when untouched on edit', async () => {
    setUserDisplayCurrency('JPY')
    const wrapper = mountModal({
      editingKey: buildKey({ quota: 0.002 }),
    })

    await wrapper.get('[data-tour="key-form-name"]').setValue('Renamed Key')
    await wrapper.get('#key-form').trigger('submit')

    const emitted = wrapper.emitted('submit') as [[ApiKeyFormSubmitPayload]] | undefined
    expect(emitted).toBeTruthy()
    expect(emitted![0][0].quotaUsd).toBe(0.002)
  })

  it('rescales displayed quota when display currency switches while modal is open', async () => {
    setUserDisplayCurrency('USD')
    const wrapper = mountModal({ editingKey: null })

    await wrapper.get('[data-tour="key-form-name"]').setValue('Multi Currency Key')
    await wrapper.get('[data-test="quota-mode-limited"]').trigger('click')
    await wrapper.get('[data-test="quota-amount-input"]').setValue('10')
    await nextTick()

    setUserDisplayCurrency('CNY')
    await nextTick()

    const inputVal = Number((wrapper.get('[data-test="quota-amount-input"]').element as HTMLInputElement).value)
    expect(inputVal).toBeCloseTo(72, 1)

    await wrapper.get('#key-form').trigger('submit')
    const emitted = wrapper.emitted('submit') as [[ApiKeyFormSubmitPayload]] | undefined
    expect(emitted![0][0].quotaUsd).toBeCloseTo(10, 4)
  })

  it('preserves ungrouped (null) and revoked exclusive group IDs when editing other fields', async () => {
    const ungroupedWrapper = mountModal({
      editingKey: buildKey({ group_id: null }),
    })
    await ungroupedWrapper.get('[data-tour="key-form-name"]').setValue('Still Ungrouped')
    await ungroupedWrapper.get('#key-form').trigger('submit')
    const ungroupedEmitted = ungroupedWrapper.emitted('submit') as [[ApiKeyFormSubmitPayload]] | undefined
    expect(ungroupedEmitted![0][0].groupId).toBeNull()

    const revokedWrapper = mountModal({
      editingKey: buildKey({
        group_id: 99,
        group: { ...sampleGroups[0], id: 99, name: 'VIP Revoked' },
      }),
    })
    expect(revokedWrapper.text()).toContain('VIP Revoked')
    await revokedWrapper.get('[data-tour="key-form-name"]').setValue('Renamed VIP Key')
    await revokedWrapper.get('#key-form').trigger('submit')
    const revokedEmitted = revokedWrapper.emitted('submit') as [[ApiKeyFormSubmitPayload]] | undefined
    expect(revokedEmitted![0][0].groupId).toBe(99)
  })
})
