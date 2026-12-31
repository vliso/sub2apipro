import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import LocaleSwitcher from '../LocaleSwitcher.vue'

const { setLocale } = vi.hoisted(() => ({ setLocale: vi.fn() }))

vi.mock('@/i18n', () => ({
  setLocale,
  availableLocales: [
    { code: 'en', name: 'English', flag: '🇺🇸' },
    { code: 'zh', name: '中文', flag: '🇨🇳' }
  ]
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: 'zh' }, t: (key: string) => key }) }))

const reload = vi.fn()

const mountSwitcher = () =>
  mount(LocaleSwitcher, { global: { stubs: { Icon: true, transition: false } } })

const choose = async (wrapper: ReturnType<typeof mountSwitcher>, name: string) => {
  await wrapper.get('button').trigger('click')
  const option = wrapper.findAll('button').find((button) => button.text().includes(name))
  await option!.trigger('click')
  await flushPromises()
}

describe('LocaleSwitcher', () => {
  beforeEach(() => {
    setLocale.mockReset().mockResolvedValue('saved')
    reload.mockReset()
    vi.stubGlobal('location', { ...window.location, reload })
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  // 分组名称等内容由后端按请求语言返回，已加载的数据要靠整页刷新换成新语言
  it('reloads the page after switching to another language', async () => {
    const wrapper = mountSwitcher()

    await choose(wrapper, 'English')

    expect(setLocale).toHaveBeenCalledWith('en')
    expect(reload).toHaveBeenCalledTimes(1)
    expect(setLocale.mock.invocationCallOrder[0]).toBeLessThan(reload.mock.invocationCallOrder[0])
  })

  it('does nothing when the current language is chosen again', async () => {
    const wrapper = mountSwitcher()

    await choose(wrapper, '中文')

    expect(setLocale).not.toHaveBeenCalled()
    expect(reload).not.toHaveBeenCalled()
  })

  it('opens above the mobile drawer control and supports keyboard dismissal', async () => {
    const wrapper = mountSwitcher()
    await wrapper.setProps({ placement: 'top' })
    const toggle = wrapper.get('button')
    await toggle.trigger('click')
    expect(wrapper.get('.vsve-glass-popover').classes()).toContain('bottom-full')
    await toggle.trigger('keydown', { key: 'Escape' })
    expect(toggle.attributes('aria-expanded')).toBe('false')
  })

  it('keeps the current content when loading fails and allows another attempt', async () => {
    setLocale.mockRejectedValueOnce(new Error('unavailable'))
    const wrapper = mountSwitcher()
    await choose(wrapper, 'English')
    expect(wrapper.get('[role="alert"]').text()).toBe('portal.nav.languageError')
    expect(reload).not.toHaveBeenCalled()
    await wrapper.findAll('button')[1].trigger('click')
    await flushPromises()
    expect(reload).toHaveBeenCalledOnce()
  })

  it.each(['temporary', 'ignored'])('does not reload for a %s selection', async result => {
    setLocale.mockResolvedValue(result)
    await choose(mountSwitcher(), 'English')
    expect(reload).not.toHaveBeenCalled()
  })
})
