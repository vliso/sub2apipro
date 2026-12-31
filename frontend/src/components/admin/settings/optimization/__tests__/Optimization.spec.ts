import { webcrypto } from 'node:crypto'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { normalize, impacts, parseVerification, siteDefaults, validateConfig } from '../config'
import { filesFor, inspect } from '../checks'
import { contentPreview, publicOrigin } from '../contentPreview'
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
  it('normalizes canonical origins and empty paths for raw HTML and sitemap checks', async () => {
    const c = normalize()
    c.seo.canonical = 'https://EXAMPLE.test:443'
    c.seo.pages['/'].canonical = 'https://Example.test'
    c.seo.pages['/docs'].canonical = 'https://Example.test:443/Guide%2FDocs?x=ABC'
    c.seo.pages['/status'].canonical = 'https://example.test:8443/status'
    expect(contentPreview(c, site, '/').canonical).toBe('https://example.test/')
    expect(contentPreview(c, site, '/docs').canonical).toBe('https://example.test/Guide%2FDocs?x=ABC')
    expect(contentPreview(c, site, '/status').canonical).toBe('https://example.test:8443/status')
    stub('<head><link rel="canonical" href="https://example.test/"></head>',
      sitemap('/', '/pricing', '/quickstart', '/Guide%2FDocs?x=ABC'))
    const result = await inspect(c, site, l, new AbortController().signal)
    expect(result.files.find((f) => f.name === 'sitemap.xml')?.content).toContain('https://example.test/</loc>')
    expect(result.issues.find((issue) => issue.label === 'Canonical link')?.status).toBe('ok')
  })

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
    expect(result.issues.find((i) => i.id === 'opt-home-title' && i.status === 'error')?.detail).toContain('older server')
    expect(result.issues.some((i) => i.targetId === 'opt-title')).toBe(false)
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

// Fixed anonymous output following the Go embed renderer. Avoid building the
// fixture with contentPreview, so a broken title generator cannot verify itself.
function published() {
  const c = normalize()
  c.social.image = 'https://cdn.test/cover.png'
  c.verification['msvalidate.01'] = 'Abc123'
  c.indexing.bots.ClaudeBot = 'allow'
  c.geo.full = true
  const labels: Record<string, string> = {
    '/': '首页', '/pricing': '模型广场', '/quickstart': '快速接入', '/docs': '接口文档', '/status': '服务状态'
  }
  const origin = site.frontend_url
  const responses: Record<string, string> = {}
  for (const [path, label] of Object.entries(labels)) {
    const title = path === '/' ? 'VSVE - Portal' : label + ' - VSVE'
    const schema = path === '/'
      ? { '@type': ['Organization', 'WebSite'], url: origin + '/', name: 'VSVE' }
      : { '@type': 'BreadcrumbList', itemListElement: [{ item: origin + '/' }, { item: origin + path }] }
    responses[path] = [
      '<!doctype html><html><head><title>' + title + '</title>',
      '<meta name="robots" content="index, follow">',
      '<meta name="description" content="Portal">',
      '<link rel="canonical" href="' + origin + path + '">',
      '<meta property="og:type" content="website">',
      '<meta property="og:url" content="' + origin + path + '">',
      '<meta name="twitter:card" content="summary_large_image">',
      ...['og', 'twitter'].flatMap((kind) => [
        '<meta name="' + kind + ':title" content="' + title + '">',
        '<meta name="' + kind + ':description" content="Portal">',
        '<meta name="' + kind + ':image" content="https://cdn.test/cover.png">'
      ]),
      path === '/' ? '<meta data-optimization-verification name="msvalidate.01" content="Abc123">' : '',
      '<script type="application/ld+json">' + JSON.stringify(schema) + '</script>',
      '</HEAD><body><title>Ignored body</title></body></html>'
    ].join('')
  }
  responses['/sitemap.xml'] = sitemap(...Object.keys(labels))
  responses['/robots.txt'] = [
    ...['*', 'OAI-SearchBot', 'Claude-SearchBot', 'PerplexityBot', 'ClaudeBot'].map((agent) => 'User-agent: ' + agent + '\nAllow: /'),
    ...['Google-Extended', 'GPTBot'].map((agent) => 'User-agent: ' + agent + '\nDisallow: /'),
    'Sitemap: ' + origin + '/sitemap.xml'
  ].join('\n\n')
  responses['/llms.txt'] = '# VSVE\n\n> Portal\n\n## 官方资源\n\n' + Object.entries(labels)
    .map(([path, label]) => '- [' + label + '](' + origin + path + ')').join('\n') + '\n'
  responses['/llms-full.txt'] = responses['/llms.txt'] + '\n## 快速接入\n\nGuide\n\n## 接口文档\n\nDocs\n'
  const fetcher = vi.fn(async (path: string) => {
    const type = path.endsWith('.txt') ? 'text/plain' : path.endsWith('.xml') ? 'application/xml' : 'text/html'
    return { ok: true, status: 200, headers: new Headers({ 'Content-Type': type }), text: async () => responses[path] }
  })
  vi.stubGlobal('fetch', fetcher)
  return { c, responses, fetcher }
}

