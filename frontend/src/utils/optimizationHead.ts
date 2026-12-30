import type { PublishedPage } from '@/types/optimization'

export function applyOptimizationHead(
  pages: Record<string, PublishedPage> | undefined,
  path: string,
  restricted: boolean
) {
  if (!pages) return
  const normalized = path.toLowerCase().replace(/\/+$/, '') || '/'
  const aliases: Record<string, string> = {
    '/home': '/',
    '/index.html': '/',
    '/agent-setup': '/quickstart',
    '/model-plaza': '/pricing'
  }
  const page = pages[aliases[normalized] || normalized]
  const head = document.head
  const nonce = document.querySelector<HTMLScriptElement>('script[nonce]')?.nonce
  head.querySelectorAll('[data-optimization]').forEach((el) => el.remove())
  function add(tag: 'meta' | 'link' | 'script', attrs: Record<string, string>, content?: string) {
    const el = document.createElement(tag)
    for (const [key, value] of Object.entries(attrs)) el.setAttribute(key, value)
    el.setAttribute('data-optimization', '')
    if (content) {
      if (nonce) el.setAttribute('nonce', nonce)
      el.textContent = content
    }
    head.appendChild(el)
  }
  function meta(name: string, content?: string) {
    if (content) add('meta', { [name.startsWith('og:') ? 'property' : 'name']: name, content })
  }
  meta('robots', !page || restricted ? 'noindex, nofollow' : page.robots)
  if (!page) return
  document.title = page.title
  meta('description', page.description)
  meta('keywords', page.keywords)
  meta('author', page.author)
  if (page.canonical) add('link', { rel: 'canonical', href: page.canonical })
  if (page.og) {
    meta('og:type', 'website')
    meta('og:url', page.canonical)
    meta('og:title', page.share_title)
    meta('og:description', page.share_description)
    meta('og:image', page.image)
  }
  if (page.twitter) {
    meta('twitter:card', page.card)
    meta('twitter:title', page.share_title)
    meta('twitter:description', page.share_description)
    meta('twitter:image', page.image)
  }
  if (!restricted)
    page.schema?.forEach((node) =>
      add('script', { type: 'application/ld+json' }, JSON.stringify(node).replace(/</g, '\\u003c'))
    )
}
