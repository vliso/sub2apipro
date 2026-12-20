import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import SiteChangesFeed from '../SiteChangesFeed.vue'
import zhMessages from '@/i18n/locales/zh'
import type { SiteModelChange } from '@/api/siteChanges'

const i18n = createI18n({
  legacy: false,
  locale: 'zh',
  messages: { zh: zhMessages },
})

function buildItem(overrides: Partial<SiteModelChange>): SiteModelChange {
  return {
    id: 1,
    batch_id: 'batch-1',
    occurred_at: new Date().toISOString(),
    group_id: 10,
    group_name: 'Claude 专属',
    group_platform: 'anthropic',
    is_exclusive: false,
    model_name: 'claude-sonnet-4-6',
    change_type: 'price_changed',
    direction: 'down',
    billing_mode: 'token',
    old_pricing: {
      billing_mode: 'token',
      rate_multiplier: 1,
      input: 3,
      output: 15,
      cache_read: 0.3,
      cache_write: 3.75,
    },
    new_pricing: {
      billing_mode: 'token',
      rate_multiplier: 1,
      input: 2,
      output: 10,
      cache_read: 0.2,
      cache_write: 2.5,
    },
    ...overrides,
  }
}

describe('SiteChangesFeed', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.restoreAllMocks()
  })

  it('aggregates entries by day and batch+group and toggles pricing detail', async () => {
    const nowIso = new Date().toISOString()
    const items: SiteModelChange[] = [
      buildItem({
        id: 1,
        batch_id: 'b1',
        group_id: 10,
        group_name: 'Claude 专属',
        model_name: 'claude-sonnet-4-6',
        change_type: 'price_changed',
        direction: 'down',
        occurred_at: nowIso,
      }),
      buildItem({
        id: 2,
        batch_id: 'b1',
        group_id: 10,
        group_name: 'Claude 专属',
        model_name: 'claude-opus-4-6',
        change_type: 'added',
        direction: 'none',
        old_pricing: null,
        new_pricing: { billing_mode: 'token', rate_multiplier: 1, input: 5, output: 25 },
        occurred_at: nowIso,
      }),
      buildItem({
        id: 3,
        batch_id: 'b2',
        group_id: 20,
        group_name: 'Gemini 画图',
        group_platform: 'gemini',
        model_name: 'gemini-3-pro-image',
        change_type: 'removed',
        direction: 'none',
        billing_mode: 'image',
        old_pricing: {
          billing_mode: 'image',
          rate_multiplier: 1,
          tiers: [
            { label: '1K', per_request: 0.04 },
            { label: '2K', per_request: 0.08 },
          ],
        },
        new_pricing: null,
        occurred_at: nowIso,
      }),
    ]

    const wrapper = mount(SiteChangesFeed, {
      props: { items, loading: false },
      global: { plugins: [i18n] },
    })

    // Grouped into 2 cards (b1:10 and b2:20) under 1 day section ("今天")
    expect(wrapper.findAll('section')).toHaveLength(1)
    expect(wrapper.findAll('article')).toHaveLength(2)
    expect(wrapper.text()).toContain('今天')
    expect(wrapper.text()).toContain('Claude 专属')
    expect(wrapper.text()).toContain('claude-sonnet-4-6')
    expect(wrapper.text()).toContain('claude-opus-4-6')
    expect(wrapper.text()).toContain('$3')
    expect(wrapper.text()).toContain('$2')
    expect(wrapper.text()).toContain('降价')
    expect(wrapper.text()).toContain('1K')
    expect(wrapper.text()).toContain('2K')

    // Click detail info button on first entry to expand full cache read/write breakdown
    const detailBtn = wrapper.find('button[title="查看完整价格明细"]')
    expect(detailBtn.exists()).toBe(true)
    expect(wrapper.text()).not.toContain('缓存读')
    await detailBtn.trigger('click')
    expect(wrapper.text()).toContain('缓存读')
    expect(wrapper.text()).toContain('缓存写')
  })

  it('renders empty state when there are no items', () => {
    const wrapper = mount(SiteChangesFeed, {
      props: { items: [], loading: false, hasFilter: true },
      global: { plugins: [i18n] },
    })

    expect(wrapper.text()).toContain('没有匹配的变动记录')
  })
})
