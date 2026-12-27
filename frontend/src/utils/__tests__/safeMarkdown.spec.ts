import { describe, expect, it } from 'vitest'
import { renderSafeMarkdown } from '../safeMarkdown'

describe('renderSafeMarkdown', () => {
  it('renders breaks cleanly without mutating global marked defaults', () => {
    const withBreaks = renderSafeMarkdown('line1\nline2', { breaks: true })
    const withoutBreaks = renderSafeMarkdown('line1\nline2')
    expect(withBreaks).toContain('<br')
    expect(withoutBreaks).not.toContain('<br')
  })

  it('adds rel=noopener noreferrer to external links, referrerpolicy to images, and strips dangerous tags', () => {
    const html = renderSafeMarkdown(
      '[ext](https://example.com) ![img](https://cdn.example.com/a.png) <form><input /></form><style>x{}</style>[proto](//evil.com/x)'
    )
    expect(html).toContain('rel="noopener noreferrer"')
    expect(html).toContain('target="_blank"')
    expect(html).toContain('referrerpolicy="no-referrer"')
    expect(html).not.toContain('<form')
    expect(html).not.toContain('<input')
    expect(html).not.toContain('<style')
    expect(html).not.toContain('//evil.com')
  })

  it('strips untrusted target and rel attributes from relative, anchor, and mailto links', () => {
    const html = renderSafeMarkdown(
      '<a href="/dashboard" target="_blank" rel="opener">internal</a> <a href="#top" target="_top">anchor</a> <a href="mailto:a@b.com" target="_blank">mail</a>'
    )
    expect(html).toContain('href="/dashboard"')
    expect(html).toContain('href="#top"')
    expect(html).toContain('href="mailto:a@b.com"')
    expect(html).not.toContain('target=')
    expect(html).not.toContain('rel=')
  })
})
