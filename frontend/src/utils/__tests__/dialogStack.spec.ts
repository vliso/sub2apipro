import { afterEach, describe, expect, it, vi } from 'vitest'
import { getTopDialogElement, isTopDialog, registerDialog } from '../dialogStack'

const cleanup: Array<() => void> = []
function mountLayer(zIndex: number, trapFocus = true) {
  const el = document.createElement('div')
  el.innerHTML = '<button>First</button><button disabled>Disabled</button><button>Last</button>'
  document.body.append(el)
  const onEscape = vi.fn()
  const release = registerDialog({ element: () => el, zIndex, trapFocus, onEscape })
  cleanup.push(() => { release(); el.remove() })
  return { el, onEscape, release }
}

afterEach(() => { cleanup.splice(0).reverse().forEach(fn => fn()) })

describe('dialog stack', () => {
  it('dispatches Escape once to the visible top layer regardless of mount order', () => {
    const auth = mountLayer(70)
    const child = mountLayer(140)
    const background = mountLayer(50, false)
    child.onEscape.mockImplementation(child.release)
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(child.onEscape).toHaveBeenCalledOnce()
    expect(auth.onEscape).not.toHaveBeenCalled()
    expect(background.onEscape).not.toHaveBeenCalled()
    expect(isTopDialog(auth.el)).toBe(true)
    expect(document.body.classList.contains('modal-open')).toBe(true)
  })

  it('wraps Tab in both directions only within the active layer', () => {
    mountLayer(70)
    const child = mountLayer(140)
    const [first, , last] = child.el.querySelectorAll('button')
    last.focus()
    last.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true }))
    expect(document.activeElement).toBe(first)
    first.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, shiftKey: true }))
    expect(document.activeElement).toBe(last)
  })

  it('leaves consumed events, composing keys and portalled listboxes to their owner', () => {
    const auth = mountLayer(70)
    const event = new KeyboardEvent('keydown', { key: 'Escape', cancelable: true })
    event.preventDefault()
    document.dispatchEvent(event)
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', isComposing: true }))
    const list = document.createElement('div')
    list.setAttribute('role', 'listbox')
    document.body.append(list)
    cleanup.push(() => list.remove())
    list.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    expect(auth.onEscape).not.toHaveBeenCalled()
  })

  it('skips controls inside display:none ancestors during Tab wrap and exposes getTopDialogElement', () => {
    const el = document.createElement('div')
    el.innerHTML = '<button id="first">First</button><div style="display: none"><button id="hidden-child">Hidden</button></div><button id="last">Last</button>'
    document.body.append(el)
    const release = registerDialog({ element: () => el, zIndex: 100, trapFocus: true })
    cleanup.push(() => { release(); el.remove() })

    expect(getTopDialogElement()).toBe(el)
    const first = el.querySelector<HTMLButtonElement>('#first')!
    const last = el.querySelector<HTMLButtonElement>('#last')!
    last.focus()
    last.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true }))
    expect(document.activeElement).toBe(first)
    first.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, shiftKey: true }))
    expect(document.activeElement).toBe(last)
  })
})