describe('anonymous publication checks', () => {
  it.each([
    ['8a37c75fc31bfff9', true, 'ok'],
    ['0000000000000000', true, 'error'],
    ['8a37c75fc31bfff9', false, 'warning']
  ] as const)('checks uploaded cover version %s with Web Crypto available=%s', async (version, available, status) => {
    const { c, responses } = published()
    vi.stubGlobal('crypto', available ? webcrypto : {})
    c.social.pages['/'].image = 'data:image/png;base64,AQID'
    responses['/'] = responses['/'].replaceAll('https://cdn.test/cover.png',
      'https://example.test/optimization/share-image?path=%2F&v=' + version)
    const { issues } = await inspect(c, site, l, new AbortController().signal)
    const problems = issues.filter((row) => row.status !== 'ok')
    if (status === 'ok') expect(problems).toEqual([])
    else expect(problems).toEqual([expect.objectContaining({ status, id: 'opt-image' })])
    if (!available) expect(problems[0].detail).toContain('not verified')
  })

  it('verifies public pages and enabled documents without credentials, redirects or cross-origin requests', async () => {
    const { c, fetcher, responses } = published()
    const result = await inspect(c, site, l, new AbortController().signal)
    expect(result.issues.filter((row) => row.status !== 'ok')).toEqual([])
    expect(result.output['msvalidate.01']).toBe('Abc123')
    expect(fetcher.mock.calls.map(([path]) => path).sort()).toEqual(Object.keys(responses).sort())
    expect(fetcher).toHaveBeenCalledWith('/docs', expect.objectContaining({
      mode: 'same-origin', cache: 'no-store', credentials: 'omit', redirect: 'error'
    }))
  })

  it('finds old title overrides on both the home and secondary pages, skipping a private plaza', async () => {
    const { c, responses, fetcher } = published()
    responses['/'] = responses['/'].replace('<title>VSVE - Portal', '<title>Old title')
    responses['/docs'] = responses['/docs'].replace('<title>接口文档 - VSVE', '<title>Legacy')
    const result = await inspect(c, { ...site, model_plaza_require_auth: true }, l, new AbortController().signal)
    const errors = result.issues.filter((row) => row.status === 'error')
    expect(errors.find((row) => row.targetId === 'opt-home-title')?.detail).toContain('Old title')
    expect(errors.find((row) => row.targetId === 'opt-template')?.detail).toContain('/docs')
    expect(fetcher).not.toHaveBeenCalledWith('/pricing', expect.anything())
  })

  it.each([
    ['/', 'name="description" content="Portal"', 'name="description" content="Old"', 'opt-description'],
    ['/docs', 'rel="canonical"', 'rel="alternate"', 'opt-page-overrides'],
    ['/docs', 'BreadcrumbList', 'Organization', 'opt-schema'],
    ['/', 'twitter:image', 'old:image', 'opt-image'],
    ['/status', 'og:description', 'old:description', 'opt-image'],
    ['/', 'Abc123', 'Stale', 'verify-msvalidate.01'],
    ['/', '<title>', '<title>duplicate</title><title>', 'opt-home-title'],
    ['/robots.txt', 'ClaudeBot\nAllow', 'ClaudeBot\nDisallow', 'opt-robots'],
    ['/llms.txt', '# VSVE', '# Old brand', 'opt-llms'],
    ['/llms-full.txt', '/docs)', '/old)', 'opt-full']
  ])('flags stale %s content at %s', async (path, from, to, id) => {
    const { c, responses } = published()
    responses[path] = responses[path].replace(from, to)
    const { issues } = await inspect(c, site, l, new AbortController().signal)
    expect(issues.filter((row) => row.status === 'error').map((row) => row.id)).toEqual([id])
  })

  it('does not mark an unvisited public origin as verified, and retries using the saved settings', async () => {
    const { c, responses, fetcher } = published()
    const draft = normalize(c)
    draft.seo.canonical = 'https://draft.test'
    const wrap = mount(WebsiteOptimization, {
      props: { modelValue: draft, section: 'overview', saved: c, site, savedSite: site, dirty: true },
      global: { plugins: [createPinia(), createI18n({ legacy: false, locale: 'en', messages: { en: {} } })] }
    })
    await flushPromises()
    expect(wrap.text()).toContain('Public origin unverified')
    expect(wrap.text()).toContain('Unsaved edits are excluded')
    expect(wrap.text()).not.toContain('All enabled checks passed')
    responses['/'] = responses['/'].replace('VSVE - Portal', 'Cached title')
    await wrap.get('section header button').trigger('click')
    await flushPromises()
    expect(wrap.text()).toContain('Cached title')
    expect(fetcher.mock.calls.filter(([path]) => path === '/')).toHaveLength(2)
    wrap.unmount()
  })

  it('explains missing origin, focuses the canonical input and rechecks only after saving', async () => {
    const { c, fetcher } = published()
    const missing = { ...site, frontend_url: '' }
    const draft = normalize(c)
    const wrap = mount(WebsiteOptimization, {
      attachTo: document.body,
      props: {
        modelValue: draft, section: 'indexing', saved: c, site: missing, savedSite: missing, dirty: false,
        'onUpdate:section': (section) => wrap.setProps({ section }),
        'onUpdate:modelValue': (modelValue) => wrap.setProps({ modelValue, dirty: true })
      },
      global: { plugins: [createPinia(), createI18n({ legacy: false, locale: 'zh', messages: { zh: {} } })] }
    })
    expect(wrap.text()).toContain('缺少公开域名')
    await wrap.get('#opt-sitemap .opt-action').trigger('click')
    await flushPromises()
    expect(document.activeElement).toBe(wrap.get('#opt-canonical input').element)
    await wrap.get('[data-section="overview"]').trigger('click')
    await flushPromises()
    expect(wrap.text()).toContain('暂未发布')
    await wrap.findAll('button').find((button) => button.text().includes('使用当前域名'))!.trigger('click')
    await flushPromises()
    expect(wrap.text()).toContain('草稿域名')
    expect(fetcher).not.toHaveBeenCalledWith('/sitemap.xml', expect.anything())
    expect(c.seo.canonical).toBe('')
    await wrap.setProps({ saved: normalize(wrap.props('modelValue')), dirty: false })
    await flushPromises()
    expect(fetcher).toHaveBeenCalledWith('/sitemap.xml', expect.anything())
    expect(wrap.text()).not.toContain('草稿域名')
    wrap.unmount()
  })
})
