import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import ModelIcon from '@/components/common/ModelIcon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import ApiKeyGroupPicker from '@/components/keys/ApiKeyGroupPicker.vue'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import type { Group } from '@/types'
import BrandSvg from '../BrandSvg'
import { BRAND_ICONS, type BrandIconId } from '../brandIcons'
import ModelVendorIcon from '../ModelVendorIcon.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('local brand registry', () => {
  it('renders all variants without missing paint references or duplicate IDs', () => {
    const ids = new Set<string>()
    for (const iconId of Object.keys(BRAND_ICONS) as BrandIconId[]) {
      for (const branded of [false, true]) {
        const wrapper = mount(BrandSvg, { props: { iconId, branded } })
        const svg = wrapper.get('svg')
        expect(svg.attributes('viewBox')).toBeTruthy()
        expect(svg.element.children.length).toBeGreaterThan(0)
        const local = svg.findAll('[id]').map(node => node.attributes('id'))
        for (const id of local) {
          expect(ids.has(id)).toBe(false)
          ids.add(id)
        }
        for (const match of svg.html().matchAll(/url\(#([^)]+)\)/g)) {
          expect(local, iconId).toContain(match[1])
        }
        expect(svg.html()).not.toContain('__UID__')
        expect(svg.find('[href^="http"]').exists()).toBe(false)
        wrapper.unmount()
      }
    }
  })

  it('distinguishes manufacturer, product and platform, even with a proxy', () => {
    const vendor = mount(ModelVendorIcon, { props: { vendor: 'anthropic' } })
    expect(vendor.get('svg').attributes('data-brand')).toBe('anthropic')
    const product = mount(ModelIcon, { props: { model: 'openrouter/anthropic/claude-sonnet-4' } })
    expect(product.get('svg').attributes('data-brand')).toBe('claude')
    const platform = mount(PlatformIcon, { props: { platform: 'openai', branded: true } })
    expect(platform.get('svg').attributes('data-brand')).toBe('openai')
    const monitor = mount(ProviderIcon, { props: { provider: 'gemini' } })
    expect(monitor.get('svg').attributes('data-brand')).toBe('gemini')
    const unknown = mount(ModelVendorIcon, { props: { vendor: 'openai', model: 'custom' } })
    expect(unknown.find('[data-brand]').exists()).toBe(false)
  })

  it('keeps the shared Alibaba filter distinct from both products', async () => {
    const mark = mount(ModelVendorIcon, { props: { vendor: 'qwen' } })
    expect(mark.get('svg').attributes('data-brand')).toBe('alibaba')
    await mark.setProps({ model: 'qwen3-32b' })
    expect(mark.get('svg').attributes('data-brand')).toBe('qwen')
    await mark.setProps({ model: 'wan2.1-t2v' })
    expect(mark.get('svg').attributes('data-brand')).toBe('wan')
    expect(mark.get('image').attributes('href')).toBeTruthy()
  })

  it('keeps group selection and filter marks consistent without guessing from group names', async () => {
    const groups = [
      { id: 1, name: 'GPT', platform: 'composite' },
      { id: 2, name: 'Standard', platform: 'gemini' },
      { id: 3, name: 'Shared', platform: 'anthropic' },
    ] as Group[]
    const picker = mount(ApiKeyGroupPicker, { props: { modelValue: 1, groups, userGroupRates: {} } })
    expect(picker.get('[data-group-card="1"]').find('[data-brand]').exists()).toBe(false)
    await picker.get('[data-group-card="2"]').trigger('click')
    expect(picker.emitted('update:modelValue')).toEqual([[2]])
    await picker.setProps({ modelValue: 2 })
    expect(picker.findAll('[data-brand="gemini"]')).toHaveLength(2)
    await picker.get('[data-tour="key-form-provider"] [data-brand="anthropic"]').trigger('click')
    expect(picker.findAll('[data-group-card]')).toHaveLength(1)
    expect(picker.get('[data-group-card="3"] svg').attributes('data-brand')).toBe('anthropic')
  })
})
