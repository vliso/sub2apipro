import { defineComponent, h } from 'vue'
import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useAutoRefresh } from '../useAutoRefresh'

describe('useAutoRefresh', () => {
  afterEach(() => {
    vi.useRealTimers()
    localStorage.clear()
  })

  it('starts the timer when an enabled preference is restored', async () => {
    vi.useFakeTimers()
    localStorage.setItem('auto-refresh-test', JSON.stringify({ enabled: true, interval_seconds: 5 }))
    const refresh = vi.fn().mockResolvedValue(undefined)
    let state!: ReturnType<typeof useAutoRefresh>

    const wrapper = mount(defineComponent({
      setup() {
        state = useAutoRefresh({
          storageKey: 'auto-refresh-test',
          intervals: [5, 10] as const,
          onRefresh: refresh,
        })
        return () => h('div')
      },
    }))

    expect(state.enabled.value).toBe(true)
    expect(state.countdown.value).toBe(5)
    await vi.advanceTimersByTimeAsync(5000)
    expect(refresh).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('consumes refresh failures and keeps the timer available', async () => {
    vi.useFakeTimers()
    const error = new Error('temporary failure')
    const refresh = vi.fn().mockRejectedValue(error)
    const onError = vi.fn()
    let state!: ReturnType<typeof useAutoRefresh>

    const wrapper = mount(defineComponent({
      setup() {
        state = useAutoRefresh({
          storageKey: 'auto-refresh-error-test',
          intervals: [5] as const,
          defaultEnabled: true,
          onRefresh: refresh,
          onError,
        })
        return () => h('div')
      },
    }))

    await vi.advanceTimersByTimeAsync(5000)
    expect(onError).toHaveBeenCalledWith(error)
    expect(state.fetching.value).toBe(false)
    await vi.advanceTimersByTimeAsync(5000)
    expect(refresh).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })
})
