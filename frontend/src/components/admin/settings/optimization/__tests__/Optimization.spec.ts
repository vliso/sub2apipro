import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { normalize, impacts, parseVerification, siteDefaults, validateConfig } from '../config'
import { filesFor, inspect } from '../checks'
import { publicOrigin } from '../contentPreview'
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
const sitemap = (...paths: string[]) =>
  '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">' +
  paths.map((path) => '<url><loc>' + site.frontend_url + path + '</loc></url>').join('') +
  '</urlset>'
const stub = (home: string, xml = sitemap('/', '/pricing', '/quickstart', '/docs', '/status'), robotsURL = site.frontend_url) => {
  const fetcher = vi.fn(async (request: string) => {
    const [type, body] = (
      {
        '/robots.txt': ['text/plain', 'User-agent: *\nSitemap: ' + robotsURL + '/sitemap.xml'],
        '/llms.txt': ['text/plain', '# VSVE'],
        '/sitemap.xml': ['application/xml', xml],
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
  it('keeps the server fallback separate from editable addresses', () => {
    const c = normalize()
    const defaults = siteDefaults({ ...site, frontend_url: '', optimization_fallback_origin: 'https://fallback.test' })
    expect(publicOrigin(c, defaults)).toBe('https://fallback.test')
    expect(defaults.frontend_url).toBe('')
    defaults.frontend_url = 'https://frontend.test/portal'
    expect(publicOrigin(c, defaults)).toBe('https://frontend.test')
    c.seo.canonical = 'https://canonical.test'
    expect(publicOrigin(c, defaults)).toBe('https://canonical.test')
  })

  it('distinguishes missing origin, disabled indexing and backend-only mode from disabled files', async () => {
    const c = normalize()
    const noOrigin = { ...site, frontend_url: '' }
    const fn = stub('<head/>')
    const { files } = await inspect(c, noOrigin, l, new AbortController().signal)
    expect(files.find((f) => f.name === 'sitemap.xml')?.blocked).toBe('origin')
    expect(fn).not.toHaveBeenCalledWith('/sitemap.xml', expect.anything())
    c.indexing.index = false
    expect(filesFor(c, site)[1].blocked).toBe('index')
    c.indexing.sitemap = false
    expect(filesFor(c, site)[1]).toMatchObject({ enabled: false, blocked: undefined })
    const backend = filesFor(c, { ...site, backend_mode_enabled: true })
    expect(backend[0].enabled).toBe(true)
    expect(backend[2].blocked).toBe('backend')
    expect(backend[3].blocked).toBeUndefined()
  })

  it.each([
    ['<urlset/>', 'empty'],
    ['<urlset><url><loc>/docs</loc></url></urlset>', 'invalid'],
    ['<urlset><url><loc>https://other.test/</loc></url></urlset>', 'unexpected'],
    [sitemap('/', '/'), 'Duplicate'],
    [sitemap('/', '/pricing'), 'Missing sitemap pages'],
    ['<urlset>', 'XML']
  ])('reports invalid or stale published sitemap %s', async (xml, message) => {
    stub('<head/>', xml)
    const { files } = await inspect(normalize(), site, l, new AbortController().signal)
    expect(files.find((f) => f.name === 'sitemap.xml')?.error).toContain(message)
  })

  it('checks published locations for hidden pages, canonical overrides and stale robots links', async () => {
    const c = normalize()
    c.indexing.pages['/status'].index = false
    c.indexing.pages['/quickstart'].sitemap = false
    c.seo.pages['/docs'].canonical = site.frontend_url + '/api-guide'
    stub('<head/>', sitemap('/', '/api-guide'), 'https://old.test')
    const { files } = await inspect(c, { ...site, model_plaza_require_auth: true }, l, new AbortController().signal)
    expect(files.find((f) => f.name === 'sitemap.xml')?.content).toContain('/api-guide')
    expect(files.find((f) => f.name === 'robots.txt')?.error).toContain('sitemap address')
  })

  it('checks only the current instance and links to the saved origin without publishing a draft', async () => {
    const fn = stub('<head/>')
    const draft = normalize()
    draft.seo.canonical = 'https://draft.test'
    const wrap = mount(WebsiteOptimization, {
      props: { modelValue: draft, section: 'overview', saved: normalize(), site, savedSite: site, dirty: true },
      global: { plugins: [createPinia(), createI18n({ legacy: false, locale: 'zh', messages: { zh: {} } })] }
    })
    await flushPromises()
    expect(wrap.get('a[href="https://example.test/sitemap.xml"]').text()).toContain('访问')
    expect(wrap.text()).toContain('仅检查当前站点')
    expect(wrap.text()).toContain('本站正常')
    expect(fn.mock.calls.every(([path]) => path.startsWith('/'))).toBe(true)
    const missing = { ...site, frontend_url: '' }
    await wrap.setProps({ modelValue: normalize(), site: missing, savedSite: missing })
    await flushPromises()
    const use = wrap.findAll('button').find((button) => button.text().includes('使用当前域名'))
    expect(use).toBeDefined()
    await use!.trigger('click')
    expect(wrap.emitted('update:modelValue')?.[0][0]).toMatchObject({ seo: { canonical: location.origin } })
    expect(wrap.props('saved').seo.canonical).toBe('')
    expect(wrap.find('a[href$="/sitemap.xml"]').exists()).toBe(false)
    wrap.unmount()
  })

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
    stub('<head><title>VSVE - Portal</title></head>')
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
