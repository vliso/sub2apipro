import { publicPaths, type Optimization, type PageMap, type SiteDefaults } from '@/types/optimization'

export const sections = ['overview', 'seo', 'geo', 'social', 'indexing', 'verification'] as const
export type Section = (typeof sections)[number]
export const sectionOf = (s: unknown): Section => sections.find((key) => key === s) ?? 'overview'
export type Text = (zh: string, en: string) => string
export function siteDefaults(site: SiteDefaults): SiteDefaults {
  const { site_name, site_subtitle, frontend_url, api_base_url } = site
  return {
    site_name,
    site_subtitle,
    frontend_url,
    optimization_fallback_origin: site.optimization_fallback_origin,
    api_base_url,
    backend_mode_enabled: site.backend_mode_enabled,
    model_plaza_enabled: site.model_plaza_enabled,
    model_plaza_require_auth: site.model_plaza_require_auth
  }
}

export function normalize(input?: Optimization): Optimization {
  function pages<T>(defaults: T, overrides?: PageMap<T>) {
    const result = { ...overrides } as PageMap<T>
    for (const path of publicPaths) result[path] = { ...defaults, ...overrides?.[path] }
    return result
  }
  const seo = { description: '', canonical: '' }
  const social = { title: '', description: '', image: '' }
  const clean = JSON.parse(
    JSON.stringify(input ?? {}, (_, v) => (v === null ? undefined : v))
  ) as Partial<Optimization>
  // Older snapshots can still carry SEO titles. Leave share titles and other fields intact.
  for (const page of [clean.seo, ...Object.values(clean.seo?.pages ?? {})]) {
    if (page && typeof page === 'object' && 'title' in page) delete page.title
  }
  return {
    ...clean,
    seo: {
      ...seo,
      keywords: [],
      author: '',
      template: '{page} - {site}',
      schema: ['WebSite', 'Organization', 'BreadcrumbList'],
      ...clean.seo,
      pages: pages(seo, clean.seo?.pages)
    },
    geo: {
      name: '',
      aliases: [],
      positioning: '',
      intro: '',
      services: [],
      strengths: [],
      audience: [],
      docs: '',
      llms: true,
      full: false,
      sources: ['brand', 'docs', 'quickstart', 'models', 'capabilities', 'protocols', 'faq'],
      faq: [],
      ...clean.geo
    },
    social: {
      ...social,
      og: true,
      twitter: true,
      card: 'summary_large_image',
      ...clean.social,
      pages: pages(social, clean.social?.pages)
    },
    indexing: {
      index: true,
      search: true,
      training: false,
      sitemap: true,
      robots: true,
      bots: {},
      ...clean.indexing,
      pages: pages({ index: true, follow: true, ai: true, sitemap: true }, clean.indexing?.pages)
    },
    verification: clean.verification ?? {}
  }
}

export const verificationProviders = [
  ['google-site-verification', 'Google Search Console', 'https://search.google.com/search-console'],
  ['baidu-site-verification', '百度', 'https://ziyuan.baidu.com/'],
  ['msvalidate.01', 'Bing Webmaster Tools', 'https://www.bing.com/webmasters/'],
  ['sogou_site_verification', '搜狗', 'https://zhanzhang.sogou.com/'],
  ['360-site-verification', '360', 'https://zhanzhang.so.com/'],
  ['yandex-verification', 'Yandex Webmaster', 'https://webmaster.yandex.com/']
] as const

export function parseVerification(raw: string, key: string) {
  if (!raw.trim().startsWith('<')) return raw.trim()
  const template = document.createElement('template')
  template.innerHTML = raw.trim()
  const el = template.content.firstElementChild
  if (
    template.content.childNodes.length === 1 &&
    el?.tagName === 'META' &&
    el.getAttribute('name') === key &&
    el.getAttribute('content')?.trim()
  )
    return el.getAttribute('content')!.trim()
  return raw.trim()
}

export const validKey = (name: string) =>
  /^[a-z0-9][a-z0-9_.-]{0,99}$/i.test(name) && (/verification|verify/i.test(name) || name === 'msvalidate.01')
export const validCode = (code: string) => /^[a-z0-9_.:+/=~-]{1,1024}$/i.test(code)
export function validURL(value: string, originOnly = false) {
  try {
    const u = new URL(value)
    return (
      /^https?:\/\//i.test(value) &&
      !/[\s\\<>"#]/.test(value) &&
      !u.username &&
      !u.password &&
      (!originOnly || (u.pathname === '/' && !value.includes('?')))
    )
  } catch {
    return false
  }
}
export function validateConfig(c: Optimization, l: Text): [Section, string, string] | undefined {
  const urlHint = l('请使用完整的 HTTP 或 HTTPS 地址', 'Enter a complete HTTP or HTTPS URL')
  if (c.seo.canonical && !validURL(c.seo.canonical, true))
    return [
      'seo',
      'opt-canonical',
      l('规范域名只填写协议、域名和端口', 'Use only a scheme, hostname and optional port')
    ]
  if (publicPaths.some((path) => {
    const value = c.seo.pages[path].canonical
    return value && !validURL(value)
  }))
    return ['seo', 'opt-page-overrides', urlHint]
  if (c.geo.docs && !validURL(c.geo.docs)) return ['geo', '', urlHint]
  if (c.geo.faq.some((f) => !f.question.trim() || !f.answer.trim()))
    return [
      'geo',
      'opt-faq',
      l('请补全问题和回答，或删除空白问答', 'Complete both fields or remove the empty FAQ')
    ]
  if (
    [c.social, ...publicPaths.map((path) => c.social.pages[path])].some(
      (p) => p.image && !validURL(p.image) && !/^data:image\/(png|jpeg|webp);base64,/i.test(p.image)
    )
  )
    return ['social', 'opt-image', urlHint]
  for (const [key, value] of Object.entries(c.verification)) {
    if (!validKey(key) || !validCode(value))
      return [
        'verification',
        'verify-' + key,
        l('请检查验证标签名称和验证码', 'Check the verification name and token')
      ]
  }
}
export function impacts(old: Optimization, draft: Optimization, l: Text) {
  const messages: string[] = []
  if (old.indexing.index && !draft.indexing.index)
    messages.push(
      l('所有公开页面将请求搜索引擎停止索引。', 'All public pages will request removal from search indexes.')
    )
  if (!old.geo.sources.includes('prices') && draft.geo.sources.includes('prices'))
    messages.push(
      l(
        'AI 文件将允许展示匿名访客可见的模型价格。',
        'AI files may publish prices visible to anonymous visitors.'
      )
    )
  if (old.seo.canonical !== draft.seo.canonical)
    messages.push(
      l('规范域名变更会影响页面链接和网站地图。', 'The canonical domain changes page and sitemap URLs.')
    )
  if (old.indexing.robots && !draft.indexing.robots)
    messages.push(
      l(
        '停用 robots.txt 后，爬虫规则将停止发布。',
        'Disabling robots.txt stops publishing the crawler rules.'
      )
    )
  if (
    (old.indexing.search && !draft.indexing.search) ||
    Object.keys(draft.indexing.bots).filter(
      (k) => draft.indexing.bots[k] === 'deny' && old.indexing.bots[k] !== 'deny'
    ).length >= 2
  )
    messages.push(
      l('多个爬虫将收到限制抓取的规则。', 'Multiple crawlers will receive more restrictive rules.')
    )
  return messages
}
