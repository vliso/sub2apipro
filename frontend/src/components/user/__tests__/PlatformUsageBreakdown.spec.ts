import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import PlatformUsageBreakdown from '../PlatformUsageBreakdown.vue'

// 组件依赖的静态 API 客户端会初始化 i18n，测试 mock 需要保留 createI18n 工厂。
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

describe('PlatformUsageBreakdown touch controls', () => {
  it('opens details by tapping and dismisses them with another tap, Escape or blur', async () => {
    const wrapper = mount(PlatformUsageBreakdown, {
      props: { today: 1, total: 2, byPlatform: [{ platform: 'openai', today_actual_cost: 1, total_actual_cost: 2 }] }
    })
    const trigger = wrapper.get('button')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(wrapper.text()).toContain('OpenAI')
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    await trigger.trigger('click')
    await trigger.trigger('keydown', { key: 'Escape' })
    expect(trigger.attributes('aria-expanded')).toBe('false')
    await trigger.trigger('click')
    await trigger.trigger('blur')
    expect(trigger.attributes('aria-expanded')).toBe('false')
  })

  it('does not show a details control for zero usage', () => {
    const wrapper = mount(PlatformUsageBreakdown, { props: { today: 0, total: 0 } })
    expect(wrapper.find('button').exists()).toBe(false)
  })
})
