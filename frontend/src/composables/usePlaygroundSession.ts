import { reactive, ref } from 'vue'
import { buildGatewayUrl } from '@/api/url'
import { consumeSSE, throwResponseError } from '@/utils/playgroundStream'
import type { ModelVendorId } from '@/components/modelPlaza/catalogUtils'

export type PlaygroundStyle = 'strict' | 'balanced' | 'creative'

export interface GeneratedMedia {
  url: string
  alt?: string
}

export interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  content: string
  images?: GeneratedMedia[]
  model?: string
  vendor?: ModelVendorId
  ttftMs?: number
  latencyMs?: number
  totalTokens?: number
  streaming?: boolean
  error?: boolean
}

export interface PlaygroundChatParams {
  temperature: number
  topP: number
  maxTokens: number
  stream: boolean
}

interface PersistedPlaygroundState {
  version: 1
  lastActivityAt?: number
  selectedKeyId: number | null
  selectedModelName: string
  isCustomModel?: boolean
  systemPrompt: string
  inputText: string
  activeStyle: PlaygroundStyle
  params: PlaygroundChatParams
  showSystemPrompt: boolean
  showParamsDrawer: boolean
  showAdvanced: boolean
  scrollTop: number
  messages: ChatMessage[]
}

const STORAGE_KEY_PREFIX = 'vsve_playground_session:v1:'
const MAX_PERSISTED_MESSAGES = 40
const MAX_INLINE_DATA_URL_CHARS = 256 * 1024 // 256 KB cap per persisted inline image
const MAX_SNAPSHOT_UTF8_BYTES = 2 * 1024 * 1024 // 2 MB UTF-8 budget for sessionStorage
const IDLE_EXPIRY_MS = 24 * 60 * 60 * 1000 // 24 hours idle expiry
const MAX_CLOCK_SKEW_MS = 60 * 1000 // Tolerate up to 60s of NTP clock rewind without wiping active chats
const ACTIVITY_TIMER_THROTTLE_MS = 1000 // Coalesce rapid pointerdown/click/keypress timer resets

let hydratedScope: string | null = null
let activeAbortController: AbortController | null = null
let activeTaskSeq = 0
let msgSeq = 0
let persistTimer: ReturnType<typeof setTimeout> | null = null
let idleExpiryTimer: ReturnType<typeof setTimeout> | null = null
let lastActivityAt: number | null = null
let inactiveExpiryTimer: ReturnType<typeof setTimeout> | null = null
let nextInactiveExpiry = Infinity
let lastPersistedKey: string | null = null
let lastPersistedSnapshot: string | null = null

export interface PlaygroundSessionState {
  selectedKeyId: number | null
  selectedModelName: string
  isCustomModel: boolean
  systemPrompt: string
  inputText: string
  activeStyle: PlaygroundStyle
  params: PlaygroundChatParams
  showSystemPrompt: boolean
  showParamsDrawer: boolean
  showAdvanced: boolean
  scrollTop: number
  messages: ChatMessage[]
  isStreaming: boolean
}

function createDefaultChatParams(): PlaygroundChatParams {
  return {
    temperature: 0.7,
    topP: 1.0,
    maxTokens: 2048,
    stream: true,
  }
}

const state = reactive<PlaygroundSessionState>({
  selectedKeyId: null,
  selectedModelName: '',
  isCustomModel: false,
  systemPrompt: '',
  inputText: '',
  activeStyle: 'balanced',
  params: createDefaultChatParams(),
  showSystemPrompt: false,
  showParamsDrawer: false,
  showAdvanced: true,
  scrollTop: 0,
  messages: [],
  isStreaming: false,
})

const sessionUpdateTick = ref(0)

function nextMessageId(prefix: 'u' | 'a'): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return `${prefix}-${crypto.randomUUID()}`
  }
  return `${prefix}-${Date.now()}-${++msgSeq}`
}

function clampNumber(val: unknown, min: number, max: number, fallback: number): number {
  if (typeof val !== 'number' || !Number.isFinite(val)) return fallback
  return Math.min(max, Math.max(min, val))
}

function getSessionStorage(): Storage | null {
  if (typeof window === 'undefined') return null
  try {
    return window.sessionStorage
  } catch {
    return null
  }
}

