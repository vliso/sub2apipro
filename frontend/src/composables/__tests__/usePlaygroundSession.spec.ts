import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  clearPlaygroundConversation,
  hydratePlaygroundSessionForUser,
  isSafeMediaUrl,
  persistPlaygroundSessionNow,
  resetPlaygroundSession,
  runPlaygroundChat,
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
    vi.useRealTimers()
  })

  it('validates media URL safety', () => {
    expect(isSafeMediaUrl('https://cdn.example.com/a.png')).toBe(true)
    expect(isSafeMediaUrl('data:image/png;base64,abc')).toBe(true)
    expect(isSafeMediaUrl('javascript:alert(1)')).toBe(false)
  })

  it('persists bounded session state per user without storing API keys, blob URLs, or oversized inline images', () => {
    const session = usePlaygroundSession()
    hydratePlaygroundSessionForUser(42)

    session.state.selectedKeyId = 7
    session.state.selectedModelName = 'gemini-3-pro-image'
    session.state.inputText = 'ocean waves at sunset'
    session.state.systemPrompt = 'concise'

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
    expect(session.state.selectedKeyId).toBe(7)
    expect(session.state.selectedModelName).toBe('gemini-3-pro-image')
    expect(session.state.inputText).toBe('ocean waves at sunset')
    expect(session.state.messages).toHaveLength(40)
    expect(session.state.messages[0].id).toBe('m-5')

    const lastMsg = session.state.messages[session.state.messages.length - 1]
    expect(lastMsg.streaming).toBe(false)
    expect(lastMsg.images).toEqual([{ url: 'https://cdn.example.com/small.png' }])
  })

  it('clamps tampered numeric params and drops unsafe image URLs when hydrating from sessionStorage', () => {
    sessionStorage.setItem(
      'vsve_playground_session:v1:u_77',
      JSON.stringify({
        version: 1,
        lastActivityAt: Date.now(),
        params: { temperature: 99, topP: -5, maxTokens: 999999, stream: true },
        scrollTop: -100,
        messages: [
          {
            id: 'm-1',
            role: 'assistant',
            content: 'hello',
            images: [
              { url: 'javascript:alert(1)' },
              { url: 'https://cdn.example.com/safe.png' },
            ],
          },
        ],
      })
    )

    hydratePlaygroundSessionForUser(77)
    const { state } = usePlaygroundSession()
    expect(state.params.temperature).toBe(2)
    expect(state.params.topP).toBe(0)
    expect(state.params.maxTokens).toBe(8192)
    expect(state.scrollTop).toBe(0)
    expect(state.messages[0].images).toEqual([{ url: 'https://cdn.example.com/safe.png' }])
  })

  it('bounds UTF-8 snapshots without trimming the outgoing context', async () => {
    hydratePlaygroundSessionForUser(42)
    const { state } = usePlaygroundSession()
    const text = '\u6d4b'.repeat(400_000)
    state.messages.push({ id: '1', role: 'user', content: text }, { id: '2', role: 'assistant', content: text })
    persistPlaygroundSessionNow()
    const raw = sessionStorage.getItem('vsve_playground_session:v1:u_42')!
    expect(new TextEncoder().encode(raw).length).toBeLessThanOrEqual(2 * 1024 * 1024)
    expect(JSON.parse(raw).messages.map((m: { id: string }) => m.id)).toEqual(['2'])
    const fetchMock = vi.fn().mockResolvedValue(Response.json({ choices: [{ message: { content: 'ok' } }] }))
    vi.stubGlobal('fetch', fetchMock)
    await runPlaygroundChat({ apiKey: 'key', model: 'model', vendor: 'openai', prompt: 'continue', requestFailedLabel: 'Failed' })
    expect(JSON.parse(fetchMock.mock.calls[0][1].body).messages.map((m: { content: string }) => m.content))
      .toEqual([text, text, 'continue'])
  })

  it('removes stale snapshots after a quota failure and keeps live drafts', () => {
    hydratePlaygroundSessionForUser(42)
    const { state } = usePlaygroundSession()
    state.inputText = 'old'
    persistPlaygroundSessionNow()
    expect(sessionStorage.length).toBe(1)
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new DOMException('quota', 'QuotaExceededError') })
    state.inputText = 'new'
    persistPlaygroundSessionNow()
    expect(sessionStorage.length).toBe(0)
    expect(state.inputText).toBe('new')
  })

  it('clears a logged-out user even before the page has hydrated', () => {
    sessionStorage.setItem('vsve_playground_session:v1:u_42', 'old')
    sessionStorage.setItem('vsve_playground_session:v1:u_43', 'other')
    resetPlaygroundSession({ userId: 42 })
    expect(sessionStorage.getItem('vsve_playground_session:v1:u_42')).toBeNull()
    expect(sessionStorage.getItem('vsve_playground_session:v1:u_43')).toBe('other')
  })

  describe('24-hour idle expiry', () => {
    const day = 24 * 60 * 60 * 1000
    const key = 'vsve_playground_session:v1:u_42'
    const session = usePlaygroundSession()
    const { state } = session

    beforeEach(() => {
      vi.useFakeTimers()
      hydratePlaygroundSessionForUser(42)
      state.messages.push({ id: '1', role: 'user', content: 'old history' })
      state.inputText = 'draft'
      state.systemPrompt = 'context'
      persistPlaygroundSessionNow()
    })

    it('clears memory, pending writes and stored content exactly at the deadline', () => {
      vi.advanceTimersByTime(day - 1)
      expect(state.messages).toHaveLength(1)
      session.schedulePersist()
      vi.advanceTimersByTime(251)
      expect(state.messages).toHaveLength(0)
      expect(state.inputText).toBe('')
      expect(state.systemPrompt).toBe('')
      expect(sessionStorage.getItem(key)).toBeNull()
      expect(session.activeUserScope()).toBe('u_42')
    })

    it('renews the deadline on activity and accepts new input after expiry', () => {
      vi.advanceTimersByTime(day - 100)
      session.recordActivity()
      vi.advanceTimersByTime(day - 1)
      expect(state.messages).toHaveLength(1)
      vi.advanceTimersByTime(1)
      expect(state.messages).toHaveLength(0)
      session.recordActivity()
      state.inputText = 'fresh draft'
      vi.advanceTimersByTime(250)
      const fresh = JSON.parse(sessionStorage.getItem(key)!)
      expect(fresh.inputText).toBe('fresh draft')
      expect(fresh.messages).toEqual([])
    })

    it('does not extend the deadline on a save, navigation or reload', () => {
      vi.advanceTimersByTime(day - 1000)
      resetPlaygroundSession({ clearStorage: false })
      hydratePlaygroundSessionForUser(42)
      expect(state.inputText).toBe('draft')
      persistPlaygroundSessionNow()
      vi.advanceTimersByTime(1000)
      expect(state.messages).toHaveLength(0)
      expect(sessionStorage.getItem(key)).toBeNull()
    })

    it('rejects expired snapshots after sleep even if timers did not run', () => {
      resetPlaygroundSession({ clearStorage: false })
      vi.setSystemTime(Date.now() + day)
      hydratePlaygroundSessionForUser(42)
      expect(state.messages).toHaveLength(0)
      expect(state.inputText).toBe('')
      expect(sessionStorage.getItem(key)).toBeNull()
    })

    it('migrates a legacy snapshot once without losing its conversation', () => {
      resetPlaygroundSession({ clearStorage: false })
      const legacy = JSON.parse(sessionStorage.getItem(key)!)
      delete legacy.lastActivityAt
      sessionStorage.setItem(key, JSON.stringify(legacy))
      hydratePlaygroundSessionForUser(42)
      expect(state.messages).toHaveLength(1)
      expect(JSON.parse(sessionStorage.getItem(key)!).lastActivityAt).toBe(Date.now())
    })

    it('keeps a background generation and starts a new deadline on completion', async () => {
      let finish!: (response: Response) => void
      vi.stubGlobal('fetch', vi.fn().mockReturnValue(new Promise<Response>((resolve) => { finish = resolve })))
      const pending = runPlaygroundChat({
        apiKey: 'key', model: 'model', vendor: 'openai', prompt: 'continue', requestFailedLabel: 'Failed',
      })
      vi.advanceTimersByTime(day + 1)
      expect(state.isStreaming).toBe(true)
      expect(state.messages).toHaveLength(3)
      finish(Response.json({ choices: [{ message: { content: 'ok' } }] }))
      await pending
      vi.advanceTimersByTime(day - 1)
      expect(state.messages[2].content).toBe('ok')
      vi.advanceTimersByTime(1)
      expect(state.messages).toHaveLength(0)
    })

    it('drops expired context before a direct send, and never retries an expired turn', async () => {
      const send = vi.fn().mockResolvedValue(Response.json({ choices: [{ message: { content: 'ok' } }] }))
      vi.stubGlobal('fetch', send)
      const options = {
        apiKey: 'fixture', model: 'model', vendor: 'openai' as const, prompt: 'new', requestFailedLabel: 'Failed',
      }
      vi.setSystemTime(Date.now() + day)
      await session.runChat(options)
      expect(JSON.parse(send.mock.calls[0][1].body).messages).toEqual([{ role: 'user', content: 'new' }])
      vi.setSystemTime(Date.now() + day)
      await session.runChat({ ...options, skipAppendUserMessage: true })
      expect(send).toHaveBeenCalledTimes(1)
      expect(state.messages).toHaveLength(0)
    })

    it.each([249, 250])('keeps a pending draft across a scope switch at %i ms', (delay) => {
      session.recordActivity()
      state.inputText = 'latest draft'
      vi.advanceTimersByTime(delay)
      session.hydrateForUser(43)
      expect(state.inputText).toBe('')
      session.hydrateForUser(42)
      expect(state.inputText).toBe('latest draft')
    })

    it('expires inactive snapshots independently without touching other storage', () => {
      const other = 'vsve_playground_session:v1:u_43'
      sessionStorage.setItem('unrelated', 'keep')
      vi.advanceTimersByTime(1000)
      session.hydrateForUser(43)
      session.recordActivity()
      state.inputText = 'other draft'
      vi.advanceTimersByTime(day - 1000)
      expect(sessionStorage.getItem(key)).toBeNull()
      expect(state.inputText).toBe('other draft')
      expect(sessionStorage.getItem(other)).toBeTruthy()
      vi.advanceTimersByTime(1000)
      expect(sessionStorage.getItem(other)).toBeNull()
      expect(sessionStorage.getItem('unrelated')).toBe('keep')
    })

    it('checks inactive deadlines after a sleep and preserves the active user', () => {
      vi.advanceTimersByTime(1000)
      session.hydrateForUser(43)
      state.inputText = 'active'
      vi.setSystemTime(Date.now() + day - 1000)
      session.checkIdleExpiry()
      expect(sessionStorage.getItem(key)).toBeNull()
      expect(state.inputText).toBe('active')
    })

    it.each(['{invalid', JSON.stringify({ version: 1, lastActivityAt: null, inputText: 'old' })])(
      'discards invalid snapshots without applying partial state: %s', (raw) => {
        resetPlaygroundSession({ clearStorage: false })
        sessionStorage.setItem(key, raw)
        session.hydrateForUser(42)
        expect(sessionStorage.getItem(key)).toBeNull()
        expect(state.inputText).toBe('')
      }
    )

    it('rejects a future-dated snapshot instead of extending retention', () => {
      resetPlaygroundSession({ clearStorage: false })
      vi.setSystemTime(Date.now() - 3600000)
      session.hydrateForUser(42)
      expect(state.messages).toHaveLength(0)
      expect(sessionStorage.getItem(key)).toBeNull()
    })

    it('tolerates minor NTP clock rewind within skew budget without wiping active conversation', () => {
      resetPlaygroundSession({ clearStorage: false })
      vi.setSystemTime(Date.now() - 30_000)
      session.hydrateForUser(42)
      expect(state.messages).toHaveLength(1)
      expect(state.inputText).toBe('draft')
    })

    it('skips redundant sessionStorage writes when persisted snapshot is unchanged', () => {
      const setItemSpy = vi.spyOn(Storage.prototype, 'setItem')
      persistPlaygroundSessionNow()
      expect(setItemSpy).not.toHaveBeenCalled()
      state.inputText = 'changed draft'
      persistPlaygroundSessionNow()
      expect(setItemSpy).toHaveBeenCalledTimes(1)
      setItemSpy.mockRestore()
    })

    it('keeps valid text and its deadline when image metadata is malformed', () => {
      resetPlaygroundSession({ clearStorage: false })
      const saved = JSON.parse(sessionStorage.getItem(key)!)
      saved.messages[0].images = {}
      sessionStorage.setItem(key, JSON.stringify(saved))
      session.hydrateForUser(42)
      expect(state.messages[0].content).toBe('old history')
      expect(state.messages[0].images).toBeUndefined()
      vi.advanceTimersByTime(day)
      expect(state.inputText).toBe('')
      expect(state.systemPrompt).toBe('')
      expect(sessionStorage.getItem(key)).toBeNull()
    })

    it('does not resurrect sessionStorage via passive schedulePersist after idle expiry', () => {
      vi.advanceTimersByTime(day)
      expect(state.messages).toHaveLength(0)
      expect(sessionStorage.getItem(key)).toBeNull()

      // Simulate reactive watcher firing schedulePersist right after expiry clears refs
      session.schedulePersist()
      vi.advanceTimersByTime(500)
      expect(sessionStorage.getItem(key)).toBeNull()
    })
  })

  it.each([true, false])('ignores a late response body after stopping, ok=%s', async (ok) => {
    hydratePlaygroundSessionForUser(42)
    let finish!: (value: unknown) => void
    const body = new Promise(resolve => { finish = resolve })
    const read = vi.fn(() => body)
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok, headers: new Headers({ 'content-type': 'application/json' }), json: read, text: read }))
    const session = usePlaygroundSession()
    const pending = session.runChat({
      apiKey: 'fixture', model: 'model', vendor: 'openai', prompt: 'first', requestFailedLabel: 'Failed',
    })
    await vi.waitFor(() => expect(read).toHaveBeenCalledOnce())
    finish(ok ? { choices: [{ message: { content: 'late answer' } }] } : 'late error')
    session.stopGeneration()
    await pending
    expect(session.state.messages[1]).toMatchObject({ streaming: false, content: '' })
    expect(session.state.messages[1].error).toBeFalsy()
  })

  it('does not resurrect timers or write into another user session when logout aborts an in-flight chat', async () => {
    vi.useFakeTimers()
    hydratePlaygroundSessionForUser(101)
    let rejectFetch!: (reason?: unknown) => void
    vi.stubGlobal(
      'fetch',
      vi.fn().mockReturnValue(new Promise<Response>((_, reject) => { rejectFetch = reject }))
    )

    const pending = runPlaygroundChat({
      apiKey: 'sk-user-101',
      model: 'gpt-5.4',
      vendor: 'openai',
      prompt: 'in-flight before logout',
      requestFailedLabel: 'Failed',
    })

    // User 101 logs out and User 202 signs in before the aborted fetch settles
    resetPlaygroundSession({ userId: 101 })
    hydratePlaygroundSessionForUser(202)
    expect(sessionStorage.getItem('vsve_playground_session:v1:u_202')).toBeNull()

    rejectFetch(new DOMException('Aborted', 'AbortError'))
    await pending

    expect(sessionStorage.getItem('vsve_playground_session:v1:u_101')).toBeNull()
    expect(sessionStorage.getItem('vsve_playground_session:v1:u_202')).toBeNull()
  })

  it('isolates state when switching between different users and clears conversation cleanly', () => {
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

    clearPlaygroundConversation()
    expect(session.state.messages).toHaveLength(0)
  })
})
