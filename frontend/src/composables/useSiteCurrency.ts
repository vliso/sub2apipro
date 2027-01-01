/**
 * Global Site Display Currency Composable (Pure Presentation Layer)
 *
 * All backend accounting, balances, quotas, and usage costs remain strictly in USD.
 * Switching currency (either via Admin default setting or the top-bar user switcher)
 * only converts display amounts on the frontend — zero backend data is mutated.
 */

import { computed, ref } from 'vue'
import { apiClient } from '@/api/client'

export type SiteCurrencyCode =
  | 'CNY'
  | 'USD'
  | 'EUR'
  | 'GBP'
  | 'JPY'
  | 'KRW'
  | 'HKD'
  | 'TWD'
  | 'SGD'
  | 'RUB'
  | 'VND'

export interface SiteCurrencyOption {
  code: SiteCurrencyCode
  symbol: string
  nameZh: string
  nameEn: string
  /** Reference units per 1 USD (CNY uses admin-configured site_currency_rate) */
  defaultRateFromUsd: number
  /** High-denomination currencies where large values look cleaner without decimals */
  zeroDecimalDisplay?: boolean
}

export const SITE_CURRENCY_OPTIONS: SiteCurrencyOption[] = [
  { code: 'CNY', symbol: '¥', nameZh: '人民币', nameEn: 'Chinese Yuan', defaultRateFromUsd: 7.2 },
  { code: 'USD', symbol: '$', nameZh: '美元', nameEn: 'US Dollar', defaultRateFromUsd: 1 },
  { code: 'EUR', symbol: '€', nameZh: '欧元', nameEn: 'Euro', defaultRateFromUsd: 0.92 },
  { code: 'GBP', symbol: '£', nameZh: '英镑', nameEn: 'British Pound', defaultRateFromUsd: 0.79 },
  { code: 'JPY', symbol: 'JP¥', nameZh: '日元', nameEn: 'Japanese Yen', defaultRateFromUsd: 154, zeroDecimalDisplay: true },
  { code: 'KRW', symbol: '₩', nameZh: '韩元', nameEn: 'Korean Won', defaultRateFromUsd: 1380, zeroDecimalDisplay: true },
  { code: 'HKD', symbol: 'HK$', nameZh: '港元', nameEn: 'Hong Kong Dollar', defaultRateFromUsd: 7.78 },
  { code: 'TWD', symbol: 'NT$', nameZh: '新台币', nameEn: 'New Taiwan Dollar', defaultRateFromUsd: 32.5 },
  { code: 'SGD', symbol: 'S$', nameZh: '新加坡元', nameEn: 'Singapore Dollar', defaultRateFromUsd: 1.34 },
  { code: 'RUB', symbol: '₽', nameZh: '俄罗斯卢布', nameEn: 'Russian Ruble', defaultRateFromUsd: 92 },
  { code: 'VND', symbol: '₫', nameZh: '越南盾', nameEn: 'Vietnamese Dong', defaultRateFromUsd: 25400, zeroDecimalDisplay: true },
]

const CURRENCY_MAP = new Map<SiteCurrencyCode, SiteCurrencyOption>(
  SITE_CURRENCY_OPTIONS.map((item) => [item.code, item])
)

const STORAGE_KEY = 'vsve_user_display_currency'
export const DEFAULT_SITE_CURRENCY: SiteCurrencyCode = 'USD'
export const DEFAULT_CNY_RATE = 7.2

export function normalizeSiteCurrencyCode(raw?: string | null): SiteCurrencyCode {
  if (!raw) return DEFAULT_SITE_CURRENCY
  const code = String(raw).trim().toUpperCase() as SiteCurrencyCode
  return CURRENCY_MAP.has(code) ? code : DEFAULT_SITE_CURRENCY
}

export function isSupportedSiteCurrencyCode(raw?: string | null): raw is SiteCurrencyCode {
  if (!raw) return false
  return CURRENCY_MAP.has(String(raw).trim().toUpperCase() as SiteCurrencyCode)
}

export function normalizeSiteCurrencyRate(raw?: number | string | null): number {
  const parsed = typeof raw === 'number' ? raw : Number(raw)
  if (!Number.isFinite(parsed) || parsed <= 0) return DEFAULT_CNY_RATE
  return Math.min(1000, Math.max(0.01, Math.round(parsed * 10000) / 10000))
}

function readStoredUserCurrency(): SiteCurrencyCode | null {
  if (typeof window === 'undefined') return null
  try {
    const stored = window.localStorage.getItem(STORAGE_KEY)
    return isSupportedSiteCurrencyCode(stored) ? (stored.trim().toUpperCase() as SiteCurrencyCode) : null
  } catch {
    return null
  }
}

function readInitialServerConfig(): { currency: SiteCurrencyCode; rate: number } {
  if (typeof window === 'undefined') {
    return { currency: DEFAULT_SITE_CURRENCY, rate: DEFAULT_CNY_RATE }
  }
  const cfg = (window as unknown as { __APP_CONFIG__?: { site_currency?: string; site_currency_rate?: number } }).__APP_CONFIG__
  return {
    currency: normalizeSiteCurrencyCode(cfg?.site_currency),
    rate: normalizeSiteCurrencyRate(cfg?.site_currency_rate),
  }
}

