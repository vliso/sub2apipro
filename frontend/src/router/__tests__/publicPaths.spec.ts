import { describe, expect, it } from 'vitest'
import { isPublicRoutePath } from '../publicPaths'

describe('isPublicRoutePath', () => {
  it.each([
    '/',
    '/home',
    '/setup',
    '/login',
    '/register',
    '/email-verify',
    '/auth/oauth/github/callback',
    '/forgot-password',
    '/reset-password',
    '/key-usage',
    '/legal/privacy',
    '/pricing',
    '/model-plaza',
    '/quickstart',
    '/docs/api',
    '/status',
    '/error/404',
    '/loading',
  ])('treats public route %s as unauthenticated-safe', (path) => {
    expect(isPublicRoutePath(path)).toBe(true)
  })

  it.each(['/dashboard', '/playground', '/keys', '/admin/dashboard', '/admin/users', '/pricing-admin'])(
    'treats protected or mismatched path %s as requiring auth',
    (path) => {
      expect(isPublicRoutePath(path)).toBe(false)
    }
  )
})
