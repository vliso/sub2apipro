import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import PlaygroundView from '../PlaygroundView.vue'
import { getModelPlaza } from '@/api/modelPlaza'

const settings = vi.hoisted(() => ({ model_plaza_enabled: true }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ cachedPublicSettings: settings }) }))
const { query, getById } = vi.hoisted(() => ({ query: {} as { keyId?: string }, getById: vi.fn() }))
vi.mock('vue-router', () => ({ useRoute: () => ({ query }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/api', () => ({ keysAPI: { getById, list: vi.fn().mockResolvedValue({ items: [{ id: 1, name: 'test', key: 'test-key', status: 'active' }] }) } }))
vi.mock('@/api/modelPlaza', () => ({ getModelPlaza: vi.fn().mockResolvedValue({ groups: [] }) }))
vi.mock('@/components/modelPlaza/catalogUtils', () => ({
  buildAggregatedCatalog: () => [{ name: 'test-model', vendor: 'openai', vendorLabel: 'OpenAI', defaultOffer: { effectiveRate: 1 } }],
  formatRateMultiplier: () => '1x', getVendorWellClass: () => '',
}))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<div><slot /></div>' } }))
vi.mock('@/components/icons/Icon.vue', () => ({ default: { template: '<span />' } }))
vi.mock('@/components/icons/ModelVendorIcon.vue', () => ({ default: { template: '<span />' } }))
afterEach(() => {
  settings.model_plaza_enabled = true
  delete query.keyId
  getById.mockReset()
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
})
