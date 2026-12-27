import { reactive, ref } from 'vue'
import { consumeSSE, throwResponseError } from '@/utils/playgroundStream'
import type { ModelVendorId } from '@/components/modelPlaza/catalogUtils'

export type PlaygroundMode = 'chat' | 'video'
export type PlaygroundStyle = 'strict' | 'balanced' | 'creative'
export type VideoProtocol = 'auto' | 'grok' | 'seedance'
export type VideoAspectRatio = '16:9' | '9:16' | '1:1'
export type VideoResolution = '480p' | '720p' | '1080p'

export interface GeneratedMedia {
  url: string
  alt?: string
}

export interface GeneratedVideo {
  url: string
  mimeType?: string
  requestId?: string
  protocol?: 'grok' | 'seedance'
  duration?: number
  resolution?: string
  aspectRatio?: string
  isBlobUrl?: boolean
}

export interface VideoTaskProgress {
  requestId?: string
  protocol: 'grok' | 'seedance'
  status: string
  progress?: number | null
  startedAt: number
}

export interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  mode?: PlaygroundMode
  content: string
  images?: GeneratedMedia[]
  videos?: GeneratedVideo[]
  videoTask?: VideoTaskProgress | null
  referenceImagePreview?: string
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

export interface PlaygroundVideoParams {
  protocol: VideoProtocol
  duration: number
  aspectRatio: VideoAspectRatio
  resolution: VideoResolution
  generateAudio: boolean
}

interface PersistedPlaygroundState {
  version: 1
  mode: PlaygroundMode
  selectedKeyId: number | null
  selectedModelName: string
  systemPrompt: string
  inputText: string
  activeStyle: PlaygroundStyle
  params: PlaygroundChatParams
  videoParams: PlaygroundVideoParams
  showSystemPrompt: boolean
  showParamsDrawer: boolean
  showAdvanced: boolean
  scrollTop: number
  messages: ChatMessage[]
}

const STORAGE_KEY_PREFIX = 'vsve_playground_session:v1:'
const MAX_PERSISTED_MESSAGES = 40
const MAX_INLINE_DATA_URL_CHARS = 256 * 1024 // 256 KB cap per persisted inline image
const VIDEO_POLL_INTERVAL_MS = 3000
const VIDEO_POLL_MAX_MS = 180_000

const trackedBlobUrls = new Set<string>()
let activeUserScope = ''
let hydratedScope: string | null = null
let activeAbortController: AbortController | null = null
let activeTaskSeq = 0
let persistTimer: ReturnType<typeof setTimeout> | null = null

export interface PlaygroundSessionState {
  mode: PlaygroundMode
  selectedKeyId: number | null
  selectedModelName: string
  systemPrompt: string
  inputText: string
  activeStyle: PlaygroundStyle
  params: PlaygroundChatParams
  videoParams: PlaygroundVideoParams
  showSystemPrompt: boolean
  showParamsDrawer: boolean
  showAdvanced: boolean
  scrollTop: number
  messages: ChatMessage[]
  isStreaming: boolean
  referenceImageDataUrl: string
  referenceImageName: string
}

function createDefaultChatParams(): PlaygroundChatParams {
  return {
    temperature: 0.7,
    topP: 1.0,
    maxTokens: 2048,
    stream: true,
  }
}

function createDefaultVideoParams(): PlaygroundVideoParams {
  return {
    protocol: 'auto',
    duration: 6,
    aspectRatio: '16:9',
    resolution: '720p',
    generateAudio: true,
  }
}

const state = reactive<PlaygroundSessionState>({
  mode: 'chat',
  selectedKeyId: null,
  selectedModelName: '',
  systemPrompt: '',
  inputText: '',
  activeStyle: 'balanced',
  params: createDefaultChatParams(),
  videoParams: createDefaultVideoParams(),
  showSystemPrompt: false,
  showParamsDrawer: false,
  showAdvanced: true,
  scrollTop: 0,
  messages: [],
  isStreaming: false,
  referenceImageDataUrl: '',
  referenceImageName: '',
})

const sessionUpdateTick = ref(0)

