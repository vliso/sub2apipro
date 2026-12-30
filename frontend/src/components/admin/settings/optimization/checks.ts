import { publicPaths, type Optimization, type SiteDefaults } from '@/types/optimization'
import { contentPreview } from './contentPreview'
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
  content?: string
  error?: string
}
export function filesFor(c: Optimization, site: SiteDefaults): PublicFile[] {
  const open = !site.backend_mode_enabled
  return [
    { name: 'robots.txt', id: 'opt-robots', section: 'indexing', enabled: c.indexing.robots },
    {
      name: 'sitemap.xml',
      id: 'opt-sitemap',
      section: 'indexing',
      enabled: open && c.indexing.index && c.indexing.sitemap
    },
    { name: 'llms.txt', id: 'opt-llms', section: 'geo', enabled: open && c.geo.llms },
    { name: 'llms-full.txt', id: 'opt-full', section: 'geo', enabled: open && c.geo.full }
  ]
}
async function read(path: string, signal: AbortSignal) {
  const r = await fetch(path, { cache: 'no-store', credentials: 'omit', redirect: 'error', signal })
  if (!r.ok) throw new Error('HTTP ' + r.status)
  return { mime: r.headers.get('content-type')?.split(';')[0].trim(), body: await r.text() }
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
    check(
      !!preview.origin,
      l('规范域名', 'Canonical origin'),
      'seo',
      'opt-canonical',
      l('请配置规范域名或前端地址。', 'Set a canonical domain or frontend URL.'),
      true
    )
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
        let valid =
          mime === 'text/plain' &&
          (f.name === 'robots.txt' ? /^User-agent:\s*\*/im.test(body) : /^#\s+\S/.test(body))
        if (f.name === 'sitemap.xml') {
          const xml = new DOMParser().parseFromString(body, 'application/xml')
          valid =
            (mime === 'application/xml' || mime === 'text/xml') &&
            xml.documentElement.localName === 'urlset' &&
            !xml.querySelector('parsererror')
        }
        if (!valid) throw new Error(l('内容格式异常', 'Unexpected format') + ' · ' + (mime || '—'))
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
  return { files, issues, output }
}
