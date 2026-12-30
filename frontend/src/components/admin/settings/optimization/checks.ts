import { publicPaths, type Optimization, type PagePath, type SiteDefaults } from '@/types/optimization'
import { contentPreview, publicOrigin } from './contentPreview'
import type { Section, Text } from './config'

export interface Issue {
  status: 'error' | 'warning' | 'ok'
  label: string
  section: Section
  id: string
  detail?: string
  targetId?: string
}
export interface PublicFile {
  name: string
  section: Section
  id: string
  enabled: boolean
  blocked?: 'backend' | 'index' | 'origin'
  content?: string
  error?: string
}
function sitemapBlock(c: Optimization, site: SiteDefaults): PublicFile['blocked'] {
  if (!c.indexing.sitemap) return
  if (site.backend_mode_enabled) return 'backend'
  if (!c.indexing.index) return 'index'
  if (!publicOrigin(c, site)) return 'origin'
}

export function filesFor(c: Optimization, site: SiteDefaults): PublicFile[] {
  const open = !site.backend_mode_enabled
  const blocked = sitemapBlock(c, site)
  return [
    { name: 'robots.txt', id: 'opt-robots', section: 'indexing', enabled: c.indexing.robots },
    {
      name: 'sitemap.xml',
      id: 'opt-sitemap',
      section: 'indexing',
      enabled: c.indexing.sitemap && !blocked,
      blocked
    },
    {
      name: 'llms.txt', id: 'opt-llms', section: 'geo',
      enabled: open && c.geo.llms,
      blocked: !open && c.geo.llms ? 'backend' : undefined
    },
    {
      name: 'llms-full.txt', id: 'opt-full', section: 'geo',
      enabled: open && c.geo.full,
      blocked: !open && c.geo.full ? 'backend' : undefined
    }
  ]
}

export function blockedReason(reason: PublicFile['blocked'], l: Text) {
  if (reason === 'backend') return l('仅后台模式下不发布此文件。', 'Backend-only mode prevents publication.')
  if (reason === 'index') return l('请先允许公开页面被索引。', 'Enable public page indexing first.')
  if (reason === 'origin') return l('请先配置规范域名或前端地址。', 'Set a canonical domain or frontend URL first.')
  return ''
}

// Keep URL eligibility in sync with optimization.Site.Sitemap in the Go server.
function expectedLocations(c: Optimization, site: SiteDefaults, origin: string) {
  const locations = new Set<string>()
  const included = (path: PagePath) =>
    (path !== '/pricing' || (site.model_plaza_enabled && !site.model_plaza_require_auth)) &&
    c.indexing.pages[path].index && c.indexing.pages[path].sitemap
  for (const path of publicPaths.filter(included)) {
    const href = c.seo.pages[path].canonical.trim() || origin + path
    try {
      const url = new URL(href)
      if (url.origin !== origin || url.username || url.password) continue
      const target = publicPaths.find((p) => p === url.pathname)
      if (!target || included(target)) locations.add(url.href)
    } catch {
      // Incomplete canonical overrides are ignored by the publisher.
    }
  }
  return locations
}

