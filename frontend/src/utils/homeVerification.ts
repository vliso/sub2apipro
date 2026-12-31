// Verification codes belong only to the public home HTML, never the settings JSON.
const marker = 'meta[data-optimization-verification]'

export function createHomeVerification() {
  const head = document.head
  let tags = Array.from(head.querySelectorAll<HTMLMetaElement>(marker))
  let current = false
  let cached = /^\/(?:home\/?|index\.html)?$/i.test(location.pathname)
  let pending: AbortController | undefined

  async function refresh() {
    const request = new AbortController()
    pending = request
    try {
      const response = await fetch('/', {
        cache: 'no-store', redirect: 'error', credentials: 'omit', signal: request.signal
      })
      if (!response.ok || !response.headers.get('content-type')?.startsWith('text/html')) return
      const html = await response.text()
      if (request.signal.aborted) return
      const doc = new DOMParser().parseFromString(html, 'text/html')
      tags = Array.from(doc.head.querySelectorAll<HTMLMetaElement>(marker), (source) => {
        const tag = document.createElement('meta')
        tag.name = source.name
        tag.content = source.content
        tag.setAttribute('data-optimization-verification', '')
        return tag
      })
      cached = true
      if (current) head.append(...tags)
    } catch {
      // A failed refresh can retry on the next visit. Do not block the page.
    } finally {
      if (pending === request) pending = undefined
    }
  }

  function showHome(home: boolean) {
    current = home
    if (!home) tags.forEach((tag) => tag.remove())
    else if (!cached && !pending) void refresh()
    else if (cached) tags.forEach((tag) => { if (!tag.isConnected) head.append(tag) })
  }

  function invalidate() {
    pending?.abort()
    pending = undefined
    tags.forEach((tag) => tag.remove())
    tags = []
    cached = false
    if (current) void refresh()
  }

  return { showHome, invalidate }
}
