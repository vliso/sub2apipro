import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import AnnouncementsView from '../AnnouncementsView.vue'

const { list, update, showError } = vi.hoisted(() => ({
  list: vi.fn(), update: vi.fn(), showError: vi.fn()
}))
vi.mock('@/api/admin', () => ({ adminAPI: { announcements: { list, update }, groups: { getAll: vi.fn().mockResolvedValue([]) } } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError, showSuccess: vi.fn() }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key })
}))

const rows = [1, 2].map(id => ({ id, title: 'Title ' + id, status: 'draft', content: 'content', targeting: { any_of: [] } }))
function mountView() {
  return mount(AnnouncementsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: { template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>' },
        DataTable: { props: ['data'], template: '<div><slot v-for="row in data" name="cell-actions" :row="row"/></div>' },
        BaseDialog: { props: ['show'], template: '<section v-if="show"><slot /><slot name="footer" /></section>' },
        AnnouncementTargetingEditor: true, AnnouncementReadStatusDialog: true, AnnouncementPopup: true, EmptyState: true, Pagination: true, Select: true, ConfirmDialog: true, Icon: true
      }
    }
  })
}

let wrapper: ReturnType<typeof mountView>
beforeEach(async () => {
  vi.clearAllMocks()
  list.mockResolvedValue({ items: rows, total: 2, page: 1, page_size: 20, pages: 1 })
  wrapper = mountView()
  await flushPromises()
})
afterEach(() => wrapper.unmount())


it('does not close a new draft when a cancelled edit finishes saving', async () => {
  let finish!: (value: unknown) => void
  update.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  const buttons = wrapper.findAll('[title="common.edit"]')
  await buttons[0]!.trigger('click')
  await wrapper.get('#announcement-form textarea').setValue('save A')
  await wrapper.get('#announcement-form').trigger('submit')
  expect(update.mock.calls[0][0]).toBe(1)
  await wrapper.findAll('button').find(button => button.text() === 'common.cancel')!.trigger('click')
  await buttons[1]!.trigger('click')
  await wrapper.get('#announcement-form textarea').setValue('draft B')
  finish({})
  await flushPromises()
  expect(wrapper.find('#announcement-form').exists()).toBe(true)
  expect((wrapper.get('#announcement-form textarea').element as HTMLTextAreaElement).value).toBe('draft B')
})

it('keeps draft and shows retry feedback when save fails', async () => {
  update.mockRejectedValueOnce(new Error('failed'))
  await wrapper.get('[title="common.edit"]').trigger('click')
  await wrapper.get('#announcement-form textarea').setValue('draft A')
  await wrapper.get('#announcement-form').trigger('submit')
  await flushPromises()
  expect(wrapper.find('[role="alert"]').exists()).toBe(true)
  expect((wrapper.get('#announcement-form textarea').element as HTMLTextAreaElement).value).toBe('draft A')
})

it('keeps the current save pending when the dismissed request fails', async () => {
  let fail!: (error: Error) => void
  let finish!: (value: unknown) => void
  update.mockReturnValueOnce(new Promise((_, reject) => { fail = reject }))
    .mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  const buttons = wrapper.findAll('[title="common.edit"]')
  await buttons[0]!.trigger('click')
  await wrapper.get('#announcement-form textarea').setValue('save A')
  await wrapper.get('#announcement-form').trigger('submit')
  await wrapper.findAll('button').find(button => button.text() === 'common.cancel')!.trigger('click')
  await buttons[1]!.trigger('click')
  await wrapper.get('#announcement-form textarea').setValue('save B')
  await wrapper.get('#announcement-form').trigger('submit')
  fail(new Error('old request failed'))
  await flushPromises()
  expect(wrapper.find('[role="alert"]').exists()).toBe(false)
  expect(wrapper.get('button[form="announcement-form"]').attributes('disabled')).toBeDefined()
  await wrapper.get('#announcement-form').trigger('submit')
  expect(update).toHaveBeenCalledTimes(2)
  expect(update).toHaveBeenLastCalledWith(2, { content: 'save B' })
  finish({})
  await flushPromises()
  expect(wrapper.find('#announcement-form').exists()).toBe(false)
})
