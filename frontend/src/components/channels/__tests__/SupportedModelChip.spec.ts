import { nextTick } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import SupportedModelChip from '../SupportedModelChip.vue'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key })
  }
})

describe('SupportedModelChip', () => {
  const model = { name: 'openrouter/google/gemini-2.5-pro', platform: 'openai', pricing: null }

  it('shows the product and routing platform separately, then closes on a second tap or outside press', async () => {
    const wrapper = mount(SupportedModelChip, { attachTo: document.body, props: { model } })
    try {
      const trigger = wrapper.get('button')
      expect(trigger.get('svg').attributes('data-brand')).toBe('gemini')
      await trigger.trigger('pointerenter', { pointerType: 'touch' })
      expect(trigger.attributes('aria-expanded')).toBe('false')
      await trigger.trigger('click')
      const panel = document.getElementById(trigger.attributes('aria-describedby'))!
      expect(panel.querySelector('svg')?.getAttribute('data-brand')).toBe('gemini')
      expect(panel.textContent).toContain('openai')
      await trigger.trigger('click')
      expect(panel.isConnected).toBe(false)
      await trigger.trigger('click')
      document.body.dispatchEvent(new Event('pointerdown', { bubbles: true }))
      await nextTick()
      expect(trigger.attributes('aria-expanded')).toBe('false')
    } finally {
      wrapper.unmount()
    }
  })

  it('fits the visual viewport, scrolls with the keyboard and dismisses on Escape without moving focus', async () => {
    const viewport = Object.assign(new EventTarget(), { width: 290, height: 160, offsetTop: 10, offsetLeft: 4 })
    vi.stubGlobal('visualViewport', viewport)
    const wrapper = mount(SupportedModelChip, { attachTo: document.body, props: { model } })
    try {
      const trigger = wrapper.get('button')
      vi.spyOn(trigger.element, 'getBoundingClientRect').mockReturnValue(new DOMRect(212, 110, 75, 30))
      trigger.element.focus()
      await nextTick()
      const panel = document.querySelector<HTMLElement>('[role="tooltip"]')!
      Object.defineProperties(panel, { scrollHeight: { value: 420 }, clientHeight: { value: 88 } })
      viewport.dispatchEvent(new Event('resize'))
      expect(panel.style.left).toBe('12px')
      expect(panel.style.width).toBe('274px')
      expect(panel.style.maxHeight).toBe('88px')
      await trigger.trigger('keydown', { key: 'PageDown' })
      expect(panel.scrollTop).toBe(88)
      await trigger.trigger('keydown', { key: 'Escape' })
      expect(document.activeElement).toBe(trigger.element)
      expect(trigger.attributes('aria-expanded')).toBe('false')
      expect(panel.isConnected).toBe(false)
    } finally {
      wrapper.unmount()
      vi.unstubAllGlobals()
    }
  })

  it.each(['availableChannels.pricing', 'admin.availableChannels.pricing'])(
    'shows video prices per second using %s translations',
    async (pricingKeyPrefix) => {
      const wrapper = mount(SupportedModelChip, {
        attachTo: document.body,
        props: {
          pricingKeyPrefix,
          model: {
            name: 'video-test',
            platform: '',
            pricing: {
              billing_mode: 'video',
              input_price: null,
              output_price: null,
              cache_write_price: null,
              cache_read_price: null,
              image_input_price: null,
              image_output_price: null,
              per_request_price: 0.05,
              intervals: [
                { tier_label: '480p', min_tokens: 0, max_tokens: null, input_price: null, output_price: null, cache_write_price: null, cache_read_price: null, per_request_price: 0 },
                { tier_label: '720p', min_tokens: 0, max_tokens: null, input_price: null, output_price: null, cache_write_price: null, cache_read_price: null, per_request_price: 0.12 }
              ]
            }
          }
        }
      })
      try {
        await wrapper.get('button').trigger('pointerenter', { pointerType: 'mouse' })
        await nextTick()
        const tooltip = document.body.querySelector('[role="tooltip"]')
        expect(tooltip?.textContent).toContain(`${pricingKeyPrefix}.billingModeVideo`)
        expect(tooltip?.textContent).toContain(`${pricingKeyPrefix}.videoPrice`)
        expect(tooltip?.textContent).toContain(`$0.05 ${pricingKeyPrefix}.unitPerSecond`)
        expect(tooltip?.textContent).toContain('480p')
        expect(tooltip?.textContent).toContain(`$0 ${pricingKeyPrefix}.unitPerSecond`)
        expect(tooltip?.textContent).toContain('720p')
        expect(tooltip?.textContent).toContain(`$0.12 ${pricingKeyPrefix}.unitPerSecond`)
        const model = wrapper.props('model')
        await wrapper.setProps({
          model: { ...model, pricing: { ...model.pricing!, per_request_price: null } }
        })
        expect(tooltip?.textContent).not.toContain(`${pricingKeyPrefix}.videoPrice`)
        expect(tooltip?.textContent).toContain(`$0.12 ${pricingKeyPrefix}.unitPerSecond`)
        await wrapper.setProps({
          model: { ...model, pricing: { ...model.pricing!, per_request_price: 0 } }
        })
        expect(tooltip?.textContent).toContain(`${pricingKeyPrefix}.videoPrice`)
        expect(wrapper.findComponent({ name: 'PricingRow' }).text()).toContain(`$0 ${pricingKeyPrefix}.unitPerSecond`)
      } finally {
        wrapper.unmount()
      }
    }
  )

  it('仅配置区间倍率时按基础价展示 token 档位', async () => {
    const wrapper = mount(SupportedModelChip, {
      attachTo: document.body,
      props: {
        model: {
          name: 'gpt-test',
          platform: '',
          pricing: {
            billing_mode: 'token',
            input_price: 10e-6,
            output_price: 50e-6,
            cache_write_price: null,
            cache_read_price: null,
            image_input_price: null,
            image_output_price: null,
            per_request_price: null,
            intervals: [{
              min_tokens: 272000,
              max_tokens: null,
              input_price: null,
              output_price: null,
              cache_write_price: null,
              cache_read_price: null,
              input_multiplier: 2,
              output_multiplier: 1.5,
              per_request_price: null
            }]
          }
        },
        showPlatform: false
      }
    })

    await wrapper.get('button').trigger('pointerenter', { pointerType: 'mouse' })
    await nextTick()

    expect(document.body.textContent).toContain('$20 / $75')
    wrapper.unmount()
  })
})
