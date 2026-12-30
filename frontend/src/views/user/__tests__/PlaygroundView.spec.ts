import { createPinia } from 'pinia'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import PlaygroundView from '../PlaygroundView.vue'
import { getModelPlaza } from '@/api/modelPlaza'
import { resetPlaygroundSession } from '@/composables/usePlaygroundSession'

const settings = vi.hoisted(() => ({ model_plaza_enabled: true }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ cachedPublicSettings: settings }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { id: 1 } }) }))
const { query, getById, listKeys } = vi.hoisted(() => ({
  query: {} as { keyId?: string; model?: string },
  getById: vi.fn(),
  listKeys: vi.fn(),
}))
vi.mock('vue-router', () => ({ useRoute: () => ({ query }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/api', () => ({ keysAPI: { getById, list: listKeys } }))
vi.mock('@/api/modelPlaza', () => ({ getModelPlaza: vi.fn().mockResolvedValue({ groups: [] }) }))
vi.mock('@/components/modelPlaza/catalogUtils', () => ({
  buildAggregatedCatalog: () => [{ name: 'test-model', vendor: 'openai', vendorLabel: 'OpenAI', defaultOffer: { effectiveRate: 1 } }],
  detectVendor: (id: string) => (id.startsWith('claude') ? 'anthropic' : 'openai'),
  getVendorLabel: (vendor: string) => (vendor === 'anthropic' ? 'Anthropic' : 'OpenAI'),
  formatRateMultiplier: () => '1x',
}))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<div><slot /></div>' } }))
vi.mock('@/components/icons/Icon.vue', () => ({ default: { template: '<span />' } }))
listKeys.mockResolvedValue({ items: [{ id: 1, name: 'test', key: 'test-key', status: 'active' }] })
afterEach(() => {
  resetPlaygroundSession({ clearStorage: true })
  sessionStorage.clear()
  settings.model_plaza_enabled = true
  delete query.keyId
  delete query.model
  getById.mockReset()
  listKeys.mockReset()
  listKeys.mockResolvedValue({ items: [{ id: 1, name: 'test', key: 'test-key', status: 'active' }] })
  vi.unstubAllGlobals()
})

function mountPlayground(extra?: { attachTo?: HTMLElement }) {
  return mount(PlaygroundView, {
    ...extra,
    global: { plugins: [createPinia()], stubs: { RouterLink: RouterLinkStub } },
  })
}

function withTestModel() {
  return vi.fn().mockResolvedValueOnce(Response.json({ data: [{ id: 'test-model' }] }))
}

describe('Playground response rendering', () => {
  it('keeps historical product logos independent of the selected model and restores picker focus', async () => {
    sessionStorage.setItem('vsve_playground_session:v1:u_1', JSON.stringify({
      version: 1, lastActivityAt: Date.now(), selectedKeyId: 1, selectedModelName: 'gpt-4o',
      messages: [
        { id: '1', role: 'assistant', content: 'first', model: 'google/gemini-2.5-pro', vendor: 'openai' },
        { id: '2', role: 'assistant', content: 'second', vendor: 'openai' },
      ],
    }))
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(Response.json({ data: [{ id: 'gpt-4o' }, { id: 'claude-sonnet-4' }] })))
    const view = mountPlayground({ attachTo: document.body })
    try {
      await flushPromises()
      const picker = view.get('[data-test="playground-model-picker"]')
      expect(picker.get('svg').attributes('data-brand')).toBe('openai')
      await picker.trigger('click')
      await flushPromises()
      const option = document.querySelector<HTMLButtonElement>('[role="dialog"] button[aria-pressed="false"]')!
      option.focus()
      option.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
      await flushPromises()
      expect(document.activeElement).toBe(picker.element)
      expect(picker.attributes('aria-expanded')).toBe('false')
      await picker.trigger('click')
      await flushPromises()
      document.querySelector<HTMLButtonElement>('[role="dialog"] button[aria-pressed="false"]')!.click()
      await flushPromises()
      expect(picker.get('svg').attributes('data-brand')).toBe('claude')
      expect(document.activeElement).toBe(picker.element)
      const replies = view.findAll('.playground-prose')
      expect(replies[0].element.parentElement?.previousElementSibling?.querySelector('svg')?.getAttribute('data-brand')).toBe('gemini')
      expect(replies[1].element.parentElement?.previousElementSibling?.querySelector('svg')?.hasAttribute('data-brand')).toBe(false)
    } finally {
      view.unmount()
    }
  })

  it('retains the draft across prompt changes and submits only a confirmed Enter', async () => {
    const fetch = withTestModel().mockResolvedValue(Response.json({ choices: [{ message: { content: 'ok' } }] }))
    vi.stubGlobal('fetch', fetch)
    const view = mountPlayground()
    await flushPromises()
    const composer = view.get('.playground-composer textarea')
    await composer.setValue('draft')
    const toggle = view.findAll('button').find(btn => btn.text() === 'playground.systemPrompt')!
    await toggle.trigger('click')
    await view.get('#playground-system-prompt').setValue('context')
    await composer.trigger('keydown', { key: 'Enter', isComposing: true })
    await composer.trigger('keydown', { key: 'Enter', shiftKey: true })
    await composer.trigger('keydown', { key: 'Enter', repeat: true })
    expect(fetch).toHaveBeenCalledTimes(1)
    expect((composer.element as HTMLTextAreaElement).value).toBe('draft')
    await composer.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(fetch).toHaveBeenCalledTimes(2)
    expect(view.get('.playground-prose').text()).toBe('ok')
    view.unmount()
  })

  it('follows the visual viewport on keyboard resize and cleans up after navigation', async () => {
    const viewport = Object.assign(new EventTarget(), { height: 480, scale: 1, offsetTop: 0 })
    vi.stubGlobal('visualViewport', viewport)
    const remove = vi.spyOn(viewport, 'removeEventListener')
    const view = mountPlayground()
    const root = view.get('.playground-shell').element as HTMLElement
    expect(root.style.maxHeight).toBe('480px')
    viewport.height = 230
    viewport.dispatchEvent(new Event('resize'))
    await new Promise(requestAnimationFrame)
    expect(root.style.maxHeight).toBe('230px')
    viewport.height = 480
    viewport.dispatchEvent(new Event('resize'))
    await new Promise(requestAnimationFrame)
    expect(root.style.maxHeight).toBe('480px')
    view.unmount()
    expect(remove).toHaveBeenCalledWith('resize', expect.any(Function))
    expect(remove).toHaveBeenCalledWith('scroll', expect.any(Function))
  })

  it('avoids a disabled model catalog and explains why models are unavailable', async () => {
    settings.model_plaza_enabled = false
    vi.mocked(getModelPlaza).mockClear()
    const wrapper = mountPlayground()
    await flushPromises()
    expect(getModelPlaza).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('playground.catalogDisabled')
    wrapper.unmount()
  })

  it('uses the requested active key beyond page one', async () => {
    query.keyId = '72'
    getById.mockResolvedValue({ id: 72, name: 'extra', key: 'fixture', status: 'active' })
    const wrapper = mountPlayground()
    await flushPromises()
    expect(getById).toHaveBeenCalledWith(72)
    expect(wrapper.get('[aria-label="playground.apiKeyLabel"]').text()).toContain('extra')
    wrapper.unmount()
  })

  it.each(['72', 'invalid', '0'])('does not silently substitute a different key for %s', async (keyId) => {
    query.keyId = keyId
    getById.mockRejectedValue(new Error('missing'))
    const wrapper = mountPlayground()
    await flushPromises()
    await wrapper.get('textarea').setValue('hello')
    expect(wrapper.get('[aria-label="playground.apiKeyLabel"]').text()).toContain('playground.keyUnavailable')
    expect(wrapper.get('button[title="playground.send"]').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('uses the original stream setting if the switch changes before headers arrive', async () => {
    let resolve!: (res: Response) => void
    const response = new Promise<Response>((done) => { resolve = done })
    vi.stubGlobal('fetch', withTestModel().mockReturnValue(response))
    const wrapper = mountPlayground()
    await flushPromises()
    await wrapper.get('textarea').setValue('hello')
    await wrapper.get('button[title="playground.send"]').trigger('click')
    await wrapper.findAll('button').find((button) => button.text() === 'playground.parameters')!.trigger('click')
    await wrapper.get('button[role="switch"]').trigger('click')
    resolve(new Response('data: {"choices":[{"delta":{"content":"ok"}}]}\n\n'))
    await flushPromises()
    expect(wrapper.get('.playground-prose').text()).toBe('ok')
    wrapper.unmount()
  })

  it('accepts JSON when a server responds without streaming', async () => {
    vi.stubGlobal('fetch', withTestModel().mockResolvedValue(Response.json({ choices: [{ message: { content: 'ok' } }] })))
    const wrapper = mountPlayground()
    await flushPromises()
    await wrapper.get('textarea').setValue('hello')
    await wrapper.get('button[title="playground.send"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('.playground-prose').text()).toBe('ok')
    wrapper.unmount()
  })

  it('renders each chunk before the response closes and displays streamed errors', async () => {
    let controller!: ReadableStreamDefaultController<Uint8Array>
    const body = new ReadableStream<Uint8Array>({ start(c) { controller = c } })
    vi.stubGlobal('fetch', withTestModel().mockResolvedValue({ ok: true, body }))
    const wrapper = mountPlayground()
    await flushPromises()
    await wrapper.get('textarea').setValue('hello')
    await wrapper.get('button[title="playground.send"]').trigger('click')
    await flushPromises()
    const enqueue = (value: string) => controller.enqueue(new TextEncoder().encode(value))
    enqueue('data: {"choices":[{"delta":{"content":"first"}}]}\n\n')
    await flushPromises()
    expect(wrapper.get('.playground-prose').text()).toContain('first')
    expect(wrapper.find('button[title="playground.stop"]').exists()).toBe(true)
    enqueue('data: {"choices":[{"delta":{"content":" second"}}]}\n\n')
    await flushPromises()
    expect(wrapper.get('.playground-prose').text()).toContain('first second')
    enqueue('data: {"error":{"message":"quota exceeded"}}\n\n')
    await flushPromises()
    expect(wrapper.get('.playground-prose').text()).toContain('quota exceeded')
    expect(wrapper.find('.border-red-200').exists()).toBe(true)
    expect(wrapper.find('button[title="playground.stop"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('loads live models from /v1/models for the selected API key and refreshes when switching keys', async () => {
    listKeys.mockResolvedValue({
      items: [
        { id: 1, name: 'OpenAI Key', key: 'sk-openai-1', status: 'active', group_id: 10, group: { id: 10, name: 'OpenAI', platform: 'openai' } },
        { id: 2, name: 'Claude Key', key: 'sk-claude-2', status: 'active', group_id: 20, group: { id: 20, name: 'Claude', platform: 'anthropic' } },
      ],
    })
    const fetchMock = vi.fn().mockImplementation((url: string, init?: RequestInit) => {
      if (String(url).endsWith('/v1/models')) {
        const auth = (init?.headers as Record<string, string> | undefined)?.Authorization
        if (auth === 'Bearer sk-openai-1') {
          return Promise.resolve(Response.json({ data: [{ id: 'gpt-6.3-astra' }, { id: 'gpt-5.4' }] }))
        }
        return Promise.resolve(Response.json({ data: [{ id: 'claude-sonnet-4-6' }] }))
      }
      return Promise.resolve(Response.json({ choices: [{ message: { content: 'ok' } }] }))
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = mountPlayground()
    await flushPromises()
    expect(wrapper.get('[data-test="playground-model-picker"]').text()).toContain('gpt-6.3-astra')

    await wrapper.get('[aria-label="playground.apiKeyLabel"]').trigger('click')
    await wrapper.findAll('button').find((button) => button.text().includes('Claude Key'))!.trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-test="playground-model-picker"]').text()).toContain('claude-sonnet-4-6')
    wrapper.unmount()
  })

  it('blocks sending while switching keys and honors an empty live list', async () => {
    listKeys.mockResolvedValue({ items: [
      { id: 1, name: 'First', key: 'one', status: 'active' },
      { id: 2, name: 'Second', key: 'two', status: 'active' },
    ] })
    let finish!: (res: Response) => void
    const fetchMock = withTestModel().mockReturnValueOnce(new Promise<Response>((resolve) => { finish = resolve }))
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = mountPlayground()
    await flushPromises()
    await wrapper.get('textarea').setValue('hello')
    const send = wrapper.get('button[title="playground.send"]')
    expect(send.attributes('disabled')).toBeUndefined()
    await wrapper.get('[aria-label="playground.apiKeyLabel"]').trigger('click')
    await wrapper.findAll('button').find((b) => b.text().includes('Second'))!.trigger('click')
    expect(send.attributes('disabled')).toBeDefined()
    finish(Response.json({ data: [] }))
    await flushPromises()
    expect(send.attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-test="playground-model-picker"]').text()).not.toContain('test-model')
    expect(fetchMock).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('ignores a late model response from the previous key', async () => {
    listKeys.mockResolvedValue({ items: [
      { id: 1, name: 'First', key: 'one', status: 'active' },
      { id: 2, name: 'Second', key: 'two', status: 'active' },
    ] })
    let finish!: (res: Response) => void
    const fetchMock = vi.fn()
      .mockReturnValueOnce(new Promise<Response>((resolve) => { finish = resolve }))
      .mockResolvedValueOnce(Response.json({ data: [{ id: 'model-two' }] }))
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = mountPlayground()
    await flushPromises()
    await wrapper.get('[aria-label="playground.apiKeyLabel"]').trigger('click')
    await wrapper.findAll('button').find((b) => b.text().includes('Second'))!.trigger('click')
    await flushPromises()
    expect(fetchMock.mock.calls[0][1].signal.aborted).toBe(true)
    finish(Response.json({ data: [{ id: 'model-one' }] }))
    await flushPromises()
    expect(wrapper.get('[data-test="playground-model-picker"]').text()).toContain('model-two')
    wrapper.unmount()
  })

  it('renews idle time on typing and clears an overdue draft when a suspended tab resumes', async () => {
    const day = 24 * 60 * 60 * 1000
    vi.useFakeTimers({ toFake: ['Date', 'setTimeout', 'clearTimeout'] })
    vi.stubGlobal('fetch', withTestModel())
    const wrapper = mountPlayground()
    try {
      await flushPromises()
      vi.advanceTimersByTime(day - 1000)
      const draft = wrapper.get('textarea')
      await draft.setValue('keep this draft')
      vi.advanceTimersByTime(1000)
      await flushPromises()
      expect((draft.element as HTMLTextAreaElement).value).toBe('keep this draft')
      vi.setSystemTime(Date.now() + day)
      document.dispatchEvent(new Event('visibilitychange'))
      await flushPromises()
      // Wait beyond debounce window to verify watchers do not resurrect expired sessionStorage
      vi.advanceTimersByTime(500)
      await flushPromises()
      expect((draft.element as HTMLTextAreaElement).value).toBe('')
      expect(sessionStorage.getItem('vsve_playground_session:v1:u_1')).toBeNull()
    } finally {
      wrapper.unmount()
      resetPlaygroundSession()
      vi.useRealTimers()
    }
  })

  it('does not send a stale draft on click without a preceding pointer or keyboard event', async () => {
    vi.useFakeTimers({ toFake: ['Date', 'setTimeout', 'clearTimeout'] })
    const fetchMock = withTestModel()
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = mountPlayground()
    try {
      await flushPromises()
      const draft = wrapper.get('textarea')
      await draft.setValue('expired')
      const send = wrapper.get('button[title="playground.send"]')
      expect(send.attributes('disabled')).toBeUndefined()
      vi.setSystemTime(Date.now() + 86_400_000)
      await send.trigger('click')
      await flushPromises()
      expect(fetchMock.mock.calls.some(([url]) => String(url).endsWith('/v1/chat/completions'))).toBe(false)
      expect((draft.element as HTMLTextAreaElement).value).toBe('')
    } finally {
      wrapper.unmount()
      resetPlaygroundSession()
      vi.useRealTimers()
    }
  })

  it('renews the draft deadline when selecting a model in the teleported dialog', async () => {
    const day = 86_400_000
    vi.useFakeTimers({ toFake: ['Date', 'setTimeout', 'clearTimeout'] })
    vi.stubGlobal('fetch', withTestModel())
    const wrapper = mountPlayground({ attachTo: document.body })
    try {
      await flushPromises()
      const draft = wrapper.get('textarea')
      await draft.setValue('still active')
      const picker = wrapper.get('[data-test="playground-model-picker"]')
      await picker.trigger('click')
      await flushPromises()
      vi.advanceTimersByTime(day - 1000)
      const input = document.body.querySelector<HTMLInputElement>('input[placeholder="playground.searchModelPlaceholder"]')!
      input.value = 'custom-qa-model'
      input.dispatchEvent(new Event('input', { bubbles: true }))
      await flushPromises()
      document.body.querySelector<HTMLButtonElement>('[data-test="playground-use-custom-model"]')!.click()
      await flushPromises()
      expect(picker.text()).toContain('custom-qa-model')
      vi.advanceTimersByTime(1000)
      await flushPromises()
      expect((draft.element as HTMLTextAreaElement).value).toBe('still active')
      vi.advanceTimersByTime(day - 1000)
      await flushPromises()
      expect((draft.element as HTMLTextAreaElement).value).toBe('')
    } finally {
      wrapper.unmount()
      resetPlaygroundSession()
      vi.useRealTimers()
    }
  })

  it('does not render export config or new chat buttons in header', async () => {
    const wrapper = mountPlayground()
    await flushPromises()
    expect(wrapper.text()).not.toContain('playground.export')
    expect(wrapper.text()).not.toContain('playground.newChat')
    wrapper.unmount()
  })

  it('preserves conversation history, selected model, API key, and draft input across page navigation', async () => {
    listKeys.mockResolvedValue({
      items: [
        { id: 1, name: 'Key One', key: 'sk-one', status: 'active' },
        { id: 2, name: 'Key Two', key: 'sk-two', status: 'active' },
      ],
    })
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation((url: string) => {
        if (String(url).endsWith('/v1/models')) {
          return Promise.resolve(Response.json({ data: [{ id: 'gpt-5.4' }, { id: 'claude-sonnet-4-6' }] }))
        }
        return Promise.resolve(Response.json({ choices: [{ message: { content: 'persisted reply' } }] }))
      })
    )

    const first = mountPlayground()
    await flushPromises()
    await first.get('[aria-label="playground.apiKeyLabel"]').trigger('click')
    await first.findAll('button').find((b) => b.text().includes('Key Two'))!.trigger('click')
    await flushPromises()

    await first.get('textarea').setValue('remember this turn')
    await first.get('button[title="playground.send"]').trigger('click')
    await flushPromises()
    expect(first.get('.playground-prose').text()).toBe('persisted reply')

    // Draft text before navigating away to another route
    await first.get('textarea').setValue('unfinished draft')
    first.unmount()

    // Navigate back to Playground
    const second = mountPlayground()
    await flushPromises()
    expect(second.get('.playground-prose').text()).toBe('persisted reply')
    expect((second.get('textarea').element as HTMLTextAreaElement).value).toBe('unfinished draft')
    expect(second.get('[aria-label="playground.apiKeyLabel"]').text()).toContain('Key Two')
    second.unmount()
  })

  it('keeps an in-flight SSE stream running in the background while away and renders completion on return', async () => {
    let controller!: ReadableStreamDefaultController<Uint8Array>
    const body = new ReadableStream<Uint8Array>({ start(c) { controller = c } })
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation((url: string) => {
        if (String(url).endsWith('/v1/models')) {
          return Promise.resolve(Response.json({ data: [{ id: 'test-model' }] }))
        }
        return Promise.resolve({ ok: true, body })
      })
    )

    const first = mountPlayground()
    await flushPromises()
    await first.get('textarea').setValue('stream across pages')
    await first.get('button[title="playground.send"]').trigger('click')
    await flushPromises()

    const enqueue = (value: string) => controller.enqueue(new TextEncoder().encode(value))
    enqueue('data: {"choices":[{"delta":{"content":"part1 "}}]}\n\n')
    await flushPromises()
    expect(first.get('.playground-prose').text()).toContain('part1')

    // User switches to Dashboard while stream is still active
    first.unmount()

    // Remaining chunks arrive while PlaygroundView is unmounted
    enqueue('data: {"choices":[{"delta":{"content":"part2"}}]}\n\n')
    enqueue('data: [DONE]\n\n')
    controller.close()
    await flushPromises()

    // User returns to Playground
    const second = mountPlayground()
    await flushPromises()
    expect(second.get('.playground-prose').text()).toBe('part1 part2')
    expect(second.find('button[title="playground.stop"]').exists()).toBe(false)
    second.unmount()
  })

  it('does not render video mode switch or file upload controls in Playground', async () => {
    vi.stubGlobal('fetch', withTestModel())
    const wrapper = mountPlayground()
    await flushPromises()
    expect(wrapper.find('[data-test="playground-mode-tabs"]').exists()).toBe(false)
    expect(wrapper.find('input[type="file"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('playground.modeVideo')
    wrapper.unmount()
  })

  it('allows sending with a custom model chosen from the model selector modal', async () => {
    const fetchMock = vi.fn().mockImplementation((url: string) => {
      if (String(url).endsWith('/v1/models')) {
        return Promise.resolve(Response.json({ data: [{ id: 'test-model' }] }))
      }
      return Promise.resolve(Response.json({ choices: [{ message: { content: 'custom ok' } }] }))
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = mountPlayground({ attachTo: document.body })
    await flushPromises()
    await wrapper.get('[data-test="playground-model-picker"]').trigger('click')
    await flushPromises()

    const searchInput = document.body.querySelector('input[placeholder="playground.searchModelPlaceholder"]') as HTMLInputElement | null
    expect(searchInput).not.toBeNull()
    searchInput!.value = 'my-custom-model-v1'
    searchInput!.dispatchEvent(new Event('input'))
    await flushPromises()

    const customBtn = document.body.querySelector('[data-test="playground-use-custom-model"]') as HTMLButtonElement | null
    expect(customBtn).not.toBeNull()
    customBtn!.click()
    await flushPromises()

    await wrapper.get('textarea').setValue('hello custom')
    const sendBtn = wrapper.get('button[title="playground.send"]')
    expect(sendBtn.attributes('disabled')).toBeUndefined()
    await sendBtn.trigger('click')
    await flushPromises()

    expect(wrapper.get('.playground-prose').text()).toBe('custom ok')
    const chatCall = fetchMock.mock.calls.find(([url]) => String(url).endsWith('/v1/chat/completions'))
    expect(chatCall).toBeDefined()
    expect(JSON.parse(String(chatCall![1].body)).model).toBe('my-custom-model-v1')
    wrapper.unmount()
  })

  it('does not fetch /v1/models with a stale hydrated key when deep-linked with ?keyId=', async () => {
    // Seed a previously selected key 1 in sessionStorage
    sessionStorage.setItem(
      'vsve_playground_session:v1:u_1',
      JSON.stringify({ version: 1, lastActivityAt: Date.now(), selectedKeyId: 1, selectedModelName: 'test-model', messages: [] })
    )
    query.keyId = '72'
    getById.mockResolvedValue({ id: 72, name: 'deep-key', key: 'sk-deep-72', status: 'active' })
    const fetchMock = vi.fn().mockResolvedValue(Response.json({ data: [{ id: 'deep-model' }] }))
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = mountPlayground()
    await flushPromises()

    const modelCalls = fetchMock.mock.calls.filter(([url]) => String(url).endsWith('/v1/models'))
    expect(modelCalls).toHaveLength(1)
    expect((modelCalls[0][1].headers as Record<string, string>).Authorization).toBe('Bearer sk-deep-72')
    wrapper.unmount()
  })

  it.each([
    ['401 rejected key', () => Promise.resolve(new Response('unauthorized', { status: 401 }))],
    ['empty authoritative model list', () => Promise.resolve(Response.json({ data: [] }))],
  ])('blocks sending with a restored custom model when /v1/models returns %s', async (_label, modelsResponse) => {
    sessionStorage.setItem(
      'vsve_playground_session:v1:u_1',
      JSON.stringify({
        version: 1,
        lastActivityAt: Date.now(),
        selectedKeyId: 1,
        selectedModelName: 'my-custom-model-v1',
        isCustomModel: true,
        messages: [],
      })
    )
    const fetchMock = vi.fn().mockImplementation((url: string) => {
      if (url === '/v1/models') return modelsResponse()
      return Promise.resolve(Response.json({ choices: [{ message: { content: 'should not send' } }] }))
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = mountPlayground()
    await flushPromises()

    await wrapper.get('textarea').setValue('attempt send on rejected key')
    const sendBtn = wrapper.get('button[title="playground.send"]')
    expect(sendBtn.attributes('disabled')).toBeDefined()
    await sendBtn.trigger('click')
    await flushPromises()

    expect(fetchMock.mock.calls.filter(([url]) => url === '/v1/chat/completions')).toHaveLength(0)
    wrapper.unmount()
  })
})