function scopeForUserId(userId: number | string | null | undefined): string {
  return userId != null && String(userId).trim() !== '' ? `u_${userId}` : 'anon'
}

function storageKeyForScope(scope: string): string {
  return `${STORAGE_KEY_PREFIX}${scope || 'anon'}`
}

function utf8ByteLength(text: string): number {
  if (typeof TextEncoder !== 'undefined') {
    return new TextEncoder().encode(text).length
  }
  return text.length * 2
}

export function isSafeMediaUrl(url: string): boolean {
  const trimmed = url.trim()
  return (
    /^https?:\/\//i.test(trimmed) ||
    /^blob:/i.test(trimmed) ||
    /^data:image\/(?:png|jpe?g|gif|webp|avif);base64,/i.test(trimmed)
  )
}

function sanitizeMessageForStorage(msg: ChatMessage): ChatMessage {
  const images = (Array.isArray(msg.images) ? msg.images : [])
    .filter((img) => {
      if (typeof img?.url !== 'string' || img.url.startsWith('blob:')) return false
      if (img.url.startsWith('data:') && img.url.length > MAX_INLINE_DATA_URL_CHARS) return false
      return isSafeMediaUrl(img.url)
    })
    .map((img) => ({ url: img.url, alt: typeof img.alt === 'string' ? img.alt : undefined }))

  return {
    id: msg.id,
    role: msg.role,
    content: typeof msg.content === 'string' ? msg.content : '',
    images: images && images.length > 0 ? images : undefined,
    model: typeof msg.model === 'string' ? msg.model : undefined,
    vendor: msg.vendor,
    ttftMs: typeof msg.ttftMs === 'number' && Number.isFinite(msg.ttftMs) ? msg.ttftMs : undefined,
    latencyMs:
      typeof msg.latencyMs === 'number' && Number.isFinite(msg.latencyMs)
        ? msg.latencyMs
        : undefined,
    totalTokens:
      typeof msg.totalTokens === 'number' && Number.isFinite(msg.totalTokens)
        ? msg.totalTokens
        : undefined,
    // On a full page reload, an in-flight stream can no longer be resumed.
    streaming: false,
    error: Boolean(msg.error) || undefined,
  }
}

function clearIdleExpiryTimer() {
  if (idleExpiryTimer !== null) {
    clearTimeout(idleExpiryTimer)
    idleExpiryTimer = null
  }
}

function clearPersistTimer() {
  if (persistTimer !== null) {
    clearTimeout(persistTimer)
    persistTimer = null
  }
}

function clearInactiveExpiryTimer() {
  if (inactiveExpiryTimer !== null) {
    clearTimeout(inactiveExpiryTimer)
    inactiveExpiryTimer = null
  }
  nextInactiveExpiry = Infinity
}

function clearPersistedCache(key?: string) {
  if (!key || lastPersistedKey === key) {
    lastPersistedKey = null
    lastPersistedSnapshot = null
  }
}

function removeStoredScope(scope: string | null) {
  if (!scope) return
  const key = storageKeyForScope(scope)
  clearPersistedCache(key)
  const store = getSessionStorage()
  if (!store) return
  try {
    store.removeItem(key)
  } catch {
    // ignore
  }
}

function isFutureTimestamp(at: number, now: number): boolean {
  return at - now > MAX_CLOCK_SKEW_MS
}

function parseSnapshot(raw: string, now: number): Partial<PersistedPlaygroundState> | null {
  try {
    const parsed = JSON.parse(raw) as Partial<PersistedPlaygroundState>
    if (!parsed || parsed.version !== 1) return null
    const at = parsed.lastActivityAt
    // Only v1 snapshots without a timestamp qualify for one-time migration.
    if (at !== undefined && (!Number.isSafeInteger(at) || isFutureTimestamp(at, now) || now - at >= IDLE_EXPIRY_MS)) {
      return null
    }
    return parsed
  } catch {
    return null
  }
}