export interface DisplayRates {
  date: string
  rates: Partial<Record<SiteCurrencyCode, number>>
}

const liveRates = ref<DisplayRates | null>(null)
let ratesFetchInFlight: Promise<void> | null = null
export const rateDate = computed(() => liveRates.value?.date)

export async function refreshDisplayRates(): Promise<void> {
  if (ratesFetchInFlight) {
    await ratesFetchInFlight
    return
  }
  ratesFetchInFlight = (async () => {
    try {
      // 该模块在主应用中已经被大量静态使用，保持静态导入可以避免构建时
      // 同一个模块同时生成动态与静态依赖，消除无法拆包的 Rollup 警告。
      const { data } = await apiClient.get<DisplayRates>('/settings/exchange-rates', { timeout: 7000 })
      const entries = data?.rates ? Object.values(data.rates).filter((v) => typeof v === 'number' && Number.isFinite(v) && v > 0) : []
      if (data?.date && entries.length > 0) liveRates.value = data
    } catch {
      // Offline clients retain the last snapshot and display its source date.
    } finally {
      ratesFetchInFlight = null
    }
  })()
  await ratesFetchInFlight
}

const initial = readInitialServerConfig()
const serverDefaultCurrencyRef = ref<SiteCurrencyCode>(initial.currency)
const serverCnyRateRef = ref<number>(initial.rate)
const userOverrideCurrencyRef = ref<SiteCurrencyCode | null>(readStoredUserCurrency())

/**
 * Called by appStore whenever public settings are hydrated or refreshed.
 */
export function syncServerSiteCurrency(currency?: string | null, cnyRate?: number | null): void {
  if (currency !== undefined && currency !== null && currency !== '') {
    serverDefaultCurrencyRef.value = normalizeSiteCurrencyCode(currency)
  }
  if (cnyRate !== undefined && cnyRate !== null) {
    serverCnyRateRef.value = normalizeSiteCurrencyRate(cnyRate)
  }
}

/**
 * Sets a user-local display currency preference (persisted in localStorage).
 */
export function setUserDisplayCurrency(code: SiteCurrencyCode): void {
  const normalized = normalizeSiteCurrencyCode(code)
  userOverrideCurrencyRef.value = normalized
  if (typeof window !== 'undefined') {
    try {
      window.localStorage.setItem(STORAGE_KEY, normalized)
    } catch {
      // ignore storage quota errors
    }
  }
}

/**
 * Clears any user-local display currency override so the admin site default applies immediately.
 */
export function clearUserDisplayCurrencyOverride(): void {
  userOverrideCurrencyRef.value = null
  if (typeof window !== 'undefined') {
    try {
      window.localStorage.removeItem(STORAGE_KEY)
    } catch {
      // ignore storage errors
    }
  }
}

export function getCurrencyOption(code: SiteCurrencyCode): SiteCurrencyOption {
  return CURRENCY_MAP.get(code) ?? CURRENCY_MAP.get(DEFAULT_SITE_CURRENCY)!
}

export function getRateForCurrency(code: SiteCurrencyCode, cnyRate = serverCnyRateRef.value): number {
  if (code === 'USD') return 1
  if (code === 'CNY') return normalizeSiteCurrencyRate(cnyRate)
  const rate = liveRates.value?.rates[code]
  return rate && rate > 0 && Number.isFinite(rate) ? rate : getCurrencyOption(code).defaultRateFromUsd
}

export function getActiveSiteCurrencyCode(): SiteCurrencyCode {
  return userOverrideCurrencyRef.value ?? serverDefaultCurrencyRef.value
}

export function getActiveSiteCurrencyOption(): SiteCurrencyOption {
  return getCurrencyOption(getActiveSiteCurrencyCode())
}

export function getActiveSiteCurrencyRate(): number {
  return getRateForCurrency(getActiveSiteCurrencyCode(), serverCnyRateRef.value)
}

export function convertUsdToSiteCurrency(usdAmount: number | null | undefined): number {
  const n = Number(usdAmount ?? 0)
  if (!Number.isFinite(n)) return 0
  return n * getActiveSiteCurrencyRate()
}

function resolveDisplayDecimals(absConverted: number, requestedDecimals: number, option: SiteCurrencyOption): number {
  if (!option.zeroDecimalDisplay) return requestedDecimals
  if (requestedDecimals <= 2) {
    if (absConverted === 0 || absConverted >= 10) return 0
    return 2
  }
  // Micro-cost display (e.g., 4 decimals in USD): keep compact precision when converted value is large
  if (absConverted >= 100) return 0
  if (absConverted >= 1) return 2
  return requestedDecimals
}

/**
 * Formats a USD ledger amount into the active site display currency (default 2 decimals).
 * Example: formatSiteMoney(128.5) -> "$128.50" (USD) or "¥925.20" (CNY @ 7.2)
 */
