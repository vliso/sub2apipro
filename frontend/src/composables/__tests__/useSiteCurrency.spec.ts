import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  clearUserDisplayCurrencyOverride,
  formatSiteCost,
  formatSiteMoney,
  formatSiteMoneyParts,
  formatSiteUnitPrice,
  setUserDisplayCurrency,
  syncServerSiteCurrency,
  useSiteCurrency,
} from '../useSiteCurrency'

describe('useSiteCurrency', () => {
  beforeEach(() => {
    clearUserDisplayCurrencyOverride()
    syncServerSiteCurrency('USD', 7.2)
  })

  afterEach(() => {
    clearUserDisplayCurrencyOverride()
    syncServerSiteCurrency('USD', 7.2)
  })

  it('keeps the in-memory preference when browser storage is unavailable', () => {
    const storage = vi.spyOn(window, 'localStorage', 'get').mockImplementation(() => { throw new Error('storage disabled') })
    try {
      const { activeCurrency } = useSiteCurrency()
      setUserDisplayCurrency('JPY')
      expect(activeCurrency.value).toBe('JPY')
      clearUserDisplayCurrencyOverride()
      expect(activeCurrency.value).toBe('USD')
    } finally {
      storage.mockRestore()
    }
  })

  it('defaults to USD with 1:1 rate', () => {
    const { activeCurrency, currencySymbol, currencyRate } = useSiteCurrency()
    expect(activeCurrency.value).toBe('USD')
    expect(currencySymbol.value).toBe('$')
    expect(currencyRate.value).toBe(1)
    expect(formatSiteMoney(128.5)).toBe('$128.50')
    expect(formatSiteCost(0.0012, 4)).toBe('$0.0012')
    expect(formatSiteUnitPrice(3)).toBe('$3.00')
  })

  it('switches site-wide to CNY using configured rate without mutating USD amounts', () => {
    syncServerSiteCurrency('CNY', 7.2)
    expect(formatSiteMoney(100)).toBe('¥720.00')
    expect(formatSiteCost(0.01, 4)).toBe('¥0.0720')
    expect(formatSiteMoneyParts(100)).toEqual({
      sign: '',
      symbol: '¥',
      integer: '720',
      fraction: '.00',
      full: '¥720.00',
    })

    // Switching back to USD is 100% lossless
    syncServerSiteCurrency('USD', 7.2)
    expect(formatSiteMoney(100)).toBe('$100.00')
  })

  it('supports custom 1:1 CNY parity mode and user local currency override', () => {
    syncServerSiteCurrency('CNY', 1)
    expect(formatSiteMoney(50)).toBe('¥50.00')

    // User switches locally to EUR or JPY
    setUserDisplayCurrency('EUR')
    expect(formatSiteMoney(100)).toBe('€92.00')

    setUserDisplayCurrency('JPY')
    expect(formatSiteMoney(10)).toBe('JP¥1540')

    // Clearing override returns immediately to admin site default
    clearUserDisplayCurrencyOverride()
    expect(formatSiteMoney(50)).toBe('¥50.00')
  })
})
