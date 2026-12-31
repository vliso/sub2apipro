import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

describe('locale selection', () => {
  beforeEach(() => {
    vi.resetModules()
    localStorage.clear()
  })

  afterEach(() => {
    vi.restoreAllMocks()
    localStorage.clear()
    document.documentElement.removeAttribute('lang')
  })

  it('recognizes a traditional Chinese browser and a saved preference', async () => {
    vi.spyOn(navigator, 'language', 'get').mockReturnValue('zh-HK')
    const { getLocale, initI18n, setLocale } = await import('../index')
    expect(getLocale()).toBe('zh-Hant')
    await initI18n()
    expect(document.documentElement.lang).toBe('zh-Hant')
    await setLocale('ja')
    vi.resetModules()
    expect((await import('../index')).getLocale()).toBe('ja')
  })

  it('keeps the most recent selection when two loads overlap', async () => {
    const { getLocale, setLocale, loadLocaleMessages } = await import('../index')
    await loadLocaleMessages('en')
    const first = setLocale('zh-Hant')
    const last = setLocale('en')
    expect(await Promise.all([first, last])).toEqual(['ignored', 'saved'])
    expect(getLocale()).toBe('en')
    expect(document.documentElement.lang).toBe('en')
    expect(localStorage.getItem('sub2api_locale')).toBe('en')
    expect(await setLocale('unknown')).toBe('ignored')
    expect(getLocale()).toBe('en')
  })

  it('keeps the chosen language in memory when storage is blocked', async () => {
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => { throw new Error('blocked') })
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('blocked') })
    const { getLocale, initI18n, setLocale } = await import('../index')
    await initI18n()
    expect(await setLocale('ko')).toBe('temporary')
    expect(getLocale()).toBe('ko')
    expect(document.documentElement.lang).toBe('ko')
  })
})
