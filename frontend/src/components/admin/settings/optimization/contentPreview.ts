import type { Optimization, PagePath, SiteDefaults } from '@/types/optimization'
import { defaultHomeTitle } from '@/utils/optimizationHead'

const serverLabels: Record<PagePath, string> = {
  '/': '首页',
  '/pricing': '模型广场',
  '/quickstart': '快速接入',
  '/docs': '接口文档',
  '/status': '服务状态'
}

export const pageLabels = {
  zh: serverLabels,
  en: {
    '/': 'Home',
    '/pricing': 'Model plaza',
    '/quickstart': 'Quickstart',
    '/docs': 'API docs',
    '/status': 'Status'
  }
}
export function getOrigin(value: string) {
  try {
    const url = new URL(value)
    if (/^https?:$/.test(url.protocol) && !url.username && !url.password) return url.origin
  } catch {
    // An incomplete URL during editing cannot be previewed yet.
  }
  return ''
}

export function publicOrigin(settings: Optimization, site: SiteDefaults) {
  return getOrigin(settings.seo.canonical.trim() || site.frontend_url?.trim() || site.optimization_fallback_origin || '')
}

export function contentPreview(settings: Optimization, site: SiteDefaults, path: PagePath) {
  const { seo, social } = settings
  const name = site.site_name?.trim() || 'VSVE'
  const inheritedHomeTitle = defaultHomeTitle(name, site.site_subtitle)
  const origin = publicOrigin(settings, site)
  const page = seo.pages[path]
  const share = social.pages[path]
  const defaultTitle =
    path === '/'
      ? seo.title.trim() || inheritedHomeTitle
      : (seo.template.trim() || '{page} - {site}').replace(/\{(site|page)\}/g, (_, key) =>
          key === 'site' ? name : serverLabels[path]
        )
  const defaultDescription = seo.description.trim() || site.site_subtitle?.trim() || ''
  const defaultCanonical = origin ? origin + path : ''
  const title = page.title.trim() || defaultTitle
  const description = page.description.trim() || defaultDescription
  const canonical = page.canonical.trim() || defaultCanonical
  const shareTitle = social.title.trim() || title
  const shareDescription = social.description.trim() || description
  return {
    name,
    inheritedHomeTitle,
    origin,
    defaultTitle,
    defaultDescription,
    defaultCanonical,
    title,
    description,
    canonical,
    shareTitle,
    shareDescription,
    image: share.image.trim() || social.image.trim(),
    socialTitle: share.title.trim() || shareTitle,
    socialDescription: share.description.trim() || shareDescription
  }
}