function getSessionStorage(): Storage | null {
  if (typeof window === 'undefined') return null
  try {
    return window.sessionStorage
  } catch {
    return null
  }
}

function storageKeyForScope(scope: string): string {
  return `${STORAGE_KEY_PREFIX}${scope || 'anon'}`
}

export function isVideoModelName(modelName: string): boolean {
  const lower = modelName.trim().toLowerCase()
  if (!lower) return false
  return (
    lower.includes('video') ||
    lower.includes('seedance') ||
    lower.includes('sora') ||
    lower.includes('veo') ||
    lower.includes('kling')
  )
}

export function resolveVideoProtocol(modelName: string, preference: VideoProtocol): 'grok' | 'seedance' {
  if (preference === 'grok' || preference === 'seedance') return preference
  const lower = modelName.trim().toLowerCase()
  if (lower.includes('seedance') || lower.includes('doubao') || lower.startsWith('ep-')) {
    return 'seedance'
  }
  return 'grok'
}

export function isSafeMediaUrl(url: string): boolean {
  const trimmed = url.trim()
  return (
    /^https?:\/\//i.test(trimmed) ||
    /^blob:/i.test(trimmed) ||
    /^data:image\/(?:png|jpe?g|gif|webp|avif);base64,/i.test(trimmed)
  )
}

export function isSafeVideoUrl(url: string): boolean {
  const trimmed = url.trim()
  return (
    /^https?:\/\//i.test(trimmed) ||
    /^blob:/i.test(trimmed) ||
    /^data:video\/(?:mp4|webm|quicktime|ogg);base64,/i.test(trimmed)
  )
}

function revokeTrackedBlobs() {
  for (const url of trackedBlobUrls) {
    try {
      URL.revokeObjectURL(url)
    } catch {
      // ignore
    }
  }
  trackedBlobUrls.clear()
}

function sanitizeMessageForStorage(msg: ChatMessage): ChatMessage {
  const images = msg.images
    ?.filter((img) => {
      if (!img?.url || img.url.startsWith('blob:')) return false
      if (img.url.startsWith('data:') && img.url.length > MAX_INLINE_DATA_URL_CHARS) return false
      return isSafeMediaUrl(img.url)
    })
    .map((img) => ({ url: img.url, alt: img.alt }))

  const videos = msg.videos
    ?.filter((vid) => {
      if (!vid?.url || vid.url.startsWith('blob:') || vid.isBlobUrl) return false
      if (vid.url.startsWith('data:')) return false
      return isSafeVideoUrl(vid.url)
    })
    .map((vid) => ({
      url: vid.url,
      mimeType: vid.mimeType,
      requestId: vid.requestId,
      protocol: vid.protocol,
      duration: vid.duration,
      resolution: vid.resolution,
      aspectRatio: vid.aspectRatio,
    }))

  return {
    id: msg.id,
    role: msg.role,
    mode: msg.mode,
    content: msg.content,
    images: images && images.length > 0 ? images : undefined,
    videos: videos && videos.length > 0 ? videos : undefined,
    videoTask: msg.streaming ? null : msg.videoTask ?? null,
    model: msg.model,
    vendor: msg.vendor,
    ttftMs: msg.ttftMs,
    latencyMs: msg.latencyMs,
    totalTokens: msg.totalTokens,
    // On a full page reload, an in-flight stream can no longer be resumed.
    streaming: false,
    error: msg.error,
  }
}

export function persistPlaygroundSessionNow() {
  if (persistTimer !== null) {
    clearTimeout(persistTimer)
    persistTimer = null
  }
  const store = getSessionStorage()
  if (!store || !hydratedScope) return
  try {
    const payload: PersistedPlaygroundState = {
      version: 1,
      mode: state.mode,
      selectedKeyId: state.selectedKeyId,
      selectedModelName: state.selectedModelName,
      systemPrompt: state.systemPrompt,
      inputText: state.inputText,
      activeStyle: state.activeStyle,
      params: { ...state.params },
      videoParams: { ...state.videoParams },
      showSystemPrompt: state.showSystemPrompt,
      showParamsDrawer: state.showParamsDrawer,
      showAdvanced: state.showAdvanced,
      scrollTop: state.scrollTop,
      messages: state.messages.slice(-MAX_PERSISTED_MESSAGES).map(sanitizeMessageForStorage),
    }
    store.setItem(storageKeyForScope(hydratedScope), JSON.stringify(payload))
  } catch {
    // QuotaExceededError or private mode: degrade gracefully without breaking in-memory state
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
      if (msg.videoTask) {
        msg.videoTask = { ...msg.videoTask, status: 'cancelled' }
      }
    }
  }
  persistPlaygroundSessionNow()
}

