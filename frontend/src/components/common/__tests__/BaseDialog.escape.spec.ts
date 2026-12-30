import { afterEach, describe, expect, it } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import BaseDialog from '../BaseDialog.vue'

enableAutoUnmount(afterEach)
const pressEscape = () => document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))

describe('stacked dialog Escape handling', () => {
  it('closes only the most recently opened dialog, then allows the parent to close', async () => {
    const parent = mount(BaseDialog, { props: { show: true, title: 'Parent' } })
    const child = mount(BaseDialog, { props: { show: true, title: 'Child' } })
    pressEscape()
    expect(child.emitted('close')).toHaveLength(1)
    expect(parent.emitted('close')).toBeUndefined()
    await child.setProps({ show: false })
    pressEscape()
    expect(parent.emitted('close')).toHaveLength(1)
  })

  it('does not dismiss a parent behind a child that disallows Escape', () => {
    const parent = mount(BaseDialog, { props: { show: true, title: 'Parent' } })
    const child = mount(BaseDialog, { props: { show: true, title: 'Child', closeOnEscape: false } })
    pressEscape()
    expect(child.emitted('close')).toBeUndefined()
    expect(parent.emitted('close')).toBeUndefined()
    child.unmount()
    pressEscape()
    expect(parent.emitted('close')).toHaveLength(1)
  })

  it('sets tabindex="-1" and traps Tab focus within BaseDialog', async () => {
    const wrapper = mount(BaseDialog, {
      props: { show: true, title: 'Trap Test' },
      slots: {
        default: '<div><button id="dlg-btn-1" type="button">First Action</button><button id="dlg-btn-2" type="button">Last Action</button></div>',
      },
      global: { stubs: { transition: true, Icon: true } },
      attachTo: document.body,
    })
    await nextTick()
    const firstBtn = document.getElementById('dlg-btn-1') as HTMLButtonElement | null
    expect(firstBtn).not.toBeNull()
    const content = firstBtn!.closest<HTMLElement>('.modal-content')!
    expect(content.getAttribute('tabindex')).toBe('-1')
    const buttons = content.querySelectorAll<HTMLButtonElement>('button')
    expect(buttons.length).toBeGreaterThanOrEqual(2)
    const first = buttons[0]
    const last = buttons[buttons.length - 1]
    last.focus()
    last.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true }))
    expect(document.activeElement).toBe(first)
    first.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, shiftKey: true }))
    expect(document.activeElement).toBe(last)
    wrapper.unmount()
  })
})
