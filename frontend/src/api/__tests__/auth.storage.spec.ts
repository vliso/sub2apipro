import { beforeEach, describe, expect, it, vi } from 'vitest'

const post = vi.hoisted(() => vi.fn())

vi.mock('@/api/client', () => ({
  apiClient: { post },
}))

describe('auth storage resilience', () => {
  beforeEach(() => {
    post.mockReset()
    vi.restoreAllMocks()
  })

  it('returns a successful login response when localStorage is blocked', async () => {
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new DOMException('Storage is disabled', 'SecurityError')
    })
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new DOMException('Storage is disabled', 'SecurityError')
    })
    vi.spyOn(Storage.prototype, 'removeItem').mockImplementation(() => {
      throw new DOMException('Storage is disabled', 'SecurityError')
    })

    const response = {
      access_token: 'access-token',
      refresh_token: 'refresh-token',
      expires_in: 3600,
      token_type: 'Bearer',
      user: { id: 1, email: 'user@example.com' },
    }
    post.mockResolvedValue({ data: response })

    const { login, getAuthToken, clearAuthToken } = await import('@/api/auth')
    await expect(login({ email: 'user@example.com', password: 'password' })).resolves.toEqual(response)
    expect(getAuthToken()).toBeNull()
    expect(() => clearAuthToken()).not.toThrow()
  })
})
