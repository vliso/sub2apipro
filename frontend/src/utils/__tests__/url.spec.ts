import { describe, expect, it } from 'vitest'
import { sanitizeUrl } from '../url'

describe('sanitizeUrl', () => {
  it('allows standard http and https URLs', () => {
    expect(sanitizeUrl('https://example.com/docs?a=1')).toBe('https://example.com/docs?a=1')
    expect(sanitizeUrl('http://example.com/path')).toBe('http://example.com/path')
  })

  it('rejects javascript, data:text/html, and protocol-relative URLs', () => {
    expect(sanitizeUrl('javascript:alert(1)')).toBe('')
    expect(sanitizeUrl('  JavaScript:alert(1)')).toBe('')
    expect(sanitizeUrl('data:text/html,<script>alert(1)</script>', { allowDataUrl: true })).toBe('')
    expect(sanitizeUrl('//evil.example/phish', { allowRelative: true })).toBe('')
  })

  it('blocks data:image/svg+xml while allowing raster base64 image data URLs', () => {
    expect(
      sanitizeUrl('data:image/svg+xml;base64,PHN2ZyBvbmxvYWQ9YWxlcnQoMSk+PC9zdmc+', { allowDataUrl: true })
    ).toBe('')
    expect(
      sanitizeUrl('data:image/svg+xml,<svg onload=alert(1)></svg>', { allowDataUrl: true })
    ).toBe('')
    expect(
      sanitizeUrl('data:image/png;base64,QUJDRA==', { allowDataUrl: true })
    ).toBe('data:image/png;base64,QUJDRA==')
    expect(
      sanitizeUrl('data:image/webp;base64,QUJDRA==', { allowDataUrl: true })
    ).toBe('data:image/webp;base64,QUJDRA==')
    expect(
      sanitizeUrl('data:image/png;base64,QUJDRA==', { allowDataUrl: false })
    ).toBe('')
  })

  it('allows single-slash relative paths only when allowRelative is true', () => {
    expect(sanitizeUrl('/logo.svg')).toBe('')
    expect(sanitizeUrl('/logo.svg', { allowRelative: true })).toBe('/logo.svg')
  })
})