export function clearPlaygroundConversation() {
  stopPlaygroundGeneration()
  revokeTrackedBlobs()
  state.messages.splice(0, state.messages.length)
  state.scrollTop = 0
  sessionUpdateTick.value += 1
  persistPlaygroundSessionNow()
}

export function clearReferenceImage() {
  state.referenceImageDataUrl = ''
  state.referenceImageName = ''
}

export function resetPlaygroundSession(options?: { clearStorage?: boolean }) {
  stopPlaygroundGeneration()
  revokeTrackedBlobs()
  const prevScope = hydratedScope
  state.mode = 'chat'
  state.selectedKeyId = null
  state.selectedModelName = ''
  state.systemPrompt = ''
  state.inputText = ''
  state.activeStyle = 'balanced'
  Object.assign(state.params, createDefaultChatParams())
  Object.assign(state.videoParams, createDefaultVideoParams())
  state.showSystemPrompt = false
  state.showParamsDrawer = false
  state.showAdvanced = true
  state.scrollTop = 0
  state.messages.splice(0, state.messages.length)
  state.isStreaming = false
  state.referenceImageDataUrl = ''
  state.referenceImageName = ''
  activeUserScope = ''
  hydratedScope = null
  if (options?.clearStorage !== false) {
    const store = getSessionStorage()
    if (store && prevScope) {
      try {
        store.removeItem(storageKeyForScope(prevScope))
      } catch {
        // ignore
      }
    }
  }
}

