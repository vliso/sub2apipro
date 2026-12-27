import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const dir = dirname(fileURLToPath(import.meta.url))
const headerSource = readFileSync(resolve(dir, '../AppHeader.vue'), 'utf8')
const portalHomeSource = readFileSync(resolve(dir, '../../../views/portal/PortalHomeView.vue'), 'utf8')
const keyUsageViewSource = readFileSync(resolve(dir, '../../../views/KeyUsageView.vue'), 'utf8')

describe('doc_url and home_content sanitization', () => {
  it('AppHeader no longer renders a configurable external documentation link', () => {
    expect(headerSource).not.toContain('appStore.docUrl')
  })

  it('PortalHomeView sanitizes custom HTML home_content with DOMPurify and sandboxes iframe URLs', () => {
    expect(portalHomeSource).toContain('DOMPurify.sanitize(homeContent.value)')
    expect(portalHomeSource).toContain('sandbox="allow-scripts allow-same-origin allow-forms allow-popups"')
  })

  it('KeyUsageView imports sanitizeUrl', () => {
    expect(keyUsageViewSource).toContain("import { sanitizeUrl } from '@/utils/url'")
  })

  it('KeyUsageView applies sanitizeUrl to docUrl', () => {
    expect(keyUsageViewSource).toContain('sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl')
  })
})
