import { describe, expect, it } from 'vitest'
import { localizedMessages } from '../locales/regional'

describe('regional language packs', () => {
  it.each(['ja', 'ko', 'de', 'vi', 'ru', 'zh-Hant'] as const)('loads %s without losing login placeholders', async code => {
    const messages = await localizedMessages(code)
    expect(messages).toHaveProperty('nav.groups')
    expect(messages).not.toHaveProperty('nav.groups', 'Groups')
    expect(messages).toHaveProperty('auth.modal.loginTitle', expect.stringContaining('{siteName}'))
    expect(messages).toHaveProperty('admin.settings.title')
  })
})