export function hydratePlaygroundSessionForUser(userId: number | string | null | undefined) {
  const nextScope = userId != null && String(userId).trim() !== '' ? `u_${userId}` : 'anon'

  // Switching to a different user: abort active tasks & clear previous user's in-memory session
  if (hydratedScope !== null && hydratedScope !== nextScope) {
    resetPlaygroundSession({ clearStorage: false })
  }

  activeUserScope = nextScope
  if (hydratedScope === nextScope) {
    return
  }
  hydratedScope = nextScope

  const store = getSessionStorage()
  if (!store) return
  try {
    const raw = store.getItem(storageKeyForScope(nextScope))
    if (!raw) return
    const parsed = JSON.parse(raw) as Partial<PersistedPlaygroundState>
    if (!parsed || parsed.version !== 1) return

    if (parsed.mode === 'chat' || parsed.mode === 'video') state.mode = parsed.mode
    if (typeof parsed.selectedKeyId === 'number' && Number.isSafeInteger(parsed.selectedKeyId)) {
      state.selectedKeyId = parsed.selectedKeyId
    }
    if (typeof parsed.selectedModelName === 'string') {
      state.selectedModelName = parsed.selectedModelName
    }
    if (typeof parsed.systemPrompt === 'string') state.systemPrompt = parsed.systemPrompt
    if (typeof parsed.inputText === 'string') state.inputText = parsed.inputText
    if (parsed.activeStyle === 'strict' || parsed.activeStyle === 'balanced' || parsed.activeStyle === 'creative') {
      state.activeStyle = parsed.activeStyle
    }
    if (parsed.params && typeof parsed.params === 'object') {
      if (typeof parsed.params.temperature === 'number') state.params.temperature = parsed.params.temperature
      if (typeof parsed.params.topP === 'number') state.params.topP = parsed.params.topP
      if (typeof parsed.params.maxTokens === 'number') state.params.maxTokens = parsed.params.maxTokens
      if (typeof parsed.params.stream === 'boolean') state.params.stream = parsed.params.stream
    }
    if (parsed.videoParams && typeof parsed.videoParams === 'object') {
      if (parsed.videoParams.protocol === 'auto' || parsed.videoParams.protocol === 'grok' || parsed.videoParams.protocol === 'seedance') {
        state.videoParams.protocol = parsed.videoParams.protocol
      }
      if (typeof parsed.videoParams.duration === 'number') state.videoParams.duration = parsed.videoParams.duration
      if (parsed.videoParams.aspectRatio === '16:9' || parsed.videoParams.aspectRatio === '9:16' || parsed.videoParams.aspectRatio === '1:1') {
        state.videoParams.aspectRatio = parsed.videoParams.aspectRatio
      }
      if (parsed.videoParams.resolution === '480p' || parsed.videoParams.resolution === '720p' || parsed.videoParams.resolution === '1080p') {
        state.videoParams.resolution = parsed.videoParams.resolution
      }
      if (typeof parsed.videoParams.generateAudio === 'boolean') {
        state.videoParams.generateAudio = parsed.videoParams.generateAudio
      }
    }
    if (typeof parsed.showSystemPrompt === 'boolean') state.showSystemPrompt = parsed.showSystemPrompt
    if (typeof parsed.showParamsDrawer === 'boolean') state.showParamsDrawer = parsed.showParamsDrawer
    if (typeof parsed.showAdvanced === 'boolean') state.showAdvanced = parsed.showAdvanced
    if (typeof parsed.scrollTop === 'number' && parsed.scrollTop >= 0) state.scrollTop = parsed.scrollTop
    if (Array.isArray(parsed.messages)) {
      state.messages.splice(
        0,
        state.messages.length,
        ...parsed.messages
          .filter((m): m is ChatMessage => Boolean(m && typeof m.id === 'string' && (m.role === 'user' || m.role === 'assistant')))
          .slice(-MAX_PERSISTED_MESSAGES)
          .map((m) => reactive({ ...m, streaming: false }))
      )
    }
  } catch {
    // Corrupt JSON: ignore cleanly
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

function abortableDelay(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolve, reject) => {
    if (signal.aborted) {
      reject(new DOMException('Aborted', 'AbortError'))
      return
    }
    const timer = setTimeout(() => {
      signal.removeEventListener('abort', onAbort)
      resolve()
    }, ms)
    const onAbort = () => {
      clearTimeout(timer)
      reject(new DOMException('Aborted', 'AbortError'))
    }
    signal.addEventListener('abort', onAbort, { once: true })
  })
}

function firstNonEmptyString(...values: unknown[]): string {
  for (const val of values) {
    if (typeof val === 'string' && val.trim()) return val.trim()
  }
  return ''
}

function extractSeedanceVideoUrl(payload: Record<string, unknown>): string {
  const content = payload.content
  if (content && typeof content === 'object' && !Array.isArray(content)) {
    const rec = content as Record<string, unknown>
    const found = firstNonEmptyString(rec.video_url, rec.url, rec.download_url)
    if (found) return found
  }
  if (Array.isArray(content)) {
    for (const part of content) {
      if (part && typeof part === 'object') {
        const rec = part as Record<string, unknown>
        const found = firstNonEmptyString(rec.video_url, rec.url)
        if (found) return found
      }
    }
  }
  const output = payload.output as Record<string, unknown> | undefined
  return firstNonEmptyString(
    payload.video_url,
    payload.url,
    output?.video_url,
    output?.url
  )
}

function extractGrokVideoUrl(payload: Record<string, unknown>): string {
  const video = payload.video as Record<string, unknown> | undefined
  return firstNonEmptyString(
    video?.url,
    payload.url,
    payload.video_url,
    payload.download_url
  )
}

export interface SendChatOptions {
  apiKey: string
  model: string
  vendor: ModelVendorId
  prompt: string
  requestFailedLabel: string
  skipAppendUserMessage?: boolean
  onProgress?: () => void
}

