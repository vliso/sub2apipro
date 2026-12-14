import { describe, expect, it } from 'vitest'
import { normalizeAuthModalMode, sanitizeAuthRedirect } from '@/composables/useAuthModal'

describe('useAuthModal helpers', () => {
  it('normalizes valid auth modal query modes and rejects unknown values', () => {
    expect(normalizeAuthModalMode('login')).toBe('login')
    expect(normalizeAuthModalMode('register')).toBe('register')
    expect(normalizeAuthModalMode('reset')).toBe('reset')
    expect(normalizeAuthModalMode(['login', 'register'])).toBe('login')
    expect(normalizeAuthModalMode('unknown')).toBeNull()
    expect(normalizeAuthModalMode(undefined)).toBeNull()
  })

  it('allows safe internal redirect paths with query parameters', () => {
    expect(sanitizeAuthRedirect('/dashboard')).toBe('/dashboard')
    expect(sanitizeAuthRedirect('/keys?group=1')).toBe('/keys?group=1')
    expect(sanitizeAuthRedirect('/oauth/mcp/authorize?response_type=code&state=a%2Bb')).toBe(
      '/oauth/mcp/authorize?response_type=code&state=a%2Bb'
    )
  })

  it('rejects external, protocol-relative, and legacy auth redirect targets', () => {
    expect(sanitizeAuthRedirect('https://evil.example.com')).toBeNull()
    expect(sanitizeAuthRedirect('//evil.example.com/dashboard')).toBeNull()
    expect(sanitizeAuthRedirect('/\\evil.example.com')).toBeNull()
    expect(sanitizeAuthRedirect('/login')).toBeNull()
    expect(sanitizeAuthRedirect('/register?promo=abc')).toBeNull()
    expect(sanitizeAuthRedirect('/forgot-password')).toBeNull()
  })

  it('strips nested auth modal query parameters to prevent redirect loops', () => {
    expect(sanitizeAuthRedirect('/?auth=login&redirect=%2Fdashboard')).toBe('/')
    expect(sanitizeAuthRedirect('/pricing?auth=register&group=pro')).toBe('/pricing?group=pro')
  })
})
