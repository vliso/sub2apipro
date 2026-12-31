import { createI18n } from 'vue-i18n'

export const availableLocales = [
  { code: 'en', name: 'English', flag: '🇺🇸' },
  { code: 'zh', name: '简体中文', flag: '🇨🇳' },
  { code: 'zh-Hant', name: '繁體中文', flag: '繁' },
  { code: 'ja', name: '日本語', flag: '🇯🇵' },
  { code: 'ko', name: '한국어', flag: '🇰🇷' },
  { code: 'de', name: 'Deutsch', flag: '🇩🇪' },
  { code: 'ru', name: 'Русский', flag: '🇷🇺' },
  { code: 'vi', name: 'Tiếng Việt', flag: '🇻🇳' }
] as const

type LocaleCode = (typeof availableLocales)[number]['code']

type LocaleMessages = Record<string, any>

const LOCALE_KEY = 'sub2api_locale'
const DEFAULT_LOCALE: LocaleCode = 'en'

async function loadMessages(code: LocaleCode): Promise<LocaleMessages> {
  if (code === 'zh') return (await import('./locales/zh')).default
  if (code === 'en') return (await import('./locales/en')).default
  const { localizedMessages } = await import('./locales/regional')
  return localizedMessages(code)
}

function isLocaleCode(value: string): value is LocaleCode {
  return availableLocales.some(({ code }) => code === value)
}

function getDefaultLocale(): LocaleCode {
  try {
    const saved = localStorage.getItem(LOCALE_KEY)
    if (saved && isLocaleCode(saved)) return saved
  } catch {
    // Browsers may disable persistent storage for this origin.
  }

  const browserLang = navigator.language.toLowerCase()
  if (/^zh-(tw|hk|mo|hant)/.test(browserLang)) return 'zh-Hant'
  if (browserLang.startsWith('zh')) {
    return 'zh'
  }

  const primary = browserLang.split('-')[0]
  return isLocaleCode(primary) ? primary : DEFAULT_LOCALE
}

export const i18n = createI18n({
  legacy: false,
  locale: getDefaultLocale(),
  fallbackLocale: DEFAULT_LOCALE,
  messages: {},
  // 禁用 HTML 消息警告 - 引导步骤使用富文本内容（driver.js 支持 HTML）
  // 这些内容是内部定义的，不存在 XSS 风险
  warnHtmlMessage: false
})

const localeLoads = new Map<LocaleCode, Promise<void>>()
let selection = 0

export function loadLocaleMessages(locale: LocaleCode): Promise<void> {
  const existing = localeLoads.get(locale)
  if (existing) return existing
  const loading = loadMessages(locale).then(messages => {
    i18n.global.setLocaleMessage(locale, messages)
  }).catch(error => {
    localeLoads.delete(locale)
    throw error
  })
  localeLoads.set(locale, loading)
  return loading
}

export async function initI18n(): Promise<void> {
  const current = getLocale()
  try {
    await loadLocaleMessages(current)
  } catch (error) {
    if (current === DEFAULT_LOCALE) throw error
    // A missing optional language pack must not leave the page blank.
    await loadLocaleMessages(DEFAULT_LOCALE)
    i18n.global.locale.value = DEFAULT_LOCALE
  }
  document.documentElement.lang = getLocale()
}

export async function setLocale(locale: string): Promise<'saved' | 'temporary' | 'ignored'> {
  if (!isLocaleCode(locale)) return 'ignored'
  const request = ++selection
  await loadLocaleMessages(locale)
  if (request !== selection) return 'ignored'

  i18n.global.locale.value = locale
  document.documentElement.lang = locale
  try {
    localStorage.setItem(LOCALE_KEY, locale)
    return 'saved'
  } catch {
    // Reloading the document would discard the selection.
    return 'temporary'
  }
}

export function getLocale(): LocaleCode {
  const current = i18n.global.locale.value
  return isLocaleCode(current) ? current : DEFAULT_LOCALE
}

export default i18n
