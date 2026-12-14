import { describe, expect, it } from 'vitest'
import { currencySymbol, formatPaymentAmount, quotePayment, roundPaymentAmount } from '../currency'

describe('formatPaymentAmount', () => {
  it('uses the currency default fraction digits', () => {
    expect(formatPaymentAmount(100, 'JPY', 'en-US')).not.toContain('.00')
    expect(formatPaymentAmount(100, 'KRW', 'en-US')).not.toContain('.00')
    expect(formatPaymentAmount(100, 'HKD', 'en-US')).toContain('.00')
  })
})

describe('currencySymbol', () => {
  it('maps common payment currencies and falls back safely', () => {
    expect(currencySymbol('USD')).toBe('$')
    expect(currencySymbol('cny')).toBe('¥')
    expect(currencySymbol('EUR')).toBe('€')
    expect(currencySymbol('')).toBe('¥')
    expect(currencySymbol('XYZ')).toBe('XYZ')
  })
})

describe('payment quotes', () => {
  it.each([
    ['JPY', 100, 1.1, 2, 102], ['USD', 100, 1.1, 1.1, 101.1],
    ['KWD', 1.001, 1, 0.011, 1.012], ['UGX', 101, 0.01, 1, 102],
    ['MGA', 1, 0.5, 1, 2], ['CNY', 7.55, 0, 0, 7.55],
  ] as const)('rounds %s fees to the next payment unit', (currency, amount, rate, fee, total) => {
    expect(quotePayment(amount, rate, currency)).toEqual({ fee, total })
  })

  it('rounds a decimal subscription conversion half up', () => {
    expect(roundPaymentAmount(1.5, 'CNY', 0.67)).toBe(1.01)
  })
})
