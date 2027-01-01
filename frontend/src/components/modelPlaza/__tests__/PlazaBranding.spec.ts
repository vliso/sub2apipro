import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import ModelVendorIcon from '@/components/icons/ModelVendorIcon.vue'
import { buildAggregatedCatalog } from '../catalogUtils'
import PlazaModelCard from '../PlazaModelCard.vue'
import PlazaModelCompactTable from '../PlazaModelCompactTable.vue'
import PlazaModelDetailDrawer from '../PlazaModelDetailDrawer.vue'
import PlazaSidebarFilters from '../PlazaSidebarFilters.vue'

vi.mock('vue-router', () => ({ useRouter: () => ({}) }))
// 组件依赖的静态 API 客户端会初始化 i18n，测试 mock 需要保留 createI18n 工厂。
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({}) }))
vi.mock('@/composables/useAuthModal', () => ({ useAuthModal: () => ({}) }))

describe('Model plaza branding', () => {
  it('keeps the vendor mark in color when selecting and clearing its filter', async () => {
    const filters = mount(PlazaSidebarFilters, {
      props: {
        activeFilterCount: 0, selectedGroupId: 'all', selectedVendor: 'all',
        selectedTag: 'all', selectedBilling: 'all', selectedEndpoint: 'all',
        groupOptions: [], tagOptions: [], billingOptions: [], endpointOptions: [],
        vendorOptions: [{ vendor: 'google', label: 'Google', count: 1 }],
      },
    })
    const button = filters.get('button[aria-pressed]')
    expect(button.attributes('aria-pressed')).toBe('false')
    await button.trigger('click')
    await filters.setProps({ selectedVendor: 'google' })
    expect(button.attributes('aria-pressed')).toBe('true')
    expect(filters.getComponent(ModelVendorIcon).props()).toMatchObject({
      vendor: 'google', branded: true, size: 'sm',
    })
    await button.trigger('click')
    expect(filters.emitted('update:selectedVendor')).toEqual([['google'], ['all']])
    filters.unmount()
  })

  it('passes the model through all product slots but leaves vendor metadata independent', () => {
    const [item] = buildAggregatedCatalog([{
      id: 1, name: 'Compatible', description: '', platform: 'openai',
      subscription_type: 'standard', rate_multiplier: 1, is_exclusive: false,
      peak_rate_enabled: false, peak_rate_multiplier: 1, peak_start: '', peak_end: '',
      image_rate_independent: false, image_rate_multiplier: 1,
      video_rate_independent: false, video_rate_multiplier: 1, long_context_pricing_enabled: false,
      models: [{ name: 'gemini-2.5-pro', platform: 'openai', pricing: null, official_pricing: null }],
    }])
    const shared = { selectedGroupId: 'all', tokenUnit: '1m' } as const
    const card = mount(PlazaModelCard, { props: { ...shared, item, priceMode: 'paid' } })
    const table = mount(PlazaModelCompactTable, { props: { ...shared, items: [item], priceMode: 'paid' } })
    const drawer = mount(PlazaModelDetailDrawer, {
      props: { ...shared, model: item },
      global: { stubs: { teleport: true, RouterLink: true } },
    })
    const product = { model: item.name, vendor: 'google' }
    expect(card.getComponent(ModelVendorIcon).props()).toMatchObject({ ...product, size: 'lg' })
    expect(table.getComponent(ModelVendorIcon).props()).toMatchObject({ ...product, size: 'list' })
    const [header, metadata] = drawer.findAllComponents(ModelVendorIcon)
    expect(header.props()).toMatchObject({ ...product, size: 'detail' })
    expect(metadata.props('vendor')).toBe('google')
    expect(metadata.props('model')).toBeFalsy()
    card.unmount()
    table.unmount()
    drawer.unmount()
  })
})