export async function runPlaygroundChat(options: SendChatOptions): Promise<void> {
  if (state.isStreaming) return

  const prompt = options.prompt.trim()
  if (!prompt || !options.apiKey || !options.model) return

  if (!options.skipAppendUserMessage) {
    state.messages.push(
      reactive<ChatMessage>({
        id: `u-${Date.now()}`,
        role: 'user',
        mode: 'chat',
        content: prompt,
      })
    )
  }

  const assistantMsg = reactive<ChatMessage>({
    id: `a-${Date.now() + 1}`,
    role: 'assistant',
    mode: 'chat',
    content: '',
    model: options.model,
    vendor: options.vendor,
    streaming: true,
  })
  state.messages.push(assistantMsg)
  options.onProgress?.()
  schedulePersistPlaygroundSession()

  const requestMessages: Array<{ role: string; content: string }> = []
  if (state.systemPrompt.trim()) {
    requestMessages.push({ role: 'system', content: state.systemPrompt.trim() })
  }
  for (const m of state.messages.slice(0, -1)) {
    if (!m.error && m.mode !== 'video' && m.content) {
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

  try {
    const res = await fetch('/v1/chat/completions', {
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

    if (!res.ok) {
      const message = await parseErrorMessage(res)
      assistantMsg.content = `${options.requestFailedLabel}: ${message}`
      assistantMsg.error = true
      return
    }

    const mime = res.headers?.get('content-type')?.split(';')[0].trim().toLowerCase()
    const isSSE = mime === 'text/event-stream' || (stream && mime !== 'application/json')
    if (isSSE && res.body) {
      await consumeSSE(res.body, (chunk) => {
        if (controller.signal.aborted || taskSeq !== activeTaskSeq) return
        const deltaObj = chunk?.choices?.[0]?.delta
        const textDelta = extractMultimodalContent(deltaObj?.content, assistantMsg)
        if (textDelta) {
          if (!firstChunkCaptured) {
            firstChunkCaptured = true
            assistantMsg.ttftMs = Math.round(performance.now() - startedAt)
          }
          assistantMsg.content += textDelta
        }
        if (deltaObj?.images) extractImagesArray(deltaObj.images, assistantMsg)
        if (chunk?.usage?.total_tokens != null) assistantMsg.totalTokens = chunk.usage.total_tokens
        sessionUpdateTick.value += 1
        options.onProgress?.()
      })
    } else {
      const json = await res.json()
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
    if (!controller.signal.aborted && (err as { name?: string })?.name !== 'AbortError') {
      assistantMsg.content = `${options.requestFailedLabel}: ${(err as Error)?.message || 'Network error'}`
      assistantMsg.error = true
    }
  } finally {
    assistantMsg.streaming = false
    assistantMsg.latencyMs = Math.round(performance.now() - startedAt)
    if (activeAbortController === controller) {
      state.isStreaming = false
      activeAbortController = null
    }
    sessionUpdateTick.value += 1
    options.onProgress?.()
    persistPlaygroundSessionNow()
  }
}

export interface SendVideoOptions {
  apiKey: string
  model: string
  vendor: ModelVendorId
  prompt: string
  referenceImageDataUrl?: string
  requestFailedLabel: string
  videoTimeoutLabel: string
  pollIntervalMs?: number
  maxWaitMs?: number
  onProgress?: () => void
}

export async function runPlaygroundVideo(options: SendVideoOptions): Promise<void> {
  if (state.isStreaming) return

  const prompt = options.prompt.trim()
  if (!prompt || !options.apiKey || !options.model) return

  const protocol = resolveVideoProtocol(options.model, state.videoParams.protocol)
  const duration = state.videoParams.duration
  const aspectRatio = state.videoParams.aspectRatio
  const resolution = state.videoParams.resolution
  const generateAudio = state.videoParams.generateAudio

  state.messages.push(
    reactive<ChatMessage>({
      id: `u-${Date.now()}`,
      role: 'user',
      mode: 'video',
      content: prompt,
      referenceImagePreview: options.referenceImageDataUrl || undefined,
    })
  )

  const startedAt = performance.now()
  const assistantMsg = reactive<ChatMessage>({
    id: `a-${Date.now() + 1}`,
    role: 'assistant',
    mode: 'video',
    content: '',
    model: options.model,
    vendor: options.vendor,
    streaming: true,
    videoTask: {
      protocol,
      status: 'submitting',
      progress: null,
      startedAt: Date.now(),
    },
  })
  state.messages.push(assistantMsg)
  options.onProgress?.()
  schedulePersistPlaygroundSession()

  state.isStreaming = true
  const controller = new AbortController()
  const taskSeq = ++activeTaskSeq
  activeAbortController = controller
  const pollIntervalMs = options.pollIntervalMs ?? VIDEO_POLL_INTERVAL_MS
  const maxWaitMs = options.maxWaitMs ?? VIDEO_POLL_MAX_MS

  try {
    // 1. Submit video generation task
    const submitUrl =
      protocol === 'seedance'
        ? '/api/v3/contents/generations/tasks'
        : '/v1/videos/generations'

    let submitBody: Record<string, unknown>
    if (protocol === 'seedance') {
      const contentItems: Array<Record<string, unknown>> = [{ type: 'text', text: prompt }]
      if (options.referenceImageDataUrl) {
        contentItems.push({
          type: 'image_url',
          image_url: { url: options.referenceImageDataUrl },
        })
      }
      submitBody = {
        model: options.model,
        content: contentItems,
        duration,
        resolution,
        ratio: aspectRatio,
        generate_audio: generateAudio,
      }
    } else {
      submitBody = {
        model: options.model,
        prompt,
        duration,
        aspect_ratio: aspectRatio,
        resolution,
      }
      if (options.referenceImageDataUrl) {
        submitBody.image = { url: options.referenceImageDataUrl }
      }
    }

    const createRes = await fetch(submitUrl, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${options.apiKey}`,
      },
      body: JSON.stringify(submitBody),
      signal: controller.signal,
    })

    if (!createRes.ok) {
      const message = await parseErrorMessage(createRes)
      assistantMsg.content = `${options.requestFailedLabel}: ${message}`
      assistantMsg.error = true
      assistantMsg.videoTask = null
      return
    }

    const createJson = (await createRes.json()) as Record<string, unknown>
    const requestId = firstNonEmptyString(createJson.request_id, createJson.id)
    if (!requestId) {
      // Some gateways return immediate video URL synchronously
      const immediateUrl =
        protocol === 'seedance'
          ? extractSeedanceVideoUrl(createJson)
          : extractGrokVideoUrl(createJson)
      if (immediateUrl && isSafeVideoUrl(immediateUrl)) {
        assistantMsg.videos = [
          {
            url: immediateUrl,
            mimeType: 'video/mp4',
            protocol,
            duration,
            resolution,
            aspectRatio,
          },
        ]
        assistantMsg.videoTask = null
        return
      }
      assistantMsg.content = `${options.requestFailedLabel}: missing task id in response`
      assistantMsg.error = true
      assistantMsg.videoTask = null
      return
    }

    assistantMsg.videoTask = {
      requestId,
      protocol,
      status: 'queued',
      progress: 0,
      startedAt: Date.now(),
    }
    sessionUpdateTick.value += 1
    options.onProgress?.()

    // 2. Poll task status until terminal state
    const statusUrl =
      protocol === 'seedance'
        ? `/api/v3/contents/generations/tasks/${encodeURIComponent(requestId)}`
        : `/v1/videos/generations/${encodeURIComponent(requestId)}`

    const deadline = Date.now() + maxWaitMs
    while (Date.now() < deadline) {
      if (controller.signal.aborted || taskSeq !== activeTaskSeq) return
      await abortableDelay(pollIntervalMs, controller.signal)
      if (controller.signal.aborted || taskSeq !== activeTaskSeq) return

      const statusRes = await fetch(statusUrl, {
        method: 'GET',
        headers: {
          Authorization: `Bearer ${options.apiKey}`,
        },
        signal: controller.signal,
      })

      if (!statusRes.ok) {
        const message = await parseErrorMessage(statusRes)
        assistantMsg.content = `${options.requestFailedLabel}: ${message}`
        assistantMsg.error = true
        assistantMsg.videoTask = null
        return
      }

      const statusJson = (await statusRes.json()) as Record<string, unknown>
      const rawStatus = firstNonEmptyString(statusJson.status, 'processing').toLowerCase()
      const progressNum =
        typeof statusJson.progress === 'number' && Number.isFinite(statusJson.progress)
          ? statusJson.progress
          : null

      assistantMsg.videoTask = {
        requestId,
        protocol,
        status: rawStatus,
        progress: progressNum,
        startedAt: assistantMsg.videoTask?.startedAt ?? Date.now(),
      }
      sessionUpdateTick.value += 1

      if (rawStatus === 'done' || rawStatus === 'completed' || rawStatus === 'succeeded' || rawStatus === 'success') {
        const usage = statusJson.usage as Record<string, unknown> | undefined
        const tokens =
          typeof usage?.total_tokens === 'number'
            ? usage.total_tokens
            : typeof usage?.completion_tokens === 'number'
              ? usage.completion_tokens
              : undefined
        if (tokens != null) assistantMsg.totalTokens = tokens

        let finalVideoUrl =
          protocol === 'seedance'
            ? extractSeedanceVideoUrl(statusJson)
            : extractGrokVideoUrl(statusJson)
        let isBlobUrl = false

        // Grok video may require Bearer-authenticated /content proxy download
        if (!finalVideoUrl && protocol === 'grok') {
          const contentRes = await fetch(
            `/v1/videos/generations/${encodeURIComponent(requestId)}/content`,
            {
              method: 'GET',
              headers: {
                Authorization: `Bearer ${options.apiKey}`,
              },
              signal: controller.signal,
            }
          )
          if (contentRes.ok) {
            const blob = await contentRes.blob()
            finalVideoUrl = URL.createObjectURL(blob)
            trackedBlobUrls.add(finalVideoUrl)
            isBlobUrl = true
          }
        }

        if (finalVideoUrl && isSafeVideoUrl(finalVideoUrl)) {
          assistantMsg.videos = [
            {
              url: finalVideoUrl,
              mimeType: 'video/mp4',
              requestId,
              protocol,
              duration,
              resolution,
              aspectRatio,
              isBlobUrl,
            },
          ]
          assistantMsg.videoTask = null
        } else {
          assistantMsg.content = `${options.requestFailedLabel}: video finished but no playable URL returned (task ${requestId})`
          assistantMsg.error = true
          assistantMsg.videoTask = null
        }
        return
      }

      if (rawStatus === 'failed' || rawStatus === 'error' || rawStatus === 'cancelled' || rawStatus === 'canceled' || rawStatus === 'expired') {
        const errObj = statusJson.error as Record<string, unknown> | undefined
        const reason = firstNonEmptyString(errObj?.message, statusJson.message, rawStatus)
        assistantMsg.content = `${options.requestFailedLabel}: ${reason}`
        assistantMsg.error = true
        assistantMsg.videoTask = null
        return
      }
    }

    assistantMsg.content = `${options.videoTimeoutLabel} (ID: ${requestId})`
    assistantMsg.error = true
    assistantMsg.videoTask = null
  } catch (err: unknown) {
    if (!controller.signal.aborted && (err as { name?: string })?.name !== 'AbortError') {
      assistantMsg.content = `${options.requestFailedLabel}: ${(err as Error)?.message || 'Network error'}`
      assistantMsg.error = true
      assistantMsg.videoTask = null
    }
  } finally {
    assistantMsg.streaming = false
    assistantMsg.latencyMs = Math.round(performance.now() - startedAt)
    if (activeAbortController === controller) {
      state.isStreaming = false
      activeAbortController = null
    }
    sessionUpdateTick.value += 1
    options.onProgress?.()
    persistPlaygroundSessionNow()
  }
}

export function usePlaygroundSession() {
  return {
    state,
    sessionUpdateTick,
    activeUserScope: () => activeUserScope,
    hydrateForUser: hydratePlaygroundSessionForUser,
    persistNow: persistPlaygroundSessionNow,
    schedulePersist: schedulePersistPlaygroundSession,
    stopGeneration: stopPlaygroundGeneration,
    clearConversation: clearPlaygroundConversation,
    clearReferenceImage,
    resetSession: resetPlaygroundSession,
    runChat: runPlaygroundChat,
    runVideo: runPlaygroundVideo,
  }
}