// One timer for all inactive Playground snapshots in this tab. Scan only on
// scope changes and at the next deadline, never on every keystroke.
function refreshInactiveExpiry() {
  if (inactiveExpiryTimer !== null) clearTimeout(inactiveExpiryTimer)
  inactiveExpiryTimer = null
  nextInactiveExpiry = Infinity
  const store = getSessionStorage()
  if (!store) return
  const activeKey = hydratedScope ? storageKeyForScope(hydratedScope) : null
  const now = Date.now()
  try {
    for (let i = store.length - 1; i >= 0; i--) {
      const key = store.key(i)
      if (!key?.startsWith(STORAGE_KEY_PREFIX) || key === activeKey) continue
      const scope = key.slice(STORAGE_KEY_PREFIX.length)
      const raw = store.getItem(key)
      if (raw === null) continue
      const parsed = parseSnapshot(raw, now)
      if (!parsed) {
        removeStoredScope(scope)
        continue
      }
      if (parsed.lastActivityAt === undefined) {
        parsed.lastActivityAt = now
        try {
          store.setItem(key, JSON.stringify(parsed))
        } catch {
          // A failed legacy migration must not prevent scheduling other users.
          removeStoredScope(scope)
          continue
        }
      }
      nextInactiveExpiry = Math.min(nextInactiveExpiry, parsed.lastActivityAt + IDLE_EXPIRY_MS)
    }
  } catch {
    // Browser storage may be unavailable. Keep the active in-memory clock independent.
  }
  if (Number.isFinite(nextInactiveExpiry)) {
    inactiveExpiryTimer = setTimeout(refreshInactiveExpiry, Math.max(0, nextInactiveExpiry - Date.now()))
  }
}

function expireIdleContent() {
  clearIdleExpiryTimer()
  clearPersistTimer()
  lastActivityAt = null
  state.messages.splice(0, state.messages.length)
  state.inputText = ''
  state.systemPrompt = ''
  state.scrollTop = 0
  removeStoredScope(hydratedScope)
  sessionUpdateTick.value += 1
}

function isIdleExpired(now = Date.now()): boolean {
  return lastActivityAt !== null && (isFutureTimestamp(lastActivityAt, now) || now - lastActivityAt >= IDLE_EXPIRY_MS)
}

function scheduleIdleExpiryTimer() {
  clearIdleExpiryTimer()
  if (lastActivityAt === null || state.isStreaming) return
  const remaining = Math.max(0, lastActivityAt + IDLE_EXPIRY_MS - Date.now())
  idleExpiryTimer = setTimeout(() => {
    idleExpiryTimer = null
    checkPlaygroundIdleExpiry()
  }, remaining)
}

export function checkPlaygroundIdleExpiry(): boolean {
  if (Date.now() >= nextInactiveExpiry) refreshInactiveExpiry()
  if (state.isStreaming) return false
  if (isIdleExpired()) {
    expireIdleContent()
    return true
  }
  scheduleIdleExpiryTimer()
  return false
}

export function recordPlaygroundActivity() {
  const now = Date.now()
  if (isIdleExpired(now) && !state.isStreaming) {
    expireIdleContent()
  }
  const timerStillFresh =
    lastActivityAt !== null &&
    idleExpiryTimer !== null &&
    now >= lastActivityAt &&
    now - lastActivityAt < ACTIVITY_TIMER_THROTTLE_MS
  if (!timerStillFresh) {
    lastActivityAt = now
    scheduleIdleExpiryTimer()
  }
  schedulePersistPlaygroundSession()
}

function buildBoundedSerializedPayload(): { serialized: string; bytes: number } {
  const sanitizedMessages = state.messages
    .slice(-MAX_PERSISTED_MESSAGES)
    .map(sanitizeMessageForStorage)

  const encodeFrom = (start: number): { serialized: string; bytes: number } => {
    const payload: PersistedPlaygroundState = {
      version: 1,
      lastActivityAt: lastActivityAt ?? Date.now(),
      selectedKeyId: state.selectedKeyId,
      selectedModelName: state.selectedModelName,
      isCustomModel: state.isCustomModel || undefined,
      systemPrompt: state.systemPrompt,
      inputText: state.inputText,
      activeStyle: state.activeStyle,
      params: { ...state.params },
      showSystemPrompt: state.showSystemPrompt,
      showParamsDrawer: state.showParamsDrawer,
      showAdvanced: state.showAdvanced,
      scrollTop: state.scrollTop,
      messages: sanitizedMessages.slice(start),
    }
    const serialized = JSON.stringify(payload)
    return { serialized, bytes: utf8ByteLength(serialized) }
  }

  const full = encodeFrom(0)
  if (full.bytes <= MAX_SNAPSHOT_UTF8_BYTES || sanitizedMessages.length === 0) {
    return full
  }

  let lo = 1
  let hi = sanitizedMessages.length
  let best = encodeFrom(sanitizedMessages.length)
  while (lo <= hi) {
    const mid = (lo + hi) >> 1
    const candidate = encodeFrom(mid)
    if (candidate.bytes <= MAX_SNAPSHOT_UTF8_BYTES) {
      best = candidate
      hi = mid - 1
    } else {
      lo = mid + 1
    }
  }
  return best
}

