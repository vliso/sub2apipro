import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const refreshTokenMock = vi.fn()
const getCurrentUserMock = vi.fn()

vi.mock('@/api', () => ({
  authAPI: {
    refreshToken: (...args: unknown[]) => refreshTokenMock(...args),
    getCurrentUser: (...args: unknown[]) => getCurrentUserMock(...args),
    logout: vi.fn().mockResolvedValue(undefined),
  },
  isTotp2FARequired: () => false,
  passkeyAPI: {},
}))

vi.mock('@/composables/useSiteChangesState', () => ({
  resetSiteChangesState: vi.fn(),
}))

vi.mock('@/composables/usePlaygroundSession', () => ({
  resetPlaygroundSession: vi.fn(),
}))

import { useAuthStore } from '../auth'

describe('useAuthStore token refresh hardening (F-03)', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    localStorage.clear()
    refreshTokenMock.mockReset()
    // 与 getCurrentUser 返回的 Axios 响应一致，确保刷新定时器是在成功读取用户资料后验证的。
    getCurrentUserMock.mockReset().mockResolvedValue({
      data: { id: 1, email: 'u@example.com', role: 'user', run_mode: 'simple' },
    })
    setActivePinia(createPinia())
  })

  afterEach(() => {
    vi.useRealTimers()
    localStorage.clear()
  })

  it('does not tight-loop when expires_in <= 120s and ignores NaN stored expiry', async () => {
    localStorage.setItem('auth_token', 'tok_initial')
    localStorage.setItem('refresh_token', 'rt_initial')
    localStorage.setItem('auth_user', JSON.stringify({ id: 1, email: 'u@example.com', role: 'user' }))
    localStorage.setItem('token_expires_at', 'NaN')

    const store = useAuthStore()
    store.checkAuth()
    await vi.advanceTimersByTimeAsync(500)
    expect(store.runMode).toBe('simple')
    // Corrupted NaN timestamp must not trigger an immediate refresh storm
    expect(refreshTokenMock).not.toHaveBeenCalled()

    // Simulate an expired stored token triggering refresh that returns short 60s TTL
    refreshTokenMock.mockResolvedValue({
      access_token: 'tok_short',
      refresh_token: 'rt_short',
      expires_in: 60,
      token_type: 'Bearer',
    })
    localStorage.setItem('token_expires_at', String(Date.now() - 1000))
    store.checkAuth()
    await vi.advanceTimersByTimeAsync(100)
    expect(refreshTokenMock).toHaveBeenCalledTimes(1)

    // Within 5 seconds after receiving 60s TTL, must NOT recurse immediately
    await vi.advanceTimersByTimeAsync(5000)
    expect(refreshTokenMock).toHaveBeenCalledTimes(1)

    // Adaptive buffer (min(120s, 60s/2) = 30s) triggers next refresh at 30s
    await vi.advanceTimersByTimeAsync(26000)
    expect(refreshTokenMock).toHaveBeenCalledTimes(2)
  })

  it('syncs reactive token state when auth-tokens-refreshed event is dispatched by 401 handler', () => {
    const store = useAuthStore()
    window.dispatchEvent(
      new CustomEvent('auth-tokens-refreshed', {
        detail: {
          access_token: 'tok_rotated',
          refresh_token: 'rt_rotated',
          expires_in: 3600,
          expires_at_ms: Date.now() + 3600 * 1000,
        },
      })
    )
    expect(store.token).toBe('tok_rotated')
  })
})
