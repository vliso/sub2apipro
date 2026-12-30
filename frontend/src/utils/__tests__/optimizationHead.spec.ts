import { describe, expect, it } from 'vitest'
import { applyOptimizationHead } from '../optimizationHead'
describe('portal navigation head', () => {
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
    applyOptimizationHead(pages, '/model-plaza', false)
    expect(document.title).toBe('Model catalog')
    expect(document.querySelector('meta[property="og:title"]')?.getAttribute('content')).toBe('Catalog')
    expect(document.querySelectorAll('meta[name="robots"]')).toHaveLength(1)
    expect(document.querySelector('script[type="application/ld+json"]')).toBeTruthy()
    applyOptimizationHead(pages, '/pricing', true)
    expect(document.querySelector('script[type="application/ld+json"]')).toBeNull()
    expect(document.querySelector('meta[name="robots"]')?.getAttribute('content')).toContain('noindex')
    applyOptimizationHead(pages, '/admin/settings', false)
    expect(document.querySelector('link[rel="canonical"]')).toBeNull()
    expect(document.querySelectorAll('[data-optimization]')).toHaveLength(1)
    expect(document.querySelector('[data-optimization-verification]')).toBeTruthy()
  })
})
