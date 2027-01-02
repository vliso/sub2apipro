import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

import AccountBulkActionsBar from '../AccountBulkActionsBar.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key
  })
}))

describe('AccountBulkActionsBar', () => {
  it('allows selecting all results before any row is selected', async () => {
    const wrapper = mount(AccountBulkActionsBar, {
      props: {
        selectedIds: [],
        totalResults: 45,
        selectingAll: false,
        allResultsSelected: false
      }
    })

    const button = wrapper.findAll('button').find(item =>
      item.text().includes('admin.accounts.bulkActions.selectAllResults')
    )

    expect(button).toBeDefined()
    await button!.trigger('click')
    expect(wrapper.emitted('select-all-results')).toHaveLength(1)
  })

  it('preserves the upstream billing probe action from v0.1.166', async () => {
    const wrapper = mount(AccountBulkActionsBar, {
      props: {
        selectedIds: [1],
        totalResults: 45,
        selectingAll: false,
        allResultsSelected: false
      }
    })

    const button = wrapper.findAll('button').find(item =>
      item.text().includes('admin.accounts.bulkActions.probeUpstreamBilling')
    )

    expect(button).toBeDefined()
    await button!.trigger('click')
    expect(wrapper.emitted('probe-upstream-billing')).toHaveLength(1)
  })

  it('keeps selection and scheduling actions distinct while the toolbar wraps', async () => {
    const wrapper = mount(AccountBulkActionsBar, {
      props: { selectedIds: [19, 42], totalResults: 45, selectingAll: false, allResultsSelected: false }
    })
    const actions = {
      'bulkActions.selectCurrentPage': 'select-page',
      'bulkActions.clear': 'clear',
      'bulkActions.delete': 'delete',
      'bulkActions.resetStatus': 'reset-status',
      'bulkActions.refreshToken': 'refresh-token',
      'bulkActions.edit': 'edit-selected',
      'bulkEdit.submit': 'edit-filtered'
    }
    const findButton = (key: string) => wrapper.findAll('button').find(button => button.text() === `admin.accounts.${key}`)!
    for (const [key, event] of Object.entries(actions)) {
      await findButton(key).trigger('click')
      expect(wrapper.emitted(event)).toHaveLength(1)
    }
    await findButton('bulkActions.enableScheduling').trigger('click')
    await findButton('bulkActions.disableScheduling').trigger('click')
    expect(wrapper.emitted('toggle-schedulable')).toEqual([[true], [false]])
    await wrapper.setProps({ selectingAll: true })
    expect(findButton('bulkActions.selectingAll').element.disabled).toBe(true)
  })
})
