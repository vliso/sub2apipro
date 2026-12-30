import { describe, expect, it } from 'vitest'
import { sanitizeAuthRedirect, sanitizeUrl } from '@/utils/url'
import { sanitizeSafeHtml } from '@/utils/safeMarkdown'
import { extractApiErrorField, extractApiErrorStatus } from '@/utils/apiError'

describe('Round 3 frontend security utilities', () => {
  it('blocks backslash and control-char open redirects in sanitizeUrl and sanitizeAuthRedirect', () => {
    expect(sanitizeUrl('/\\evil.com/x', { allowRelative: true })).toBe('')
    expect(sanitizeUrl('//evil.com/x', { allowRelative: true })).toBe('')
    expect(sanitizeUrl('/ok\r\nSet-Cookie: a=1', { allowRelative: true })).toBe('')
    expect(sanitizeUrl('/dashboard?tab=1', { allowRelative: true })).toBe('/dashboard?tab=1')

    expect(sanitizeAuthRedirect('/\\evil.com')).toBe('/dashboard')
    expect(sanitizeAuthRedirect('//evil.com')).toBe('/dashboard')
    expect(sanitizeAuthRedirect('javascript:alert(1)')).toBe('/dashboard')
    expect(sanitizeAuthRedirect('/admin/settings?tab=general')).toBe('/admin/settings?tab=general')
    expect(sanitizeAuthRedirect('/\\evil.com', '/purchase')).toBe('/purchase')
  })

  it('strips dangerous tags and SVG data URIs in sanitizeSafeHtml', () => {
    const html = sanitizeSafeHtml(
      '<p>Hello</p><form action="https://evil.example"><input name="pw" /></form><style>body{display:none}</style><img src="data:image/svg+xml;base64,PHN2Zy8+" />',
    )
    expect(html).toContain('<p>Hello</p>')
    expect(html).not.toContain('<form')
    expect(html).not.toContain('<input')
    expect(html).not.toContain('<style')
    expect(html).not.toContain('data:image/svg+xml')
  })

  it('extracts status and fields from both flat apiClient errors and raw AxiosError shapes', () => {
    expect(extractApiErrorStatus({ status: 409, error: 'mixed_channel_warning' })).toBe(409)
    expect(extractApiErrorStatus({ response: { status: 401 } })).toBe(401)
    expect(extractApiErrorField({ status: 409, error: 'mixed_channel_warning' }, 'error')).toBe('mixed_channel_warning')
    expect(extractApiErrorField({ response: { data: { reason: 'FORBIDDEN' } } }, 'reason')).toBe('FORBIDDEN')
  })
})
