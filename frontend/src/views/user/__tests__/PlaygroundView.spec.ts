import { flushPromises, mount } from '@vue/test-utils'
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
  formatRateMultiplier: () => '1x', getVendorWellClass: () => '',
}))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<div><slot /></div>' } }))
vi.mock('@/components/icons/Icon.vue', () => ({ default: { template: '<span />' } }))
vi.mock('@/components/icons/ModelVendorIcon.vue', () => ({ default: { template: '<span />' } }))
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

describe('Playground response rendering', () => {
  it('avoids a disabled model catalog and explains why models are unavailable', async () => {
    settings.model_plaza_enabled = false
    vi.mocked(getModelPlaza).mockClear()
    const wrapper = mount(PlaygroundView)
    await flushPromises()
    expect(getModelPlaza).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('playground.catalogDisabled')
    wrapper.unmount()
  })

  it('uses the requested active key beyond page one', async () => {
    query.keyId = '72'
    getById.mockResolvedValue({ id: 72, name: 'extra', key: 'fixture', status: 'active' })
    const wrapper = mount(PlaygroundView)
    await flushPromises()
    expect(getById).toHaveBeenCalledWith(72)
    expect(wrapper.get('[aria-label="playground.apiKeyLabel"]').text()).toContain('extra')
    wrapper.unmount()
  })

  it.each(['72', 'invalid', '0'])('does not silently substitute a different key for %s', async (keyId) => {
    query.keyId = keyId
    getById.mockRejectedValue(new Error('missing'))
    const wrapper = mount(PlaygroundView)
    await flushPromises()
    await wrapper.get('textarea').setValue('hello')
    expect(wrapper.get('[aria-label="playground.apiKeyLabel"]').text()).toContain('playground.keyUnavailable')
    expect(wrapper.get('button[title="playground.send"]').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('uses the original stream setting if the switch changes before headers arrive', async () => {
    let resolve!: (res: Response) => void
    const response = new Promise<Response>((done) => { resolve = done })
    vi.stubGlobal('fetch', vi.fn().mockReturnValue(response))
    const wrapper = mount(PlaygroundView)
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
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(Response.json({ choices: [{ message: { content: 'ok' } }] })))
    const wrapper = mount(PlaygroundView)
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
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, body }))
    const wrapper = mount(PlaygroundView)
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
      if (url === '/v1/models') {
        const auth = (init?.headers as Record<string, string> | undefined)?.Authorization
        if (auth === 'Bearer sk-openai-1') {
          return Promise.resolve(Response.json({ data: [{ id: 'gpt-6.3-astra' }, { id: 'gpt-5.4' }] }))
        }
        return Promise.resolve(Response.json({ data: [{ id: 'claude-sonnet-4-6' }] }))
      }
      return Promise.resolve(Response.json({ choices: [{ message: { content: 'ok' } }] }))
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = mount(PlaygroundView)
    await flushPromises()
    expect(wrapper.get('[data-test="playground-model-picker"]').text()).toContain('gpt-6.3-astra')

    await wrapper.get('[aria-label="playground.apiKeyLabel"]').trigger('click')
    await wrapper.findAll('button').find((button) => button.text().includes('Claude Key'))!.trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-test="playground-model-picker"]').text()).toContain('claude-sonnet-4-6')
    wrapper.unmount()
  })

  it('does not render export config or new chat buttons in header', async () => {
    const wrapper = mount(PlaygroundView)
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
        if (url === '/v1/models') {
          return Promise.resolve(Response.json({ data: [{ id: 'gpt-5.4' }, { id: 'claude-sonnet-4-6' }] }))
        }
        return Promise.resolve(Response.json({ choices: [{ message: { content: 'persisted reply' } }] }))
      })
    )

    const first = mount(PlaygroundView)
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
    const second = mount(PlaygroundView)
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
        if (url === '/v1/models') {
          return Promise.resolve(Response.json({ data: [{ id: 'test-model' }] }))
        }
        return Promise.resolve({ ok: true, body })
      })
    )

    const first = mount(PlaygroundView)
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
    const second = mount(PlaygroundView)
    await flushPromises()
    expect(second.get('.playground-prose').text()).toBe('part1 part2')
    expect(second.find('button[title="playground.stop"]').exists()).toBe(false)
    second.unmount()
  })

  it('supports video mode switching and renders playable video player for immediate video result', async () => {
    const fetchMock = vi.fn().mockImplementation((url: string) => {
      if (url === '/v1/models') {
        return Promise.resolve(Response.json({ data: [{ id: 'grok-imagine-video' }] }))
      }
      if (url === '/v1/videos/generations') {
        return Promise.resolve(Response.json({ url: 'https://cdn.example.com/generated.mp4' }))
      }
      return Promise.resolve(Response.json({}))
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = mount(PlaygroundView)
    await flushPromises()

    // Switch to Video mode tab
    const videoTab = wrapper.findAll('button[role="tab"]').find((b) => b.text().includes('playground.modeVideo'))
    expect(videoTab).toBeDefined()
    await videoTab!.trigger('click')

    await wrapper.get('textarea').setValue('cyberpunk rain street')
    await wrapper.get('button[title="playground.send"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('video').exists()).toBe(true)
    expect(wrapper.get('video').attributes('src')).toBe('https://cdn.example.com/generated.mp4')
    wrapper.unmount()
  })
})
