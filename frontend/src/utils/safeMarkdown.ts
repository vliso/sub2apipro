import { Marked } from 'marked'
import DOMPurify from 'dompurify'

const SAFE_URI_REGEXP =
  /^(?:(?:https?|mailto|tel):|data:image\/(?:png|jpe?g|gif|webp|avif);base64,|#|(?!\/\/)\/)/i

const FORBID_TAGS = [
  'style',
  'form',
  'input',
  'textarea',
  'select',
  'button',
  'iframe',
  'object',
  'embed',
]

const defaultMarked = new Marked({ gfm: true })
const breaksMarked = new Marked({ gfm: true, breaks: true })

export interface SafeMarkdownOptions {
  breaks?: boolean
}

export function renderSafeMarkdown(md: string, options?: SafeMarkdownOptions): string {
  if (!md) return ''
  const parser = options?.breaks ? breaksMarked : defaultMarked
  const dirty = parser.parse(md) as string
  const clean = DOMPurify.sanitize(dirty, {
    FORBID_TAGS,
    ALLOWED_URI_REGEXP: SAFE_URI_REGEXP,
    ADD_ATTR: ['target', 'rel', 'referrerpolicy'],
  })
  if (typeof DOMParser === 'undefined') return clean
  const doc = new DOMParser().parseFromString(clean, 'text/html')
  doc.querySelectorAll('a[href]').forEach((a) => {
    const href = (a.getAttribute('href') || '').trim()
    if (/^https?:\/\//i.test(href)) {
      a.setAttribute('target', '_blank')
      a.setAttribute('rel', 'noopener noreferrer')
    }
  })
  doc.querySelectorAll('img[src]').forEach((img) => {
    img.setAttribute('referrerpolicy', 'no-referrer')
  })
  return doc.body.innerHTML
}