export function persistPlaygroundSessionNow() {
  clearPersistTimer()
  const store = getSessionStorage()
  if (!store || !hydratedScope) return
  if (!state.isStreaming && isIdleExpired()) {
    expireIdleContent()
    return
  }
  // Do not let passive reactive watchers resurrect a snapshot after idle expiry
  if (!state.isStreaming && lastActivityAt === null) {
    return
  }
  const key = storageKeyForScope(hydratedScope)
  try {
    const { serialized, bytes } = buildBoundedSerializedPayload()
    if (bytes > MAX_SNAPSHOT_UTF8_BYTES) {
      clearPersistedCache(key)
      store.removeItem(key)
      return
    }
    if (lastPersistedKey === key && lastPersistedSnapshot === serialized) {
      return
    }
    store.setItem(key, serialized)
    lastPersistedKey = key
    lastPersistedSnapshot = serialized
  } catch {
    // QuotaExceededError or private mode: remove stale snapshot so old drafts do not resurrect
    clearPersistedCache(key)
    try {
      store.removeItem(key)
    } catch {
      // ignore
    }
  }
}

export function schedulePersistPlaygroundSession() {
  if (persistTimer !== null) return
  persistTimer = setTimeout(() => {
    persistTimer = null
    persistPlaygroundSessionNow()
  }, 250)
}

export function stopPlaygroundGeneration() {
  activeTaskSeq += 1
  if (activeAbortController) {
    activeAbortController.abort()
    activeAbortController = null
  }
  state.isStreaming = false
  for (const msg of state.messages) {
    if (msg.streaming) {
      msg.streaming = false
    }
  }
  if (lastActivityAt !== null) {
    scheduleIdleExpiryTimer()
  }
  persistPlaygroundSessionNow()
}

export function clearPlaygroundConversation() {
  stopPlaygroundGeneration()
  state.messages.splice(0, state.messages.length)
  state.scrollTop = 0
  sessionUpdateTick.value += 1
  persistPlaygroundSessionNow()
}

export function resetPlaygroundSession(options?: {
  clearStorage?: boolean
  userId?: number | string | null
}) {
  clearIdleExpiryTimer()
  clearPersistTimer()
  clearPersistedCache()
  if (options?.clearStorage !== false) {
    clearInactiveExpiryTimer()
  }
  activeTaskSeq += 1
  if (activeAbortController) {
    activeAbortController.abort()
    activeAbortController = null
  }
  const prevScope = hydratedScope
  state.selectedKeyId = null
  state.selectedModelName = ''
  state.isCustomModel = false
  state.systemPrompt = ''
  state.inputText = ''
  state.activeStyle = 'balanced'
  Object.assign(state.params, createDefaultChatParams())
  state.showSystemPrompt = false
  state.showParamsDrawer = false
  state.showAdvanced = true
  state.scrollTop = 0
  state.messages.splice(0, state.messages.length)
  state.isStreaming = false
  lastActivityAt = null
  hydratedScope = null

  if (options?.clearStorage !== false) {
    if (options?.userId !== undefined && options.userId !== null && String(options.userId).trim() !== '') {
      removeStoredScope(scopeForUserId(options.userId))
    }
    removeStoredScope(prevScope)
  }
}

