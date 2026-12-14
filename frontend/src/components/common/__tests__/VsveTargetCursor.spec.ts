import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { expect, it, vi } from 'vitest'
import VsveTargetCursor from '../VsveTargetCursor.vue'

it('stops scheduling frames once settled, wakes on movement and cancels on unmount', async () => {
  const callbacks = new Map<number, FrameRequestCallback>()
  let counter = 0
  vi.stubGlobal('matchMedia', (query: string) => ({ matches: query.includes('pointer: fine') }))
  vi.stubGlobal('requestAnimationFrame', (callback: FrameRequestCallback) => {
    callbacks.set(++counter, callback)
    return counter
  })
  vi.stubGlobal('cancelAnimationFrame', (id: number) => callbacks.delete(id))
  const wrapper = mount(VsveTargetCursor)
  try {
    await nextTick()
    expect(counter).toBe(0)
    const move = (clientX: number) => window.dispatchEvent(new MouseEvent('pointermove', { clientX }))
    move(10)
    move(200)
    expect(callbacks.size).toBe(1)
    for (let i = 0; i < 60 && callbacks.size; i++) {
      const [id, tick] = [...callbacks][0]
      callbacks.delete(id)
      tick(i * 16)
    }
    expect(callbacks.size).toBe(0)
    move(250)
    expect(callbacks.size).toBe(1)
  } finally {
    wrapper.unmount()
    vi.unstubAllGlobals()
  }
  expect(callbacks.size).toBe(0)
})
