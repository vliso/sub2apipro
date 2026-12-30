import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Channel, UpdateChannelRequest } from '@/api/admin/channels'
import ChannelsView from '@/views/admin/ChannelsView.vue'

const { listChannels, updateChannel, getGroups, showError } = vi.hoisted(() => ({
  listChannels: vi.fn(),
  updateChannel: vi.fn(),
  getGroups: vi.fn(),
  showError: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    channels: { list: listChannels, create: vi.fn(), update: updateChannel },
    groups: { getAll: getGroups },
    settings: { getWebSearchEmulationConfig: vi.fn().mockResolvedValue({ enabled: false }) }
  }
}))

vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess: vi.fn(), showError }) }))

vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key })
}))

function mountView() {
  return mount(ChannelsView, {
    global: {
      stubs: {
        AppLayout: defineComponent({ template: '<main><slot /></main>' }),
        TablePageLayout: defineComponent({
          template: '<section><slot name="filters" /><slot name="table" /><slot name="pagination" /></section>'
        }),
        BaseDialog: defineComponent({
          props: ['show'],
          template: '<section v-if="show"><slot /><slot name="footer" /></section>'
        }),
        DataTable: defineComponent({
          inheritAttrs: false,
          props: ['data'],
          template: '<div v-for="row in data" :key="row.id"><slot name="cell-actions" :row="row" /></div>'
        }),
        Pagination: true,
        ConfirmDialog: true,
        EmptyState: true,
        Select: true,
        Icon: true,
        PlatformIcon: true,
        PricingEntryCard: true
      }
    }
  })
}

function makeChannel(): Channel {
  return {
    id: 1, name: 'Relay', description: 'Old description', status: 'active',
    billing_model_source: 'channel_mapped', restrict_models: false,
    features_config: {}, group_ids: [11], model_pricing: [], model_mapping: {},
    apply_pricing_to_account_stats: false, account_stats_pricing_rules: [],
    created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z'
  }
}

async function editAndSubmitDescription(value: string) {
  const wrapper = mountView()
  await flushPromises()
  const edit = wrapper.findAll('button').find(button => button.text() === 'common.edit')
  expect(edit).toBeDefined()
  await edit!.trigger('click')
  await flushPromises()
  const textarea = wrapper.get('textarea[placeholder="admin.channels.form.descriptionPlaceholder"]')
  expect((textarea.element as HTMLTextAreaElement).value).toBe('Old description')
  await textarea.setValue(value)
  await wrapper.get('#channel-form').trigger('submit')
  await flushPromises()
  expect(showError).not.toHaveBeenCalled()
  expect(updateChannel).toHaveBeenCalledOnce()
  wrapper.unmount()
  return updateChannel.mock.calls[0][1] as UpdateChannelRequest
}

describe('ChannelsView edit description', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    listChannels.mockResolvedValue({ items: [makeChannel()], total: 1 })
    getGroups.mockResolvedValue([{ id: 11, name: 'Anthropic group', platform: 'anthropic', rate_multiplier: 1 }])
    updateChannel.mockImplementation(async (_id: number, request: UpdateChannelRequest) => ({ ...makeChannel(), ...request }))
  })

  it.each(['', '   '])('sends an empty description when the existing one is cleared (%j)', async value => {
    const request = await editAndSubmitDescription(value)
    expect(request).toHaveProperty('description', '')
  })

  it('sends the trimmed description when it is changed', async () => {
    const request = await editAndSubmitDescription('  New description  ')
    expect(request.description).toBe('New description')
  })
})

describe('ChannelsView editor data integrity', () => {
  const groups = [
    { id: 11, name: 'Group A', platform: 'anthropic', rate_multiplier: 1 },
    { id: 22, name: 'Group B', platform: 'anthropic', rate_multiplier: 1 }
  ]
  let wrapper: ReturnType<typeof mountView>

  beforeEach(async () => {
    vi.clearAllMocks()
    localStorage.clear()
    listChannels.mockResolvedValue({
      items: [makeChannel(), { ...makeChannel(), id: 2, name: 'Second', group_ids: [22] }],
      total: 2
    })
    getGroups.mockResolvedValue(groups)
    updateChannel.mockResolvedValue(makeChannel())
    wrapper = mountView()
    await flushPromises()
  })

  afterEach(() => wrapper.unmount())

  async function edit(index: number) {
    const buttons = wrapper.findAll('button').filter(button => button.text() === 'common.edit')
    await buttons[index]!.trigger('click')
    await flushPromises()
  }

  async function save() {
    await wrapper.get('textarea').setValue('Changed description')
    await wrapper.get('#channel-form').trigger('submit')
    await flushPromises()
  }

  it.each(['failed', 'missing', 'unknown platform'])('blocks %s group lookups and allows retry', async reason => {
    if (reason === 'failed') getGroups.mockRejectedValueOnce(new Error('group service unavailable'))
    else if (reason === 'missing') getGroups.mockResolvedValueOnce([groups[1]])
    else getGroups.mockResolvedValueOnce([{ ...groups[0], platform: 'unavailable' }])

    await edit(0)
    expect(wrapper.find('#channel-form').exists()).toBe(false)
    expect(showError).toHaveBeenCalledWith('admin.users.failedToLoadGroups')
    expect(updateChannel).not.toHaveBeenCalled()

    await edit(0)
    await save()
    expect(updateChannel).toHaveBeenCalledWith(1, expect.objectContaining({ group_ids: [11] }))
  })

  it('keeps the latest channel and group together when earlier group data arrives last', async () => {
    let finish!: (value: unknown) => void
    getGroups.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    await edit(0)
    await edit(1)
    finish([groups[0]])
    await flushPromises()
    expect(wrapper.get('#channel-form').text()).toContain('Group B')
    await save()
    expect(showError).not.toHaveBeenCalled()
    expect(updateChannel).toHaveBeenCalledWith(2, expect.objectContaining({ name: 'Second', group_ids: [22] }))
  })

  it('ignores a late failure after another channel opens', async () => {
    let fail!: (error: Error) => void
    getGroups.mockReturnValueOnce(new Promise((_, reject) => { fail = reject }))
    await edit(0)
    await edit(1)
    fail(new Error('stale'))
    await flushPromises()
    expect(showError).not.toHaveBeenCalled()
    await save()
    expect(updateChannel).toHaveBeenCalledWith(2, expect.objectContaining({ group_ids: [22] }))
  })
})