export function hydratePlaygroundSessionForUser(userId: number | string | null | undefined) {
  const nextScope = scopeForUserId(userId)

  // Switching to a different user: abort active tasks & clear previous user's in-memory session
  if (hydratedScope !== null && hydratedScope !== nextScope) {
    // Flush under the old scope before reset cancels its pending write.
    if (persistTimer !== null) persistPlaygroundSessionNow()
    resetPlaygroundSession({ clearStorage: false })
  }

  if (hydratedScope === nextScope) {
    checkPlaygroundIdleExpiry()
    return
  }
  hydratedScope = nextScope
  refreshInactiveExpiry()

  const store = getSessionStorage()
  let raw: string | null = null
  try {
    raw = store?.getItem(storageKeyForScope(nextScope)) ?? null
  } catch {
    // Private browsing can disable storage while the session is still usable.
  }
  const now = Date.now()
  if (raw === null) {
    lastActivityAt = now
    scheduleIdleExpiryTimer()
    return
  }
  const parsed = parseSnapshot(raw, now)
  if (!parsed) {
    expireIdleContent()
    return
  }
  lastActivityAt = parsed.lastActivityAt ?? now
  try {
    if (typeof parsed.selectedKeyId === 'number' && Number.isSafeInteger(parsed.selectedKeyId)) {
      state.selectedKeyId = parsed.selectedKeyId
    }
    if (typeof parsed.selectedModelName === 'string') {
      state.selectedModelName = parsed.selectedModelName
    }
    state.isCustomModel = Boolean(parsed.isCustomModel)
    if (typeof parsed.systemPrompt === 'string') state.systemPrompt = parsed.systemPrompt
    if (typeof parsed.inputText === 'string') state.inputText = parsed.inputText
    if (parsed.activeStyle === 'strict' || parsed.activeStyle === 'balanced' || parsed.activeStyle === 'creative') {
      state.activeStyle = parsed.activeStyle
    }
    if (parsed.params && typeof parsed.params === 'object') {
      state.params.temperature = clampNumber(parsed.params.temperature, 0, 2, 0.7)
      state.params.topP = clampNumber(parsed.params.topP, 0, 1, 1.0)
      state.params.maxTokens = Math.round(clampNumber(parsed.params.maxTokens, 128, 8192, 2048))
      if (typeof parsed.params.stream === 'boolean') state.params.stream = parsed.params.stream
    }
    if (typeof parsed.showSystemPrompt === 'boolean') state.showSystemPrompt = parsed.showSystemPrompt
    if (typeof parsed.showParamsDrawer === 'boolean') state.showParamsDrawer = parsed.showParamsDrawer
    if (typeof parsed.showAdvanced === 'boolean') state.showAdvanced = parsed.showAdvanced
    state.scrollTop = clampNumber(parsed.scrollTop, 0, 1_000_000, 0)
    if (Array.isArray(parsed.messages)) {
      state.messages.splice(
        0,
        state.messages.length,
        ...parsed.messages
          .filter((m): m is ChatMessage => Boolean(m && typeof m.id === 'string' && (m.role === 'user' || m.role === 'assistant')))
          .slice(-MAX_PERSISTED_MESSAGES)
          .map((m) => reactive(sanitizeMessageForStorage(m)))
      )
    }

    scheduleIdleExpiryTimer()
    if (parsed.lastActivityAt === undefined) persistPlaygroundSessionNow()
  } catch {
    // Do not leave partially restored content without an expiry timer.
    expireIdleContent()
  }
}

function appendUniqueImage(msg: ChatMessage, rawUrl: string, alt?: string) {
  const trimmed = rawUrl.trim()
  if (!trimmed || !isSafeMediaUrl(trimmed)) return
  if (!msg.images) msg.images = []
  if (!msg.images.some((item) => item.url === trimmed)) {
    msg.images.push({ url: trimmed, alt })
  }
}

