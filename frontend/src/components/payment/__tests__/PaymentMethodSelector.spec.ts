import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import PaymentMethodSelector from '@/components/payment/PaymentMethodSelector.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, fallback?: string) => fallback ?? key,
  }),
}))

describe('PaymentMethodSelector', () => {
  it('wraps large custom method collections without letting labels widen the selector', () => {
    const methods = Array.from({ length: 12 }, (_, index) => ({
      type: `custom_${index}`,
      display_name: `CUSTOM_PAYMENT_METHOD_${index}`,
      fee_rate: 0,
      available: true,
    }))

    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'custom_0',
        methods,
      },
    })

    const grid = wrapper.get('[data-testid="payment-method-grid"]')
    expect(grid.classes()).toEqual(expect.arrayContaining(['grid', 'grid-cols-1', 'sm:grid-cols-2']))
    expect(grid.classes()).not.toContain('sm:flex')

    const buttons = wrapper.findAll('button')
    expect(buttons).toHaveLength(methods.length)
    expect(buttons.every(button => button.classes().includes('min-w-0'))).toBe(true)
    expect(buttons.every((button, index) => button.attributes('title') === methods[index].display_name)).toBe(true)
    expect(wrapper.findAll('[data-testid="payment-method-label"]').every(label => label.classes().includes('truncate'))).toBe(true)
  })

  it('shows the configured display name for custom EasyPay methods', () => {
    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'ldc',
        methods: [{ type: 'ldc', display_name: 'LDC Pay', fee_rate: 0, available: true }],
      },
    })

    expect(wrapper.text()).toContain('LDC Pay')
    expect(wrapper.text()).not.toContain('ldc')
    expect(wrapper.text()).not.toContain('payment.methods.ldc')
  })

  it('uses the generic selected style for custom methods that contain built-in names', () => {
    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'card_alipay',
        methods: [{ type: 'card_alipay', display_name: 'Card Pay', fee_rate: 0, available: true }],
      },
    })

    const button = wrapper.get('button')
    expect(button.classes()).toContain('border-gray-950')
    expect(button.classes()).not.toContain('border-[#02A9F1]')
  })

  it('preserves provider-ordered method_options without re-grouping and renders 3 columns on desktop', async () => {
    const methods = [
      { key: '1:wxpay', provider_instance_id: 1, type: 'wxpay', fee_rate: 0, available: true },
      { key: '1:alipay', provider_instance_id: 1, type: 'alipay', fee_rate: 0, available: true },
      { key: '2:wxpay', provider_instance_id: 2, type: 'wxpay', fee_rate: 0, available: true },
      { key: '2:alipay', provider_instance_id: 2, type: 'alipay', fee_rate: 0, available: true },
      { key: '2:qqpay', provider_instance_id: 2, type: 'qqpay', display_name: 'QQ Pay', fee_rate: 0, available: true },
    ]

    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: '1:wxpay',
        methods,
        preserveOrder: true,
      },
    })

    const grid = wrapper.get('[data-testid="payment-method-grid"]')
    expect(grid.classes()).toContain('lg:grid-cols-3')

    const labels = wrapper.findAll('[data-testid="payment-method-label"]').map(el => el.text())
    expect(labels).toEqual(['wxpay', 'alipay', 'wxpay', 'alipay', 'QQ Pay'])

    const buttons = wrapper.findAll('button')
    await buttons[2].trigger('click')
    expect(wrapper.emitted('select')).toEqual([['2:wxpay']])
  })
})
