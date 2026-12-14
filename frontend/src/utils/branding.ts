import { sanitizeUrl } from '@/utils/url'

export function updateFavicon(iconUrl: string): void {
  const sanitizedUrl = sanitizeUrl(iconUrl, {
    allowRelative: true,
    allowDataUrl: true
  })
  if (!sanitizedUrl) {
    return
  }

  let link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
  if (!link) {
    link = document.createElement('link')
    link.rel = 'icon'
    document.head.appendChild(link)
  }

  const lower = sanitizedUrl.toLowerCase()
  if (lower.endsWith('.svg') || lower.startsWith('data:image/svg+xml')) {
    link.type = 'image/svg+xml'
  } else if (lower.endsWith('.png') || lower.startsWith('data:image/png')) {
    link.type = 'image/png'
  } else if (lower.endsWith('.webp') || lower.startsWith('data:image/webp')) {
    link.type = 'image/webp'
  } else {
    link.type = 'image/x-icon'
  }
  link.href = sanitizedUrl
}
