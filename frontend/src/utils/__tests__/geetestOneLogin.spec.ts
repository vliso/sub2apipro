import { afterEach, describe, expect, it, vi } from 'vitest'
import { triggerGeetestOneLogin } from '../geetestOneLogin'

afterEach(() => { delete window.GOL; document.querySelectorAll('script').forEach((script) => script.remove()); vi.useRealTimers() })
describe('OneLogin SDK loading', () => {
  it('removes failed scripts and inserts a fresh script on retry', async () => {
    const first = triggerGeetestOneLogin({ appId: 'test', sdkUrl: 'https://static.geetest.com/retry.js' })
    const failed = document.querySelector('script')!
    const rejection = expect(first).rejects.toThrow('ONELOGIN_SDK_LOAD_FAILED')
    failed.dispatchEvent(new Event('error'))
    await rejection
    expect(failed.isConnected).toBe(false)
    const second = triggerGeetestOneLogin({ appId: 'test', sdkUrl: 'https://static.geetest.com/retry.js' })
    const fresh = document.querySelector('script')!
    expect(fresh).not.toBe(failed)
    const retryRejection = expect(second).rejects.toThrow('ONELOGIN_SDK_LOAD_FAILED')
    fresh.dispatchEvent(new Event('error'))
    await retryRejection
  })
  it('bounds a stalled script and clears the node', async () => {
    vi.useFakeTimers()
    const pending = triggerGeetestOneLogin({ appId: 'test', sdkUrl: 'https://static.geetest.com/stalled.js', timeoutMs: 100 })
    const rejection = expect(pending).rejects.toThrow('ONELOGIN_SDK_LOAD_FAILED')
    await vi.advanceTimersByTimeAsync(100)
    await rejection
    expect(document.querySelector('script')).toBeNull()
  })
  it('rejects a loaded script without the GOL constructor', async () => {
    const pending = triggerGeetestOneLogin({ appId: 'test', sdkUrl: 'https://static.geetest.com/empty.js' })
    const rejection = expect(pending).rejects.toThrow('ONELOGIN_SDK_LOAD_FAILED')
    document.querySelector('script')!.dispatchEvent(new Event('load'))
    await rejection
  })
})
