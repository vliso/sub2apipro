import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const dir = dirname(fileURLToPath(import.meta.url))
const headerSource = readFileSync(resolve(dir, '../AppHeader.vue'), 'utf8')
const portalLayoutSource = readFileSync(resolve(dir, '../PortalLayout.vue'), 'utf8')
const portalHomeSource = readFileSync(resolve(dir, '../../../views/portal/PortalHomeView.vue'), 'utf8')
const portalDocsSource = readFileSync(resolve(dir, '../../../views/portal/PortalDocsView.vue'), 'utf8')
const keyUsageViewSource = readFileSync(resolve(dir, '../../../views/KeyUsageView.vue'), 'utf8')
const settingsViewSource = readFileSync(resolve(dir, '../../../views/admin/SettingsView.vue'), 'utf8')
const accountUsageCellSource = readFileSync(resolve(dir, '../../account/AccountUsageCell.vue'), 'utf8')

describe('doc_url and home_content sanitization', () => {
  it('AppHeader no longer renders a configurable external documentation link', () => {
    expect(headerSource).not.toContain('appStore.docUrl')
  })

  it('PortalHomeView sanitizes custom HTML home_content with sanitizeSafeHtml and sandboxes iframe URLs without allow-same-origin', () => {
    expect(portalHomeSource).toContain('sanitizeSafeHtml(homeContent.value)')
    expect(portalHomeSource).toContain('sandbox="allow-scripts allow-forms allow-popups"')
    expect(portalHomeSource).not.toContain('allow-same-origin')
  })

  it('KeyUsageView imports sanitizeUrl', () => {
    expect(keyUsageViewSource).toContain("import { sanitizeUrl } from '@/utils/url'")
  })

  it('KeyUsageView applies sanitizeUrl to docUrl', () => {
    expect(keyUsageViewSource).toContain('sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl')
  })

  it('PortalLayout and PortalDocsView sanitize doc_url before binding href', () => {
    expect(portalLayoutSource).toContain("import { sanitizeUrl } from '@/utils/url'")
    expect(portalLayoutSource).toContain('sanitizeUrl(appStore.docUrl || appStore.cachedPublicSettings?.doc_url')
    expect(portalDocsSource).toContain("import { sanitizeUrl } from '@/utils/url'")
    expect(portalDocsSource).toContain('sanitizeUrl(appStore.docUrl || appStore.cachedPublicSettings?.doc_url')
  })

  it('SettingsView websearch results and AccountUsageCell validationURL sanitize URLs', () => {
    expect(settingsViewSource).toContain('sanitizeUrl(r.url)')
    expect(settingsViewSource).toContain('rel="noopener noreferrer"')
    expect(accountUsageCellSource).toContain('sanitizeUrl(usageInfo.value?.validation_url')
  })
})
