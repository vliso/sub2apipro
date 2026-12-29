import fs from 'node:fs'
import path from 'node:path'
import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import VsveTargetCursor from '../VsveTargetCursor.vue'

function stubRect(el: HTMLElement, rect: Partial<DOMRect>) {
  const fullRect = {
    x: rect.left ?? 100,
    y: rect.top ?? 100,
    left: rect.left ?? 100,
    top: rect.top ?? 100,
    width: rect.width ?? 120,
    height: rect.height ?? 40,
    right: (rect.left ?? 100) + (rect.width ?? 120),
    bottom: (rect.top ?? 100) + (rect.height ?? 40),
    toJSON: () => ({}),
  } as DOMRect
  el.getBoundingClientRect = () => fullRect
  el.getClientRects = () => [fullRect] as unknown as DOMRectList
  return fullRect
}

function createRafHarness() {
  const callbacks = new Map<number, FrameRequestCallback>()
  let counter = 0
  vi.stubGlobal('requestAnimationFrame', (callback: FrameRequestCallback) => {
    callbacks.set(++counter, callback)
    return counter
  })
  vi.stubGlobal('cancelAnimationFrame', (id: number) => callbacks.delete(id))
  const flush = (maxFrames = 60) => {
    for (let i = 0; i < maxFrames && callbacks.size; i++) {
      const [id, tick] = [...callbacks][0]
      callbacks.delete(id)
      tick(i * 16)
    }
  }
  return { callbacks, flush }
}

function dispatchMove(target: EventTarget, clientX: number, clientY: number, pointerType = 'mouse') {
  const ev = new MouseEvent('pointermove', { clientX, clientY, bubbles: true })
  Object.defineProperty(ev, 'pointerType', { value: pointerType })
  target.dispatchEvent(ev)
}