function validateSitemap(body: string, c: Optimization, site: SiteDefaults, origin: string, l: Text) {
  const xml = new DOMParser().parseFromString(body, 'application/xml')
  const root = xml.documentElement
  if (root.localName !== 'urlset' || xml.querySelector('parsererror')) {
    throw new Error(l('网站地图 XML 格式异常。', 'Invalid sitemap XML.'))
  }
  const entries = Array.from(root.children).filter((node) => node.localName === 'url')
  if (!entries.length) {
    throw new Error(l('网站地图为空，请检查页面收录规则与规范网址。', 'The sitemap is empty. Check page indexing and canonical URLs.'))
  }
  const expected = expectedLocations(c, site, origin)
  for (const entry of entries) {
    const values = Array.from(entry.children).filter((node) => node.localName === 'loc')
    const loc = values.length === 1 && !values[0].children.length ? values[0].textContent?.trim() : ''
    let url: URL
    try {
      url = new URL(loc || '')
    } catch {
      throw new Error(l('网站地图包含缺失或无效的网址。', 'Missing or invalid sitemap URL.'))
    }
    if (url.origin !== origin || !expected.delete(url.href)) {
      throw new Error(l('网站地图包含重复或与已保存设置不符的网址。', 'Duplicate or unexpected sitemap URL.'))
    }
  }
  if (expected.size) throw new Error(l('网站地图缺少已启用的页面', 'Missing sitemap pages') + ' · ' + expected.size)
}
async function read(path: string, signal: AbortSignal) {
  const r = await fetch(path, { cache: 'no-store', credentials: 'omit', redirect: 'error', signal })
  if (!r.ok) throw new Error('HTTP ' + r.status)
  return { mime: r.headers.get('content-type')?.split(';')[0].trim().toLowerCase(), body: await r.text() }
}
export async function inspect(c: Optimization, site: SiteDefaults, l: Text, signal: AbortSignal) {
  const files = filesFor(c, site)
  const issues: Issue[] = []
  const output: Record<string, string> = {}
  const preview = contentPreview(c, site, '/')
  function check(ok: boolean, label: string, section: Section, id: string, detail = '', warn = false, targetId = id) {
    issues.push({
      label,
      section,
      id,
      targetId,
      status: ok ? 'ok' : warn ? 'warning' : 'error',
      detail: ok ? '' : detail
    })
  }
  if (!site.backend_mode_enabled) {
    if (!files.some((file) => file.blocked === 'origin')) {
      check(
        !!preview.origin,
        l('规范域名', 'Canonical origin'),
        'seo',
        'opt-canonical',
        l('请配置规范域名或前端地址。', 'Set a canonical domain or frontend URL.'),
        true
      )
    }
    check(
      !!preview.description,
      l('网站描述', 'Description'),
      'seo',
      'opt-description',
      l('填写网站描述或站点副标题。', 'Add a description or subtitle.'),
      true
    )
    if (c.social.og || c.social.twitter)
      check(
        !!preview.image,
        l('默认分享封面', 'Share image'),
        'social',
        'opt-image',
        l('尚未设置首页分享封面。', 'No home page image is set.'),
        true
      )
    if ((c.geo.llms || c.geo.full) && c.geo.sources.includes('brand'))
      check(
        !!(c.geo.intro || c.geo.positioning || site.site_subtitle),
        l('AI 品牌介绍', 'Brand introduction'),
        'geo',
        'opt-intro',
        l('请填写品牌介绍或站点副标题。', 'Add brand information or a site subtitle.'),
        true
      )
    const paths = publicPaths.filter(
      (p) =>
        (p !== '/pricing' || (site.model_plaza_enabled && !site.model_plaza_require_auth)) &&
        c.indexing.index &&
        c.indexing.pages[p].index
    )
    check(
      new Set(paths.map((p) => contentPreview(c, site, p).title)).size === paths.length,
      l('页面标题', 'Page titles'),
      'seo',
      'opt-title',
      l('多个可索引页面使用相同标题。', 'Indexable pages have duplicate titles.'),
      true
    )
    if (c.indexing.robots && !c.indexing.index && Object.values(c.indexing.bots).includes('deny'))
      check(
        false,
        l('抓取与索引', 'Crawling and indexing'),
        'indexing',
        'opt-bots',
        l('禁止抓取的爬虫可能无法读取 noindex。', 'Blocked crawlers may not see noindex.'),
        true
      )
  }
  const requests = files
    .filter((f) => f.enabled)
    .map(async (f) => {
      try {
        const { mime, body } = await read('/' + f.name, signal)
        const valid = f.name === 'sitemap.xml'
          ? mime === 'application/xml' || mime === 'text/xml'
          : mime === 'text/plain' &&
            (f.name === 'robots.txt' ? /^User-agent:\s*\*/im.test(body) : /^#\s+\S/.test(body))
        if (!valid) throw new Error(l('内容格式异常', 'Unexpected format') + ' · ' + (mime || '—'))
        if (f.name === 'sitemap.xml') validateSitemap(body, c, site, preview.origin, l)
        if (f.name === 'robots.txt' && files.some((file) => file.name === 'sitemap.xml' && file.enabled)) {
          const declared = body.match(/^Sitemap:[ \t]*(\S+)/im)?.[1]
          if (declared !== preview.origin + '/sitemap.xml') {
            throw new Error(l('robots.txt 缺少正确的网站地图地址。', 'Missing or incorrect sitemap address in robots.txt.'))
          }
        }
        f.content = body
      } catch (e) {
        f.error = e instanceof Error ? e.message : String(e)
      }
    })
  if (!site.backend_mode_enabled)
    requests.push(
      (async () => {
        try {
          const { body, mime } = await read('/', signal)
          if (mime !== 'text/html') throw new Error(mime || 'Invalid HTML')
          const html = document.createElement('template')
          html.innerHTML = body.slice(0, body.indexOf('</head>') + 7)
          const head = html.content
          const meta = (name: string) =>
            head
              .querySelector('meta[name="' + name + '"],meta[property="' + name + '"]')
              ?.getAttribute('content') ?? ''
          const actual = head.querySelector('title')?.textContent || ''
          const mismatch = l(
            '响应与已保存设置不一致，请检查缓存和反向代理。',
            'Response differs from saved settings. Check caches and the reverse proxy.'
          )
          check(
            actual === preview.title,
            l('首页标题', 'Home page title'),
            'seo',
            'opt-title',
            l('预期', 'Expected') + ' ' + preview.title + ' · ' + l('实际', 'Actual') + ' ' + (actual || '—')
          )
          if (preview.description)
            check(
              meta('description') === preview.description,
              l('首页描述输出', 'Home description output'),
              'seo',
              'opt-description',
              mismatch
            )
          if (preview.canonical)
            check(
              head.querySelector('link[rel="canonical"]')?.getAttribute('href') === preview.canonical,
              l('规范网址输出', 'Canonical link'),
              'seo',
              'opt-canonical',
              mismatch
            )
          const home = c.indexing.pages['/']
          const indexable = c.indexing.index && home.index
          const directives = new Set(meta('robots').toLowerCase().split(/[,\s]+/))
          const matches = (name: string, enabled: boolean) =>
            directives.has(enabled ? name : 'no' + name) && !directives.has(enabled ? 'no' + name : name)
          const follows = matches('follow', home.follow)
          check(
            matches('index', indexable) && follows,
            l('首页索引指令', 'Home page indexing'),
            'indexing',
            'opt-index',
            follows
              ? mismatch
              : l('首页跟随链接指令与已保存设置不一致。', 'Home follow directive differs from saved settings.'),
            false,
            follows ? 'opt-index' : 'opt-pages'
          )
          if (c.social.og || c.social.twitter)
            check(
              (!c.social.og || meta('og:title') === preview.socialTitle) &&
                (!c.social.twitter || meta('twitter:title') === preview.socialTitle),
              l('分享标签', 'Sharing tags'),
              'social',
              'opt-image',
              mismatch
            )
          const schemas = head.querySelectorAll('script[type="application/ld+json"]')
          const present = new Set<string>()
          const valid = Array.from(schemas).every((s) => {
            try {
              const type = JSON.parse(s.textContent || '')['@type']
              const types = Array.isArray(type) ? type : [type]
              if (!types.length || types.some((t) => typeof t !== 'string' || !t.trim())) return false
              types.forEach((t) => present.add(t))
              return true
            } catch {
              return false
            }
          })
          const missing =
            preview.origin && indexable
              ? c.seo.schema.filter((t) => (t === 'WebSite' || t === 'Organization') && !present.has(t))
              : []
          if (schemas.length || missing.length)
            check(
              valid && !missing.length,
              l('结构化数据', 'Structured data'),
              'seo',
              'opt-schema',
              valid
                ? l('缺少结构化数据类型', 'Missing structured data types') + ' · ' + missing.join(', ')
                : mismatch
            )
          for (const [key, value] of Object.entries(c.verification)) {
            output[key] = meta(key)
            check(value === output[key], key, 'verification', 'verify-' + key, mismatch)
          }
        } catch (e) {
          check(false, l('访问首页', 'Home page request'), 'seo', 'opt-canonical', String(e))
        }
      })()
    )
  await Promise.all(requests)
  for (const f of files.filter((f) => f.enabled)) check(!f.error, f.name, f.section, f.id, f.error)
  for (const f of files.filter((f) => f.blocked)) {
    const target = f.blocked === 'origin' ? 'opt-canonical' : f.blocked === 'index' ? 'opt-index' : f.id
    check(false, f.name, f.blocked === 'origin' ? 'seo' : f.section, f.id, blockedReason(f.blocked, l), true, target)
  }
  return { files, issues, output }
}
