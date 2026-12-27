import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  clearPlaygroundConversation,
  hydratePlaygroundSessionForUser,
  isSafeMediaUrl,
  isSafeVideoUrl,
  isVideoModelName,
  persistPlaygroundSessionNow,
  resetPlaygroundSession,
  resolveVideoProtocol,
  runPlaygroundVideo,
  usePlaygroundSession,
} from '../usePlaygroundSession'

describe('usePlaygroundSession', () => {
  beforeEach(() => {
    sessionStorage.clear()
    resetPlaygroundSession({ clearStorage: true })
  })

  afterEach(() => {
    resetPlaygroundSession({ clearStorage: true })
    sessionStorage.clear()
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('detects video model names and resolves grok vs seedance protocol accurately', () => {
    expect(isVideoModelName('grok-imagine-video')).toBe(true)
    expect(isVideoModelName('doubao-seedance-1-0-pro')).toBe(true)
    expect(isVideoModelName('sora-2')).toBe(true)
    expect(isVideoModelName('veo-3')).toBe(true)
    expect(isVideoModelName('gpt-5.4')).toBe(false)
    expect(isVideoModelName('claude-sonnet-4-6')).toBe(false)

    expect(resolveVideoProtocol('grok-imagine-video', 'auto')).toBe('grok')
    expect(resolveVideoProtocol('doubao-seedance-1-0-pro', 'auto')).toBe('seedance')
    expect(resolveVideoProtocol('ep-20260101-seed', 'auto')).toBe('seedance')
    expect(resolveVideoProtocol('grok-imagine-video', 'seedance')).toBe('seedance')
    expect(resolveVideoProtocol('doubao-seedance-1-0-pro', 'grok')).toBe('grok')
  })

  it('validates media and video URL safety', () => {
    expect(isSafeMediaUrl('https://cdn.example.com/a.png')).toBe(true)
    expect(isSafeMediaUrl('data:image/png;base64,abc')).toBe(true)
    expect(isSafeMediaUrl('javascript:alert(1)')).toBe(false)

    expect(isSafeVideoUrl('https://cdn.example.com/v.mp4')).toBe(true)
    expect(isSafeVideoUrl('blob:https://example.com/1234')).toBe(true)
    expect(isSafeVideoUrl('javascript:alert(1)')).toBe(false)
  })

  it('persists bounded session state per user without storing API keys, blob URLs, or oversized inline images', () => {
    const session = usePlaygroundSession()
    hydratePlaygroundSessionForUser(42)

    session.state.mode = 'video'
    session.state.selectedKeyId = 7
    session.state.selectedModelName = 'grok-imagine-video'
    session.state.inputText = 'ocean waves at sunset'
    session.state.systemPrompt = 'concise'
    session.state.videoParams.aspectRatio = '9:16'
    session.state.videoParams.duration = 8

    // Push 45 messages to verify 40-message cap + sanitization
    for (let i = 0; i < 45; i++) {
      session.state.messages.push({
        id: `m-${i}`,
        role: i % 2 === 0 ? 'user' : 'assistant',
        content: `message-${i}`,
        streaming: i === 44,
        images:
          i === 44
            ? [
                { url: 'https://cdn.example.com/small.png' },
                { url: 'blob:https://example.com/ephemeral' },
                { url: `data:image/png;base64,${'A'.repeat(300 * 1024)}` },
              ]
            : undefined,
        videos:
          i === 44
            ? [
                { url: 'https://cdn.example.com/final.mp4', protocol: 'seedance' },
                { url: 'blob:https://example.com/video-blob', isBlobUrl: true, protocol: 'grok' },
              ]
            : undefined,
      })
    }

    persistPlaygroundSessionNow()

    const raw = sessionStorage.getItem('vsve_playground_session:v1:u_42')
    expect(raw).toBeTruthy()
    expect(raw).not.toContain('sk-')

    // Simulate full page reload (clear in-memory only, keep sessionStorage)
    resetPlaygroundSession({ clearStorage: false })
    expect(session.state.messages).toHaveLength(0)

    hydratePlaygroundSessionForUser(42)
    expect(session.state.mode).toBe('video')
    expect(session.state.selectedKeyId).toBe(7)
    expect(session.state.selectedModelName).toBe('grok-imagine-video')
    expect(session.state.inputText).toBe('ocean waves at sunset')
    expect(session.state.videoParams.aspectRatio).toBe('9:16')
    expect(session.state.videoParams.duration).toBe(8)
    expect(session.state.messages).toHaveLength(40)
    expect(session.state.messages[0].id).toBe('m-5')

    const lastMsg = session.state.messages[session.state.messages.length - 1]
    expect(lastMsg.streaming).toBe(false)
    expect(lastMsg.images).toEqual([{ url: 'https://cdn.example.com/small.png' }])
    expect(lastMsg.videos).toEqual([
      { url: 'https://cdn.example.com/final.mp4', protocol: 'seedance' },
    ])
  })

  it('isolates state when switching between different users', () => {
    const session = usePlaygroundSession()
    hydratePlaygroundSessionForUser(101)
    session.state.selectedModelName = 'gpt-5.4'
    session.state.messages.push({ id: 'u-1', role: 'user', content: 'user 101 secret' })
    persistPlaygroundSessionNow()

    hydratePlaygroundSessionForUser(202)
    expect(session.state.messages).toHaveLength(0)
    expect(session.state.selectedModelName).toBe('')
    session.state.messages.push({ id: 'u-2', role: 'user', content: 'user 202 prompt' })
    persistPlaygroundSessionNow()

    // Switching back restores user 101's own session
    hydratePlaygroundSessionForUser(101)
    expect(session.state.selectedModelName).toBe('gpt-5.4')
    expect(session.state.messages.map((m) => m.content)).toEqual(['user 101 secret'])
  })

  it('runs Grok video generation with polling and authenticated /content blob fallback, then revokes blob on clear', async () => {
    const session = usePlaygroundSession()
    hydratePlaygroundSessionForUser(1)
    const createObjectURL = vi.fn().mockReturnValue('blob:http://localhost/grok-vid-1')
    const revokeObjectURL = vi.fn()
    vi.stubGlobal('URL', { ...URL, createObjectURL, revokeObjectURL })

    const fetchMock = vi.fn()
      .mockResolvedValueOnce(Response.json({ request_id: 'req-grok-1' }))
      .mockResolvedValueOnce(Response.json({ status: 'processing', progress: 50 }))
      .mockResolvedValueOnce(Response.json({ status: 'done', progress: 100 }))
      .mockResolvedValueOnce(new Response(new Uint8Array([0, 0, 0, 1]), { status: 200, headers: { 'content-type': 'video/mp4' } }))
    vi.stubGlobal('fetch', fetchMock)

    await runPlaygroundVideo({
      apiKey: 'sk-video-test',
      model: 'grok-imagine-video',
      vendor: 'xai',
      prompt: 'neon skyline flythrough',
      requestFailedLabel: 'Failed',
      videoTimeoutLabel: 'Timeout',
      pollIntervalMs: 1,
      maxWaitMs: 5000,
    })

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/v1/videos/generations',
      expect.objectContaining({
        method: 'POST',
        headers: expect.objectContaining({ Authorization: 'Bearer sk-video-test' }),
      })
    )
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/v1/videos/generations/req-grok-1',
      expect.objectContaining({ method: 'GET' })
    )
    expect(fetchMock).toHaveBeenNthCalledWith(
      4,
      '/v1/videos/generations/req-grok-1/content',
      expect.objectContaining({
        method: 'GET',
        headers: expect.objectContaining({ Authorization: 'Bearer sk-video-test' }),
      })
    )

    expect(session.state.isStreaming).toBe(false)
    expect(session.state.messages).toHaveLength(2)
    const assistant = session.state.messages[1]
    expect(assistant.error).toBeFalsy()
    expect(assistant.videos).toHaveLength(1)
    expect(assistant.videos?.[0].url).toBe('blob:http://localhost/grok-vid-1')
    expect(assistant.videos?.[0].isBlobUrl).toBe(true)

    clearPlaygroundConversation()
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:http://localhost/grok-vid-1')
    expect(session.state.messages).toHaveLength(0)
  })

  it('runs Seedance Ark video task generation with reference image and extracts video_url + tokens', async () => {
    const session = usePlaygroundSession()
    hydratePlaygroundSessionForUser(1)
    session.state.videoParams.duration = 5
    session.state.videoParams.resolution = '1080p'
    session.state.videoParams.aspectRatio = '16:9'
    session.state.videoParams.generateAudio = true

    const fetchMock = vi.fn()
      .mockResolvedValueOnce(Response.json({ id: 'cgt-seed-99' }))
      .mockResolvedValueOnce(
        Response.json({
          id: 'cgt-seed-99',
          status: 'succeeded',
          content: { video_url: 'https://ark.example.com/out.mp4' },
          usage: { completion_tokens: 108864 },
        })
      )
    vi.stubGlobal('fetch', fetchMock)

    await runPlaygroundVideo({
      apiKey: 'sk-seed-test',
      model: 'doubao-seedance-1-0-pro',
      vendor: 'bytedance',
      prompt: 'rain drops on window',
      referenceImageDataUrl: 'data:image/png;base64,iVBORw0KGgo=',
      requestFailedLabel: 'Failed',
      videoTimeoutLabel: 'Timeout',
      pollIntervalMs: 1,
      maxWaitMs: 5000,
    })

    const [submitUrl, submitInit] = fetchMock.mock.calls[0]
    expect(submitUrl).toBe('/api/v3/contents/generations/tasks')
    const parsedBody = JSON.parse(String(submitInit.body))
    expect(parsedBody).toMatchObject({
      model: 'doubao-seedance-1-0-pro',
      duration: 5,
      resolution: '1080p',
      ratio: '16:9',
      generate_audio: true,
    })
    expect(parsedBody.content).toEqual([
      { type: 'text', text: 'rain drops on window' },
      { type: 'image_url', image_url: { url: 'data:image/png;base64,iVBORw0KGgo=' } },
    ])

    expect(fetchMock.mock.calls[1][0]).toBe('/api/v3/contents/generations/tasks/cgt-seed-99')

    const assistant = session.state.messages[1]
    expect(assistant.error).toBeFalsy()
    expect(assistant.totalTokens).toBe(108864)
    expect(assistant.videos?.[0]).toMatchObject({
      url: 'https://ark.example.com/out.mp4',
      protocol: 'seedance',
      requestId: 'cgt-seed-99',
    })
  })
})
