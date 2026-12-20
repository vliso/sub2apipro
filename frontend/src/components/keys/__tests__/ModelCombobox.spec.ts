import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import ModelCombobox from '../ModelCombobox.vue'
import zhMessages from '@/i18n/locales/zh'

const i18n = createI18n({
  legacy: false,
  locale: 'zh',
  messages: { zh: zhMessages },
})

const options = [
  { name: 'gpt-6.1-sol', platform: 'openai' },
  { name: 'gpt-5.4', platform: 'openai' },
  { name: 'gpt-5-mini', platform: 'openai' },
]

describe('ModelCombobox', () => {
  it('shows all sibling models when focused with an already selected value', async () => {
    const wrapper = mount(ModelCombobox, {
      props: { modelValue: 'gpt-6.1-sol', options },
      global: { plugins: [i18n] },
    })

    await wrapper.get('input').trigger('focus')
    expect(wrapper.findAll('[role="option"]')).toHaveLength(3)
  })

  it('does not overwrite a custom typed model on Enter unless an option was explicitly navigated to', async () => {
    const wrapper = mount(ModelCombobox, {
      props: { modelValue: 'gpt-5', options },
      global: { plugins: [i18n] },
    })

    const input = wrapper.get('input')
    await input.trigger('focus')
    await input.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()

    // Explicit ArrowDown + Enter selects the highlighted option
    await input.trigger('keydown', { key: 'ArrowDown' })
    await input.trigger('keydown', { key: 'ArrowDown' })
    await input.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['gpt-6.1-sol'])
  })

  it('shows empty state when typed query matches no models while preserving custom input', async () => {
    const wrapper = mount(ModelCombobox, {
      props: { modelValue: 'custom-xyz-999', options },
      global: { plugins: [i18n] },
    })

    const input = wrapper.get('input')
    await input.setValue('custom-xyz-999')
    expect(wrapper.findAll('[role="option"]')).toHaveLength(0)
    expect(wrapper.find('[data-test="model-combobox-empty"]').exists()).toBe(true)
    expect(wrapper.get('[data-test="model-combobox-empty"]').text()).toContain('没有匹配的模型')
  })
})
