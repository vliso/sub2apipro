import { Marked } from 'marked'
import DOMPurify from 'dompurify'

const SAFE_URI_REGEXP =
  /^(?:(?:https?|mailto|tel):|data:image\/(?:png|jpe?g|gif|webp|avif);base64,|#|(?!\/\/)\/)/i

const SAFE_IMG_SRC_REGEXP =
  /^(?:https?:\/\/|data:image\/(?:png|jpe?g|gif|webp|avif);base64,|\/(?![/\\]))/i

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

export function sanitizeSafeHtml(dirty: string): string {
  if (!dirty) return ''

  if (typeof document === 'undefined') {
    // Non-DOM fallback: omit target/rel from ADD_ATTR so DOMPurify strips untrusted link targets.
    return DOMPurify.sanitize(dirty, {
      FORBID_TAGS,
      ALLOWED_URI_REGEXP: SAFE_URI_REGEXP,
      ADD_ATTR: ['referrerpolicy'],
    })
  }

  // Single-pass sanitization into a DocumentFragment avoids a second DOMParser parse + serialize.
  const fragment = DOMPurify.sanitize(dirty, {
    FORBID_TAGS,
    ALLOWED_URI_REGEXP: SAFE_URI_REGEXP,
    ADD_ATTR: ['target', 'rel', 'referrerpolicy'],
    RETURN_DOM_FRAGMENT: true,
  })
  if (!fragment) return ''
  fragment.querySelectorAll('a').forEach((a) => {
    const href = (a.getAttribute('href') || '').trim()
    if (/^https?:\/\//i.test(href)) {
      a.setAttribute('target', '_blank')
      a.setAttribute('rel', 'noopener noreferrer')
    } else {
      a.removeAttribute('target')
      a.removeAttribute('rel')
    }
  })
  fragment.querySelectorAll('img[src]').forEach((img) => {
    const src = (img.getAttribute('src') || '').trim()
    if (!SAFE_IMG_SRC_REGEXP.test(src)) {
      img.removeAttribute('src')
      return
    }
    img.setAttribute('referrerpolicy', 'no-referrer')
  })
  const container = document.createElement('div')
  container.appendChild(fragment)
  return container.innerHTML
}

export function renderSafeMarkdown(md: string, options?: SafeMarkdownOptions): string {
  if (!md) return ''
  const parser = options?.breaks ? breaksMarked : defaultMarked
  const dirty = parser.parse(md) as string
  return sanitizeSafeHtml(dirty)
}
