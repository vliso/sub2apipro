import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import AccountsView from '../AccountsView.vue'

const { listAccounts, updateSortOrder, showError, showSuccess } = vi.hoisted(() => ({
  listAccounts: vi.fn(),
  updateSortOrder: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: {
      list: listAccounts,
      listWithEtag: vi.fn(),
      updateSortOrder,
      getBatchTodayStats: vi.fn().mockResolvedValue({ stats: {} }),
      getUpstreamBillingProbeSettings: vi.fn().mockResolvedValue({ enabled: true, interval_minutes: 30 }),
      delete: vi.fn(),
      batchClearError: vi.fn(),
      batchRefresh: vi.fn(),
      toggleSchedulable: vi.fn()
    },
    proxies: { getAllWithCount: vi.fn().mockResolvedValue([]) },
    groups: { getAll: vi.fn().mockResolvedValue([]) }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError, showSuccess, showInfo: vi.fn() })
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ token: 'test-token', isSimpleMode: false })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key })
  }
})

const DataTableStub = {
  props: ['columns', 'data', 'rowDraggable'],
  emits: ['sort', 'reorder'],
  template: `
    <div data-test="data-table" :data-draggable="String(Boolean(rowDraggable))">
      <div class="columns">
        <span v-for="column in columns" :key="column.key" :data-column="column.key" />
      </div>
      <div v-for="(row, index) in data" :key="row.id" :data-row-id="row.id">
        <slot name="cell-sort_order" :row="row" :value="row.sort_order" :index="index" />
        <span data-test="row-name">{{ row.name }}</span>
      </div>
      <button data-test="trigger-reorder" @click="$emit('reorder', { oldIndex: 2, newIndex: 0 })" />
      <button data-test="sort-by-name" @click="$emit('sort', 'name', 'asc')" />
    </div>
  `
}

function mountView() {
  return mount(AccountsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: {
          template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>'
        },
        DataTable: DataTableStub,
        AccountTableActions: { template: '<div><slot name="after" /></div>' },
        AccountTableFilters: true,
        AccountBulkActionsBar: true,
        Pagination: true,
        ConfirmDialog: true,
        AccountActionMenu: true,
        ImportDataModal: true,
        ReAuthAccountModal: true,
        AccountTestModal: true,
        AccountStatsModal: true,
        ScheduledTestsPanel: true,
        SyncFromCrsModal: true,
        TempUnschedStatusModal: true,
        ErrorPassthroughRulesModal: true,
        TLSFingerprintProfilesModal: true,
        CreateAccountModal: true,
        EditAccountModal: true,
        BulkEditAccountModal: true,
        PlatformTypeBadge: true,
        AccountCapacityCell: true,
        AccountStatusIndicator: true,
        AccountTodayStatsCell: true,
        AccountGroupsCell: true,
        AccountUsageCell: true,
        HelpTooltip: true,
        Icon: true,
        Teleport: true
      }
    }
  })
}

const sampleAccounts = [
  { id: 2, name: 'deepseek', sort_order: 1, platform: 'deepseek', type: 'apikey', status: 'active', priority: 50, concurrency: 10, schedulable: true },
  { id: 5, name: 'claude-pro', sort_order: 2, platform: 'anthropic', type: 'oauth', status: 'active', priority: 50, concurrency: 10, schedulable: true },
  { id: 9, name: 'openai-main', sort_order: 3, platform: 'openai', type: 'apikey', status: 'active', priority: 50, concurrency: 10, schedulable: true }
]

describe('admin AccountsView drag-and-drop sort_order', () => {
  beforeEach(() => {
    localStorage.clear()
    showError.mockReset()
    showSuccess.mockReset()
    updateSortOrder.mockReset().mockResolvedValue({ message: 'ok' })
    listAccounts.mockReset().mockResolvedValue({
      items: sampleAccounts.map(item => ({ ...item })),
      total: sampleAccounts.length,
      page: 1,
      page_size: 20,
      pages: 1
    })
  })

  it('hides raw DB id by default, requests sort_order asc, and displays continuous 1..N numbers', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(listAccounts).toHaveBeenCalledWith(
      1,
      20,
      expect.objectContaining({ sort_by: 'sort_order', sort_order: 'asc' }),
      expect.any(Object)
    )
    expect(wrapper.find('[data-column="id"]').exists()).toBe(false)
    expect(wrapper.find('[data-column="sort_order"]').exists()).toBe(true)
    expect(wrapper.get('[data-test="data-table"]').attributes('data-draggable')).toBe('true')

    // Even with gapped DB IDs (2, 5, 9), UI shows clean continuous 1, 2, 3
    const numbers = wrapper.findAll('[data-test="account-seq-number"]').map(el => el.text().trim())
    expect(numbers).toEqual(['1', '2', '3'])
  })

  it('optimistically reorders rows and persists sequential sort_order values', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-test="trigger-reorder"]').trigger('click')
    await flushPromises()

    expect(updateSortOrder).toHaveBeenCalledWith([
      { id: 9, sort_order: 1 },
      { id: 2, sort_order: 2 },
      { id: 5, sort_order: 3 }
    ])
    const names = wrapper.findAll('[data-test="row-name"]').map(el => el.text().trim())
    expect(names).toEqual(['openai-main', 'deepseek', 'claude-pro'])
    expect(showSuccess).toHaveBeenCalledWith('admin.accounts.dragSort.updated')
  })

  it('rolls back order and shows error toast when updateSortOrder fails', async () => {
    updateSortOrder.mockRejectedValueOnce(new Error('network error'))
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-test="trigger-reorder"]').trigger('click')
    await flushPromises()

    const names = wrapper.findAll('[data-test="row-name"]').map(el => el.text().trim())
    expect(names).toEqual(['deepseek', 'claude-pro', 'openai-main'])
    expect(showError).toHaveBeenCalled()
  })

  it('disables drag sorting when sorted by another column', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.get('[data-test="data-table"]').attributes('data-draggable')).toBe('true')

    await wrapper.get('[data-test="sort-by-name"]').trigger('click')
    await flushPromises()

    expect(wrapper.get('[data-test="data-table"]').attributes('data-draggable')).toBe('false')
  })
})