describe('VsveTargetCursor (Variant B + SpongeBob cursor compatibility)', () => {
  afterEach(() => {
    document.body.innerHTML = ''
    document.body.className = ''
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('Positive: stays hidden with zero rAF on idle areas and locks 4 corners without center dot on buttons', async () => {
    vi.stubGlobal('matchMedia', (query: string) => ({ matches: query.includes('pointer: fine') }))
    const raf = createRafHarness()

    const blank = document.createElement('div')
    const btn = document.createElement('button')
    btn.textContent = 'Save'
    stubRect(btn, { left: 100, top: 80, width: 120, height: 36 })
    document.body.append(blank, btn)

    const wrapper = mount(VsveTargetCursor)
    try {
      await nextTick()
      const overlay = document.body.querySelector('.vsve-target-cursor') as HTMLElement
      expect(overlay).not.toBeNull()
      // Variant B omits the center dot so SpongeBob's pointing hand stays unobstructed.
      expect(overlay.querySelector('.vsve-tc-dot')).toBeNull()
      expect(overlay.querySelectorAll('.vsve-tc-corner')).toHaveLength(4)

      // Idle movement over blank area schedules zero frames and stays hidden.
      dispatchMove(blank, 10, 10)
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(false)
      expect(overlay.classList.contains('visible')).toBe(false)
      expect(raf.callbacks.size).toBe(0)

      // Hovering an enabled button locks the 4 corners and settles cleanly.
      dispatchMove(btn, 140, 95)
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(true)
      expect(overlay.classList.contains('visible')).toBe(true)
      expect(raf.callbacks.size).toBe(1)

      raf.flush()
      expect(raf.callbacks.size).toBe(0)

      // Press recoil wakes animation and settles again on release.
      window.dispatchEvent(new Event('pointerdown'))
      expect(raf.callbacks.size).toBe(1)
      raf.flush()
      window.dispatchEvent(new Event('pointerup'))
      expect(raf.callbacks.size).toBe(1)
      raf.flush()

      // Leaving the button back to blank space immediately releases lock with zero rAF.
      dispatchMove(blank, 20, 20)
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(false)
      expect(overlay.classList.contains('visible')).toBe(false)
      expect(raf.callbacks.size).toBe(0)
    } finally {
      wrapper.unmount()
    }
  })

  it('Negative: never locks disabled controls, touch pointers, or reduced-motion environments', async () => {
    vi.stubGlobal('matchMedia', (query: string) => ({ matches: query.includes('pointer: fine') }))
    const raf = createRafHarness()

    const disabledBtn = document.createElement('button')
    disabledBtn.disabled = true
    const innerSpan = document.createElement('span')
    disabledBtn.appendChild(innerSpan)
    stubRect(disabledBtn, { left: 50, top: 50, width: 100, height: 32 })

    const ariaDisabled = document.createElement('div')
    ariaDisabled.setAttribute('role', 'button')
    ariaDisabled.setAttribute('aria-disabled', 'true')
    stubRect(ariaDisabled, { left: 200, top: 50, width: 100, height: 32 })

    const activeBtn = document.createElement('button')
    stubRect(activeBtn, { left: 320, top: 50, width: 100, height: 32 })

    document.body.append(disabledBtn, ariaDisabled, activeBtn)

    const wrapper = mount(VsveTargetCursor)
    try {
      await nextTick()
      const overlay = document.body.querySelector('.vsve-target-cursor') as HTMLElement

      // Disabled button child span
      dispatchMove(innerSpan, 70, 60)
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(false)
      expect(raf.callbacks.size).toBe(0)

      // aria-disabled role="button"
      dispatchMove(ariaDisabled, 220, 60)
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(false)

      // Touch pointermove must be ignored
      dispatchMove(activeBtn, 340, 60, 'touch')
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(false)
    } finally {
      wrapper.unmount()
    }

    // Reduced-motion disables reticle completely (native SpongeBob link.png handles buttons).
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: query.includes('prefers-reduced-motion') || query.includes('pointer: fine'),
    }))
    const reducedWrapper = mount(VsveTargetCursor)
    try {
      await nextTick()
      expect(document.body.querySelector('.vsve-target-cursor')).toBeNull()
    } finally {
      reducedWrapper.unmount()
    }
  })

  it('Boundary: skips oversized cards unless explicitly marked .cursor-target, and releases on unmount/scroll/blur', async () => {
    vi.useFakeTimers()
    vi.stubGlobal('matchMedia', (query: string) => ({ matches: query.includes('pointer: fine') }))
    const raf = createRafHarness()

    const hugeLink = document.createElement('a')
    hugeLink.href = '#card'
    stubRect(hugeLink, { left: 0, top: 0, width: 640, height: 240 })

    const explicitHuge = document.createElement('div')
    explicitHuge.className = 'cursor-target'
    stubRect(explicitHuge, { left: 0, top: 0, width: 640, height: 240 })

    const btn = document.createElement('button')
    stubRect(btn, { left: 40, top: 40, width: 96, height: 32 })

    document.body.append(hugeLink, explicitHuge, btn)

    const wrapper = mount(VsveTargetCursor)
    try {
      await nextTick()
      const overlay = document.body.querySelector('.vsve-target-cursor') as HTMLElement

      // Oversized generic link does not stretch reticle across a big card.
      dispatchMove(hugeLink, 100, 100)
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(false)

      // Explicit .cursor-target overrides size cap.
      dispatchMove(explicitHuge, 100, 100)
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(true)

      // Scroll releases lock immediately.
      document.dispatchEvent(new Event('scroll'))
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(false)
      expect(raf.callbacks.size).toBe(0)

      // Unmounting a locked button AFTER animation settles (rafId === 0) must still release via MutationObserver.
      dispatchMove(btn, 60, 50)
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(true)
      raf.flush()
      expect(raf.callbacks.size).toBe(0)
      btn.remove()
      await nextTick()
      await Promise.resolve()
      expect(overlay.classList.contains('locked')).toBe(false)
      expect(raf.callbacks.size).toBe(0)

      // Unrelated scrollable container must not unlock a sibling locked target.
      const scrollBox = document.createElement('div')
      document.body.appendChild(scrollBox)
      dispatchMove(explicitHuge, 120, 120)
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(true)
      scrollBox.dispatchEvent(new Event('scroll', { bubbles: false }))
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(true)

      // pointercancel resets press state cleanly so dragstart / link drag never sticks recoil.
      window.dispatchEvent(new MouseEvent('pointerdown', { button: 0 }))
      raf.flush()
      window.dispatchEvent(new Event('pointercancel'))
      expect(raf.callbacks.size).toBe(1)
      raf.flush()

      // Window blur clears lock cleanly.
      window.dispatchEvent(new Event('blur'))
      await nextTick()
      expect(overlay.classList.contains('locked')).toBe(false)
    } finally {
      wrapper.unmount()
    }
  })

  it('Assets & CSS contract: all 15 SpongeBob PNG cursors exist and tokens.css avoids cursor: none', () => {
    const tokensPath = path.resolve(__dirname, '../../../styles/tokens.css')
    const stylePath = path.resolve(__dirname, '../../../style.css')
    const publicDir = path.resolve(__dirname, '../../../../public/cursors/spongebob')

    const tokensCss = fs.readFileSync(tokensPath, 'utf8')
    const styleCss = fs.readFileSync(stylePath, 'utf8')

    const stripComments = (css: string) => css.replace(/\/\*[\s\S]*?\*\//g, '')

    // Variant B must never hide the native SpongeBob hardware cursor.
    expect(stripComments(tokensCss)).not.toMatch(/cursor\s*:\s*none/)
    expect(stripComments(styleCss)).not.toMatch(/cursor\s*:\s*none/)
    // F-07: CSS uses zero-specificity :where(...) wrappers and preserves pointer on <button><code>.
    expect(styleCss).toContain(':where(a[href], button, [role=\'button\']) :where(code, pre)')
    expect(styleCss).toContain("input[type='file']")

    const expectedAssets = [
      'normal.png',
      'link.png',
      'text.png',
      'unavailable.png',
      'help.png',
      'move.png',
      'working.png',
      'busy.png',
      'precision.png',
      'vertical.png',
      'horizontal.png',
      'diagonal1.png',
      'diagonal2.png',
      'handwriting.png',
      'alternate.png',
    ]

    for (const file of expectedAssets) {
      expect(tokensCss).toContain(`/cursors/spongebob/${file}`)
      const fullPath = path.join(publicDir, file)
      expect(fs.existsSync(fullPath)).toBe(true)
      const header = fs.readFileSync(fullPath).subarray(0, 8)
      expect(header.equals(Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]))).toBe(true)
    }
  })
})
