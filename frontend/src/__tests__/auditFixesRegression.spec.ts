import { describe, it, expect, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'
import AmountInput from '@/components/payment/AmountInput.vue'
import {
  formatSiteMoney,
  formatSiteMoneyParts,
  setUserDisplayCurrency
} from '@/composables/useSiteCurrency'
import {
  useSiteChangesState,
  syncSiteChangesSummary,
  markSiteChangesSeen,
  resetSiteChangesState
} from '@/composables/useSiteChangesState'
import {
  buildCcSwitchImportDeeplink,
  CC_SWITCH_USAGE_SCRIPT
} from '@/utils/ccswitchImport'

describe('audit fixes regression suite', () => {
  beforeEach(() => {
    window.localStorage.clear()
    setUserDisplayCurrency('USD')
    resetSiteChangesState()
  })

  it('formatSiteMoney and formatSiteMoneyParts do not render negative zero (-$0.00)', () => {
    expect(formatSiteMoney(-0.0001, 2)).toBe('$0.00')
    expect(formatSiteMoneyParts(-0.0001, 2).sign).toBe('')
    expect(formatSiteMoneyParts(-0.0001, 2).full).toBe('$0.00')
    expect(formatSiteMoney(-1.25, 2)).toBe('-$1.25')
  })

  it('useSiteChangesState treats corrupted lastSeenAt as unread and supports state reset', () => {
    markSiteChangesSeen('corrupted-date-string')
    syncSiteChangesSummary('2026-12-26T12:00:00Z', {
      all: 3,
      added: 2,
      removed: 1,
      price_changed: 0
    })
    const { hasUnread, latestCounts } = useSiteChangesState()
    expect(hasUnread.value).toBe(true)

    resetSiteChangesState()
    expect(latestCounts.value.all).toBe(0)
    expect(hasUnread.value).toBe(false)
  })

  it('buildCcSwitchImportDeeplink stays within Windows 2048 char limit for long Codex inputs', () => {
    const deeplink = buildCcSwitchImportDeeplink({
      baseUrl: 'https://api-gateway-prod-cn-east.example-enterprise-domain.com/custom-prefix/v1',
      platform: 'openai',
      clientType: 'codex-websocket',
      providerName: 'Enterprise Production OpenAI Codex Channel - Primary',
      apiKey: 'sk-' + 'a'.repeat(128),
      usageScript: CC_SWITCH_USAGE_SCRIPT,
      notes: 'Long note '.repeat(20)
    })
    expect(deeplink.length).toBeLessThanOrEqual(2048)
    expect(deeplink).toContain('configFormat=json')
  })

  it('AmountInput syncs customText when parent resets modelValue and rejects unsafe huge integers', async () => {
    const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: {} } })
    const wrapper = mount(AmountInput, {
      props: { modelValue: null, currency: 'USD' },
      global: { plugins: [i18n] }
    })

    const input = wrapper.find('input')
    await input.setValue('88')
    expect((input.element as HTMLInputElement).value).toBe('88')
    // 模拟父组件 v-model 同步接收到 88 后，再由外部重置为 null
    await wrapper.setProps({ modelValue: 88 })
    await wrapper.setProps({ modelValue: null })
    expect((input.element as HTMLInputElement).value).toBe('')

    // 17位 9 超出 Number.MAX_SAFE_INTEGER，不应被静默舍入接受
    await input.setValue('99999999999999999')
    expect((input.element as HTMLInputElement).value).toBe('')
  })

  it('apiClient request interceptor preserves explicit timezone and handles URLSearchParams without mutating caller params', async () => {
    const handlers = (apiClient.interceptors.request as unknown as {
      handlers: Array<{ fulfilled: (cfg: Record<string, unknown>) => Record<string, unknown> }>
    }).handlers
    const interceptor = handlers[0].fulfilled

    // 1. 不应原地修改调用方的 params 对象，且保留显式 timezone
    const callerParams = { page: 1, timezone: 'UTC' }
    const out1 = interceptor({ method: 'get', url: '/usage', params: callerParams, headers: {} })
    expect((out1.params as Record<string, unknown>).timezone).toBe('UTC')

    // 2. URLSearchParams 应通过 .get('timezone') 可读取，而不是挂在实例属性上失效
    const usp = new URLSearchParams('page=1')
    const out2 = interceptor({ method: 'get', url: '/usage', params: usp, headers: {} })
    expect(out2.params).toBeInstanceOf(URLSearchParams)
    expect((out2.params as URLSearchParams).get('timezone')).toBeTruthy()
  })
})
