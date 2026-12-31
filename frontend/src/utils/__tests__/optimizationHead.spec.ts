import { describe, expect, it } from 'vitest'
import { applyOptimizationHead, defaultHomeTitle } from '../optimizationHead'
describe('portal navigation head', () => {
  it.each(['/', '/home', '/index.html'])('uses the general settings on %s even with a legacy title', (path) => {
    document.head.innerHTML = '<meta charset="utf-8"><title>VSVE</title><script id="config"></script>'
    const page = {
      title: 'VSVE', description: '全球大模型智联网关服务通用服务', canonical: 'https://example.test/',
      robots: 'index, follow', keywords: '', author: '', og: true, twitter: false, card: 'summary',
      image: '', share_title: '自定义分享', share_description: '分享描述'
    }
    applyOptimizationHead({ '/': page }, path, false, defaultHomeTitle('VSVE', page.description))
    expect(document.title).toBe('VSVE - 全球大模型智联网关服务通用服务')
    const meta = document.querySelector('meta[name="description"]')!
    expect(meta.getAttribute('content')).toBe(page.description)
    expect(meta.compareDocumentPosition(document.getElementById('config')!)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    expect(document.querySelector('meta[property="og:title"]')?.getAttribute('content')).toBe('自定义分享')
  })

  it('uses site defaults with no trailing separator when settings are missing', () => {
    expect(defaultHomeTitle(' Demo ', ' ')).toBe('Demo')
    expect(defaultHomeTitle('  ', ' Portal ')).toBe('VSVE - Portal')
    applyOptimizationHead(undefined, '/', false, defaultHomeTitle('Demo', 'Portal'))
    expect(document.title).toBe('Demo - Portal')
  })

  it('applies aliases, preserves provider verification and removes stale schema on private pages', () => {
    document.head.innerHTML =
      '<meta data-optimization name="robots" content="index"><meta data-optimization-verification name="msvalidate.01" content="code">'
    const pages = {
      '/pricing': {
        title: 'Model catalog',
        description: 'A & B',
        canonical: 'https://example.test/pricing',
        og: true,
        twitter: true,
        card: 'summary',
        image: 'https://example.test/logo.png',
        share_title: 'Catalog',
        share_description: 'Price list',
        keywords: '',
        author: '',
        robots: 'index, follow',
        schema: [{ '@type': 'BreadcrumbList' }]
      }
    }
    applyOptimizationHead(pages, '/model-plaza', false, 'Pricing - Demo')
    expect(document.title).toBe('Model catalog')
    expect(document.querySelector('meta[property="og:title"]')?.getAttribute('content')).toBe('Catalog')
    expect(document.querySelectorAll('meta[name="robots"]')).toHaveLength(1)
    expect(document.querySelector('script[type="application/ld+json"]')).toBeTruthy()
    applyOptimizationHead(pages, '/pricing', true)
    expect(document.querySelector('script[type="application/ld+json"]')).toBeNull()
    expect(document.querySelector('meta[name="robots"]')?.getAttribute('content')).toContain('noindex')
    applyOptimizationHead(pages, '/admin/settings', false, 'Settings - Demo')
    expect(document.title).toBe('Settings - Demo')
    expect(document.querySelector('link[rel="canonical"]')).toBeNull()
    expect(document.querySelectorAll('[data-optimization]')).toHaveLength(1)
    expect(document.querySelector('[data-optimization-verification]')).toBeTruthy()
  })
})
