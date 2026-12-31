import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { reactive, type Component } from 'vue'
import { createI18n } from 'vue-i18n'
import { publicPaths } from '@/types/optimization'
import SeoSettings from '../SeoSettings.vue'
import GeoSettings from '../GeoSettings.vue'
import SocialSettings from '../SocialSettings.vue'
import { normalize, validateConfig } from '../config'
import { contentPreview, getOrigin } from '../contentPreview'

const site = {
  site_name: 'VSVE',
  site_subtitle: 'Site intro',
  frontend_url: 'https://example.com/',
  api_base_url: ''
}
function render(component: Component, locale = 'zh') {
  const settings = reactive(normalize())
  const i18n = createI18n({ legacy: false, locale, fallbackLocale: 'en', messages: { zh: {}, en: {} } })
  const wrapper = mount(component, { props: { site, modelValue: settings }, global: { plugins: [i18n] } })
  return { wrapper, settings }
}

describe('website optimization content panels', () => {
  it('uses the template for public pages and preserves independent global and per-page share titles', () => {
    const cfg = normalize()
    cfg.seo.template = '{site} / {page}'
    expect(contentPreview(cfg, site, '/pricing')).toMatchObject({
      title: 'VSVE / 模型广场',
      canonical: 'https://example.com/pricing',
      description: 'Site intro'
    })
    expect(contentPreview(cfg, site, '/pricing').socialTitle).toBe('VSVE / 模型广场')
    cfg.social.title = 'Shared'
    expect(contentPreview(cfg, site, '/pricing').socialTitle).toBe('Shared')
    cfg.social.pages['/pricing'].title = 'Price list'
    expect(contentPreview(cfg, site, '/pricing')).toMatchObject({
      socialTitle: 'Price list',
      title: 'VSVE / 模型广场'
    })
    cfg.seo.template = '   '
    expect(contentPreview(cfg, site, '/docs').title).toBe('接口文档 - VSVE')
    for (const url of ['data:text/plain,1', 'javascript:foo', '//example.com', 'https://test@site.com'])
      expect(getOrigin(url)).toBe('')
  })

  it('ignores legacy titles even before normalization and leaves the home page outside the template', () => {
    const cfg = normalize()
    cfg.seo.template = '{page} | {site}'
    Object.assign(cfg.seo, { title: 'Old home' })
    for (const path of publicPaths) Object.assign(cfg.seo.pages[path], { title: 'Old page' })
    const current = { ...site, site_name: ' VSVE ', site_subtitle: '  ' }
    expect(contentPreview(cfg, current, '/').title).toBe('VSVE')
    current.site_subtitle = ' Portal '
    expect(contentPreview(cfg, current, '/').title).toBe('VSVE - Portal')
    expect(contentPreview(cfg, current, '/').socialTitle).toBe('VSVE - Portal')
    expect(contentPreview(cfg, current, '/pricing').title).toBe('模型广场 | VSVE')
    current.site_name = ' New site '
    expect(contentPreview(cfg, current, '/').title).toBe('New site - Portal')
    current.site_name = '  '
    expect(contentPreview(cfg, current, '/').title).toBe('VSVE - Portal')
  })

  it('drops only retired SEO title fields from a copy and keeps other settings through another save', () => {
    const original = normalize()
    Object.assign(original, { extension: { title: 'Feature' } })
    Object.assign(original.seo, { title: 'Old home', author: 'Team', extension: true })
    for (const path of publicPaths) {
      Object.assign(original.seo.pages[path], { title: 'Old page', description: path, extra: 42 })
      original.social.pages[path].title = 'Share ' + path
    }
    original.social.title = 'Default share'
    original.seo.pages['/docs'].canonical = 'https://example.com/guide'
    original.indexing.pages['/'].ai = false
    const draft = normalize(original)
    expect(draft).toHaveProperty('extension.title', 'Feature')
    expect(draft.seo).toMatchObject({ author: 'Team', extension: true })
    expect(draft.seo).not.toHaveProperty('title')
    for (const path of publicPaths) {
      expect(draft.seo.pages[path]).not.toHaveProperty('title')
      expect(draft.seo.pages[path]).toMatchObject({ description: path, extra: 42 })
      expect(original.seo.pages[path]).toHaveProperty('title', 'Old page')
    }
    expect(draft.seo.pages['/docs'].canonical).toBe('https://example.com/guide')
    expect(draft.social).toEqual(original.social)
    expect(draft.indexing).toEqual(original.indexing)
    expect(normalize(draft)).toEqual(draft)
    expect(original.seo).toHaveProperty('title', 'Old home')
  })

  it('updates SEO draft and preview, restores defaults and deduplicates tags', async () => {
    const { wrapper, settings } = render(SeoSettings)
    expect(wrapper.text()).toContain('搜索结果预览')
    expect(wrapper.text()).toContain('VSVE - Site intro')
    expect(wrapper.find('#opt-title').exists()).toBe(false)
    expect(wrapper.get('#opt-home-title').text()).toContain('通用设置')
    expect(wrapper.get('#opt-home-title').find('input').exists()).toBe(false)
    await wrapper.setProps({ site: { ...site, site_name: 'New site', site_subtitle: '  ' } })
    expect(wrapper.get('aside').text()).toContain('New site')
    expect(wrapper.get('aside').text()).not.toContain('New site -')
    await wrapper.setProps({ site })
    await wrapper.get('#opt-description textarea').setValue('New intro')
    expect(settings.seo.description).toBe('New intro')
    expect(wrapper.get('aside').text()).toContain('VSVE - Site intro')
    expect(wrapper.get('aside').text()).toContain('New intro')
    await wrapper.get('#opt-description button').trigger('click')
    expect(settings.seo.description).toBe('')
    expect(wrapper.get('aside').text()).toContain('VSVE - Site intro')
    const tags = wrapper.get('input[placeholder="用逗号或回车分隔"]')
    await tags.setValue('GEO，SEO,GEO')
    await tags.trigger('keydown', { key: 'Enter' })
    expect(settings.seo.keywords).toEqual(['GEO', 'SEO'])
    await wrapper.get('input[value="WebSite"]').setValue(false)
    expect(settings.seo.schema).not.toContain('WebSite')
  })

  it('lets an admin override page descriptions and URLs while titles follow the template', async () => {
    const { wrapper, settings } = render(SeoSettings, 'en')
    const button = wrapper.findAll('button').find((el) => el.text().includes('/pricing'))!
    await button.trigger('click')
    const overrides = wrapper.get('#opt-page-overrides')
    expect(overrides.findAll('input')).toHaveLength(1)
    expect(overrides.get('input').attributes('inputmode')).toBe('url')
    await overrides.get('textarea').setValue('My pricing')
    await overrides.get('input').setValue('https://example.com/prices')
    await wrapper.get('#opt-template input').setValue('{site} / {page}')
    expect(settings.seo.pages['/pricing']).toEqual({ description: 'My pricing', canonical: 'https://example.com/prices' })
    expect(settings.seo.description).toBe('')
    expect(overrides.get('aside').text()).toContain('My pricing')
    expect(overrides.get('aside').text()).toContain('VSVE / 模型广场')
    expect(wrapper.get('aside').text()).toContain('VSVE - Site intro')
    expect(button.text()).toContain('Custom')
    await overrides.get('textarea').setValue('')
    await overrides.get('input').setValue('')
    expect(button.text()).toContain('Automatic')
  })

  it('keeps both share title controls and restores the generated title when cleared', async () => {
    const { wrapper, settings } = render(SocialSettings)
    const globalTitle = wrapper.get('input[placeholder="VSVE - Site intro"]')
    await globalTitle.setValue('Default share')
    await wrapper.findAll('button').find((el) => el.text().includes('/pricing'))!.trigger('click')
    const pageTitle = wrapper.get('input[placeholder="Default share"]')
    await pageTitle.setValue('Pricing share')
    expect(settings.social.title).toBe('Default share')
    expect(settings.social.pages['/pricing'].title).toBe('Pricing share')
    expect(wrapper.findAll('aside')[1].text()).toContain('Pricing share')
    await pageTitle.setValue('')
    expect(wrapper.findAll('aside')[1].text()).toContain('Default share')
    await globalTitle.setValue('')
    expect(wrapper.findAll('aside')[1].text()).toContain('模型广场 - VSVE')
  })

  it('edits an opt-in price source and maintains FAQ order, variables, switches and removal', async () => {
    const { wrapper, settings } = render(GeoSettings)
    expect(settings.geo.sources).not.toContain('prices')
    await wrapper.get('input[value="prices"]').setValue(true)
    expect(settings.geo.sources).toContain('prices')
    await wrapper.get('#opt-full button').trigger('click')
    expect(settings.geo.full).toBe(true)
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('预设问答'))!
      .trigger('click')
    expect(settings.geo.faq).toHaveLength(2)
    expect(settings.geo.faq[0].answer).toContain('{docs_url}')
    await wrapper.get('[aria-label="下移"]').trigger('click')
    expect(settings.geo.faq[0].answer).toContain('{pricing_url}')
    await wrapper.get('[aria-label="启用问答 1"]').trigger('click')
    expect(settings.geo.faq[0].enabled).toBe(false)
    await wrapper.get('[aria-label="删除"]').trigger('click')
    expect(settings.geo.faq).toHaveLength(1)
    await flushPromises()
  })

  it('renders share previews, suppresses invalid URLs and rejects large uploads', async () => {
    const { wrapper, settings } = render(SocialSettings)
    await wrapper.get('#opt-image input[type="text"]').setValue('https://example.com/image.png')
    expect(wrapper.get('img').attributes('src')).toBe('https://example.com/image.png')
    await wrapper.get('#opt-image input[type="text"]').setValue('javascript:foo')
    expect(wrapper.find('img').exists()).toBe(false)
    const input = wrapper.get('input[type="file"]')
    Object.defineProperty(input.element, 'files', {
      value: [new File([new Uint8Array(512 * 1024 + 1)], 'large.jpg', { type: 'image/jpeg' })]
    })
    await input.trigger('change')
    expect(wrapper.get('[role="alert"]').text()).toContain('512')
    expect(settings.social.image).toBe('javascript:foo')
    await wrapper.get('select').setValue('summary')
    expect(settings.social.card).toBe('summary')
  })

  it('points incomplete FAQs and malformed origins to the matching form field', async () => {
    const { wrapper, settings } = render(GeoSettings)
    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('添加问答'))!
      .trigger('click')
    expect(wrapper.get('#opt-faq').text()).toContain('请补全问题和回答')
    expect(validateConfig(settings, (zh) => zh)?.slice(0, 2)).toEqual(['geo', 'opt-faq'])
    await wrapper.get('input[aria-label="问题 1"]').setValue('Q')
    await wrapper.get('textarea[aria-label="回答 1"]').setValue('A')
    expect(validateConfig(settings, (zh) => zh)).toBeUndefined()
    const { wrapper: seo, settings: cfg } = render(SeoSettings)
    await seo.get('#opt-canonical input').setValue('https://example.com/path')
    expect(seo.get('#opt-canonical input').attributes('aria-invalid')).toBe('true')
    expect(validateConfig(cfg, (zh) => zh)?.slice(0, 2)).toEqual(['seo', 'opt-canonical'])
  })

  it('uploads a decoded cover into the draft and restores inheritance', async () => {
    const { wrapper, settings } = render(SocialSettings)
    vi.stubGlobal(
      'Image',
      class {
        naturalWidth = 1200
        naturalHeight = 630
        decode = async () => undefined
      }
    )
    try {
      const input = wrapper.get('input[type="file"]')
      Object.defineProperty(input.element, 'files', {
        value: [new File(['data'], 'cover.png', { type: 'image/png' })]
      })
      await input.trigger('change')
      await vi.waitFor(() => expect(settings.social.image).toMatch(/^data:image\/png;base64,/))
      expect(wrapper.get('img').attributes('src')).toBe(settings.social.image)
      await wrapper
        .get('#opt-image')
        .findAll('button')
        .find((b) => b.text().includes('恢复默认'))!
        .trigger('click')
      expect(settings.social.image).toBe('')
    } finally {
      vi.unstubAllGlobals()
    }
  })
})
