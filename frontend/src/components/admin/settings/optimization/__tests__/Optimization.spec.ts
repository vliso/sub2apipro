import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { normalize, impacts, parseVerification, validateConfig } from '../config'
import { inspect } from '../checks'
import WebsiteOptimization from '../WebsiteOptimization.vue'
import { createPinia } from 'pinia'
const site = {
  site_name: 'VSVE',
  site_subtitle: 'Portal',
  frontend_url: 'https://example.test',
  api_base_url: '',
  model_plaza_enabled: true
}
const l = (_zh: string, en: string) => en
const stub = (home: string) => {
  const fetcher = vi.fn(async (request: string) => {
    const [type, body] = (
      {
        '/robots.txt': ['text/plain', 'User-agent: *'],
        '/llms.txt': ['text/plain', '# VSVE'],
        '/sitemap.xml': ['application/xml', '<urlset/>'],
        '/': ['text/html', home]
      } as Record<string, string[]>
    )[request] ?? ['text/html', '<html/>']
    return { ok: true, status: 200, headers: new Headers({ 'Content-Type': type }), text: async () => body }
  })
  vi.stubGlobal('fetch', fetcher)
  return fetcher
}
afterEach(() => vi.unstubAllGlobals())
describe('website optimization', () => {
  it.each(['https://example.org?', 'https://example.org?x=1'])('rejects a query in origin %s', url => {
    const draft = normalize()
    draft.seo.canonical = url
    expect(validateConfig(draft, l)?.slice(0, 2)).toEqual(['seo', 'opt-canonical'])
    draft.seo.canonical = 'https://example.org'
    expect(validateConfig(draft, l)).toBeUndefined()
  })

  it('separates draft, published data and per-page defaults', () => {
    const published = normalize()
    const draft = normalize(published)
    draft.indexing.pages['/'].index = false
    draft.social.pages['/'].image = 'https://example.test/share.png'
    expect(draft.indexing.pages['/docs'].index).toBe(true)
    expect(published.indexing.pages['/'].index).toBe(true)
    expect(published.social.pages['/'].image).toBe('')
    expect(draft.geo.sources).not.toContain('prices')
    expect(impacts(published, draft, l)).toEqual([])
    draft.indexing.index = false
    draft.geo.sources.push('prices')
    draft.seo.canonical = 'https://domain.test'
    expect(impacts(published, draft, l)).toHaveLength(3)
  })
  it('recognizes provider tags and rejects mismatched providers and broken page URLs', () => {
    const key = '360-site-verification'
    const tag = '<meta content="Token-123" name="360-site-verification">'
    expect(parseVerification(tag, key)).toBe('Token-123')
    const c = normalize()
    c.verification[key] = parseVerification(tag, 'msvalidate.01')
    expect(validateConfig(c, l)?.[0]).toBe('verification')
    c.verification[key] = 'Token-123'
    expect(validateConfig(c, l)).toBeUndefined()
    c.seo.pages['/docs'].canonical = 'https://site.test/docs#invalid'
    expect(validateConfig(c, l)?.[0]).toBe('seo')
  })
  it('detects an HTML fallback, distinguishes disabled features and reads the anonymous head', async () => {
    const c = normalize()
    c.geo.full = true
    c.verification['msvalidate.01'] = 'Code'
    c.indexing.index = false
    const fn = stub(
      '<html><head><title>Other</title><meta name="msvalidate.01" content="Code"><meta name="robots" content="noindex, follow"></head></html>'
    )
    const result = await inspect(c, site, l, new AbortController().signal)
    expect(result.output['msvalidate.01']).toBe('Code')
    expect(result.files.find((f) => f.name === 'llms-full.txt')?.error).toContain('Unexpected format')
    expect(result.issues.some((i) => i.id === 'opt-title' && i.status === 'error')).toBe(true)
    expect(result.issues.some((i) => i.id === 'opt-schema')).toBe(false)
    expect(fn).not.toHaveBeenCalledWith('/sitemap.xml', expect.anything())
    expect(fn).toHaveBeenCalledWith('/', expect.objectContaining({ credentials: 'omit' }))
  })
  it.each([
    ['index, nofollow', true, 'error'],
    ['INDEX, follow, nofollow', true, 'error'],
    ['follow, index, noindex', true, 'error'],
    ['index', false, 'error'],
    ['NOFOLLOW, INDEX', false, 'ok'],
    ['Follow, INDEX, max-snippet:50', true, 'ok']
  ] as const)('checks both robots directives for %s', async (robots, follow, expected) => {
    const c = normalize()
    c.indexing.pages['/'].follow = follow
    stub(`<head><meta name="robots" content="${robots}"></head>`)
    const { issues } = await inspect(c, site, l, new AbortController().signal)
    const issue = issues.find((i) => i.id === 'opt-index')
    expect(issue?.status).toBe(expected)
    if (robots === 'index, nofollow') expect(issue?.targetId).toBe('opt-pages')
  })
  it.each([
    ['{"@type":"WebSite"}', 'error'],
    ['{"@type":"Organization"}', 'error'],
    ['{"@type":["WebSite","Organization"]}', 'ok'],
    ['{"@type":[]}', 'error'],
    ['{', 'error']
  ])('verifies the configured homepage types for %s', async (data, expected) => {
    const c = normalize()
    stub(`<head><script type="application/ld+json">${data}</script></head>`)
    const { issues } = await inspect(c, site, l, new AbortController().signal)
    expect(issues.find((i) => i.id === 'opt-schema')?.status).toBe(expected)
  })
  it('keeps six destinations, groups checks and navigates to a field', async () => {
    stub('<head><title>VSVE - AI API Gateway</title></head>')
    const wrap = mount(WebsiteOptimization, {
      props: {
        modelValue: normalize(),
        section: 'overview',
        saved: normalize(),
        site,
        savedSite: site,
        dirty: false
      },
      global: { plugins: [createPinia(), createI18n({ legacy: false, locale: 'zh', messages: { zh: {} } })] }
    })
    await flushPromises()
    expect(wrap.findAll('[data-section]')).toHaveLength(6)
    expect(wrap.text()).toContain('公开文件')
    expect(wrap.text()).not.toContain('完整度')
    const action = wrap.findAll('button').find((b) => b.text().includes('去设置'))
    await action!.trigger('click')
    expect(wrap.emitted('update:section')?.[0]).toEqual(['seo'])
    await wrap.setProps({ section: 'indexing' })
    expect(wrap.findAll('#opt-pages [role="switch"]')).toHaveLength(20)
    await wrap.setProps({ section: 'verification' })
    await wrap
      .get('#verification-google-site-verification')
      .setValue('<meta name="google-site-verification" content="Abc123"/>')
    expect(wrap.props('modelValue').verification['google-site-verification']).toBe('Abc123')
    wrap.unmount()
  })
})
