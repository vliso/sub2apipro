import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import AccountTableActions from '../AccountTableActions.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

describe('AccountTableActions', () => {
  it('labels the icon-only refresh button and disables it while loading', async () => {
    const wrapper = mount(AccountTableActions, { props: { loading: true } })
    const refresh = wrapper.get('button[aria-label="common.refresh"]')
    expect(refresh.attributes('title')).toBe('common.refresh')
    expect(refresh.attributes('disabled')).toBeDefined()
    await refresh.trigger('click')
    expect(wrapper.emitted('refresh')).toBeUndefined()

    await wrapper.setProps({ loading: false })
    await refresh.trigger('click')
    expect(wrapper.emitted('refresh')).toHaveLength(1)
    await wrapper.get('button.btn-primary').trigger('click')
    expect(wrapper.emitted('create')).toHaveLength(1)
  })
})