export function formatSiteMoney(
  usdAmount: number | null | undefined,
  decimals = 2,
  options?: { grouping?: boolean; indicateSubPrecision?: boolean }
): string {
  const option = getActiveSiteCurrencyOption()
  const raw = Number(usdAmount ?? 0)
  const safeUsd = Number.isFinite(raw) ? raw : 0
  const converted = safeUsd * getActiveSiteCurrencyRate()
  const absVal = Math.abs(converted)
  const d = Math.max(0, Math.min(20, resolveDisplayDecimals(absVal, decimals, option)))
  const roundedZero = Number(absVal.toFixed(d)) === 0
  if (options?.indicateSubPrecision && safeUsd > 0 && converted > 0 && roundedZero) {
    const minUnit = (10 ** -d).toFixed(d)
    return `< ${option.symbol}${minUnit}`
  }
  const sign = converted < 0 && !roundedZero ? '-' : ''
  const formatted = options?.grouping
    ? absVal.toLocaleString(undefined, { minimumFractionDigits: d, maximumFractionDigits: d })
    : absVal.toFixed(d)
  return `${sign}${option.symbol}${formatted}`
}

/**
 * Formats a micro-cost USD amount (e.g., API usage cost, default 4 decimals).
 */
export function formatSiteCost(
  usdAmount: number | null | undefined,
  decimals = 4,
  options?: { indicateSubPrecision?: boolean }
): string {
  return formatSiteMoney(usdAmount, decimals, options)
}

/**
 * Formats a balance into split integer/fraction parts for large Hero wallet typography.
 */
export function formatSiteMoneyParts(
  usdAmount: number | null | undefined,
  decimals = 2
): { sign: string; symbol: string; integer: string; fraction: string; full: string } {
  const option = getActiveSiteCurrencyOption()
  const raw = Number(usdAmount ?? 0)
  const safeUsd = Number.isFinite(raw) ? raw : 0
  const converted = safeUsd * getActiveSiteCurrencyRate()
  const absVal = Math.abs(converted)
  const d = Math.max(0, Math.min(20, resolveDisplayDecimals(absVal, decimals, option)))
  const fixed = absVal.toFixed(d)
  const sign = converted < 0 && Number(fixed) !== 0 ? '-' : ''
  const [intRaw, fracRaw] = fixed.split('.')
  const integer = Number(intRaw || 0).toLocaleString('en-US')
  const fraction = d > 0 && fracRaw !== undefined ? `.${fracRaw}` : ''
  return {
    sign,
    symbol: option.symbol,
    integer,
    fraction,
    full: `${sign}${option.symbol}${integer}${fraction}`,
  }
}

/**
 * Formats a USD unit price (Model Plaza per 1M / 1K tokens or per call) in the active site currency.
 */
export function formatSiteUnitPrice(usdPerUnit: number | null | undefined): string {
  const option = getActiveSiteCurrencyOption()
  const raw = Number(usdPerUnit ?? 0)
  if (!Number.isFinite(raw) || raw < 0) return `${option.symbol}0.00`
  if (raw === 0) return option.zeroDecimalDisplay ? `${option.symbol}0` : `${option.symbol}0.00`

  const converted = raw * getActiveSiteCurrencyRate()
  if (option.zeroDecimalDisplay && converted >= 100) {
    return `${option.symbol}${Math.round(converted).toLocaleString('en-US')}`
  }
  if (converted >= 0.01) {
    return `${option.symbol}${converted.toFixed(2)}`
  }
  if (converted >= 0.001) {
    return `${option.symbol}${converted.toFixed(3)}`
  }
  return `${option.symbol}${converted.toFixed(4)}`
}

export function useSiteCurrency() {
  const activeCurrency = computed<SiteCurrencyCode>(() => getActiveSiteCurrencyCode())
  const activeOption = computed<SiteCurrencyOption>(() => getActiveSiteCurrencyOption())
  const currencySymbol = computed<string>(() => activeOption.value.symbol)
  const currencyCode = computed<SiteCurrencyCode>(() => activeCurrency.value)
  const currencyRate = computed<number>(() => getActiveSiteCurrencyRate())
  const siteDefaultCurrency = computed<SiteCurrencyCode>(() => serverDefaultCurrencyRef.value)
  const siteCnyRate = computed<number>(() => serverCnyRateRef.value)
  const hasUserOverride = computed<boolean>(() => userOverrideCurrencyRef.value !== null)
  const isUsd = computed<boolean>(() => activeCurrency.value === 'USD')

  return {
    currencies: SITE_CURRENCY_OPTIONS,
    activeCurrency,
    activeOption,
    currencySymbol,
    currencyCode,
    currencyRate,
    siteDefaultCurrency,
    siteCnyRate,
    hasUserOverride,
    isUsd,
    setUserCurrency: setUserDisplayCurrency,
    clearUserOverride: clearUserDisplayCurrencyOverride,
    convertFromUsd: convertUsdToSiteCurrency,
    formatMoney: formatSiteMoney,
    formatCost: formatSiteCost,
    formatMoneyParts: formatSiteMoneyParts,
    formatUnitPrice: formatSiteUnitPrice,
  }
}
