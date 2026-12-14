import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { useAppStore } from '@/stores'
import VsveBrandMark from '@/components/common/VsveBrandMark.vue'

describe('shared site logo sanitization', () => {
  beforeEach(() => { setActivePinia(createPinia()) })
  it('rejects executable URLs in all logo variants', () => {
    const app = useAppStore()
    app.siteLogo = 'javascript:alert(1)'
    app.siteLogoLight = 'javascript:alert(2)'
    app.siteLogoDark = 'javascript:alert(3)'
    const wrapper = mount(VsveBrandMark)
    expect(wrapper.get('img').attributes('src')).not.toContain('javascript:')
  })
  it('preserves local brand assets', () => {
    const app = useAppStore()
    app.siteLogo = '/brand/custom.png'
    app.siteLogoLight = '/brand/custom.png'
    app.siteLogoDark = '/brand/custom.png'
    const wrapper = mount(VsveBrandMark)
    expect(wrapper.get('img').attributes('src')).toBe('/brand/custom.png')
  })
})
