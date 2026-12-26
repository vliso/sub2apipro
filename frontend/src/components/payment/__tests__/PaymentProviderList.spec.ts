import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import PaymentProviderList from '../PaymentProviderList.vue'
import type { ProviderInstance } from '@/types/payment'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

const instance = (id: number, name: string): ProviderInstance => ({
  id, name, provider_key: 'easypay', config: {}, supported_types: [],
  enabled: false, payment_mode: '', refund_enabled: false, allow_user_refund: false,
  limits: '', sort_order: id
})

describe('payment provider management', () => {
  it('allows removal with the type off and keeps the remaining stable IDs without row numbers', async () => {
    const first = instance(41, 'Old')
    const second = instance(99, 'Next')
    const wrapper = mount(PaymentProviderList, {
      props: {
        providers: [first, second], loading: false, canCreate: false,
        enabledPaymentTypes: [], allPaymentTypes: [], redirectLabel: 'Redirect'
      },
      global: { stubs: { Icon: true, VueDraggable: { template: '<div><slot /></div>' } } }
    })
    expect(wrapper.find('.tabular-nums').exists()).toBe(false)
    expect(wrapper.findAll('.drag-handle')).toHaveLength(2)
    expect(wrapper.get('fieldset').attributes('disabled')).toBeDefined()
    const remove = wrapper.findAll('button').find(b => b.text() === 'common.delete')!
    expect(remove.element.matches(':disabled')).toBe(false)
    expect(remove.element.closest('.pointer-events-none')).toBeNull()
    await remove.trigger('click')
    expect(wrapper.emitted('delete')).toEqual([[first]])
    await wrapper.setProps({ providers: [second], enabledPaymentTypes: ['easypay'] })
    expect(wrapper.text()).not.toContain('Old')
    expect(wrapper.text()).toContain('Next')
    expect(wrapper.get('fieldset').attributes('disabled')).toBeUndefined()
    expect(wrapper.findAll('.drag-handle')).toHaveLength(1)
    wrapper.unmount()
  })
})
