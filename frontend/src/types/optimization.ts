export const publicPaths = ['/', '/pricing', '/quickstart', '/docs', '/status'] as const
export type PagePath = (typeof publicPaths)[number]
export type PageMap<T> = Record<PagePath, T>
export interface SeoPage {
  description: string
  canonical: string
}
export interface SharePage {
  title: string
  description: string
  image: string
}
export interface Optimization {
  seo: SeoPage & {
    keywords: string[]
    author: string
    template: string
    schema: string[]
    pages: PageMap<SeoPage>
  }
  geo: {
    name: string
    aliases: string[]
    positioning: string
    intro: string
    services: string[]
    strengths: string[]
    audience: string[]
    docs: string
    llms: boolean
    full: boolean
    sources: string[]
    faq: { question: string; answer: string; enabled: boolean }[]
  }
  social: SharePage & {
    og: boolean
    twitter: boolean
    card: 'summary' | 'summary_large_image'
    pages: PageMap<SharePage>
  }
  indexing: {
    index: boolean
    search: boolean
    training: boolean
    robots: boolean
    sitemap: boolean
    bots: Record<string, 'allow' | 'deny'>
    pages: PageMap<{ index: boolean; follow: boolean; sitemap: boolean; ai: boolean }>
  }
  verification: Record<string, string>
}
export interface SiteDefaults {
  site_name: string
  site_subtitle: string
  frontend_url: string
  readonly optimization_fallback_origin?: string
  api_base_url: string
  backend_mode_enabled?: boolean
  model_plaza_enabled?: boolean
  model_plaza_require_auth?: boolean
}
export interface PublishedPage extends SeoPage {
  title: string
  robots: string
  og: boolean
  twitter: boolean
  card: string
  image: string
  share_title: string
  share_description: string
  keywords: string
  author: string
  schema?: unknown[]
}
