import { describe, expect, it } from 'vitest'
import { sanitizeAuthRedirect } from '@/composables/useAuthModal'
import { isPublicRoutePath } from '@/router/publicPaths'

describe('sanitizeAuthRedirect (F-01 Open Redirect hardening)', () => {
  it('rejects control-character bypasses, protocol-relative URLs, and backslashes', () => {
    expect(sanitizeAuthRedirect('/\t/evil.com')).toBeNull()
    expect(sanitizeAuthRedirect('/\r\n/evil.com')).toBeNull()
    expect(sanitizeAuthRedirect('/\u0000/evil.com')).toBeNull()
    expect(sanitizeAuthRedirect('//evil.com')).toBeNull()
    expect(sanitizeAuthRedirect('/\\evil.com')).toBeNull()
    expect(sanitizeAuthRedirect('https://evil.com/dashboard')).toBeNull()
  })

  it('preserves valid same-origin paths with query parameters and hashes', () => {
    expect(sanitizeAuthRedirect('/wallet?tab=redeem#top')).toBe('/wallet?tab=redeem#top')
    expect(sanitizeAuthRedirect('/oauth/mcp/authorize?client_id=abc&state=xyz')).toBe(
      '/oauth/mcp/authorize?client_id=abc&state=xyz'
    )
    expect(sanitizeAuthRedirect('/?auth=login&redirect=%2Fdashboard&foo=1')).toBe('/?foo=1')
  })
})

describe('isPublicRoutePath (F-02 public payment & setup route alignment)', () => {
  it('recognizes all public payment and quickstart alias routes', () => {
    const requiredPublicPaths = [
      '/',
      '/home',
      '/login',
      '/register',
      '/pricing',
      '/model-plaza',
      '/quickstart',
      '/agent-setup',
      '/payment/result',
      '/payment/stripe',
      '/payment/airwallex',
      '/payment/stripe-popup',
      '/legal/terms',
    ]
    for (const p of requiredPublicPaths) {
      expect(isPublicRoutePath(p), `expected ${p} to be public`).toBe(true)
    }
    expect(isPublicRoutePath('/dashboard')).toBe(false)
    expect(isPublicRoutePath('/admin/settings')).toBe(false)
    expect(isPublicRoutePath('/payment/result-fake')).toBe(false)
  })
})
