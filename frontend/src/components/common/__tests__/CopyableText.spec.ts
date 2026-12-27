import { describe, expect, it, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import CopyableText from '../CopyableText.vue'

const { copyToClipboardMock } = vi.hoisted(() => ({
  copyToClipboardMock: vi.fn()
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copied: { value: false },
    copyToClipboard: copyToClipboardMock
  })
}))

describe('CopyableText', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders full text with title tooltip and copies on button click', async () => {
    const longModel = 'anthropic/claude-opus-4-5-20251101-thinking-high'
    const wrapper = mount(CopyableText, {
      props: { text: longModel },
      global: { stubs: { Icon: true } }
    })

    expect(wrapper.text()).toContain(longModel)
    expect(wrapper.find(`[title="${longModel}"]`).exists()).toBe(true)

    await wrapper.find('[data-testid="copyable-text-btn"]').trigger('click')
    expect(copyToClipboardMock).toHaveBeenCalledWith(longModel)
  })
})
