import { describe, expect, it } from 'vitest'
import { baseCompile } from '@intlify/message-compiler'
import en from '../locales/en'
import zh from '../locales/zh'
import { regionalByKey, localizedMessages } from '../locales/regional'

describe('regional language packs', () => {
  it.each(['ja', 'ko', 'de', 'vi', 'ru', 'zh-Hant'] as const)('loads %s without losing login placeholders', async code => {
    const messages = await localizedMessages(code)
    expect(messages).toHaveProperty('nav.groups')
    expect(messages).not.toHaveProperty('nav.groups', 'Groups')
    expect(messages).toHaveProperty('auth.modal.loginTitle', expect.stringContaining('{siteName}'))
    expect(messages).toHaveProperty('admin.settings.title')
    expect(messages).not.toHaveProperty('portal.hero.titleStart', 'One API Key')
    expect(messages).not.toHaveProperty('profile.title', 'Profile Settings')
    expect(messages).not.toHaveProperty('onboarding.admin.welcome.title', '👋 Welcome to VSVE')
    expect(messages).not.toHaveProperty('profileSettings.language', 'Interface Language')
    if (code === 'zh-Hant') {
      expect(messages).not.toHaveProperty('portal.hero.titleStart', '一个密钥，')
    }
  })

  it('uses existing translation keys and preserves named placeholders in every column', () => {
    for (const [key, translations] of Object.entries(regionalByKey)) {
      expect(en).toHaveProperty(key)
      expect(zh).toHaveProperty(key)
      const source = key.split('.').reduce<unknown>((node, part) =>
        (node as Record<string, unknown>)[part], en)
      const slots = (text: string) => (text.match(/\{\w+\}/g) ?? []).sort()
      for (const text of translations) {
        expect(text.trim(), key).not.toBe('')
        expect(slots(text), key).toEqual(slots(String(source)))
        expect(() => baseCompile(text), key).not.toThrow()
      }
    }
  })
})