function extractMultimodalContent(content: unknown, msg: ChatMessage): string {
  if (typeof content === 'string') return content
  if (!Array.isArray(content)) return ''

  let textOut = ''
  for (const part of content) {
    if (!part || typeof part !== 'object') continue
    const item = part as Record<string, unknown>

    if (typeof item.text === 'string') {
      textOut += item.text
    }

    const imageUrlField = item.image_url
    if (typeof imageUrlField === 'string') {
      appendUniqueImage(msg, imageUrlField)
    } else if (imageUrlField && typeof imageUrlField === 'object') {
      const urlVal = (imageUrlField as Record<string, unknown>).url
      if (typeof urlVal === 'string') appendUniqueImage(msg, urlVal)
    }

    const inlineData = (item.inline_data ?? item.inlineData) as Record<string, unknown> | undefined
    if (inlineData && typeof inlineData.data === 'string') {
      const mime =
        typeof inlineData.mime_type === 'string'
          ? inlineData.mime_type
          : typeof inlineData.mimeType === 'string'
            ? inlineData.mimeType
            : 'image/png'
      appendUniqueImage(msg, `data:${mime};base64,${inlineData.data}`)
    }

    const source = item.source as Record<string, unknown> | undefined
    if (source && typeof source.data === 'string') {
      const mime = typeof source.media_type === 'string' ? source.media_type : 'image/png'
      appendUniqueImage(msg, `data:${mime};base64,${source.data}`)
    }

    if (typeof item.b64_json === 'string') {
      appendUniqueImage(msg, `data:image/png;base64,${item.b64_json}`)
    }
    if (typeof item.url === 'string' && (item.type === 'image' || item.type === 'image_url')) {
      appendUniqueImage(msg, item.url)
    }
  }
  return textOut
}

function extractImagesArray(imagesField: unknown, msg: ChatMessage) {
  if (!Array.isArray(imagesField)) return
  for (const entry of imagesField) {
    if (typeof entry === 'string') {
      appendUniqueImage(msg, entry)
    } else if (entry && typeof entry === 'object') {
      const rec = entry as Record<string, unknown>
      if (typeof rec.url === 'string') {
        appendUniqueImage(msg, rec.url)
      } else if (typeof rec.b64_json === 'string') {
        appendUniqueImage(msg, `data:image/png;base64,${rec.b64_json}`)
      } else if (rec.image_url && typeof rec.image_url === 'object') {
        const nested = (rec.image_url as Record<string, unknown>).url
        if (typeof nested === 'string') appendUniqueImage(msg, nested)
      }
    }
  }
}

async function parseErrorMessage(res: Response): Promise<string> {
  const errText = await res.text().catch(() => '')
  let message = `HTTP ${res.status}`
  try {
    const parsed = JSON.parse(errText)
    message = parsed?.error?.message || parsed?.message || message
  } catch {
    if (errText) message = errText.slice(0, 240)
  }
  return message
}

export interface SendChatOptions {
  apiKey: string
  model: string
  vendor: ModelVendorId
  prompt: string
  requestFailedLabel: string
  skipAppendUserMessage?: boolean
}

