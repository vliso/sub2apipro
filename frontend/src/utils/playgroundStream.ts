// Limit one SSE event, including image payloads, to 8 MiB of decoded text.
const MAX_EVENT_CHARS = 8 * 1024 * 1024

type CompletionChunk = {
  error?: { message?: string; type?: string } | string
  choices?: Array<{ delta?: { content?: unknown; images?: unknown } }>
  usage?: { total_tokens?: number }
}

function streamError(value: unknown): Error {
  const message = typeof value === 'string' ? value.trim().slice(0, 240) : ''
  return new Error(message || 'Stream error')
}

export function throwResponseError(chunk: CompletionChunk): void {
  if (chunk?.error) {
    const error = chunk.error
    throw streamError(typeof error === 'string' ? error : error.message || error.type || 'Request failed')
  }
}

export async function consumeSSE(body: ReadableStream<Uint8Array>, onChunk: (chunk: CompletionChunk) => void): Promise<void> {
  const reader = body.getReader()
  const decoder = new TextDecoder()
  let fragments: string[] = []
  let lineSize = 0
  let previousCR = false
  let data: string[] = []
  let eventName = ''
  let eventSize = 0
  let finished = false
  const dispatch = () => {
    const payload = data.join('\n')
    const currentEvent = eventName
    data = []
    eventName = ''
    eventSize = 0
    if (currentEvent === 'error' && !payload.trim()) throw streamError('')
    if (!payload) return
    if (currentEvent !== 'error' && payload.trim() === '[DONE]') { finished = true; return }
    let chunk: CompletionChunk
    try {
      chunk = JSON.parse(payload)
    } catch {
      if (currentEvent === 'error') {
        throw streamError(payload)
      }
      return // Ignore non-JSON keepalives.
    }
    throwResponseError(chunk)
    if (currentEvent === 'error') {
      const raw: unknown = chunk
      throw streamError(raw && typeof raw === 'object' && 'message' in raw ? raw.message : raw)
    }
    onChunk(chunk)
  }
  const line = (value: string) => {
    if (!value) { dispatch(); return }
    eventSize += value.length
    if (eventSize > MAX_EVENT_CHARS) throw new Error('SSE event is too large')
    if (value.startsWith('event:')) eventName = value.slice(6).trim().toLowerCase()
    else if (value.startsWith('data:')) data.push(value.slice(5).replace(/^ /, ''))
  }
  try {
    while (!finished) {
      const { done, value } = await reader.read()
      const text = done ? decoder.decode() : decoder.decode(value, { stream: true })
      // Scan each decoded block once, even for large images delivered in tiny chunks.
      let start = 0
      for (let i = 0; i < text.length; i++) {
        const char = text[i]
        const skipLF = previousCR && char === '\n'
        previousCR = char === '\r'
        if (skipLF) { start = i + 1; continue }
        if (char !== '\n' && char !== '\r') continue
        if (eventSize + lineSize + i - start > MAX_EVENT_CHARS) throw new Error('SSE event is too large')
        fragments.push(text.slice(start, i))
        line(fragments.join(''))
        fragments = []
        lineSize = 0
        start = i + 1
        if (finished) break
      }
      if (finished) break
      if (start < text.length) {
        lineSize += text.length - start
        if (lineSize + eventSize > MAX_EVENT_CHARS) throw new Error('SSE event is too large')
        fragments.push(text.slice(start))
      }
      if (done) {
        if (lineSize) line(fragments.join(''))
        dispatch()
        break
      }
    }
  } finally {
    try { await reader.cancel() } finally { reader.releaseLock() }
  }
}
