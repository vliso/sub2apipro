import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import PromoCodesView from '../PromoCodesView.vue'

const { list, getUsages, update, showError } = vi.hoisted(() => ({
  list: vi.fn(), getUsages: vi.fn(), update: vi.fn(), showError: vi.fn()
}))
vi.mock('@/api/admin', () => ({ adminAPI: { promo: { list, getUsages, update } } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError, showSuccess: vi.fn() }) }))
vi.mock('@/composables/useSiteCurrency', () => ({ formatSiteMoney: String }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key })
}))

const expiresAt = '2031-02-02T13:30:45Z'
const rows = [1, 2].map(id => ({
  id, code: 'XYZ' + id, status: 'active', bonus_amount: 1, max_uses: 0, expires_at: expiresAt
}))

function usageResult(id: number) {
  return {
    items: [{ id, user: { email: 'user' + id + '@example.com' }, used_at: expiresAt, bonus_amount: 2 }],
    total: 1
  }
}

function mountView() {
  return mount(PromoCodesView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: { template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>' },
        DataTable: { props: ['data'], template: '<div><slot v-for="row in data" name="cell-actions" :row="row"/></div>' },
        BaseDialog: { props: ['show'], template: '<section v-if="show"><slot /><slot name="footer" /></section>' },
        Pagination: true, Select: true, ConfirmDialog: true, Icon: true
      }
    }
  })
}

let wrapper: ReturnType<typeof mountView>
beforeEach(async () => {
  vi.clearAllMocks()
  list.mockResolvedValue({ items: rows, total: 300 })
  wrapper = mountView()
  await flushPromises()
})
afterEach(() => wrapper.unmount())

it('shows the most recently opened code usages', async () => {
  const handlers = wrapper.findAll('[title="admin.promo.viewUsages"]')
  let finish!: (value: unknown) => void
  getUsages.mockReturnValueOnce(new Promise(resolve => { finish = resolve })).mockResolvedValueOnce(usageResult(2))
  await handlers[0]!.trigger('click')
  await wrapper.get('section button').trigger('click')
  await handlers[1]!.trigger('click')
  await flushPromises()
  expect(wrapper.get('section').text()).toContain('user2@example.com')
  finish(usageResult(1))
  await flushPromises()
  expect(wrapper.get('section').text()).toContain('user2@example.com')
})

it('starts status filtering on first page', async () => {
  wrapper.getComponent({ name: 'Pagination' }).vm.$emit('update:page', 3)
  await flushPromises()
  const filter = wrapper.getComponent({ name: 'Select' })
  filter.vm.$emit('update:modelValue', 'disabled')
  filter.vm.$emit('change')
  await flushPromises()
  expect(list.mock.lastCall?.[2].status).toBe('disabled')
  expect(list.mock.lastCall?.[0]).toBe(1)
})

it('preserves expiration seconds on editing notes only', async () => {
  await wrapper.get('[title="common.edit"]').trigger('click')
  await wrapper.get('#edit-promo-form textarea').setValue('new notes')
  await wrapper.get('#edit-promo-form').trigger('submit')
  await flushPromises()
  expect(update.mock.lastCall?.[1].notes).toBe('new notes')
  expect(update.mock.lastCall?.[1].expires_at).toBeUndefined()
})

it('explicitly clears expiration using zero', async () => {
  await wrapper.get('[title="common.edit"]').trigger('click')
  await wrapper.get('#edit-promo-form input[type="datetime-local"]').setValue('')
  await wrapper.get('#edit-promo-form').trigger('submit')
  await flushPromises()
  expect(update.mock.lastCall?.[1].expires_at).toBe(0)
})

it('shows an error and clears old items when next usage load fails', async () => {
  const handlers = wrapper.findAll('[title="admin.promo.viewUsages"]')
  getUsages.mockResolvedValueOnce(usageResult(1))
    .mockRejectedValueOnce(new Error('test request failed'))
  await handlers[0]!.trigger('click')
  await flushPromises()
  expect(wrapper.get('section').text()).toContain('user1@example.com')
  await wrapper.get('section button').trigger('click')
  await handlers[1]!.trigger('click')
  await flushPromises()
  expect(wrapper.get('section').text()).not.toContain('user1@example.com')
  expect(showError).toHaveBeenCalledOnce()
})

it('ignores a failed usage request after closing the dialog', async () => {
  let fail!: (error: Error) => void
  getUsages.mockReturnValueOnce(new Promise((_, reject) => { fail = reject }))
  await wrapper.get('[title="admin.promo.viewUsages"]').trigger('click')
  await wrapper.get('section button').trigger('click')
  fail(new Error('stale usage request'))
  await flushPromises()
  expect(showError).not.toHaveBeenCalled()
  expect(wrapper.find('section').exists()).toBe(false)
})

it('submits a changed expiration in local time', async () => {
  const value = '2032-09-14T10:20'
  await wrapper.get('[title="common.edit"]').trigger('click')
  await wrapper.get('#edit-promo-form input[type="datetime-local"]').setValue(value)
  await wrapper.get('#edit-promo-form').trigger('submit')
  await flushPromises()
  expect(update.mock.lastCall?.[1].expires_at).toBe(new Date(2032, 8, 14, 10, 20).getTime() / 1000)
})