export async function runPlaygroundChat(options: SendChatOptions): Promise<void> {
  if (state.isStreaming) return

  const prompt = options.prompt.trim()
  if (!prompt || !options.apiKey || !options.model) return

  // A suspended tab may submit before its timer or visibility handler runs.
  // A fresh prompt can proceed without history, a retry requires the old turn.
  if (checkPlaygroundIdleExpiry() && options.skipAppendUserMessage) return
  lastActivityAt = Date.now()
  clearIdleExpiryTimer()

  if (!options.skipAppendUserMessage) {
    state.messages.push(
      reactive<ChatMessage>({
        id: nextMessageId('u'),
        role: 'user',
        content: prompt,
      })
    )
  }

  const assistantMsg = reactive<ChatMessage>({
    id: nextMessageId('a'),
    role: 'assistant',
    content: '',
    model: options.model,
    vendor: options.vendor,
    streaming: true,
  })
  state.messages.push(assistantMsg)
  sessionUpdateTick.value += 1
  schedulePersistPlaygroundSession()

  const requestMessages: Array<{ role: string; content: string }> = []
  if (state.systemPrompt.trim()) {
    requestMessages.push({ role: 'system', content: state.systemPrompt.trim() })
  }
  for (const m of state.messages.slice(0, -1)) {
    if (!m.error && m.content) {
      requestMessages.push({ role: m.role, content: m.content })
    }
  }

  const startedAt = performance.now()
  let firstChunkCaptured = false
  state.isStreaming = true
  const stream = state.params.stream
  const controller = new AbortController()
  const taskSeq = ++activeTaskSeq
  activeAbortController = controller
  const isCurrentTask = () => taskSeq === activeTaskSeq && !controller.signal.aborted

  try {
    const res = await fetch(buildGatewayUrl('/v1/chat/completions'), {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${options.apiKey}`,
      },
      body: JSON.stringify({
        model: options.model,
        messages: requestMessages,
        temperature: state.params.temperature,
        top_p: state.params.topP,
        max_tokens: state.params.maxTokens,
        stream,
      }),
      signal: controller.signal,
    })

    if (!isCurrentTask()) return
    if (!res.ok) {
      const message = await parseErrorMessage(res)
      if (!isCurrentTask()) return
      assistantMsg.content = `${options.requestFailedLabel}: ${message}`
      assistantMsg.error = true
      return
    }

    const mime = res.headers?.get('content-type')?.split(';')[0].trim().toLowerCase()
    const isSSE = mime === 'text/event-stream' || (stream && mime !== 'application/json')
    if (isSSE && res.body) {
      let pendingText = ''
      let flushQueued = false
      const flushPending = () => {
        flushQueued = false
        if (!pendingText || !isCurrentTask()) {
          pendingText = ''
          return
        }
        assistantMsg.content += pendingText
        pendingText = ''
        sessionUpdateTick.value += 1
      }
      try {
        await consumeSSE(res.body, (chunk) => {
          if (!isCurrentTask()) return
          const deltaObj = chunk?.choices?.[0]?.delta
          const textDelta = extractMultimodalContent(deltaObj?.content, assistantMsg)
          if (textDelta) {
            if (!firstChunkCaptured) {
              firstChunkCaptured = true
              assistantMsg.ttftMs = Math.round(performance.now() - startedAt)
            }
            pendingText += textDelta
            if (!flushQueued) {
              flushQueued = true
              queueMicrotask(flushPending)
            }
          }
          if (deltaObj?.images) {
            extractImagesArray(deltaObj.images, assistantMsg)
            sessionUpdateTick.value += 1
          }
          if (chunk?.usage?.total_tokens != null) assistantMsg.totalTokens = chunk.usage.total_tokens
        })
      } finally {
        flushPending()
      }
    } else {
      const json = await res.json()
      if (!isCurrentTask()) return
      throwResponseError(json)
      const msgObj = json?.choices?.[0]?.message
      const extractedText = extractMultimodalContent(msgObj?.content ?? json?.content, assistantMsg)
      if (msgObj?.images) {
        extractImagesArray(msgObj.images, assistantMsg)
      }
      if (Array.isArray(json?.data)) {
        extractImagesArray(json.data, assistantMsg)
      }
      assistantMsg.content =
        extractedText ||
        (assistantMsg.images && assistantMsg.images.length > 0 ? '' : JSON.stringify(json, null, 2))
      if (json?.usage?.total_tokens != null) {
        assistantMsg.totalTokens = json.usage.total_tokens
      }
    }
  } catch (err: unknown) {
    if (isCurrentTask() && (err as { name?: string })?.name !== 'AbortError') {
      assistantMsg.content = `${options.requestFailedLabel}: ${(err as Error)?.message || 'Network error'}`
      assistantMsg.error = true
    }
  } finally {
    if (isCurrentTask()) {
      assistantMsg.streaming = false
      assistantMsg.latencyMs = Math.round(performance.now() - startedAt)
      state.isStreaming = false
      activeAbortController = null
      sessionUpdateTick.value += 1
      if (hydratedScope !== null) {
        lastActivityAt = Date.now()
        scheduleIdleExpiryTimer()
        persistPlaygroundSessionNow()
      }
    }
  }
}

export function usePlaygroundSession() {
  return {
    state,
    sessionUpdateTick,
    activeUserScope: () => hydratedScope ?? '',
    hydrateForUser: hydratePlaygroundSessionForUser,
    persistNow: persistPlaygroundSessionNow,
    schedulePersist: schedulePersistPlaygroundSession,
    recordActivity: recordPlaygroundActivity,
    checkIdleExpiry: checkPlaygroundIdleExpiry,
    stopGeneration: stopPlaygroundGeneration,
    clearConversation: clearPlaygroundConversation,
    resetSession: resetPlaygroundSession,
    runChat: runPlaygroundChat,
  }
}
