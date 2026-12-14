import Decimal from 'decimal.js'

export const DEFAULT_PAYMENT_CURRENCY = 'CNY'

const PAYMENT_CURRENCY_SYMBOLS: Record<string, string> = {
  USD: '$',
  CNY: '¥',
  RMB: '¥',
  EUR: '€',
  GBP: '£',
  JPY: '¥',
  HKD: 'HK$',
  TWD: 'NT$',
  KRW: '₩',
  AUD: 'A$',
  CAD: 'C$',
  SGD: 'S$',
  NZD: 'NZ$',
  MOP: 'MOP$',
  MYR: 'RM',
  THB: '฿',
  PHP: '₱',
  INR: '₹',
}

export function normalizePaymentCurrency(currency?: string | null): string {
  const normalized = String(currency || '').trim().toUpperCase()
  return /^[A-Z]{3}$/.test(normalized) ? normalized : DEFAULT_PAYMENT_CURRENCY
}

export function currencySymbol(currency?: string | null): string {
  const normalized = normalizePaymentCurrency(currency)
  return PAYMENT_CURRENCY_SYMBOLS[normalized] || normalized
}

// Match backend/internal/payment/currency.go, including the legacy ISK/UGX rules.
const wholeCurrencies = new Set('BIF CLP DJF GNF JPY KMF KRW MGA PYG RWF VND VUV XAF XOF XPF ISK UGX'.split(' '))
const threeDigitCurrencies = new Set('BHD IQD JOD KWD LYD OMR TND'.split(' '))

export function paymentCurrencyFractionDigits(currency: string): number {
  const code = normalizePaymentCurrency(currency)
  if (wholeCurrencies.has(code)) return 0
  return threeDigitCurrencies.has(code) ? 3 : 2
}

export function roundPaymentAmount(value: number, currency: string, rate = 1): number {
  if (!Number.isFinite(value) || !Number.isFinite(rate)) return 0
  return new Decimal(value).times(rate).toDecimalPlaces(paymentCurrencyFractionDigits(currency), Decimal.ROUND_HALF_UP).toNumber()
}

// The order API rounds the fee up before adding it to the payment base.
export function quotePayment(base: number, feeRate: number, currency: string) {
  if (!Number.isFinite(base) || base <= 0) return { fee: 0, total: 0 }
  if (!Number.isFinite(feeRate) || feeRate <= 0) return { fee: 0, total: base }
  const digits = paymentCurrencyFractionDigits(currency)
  const amount = new Decimal(base)
  const fee = amount.times(feeRate).div(100).toDecimalPlaces(digits, Decimal.ROUND_UP)
  return { fee: fee.toNumber(), total: amount.plus(fee).toDecimalPlaces(digits, Decimal.ROUND_HALF_UP).toNumber() }
}

export function formatPaymentAmount(amount: number, currency?: string | null, locale?: string): string {
  const normalized = normalizePaymentCurrency(currency)
  const fractionDigits = paymentCurrencyFractionDigits(normalized)
  try {
    return new Intl.NumberFormat(locale || undefined, {
      style: 'currency',
      currency: normalized,
      currencyDisplay: 'narrowSymbol',
      minimumFractionDigits: fractionDigits,
      maximumFractionDigits: fractionDigits,
    }).format(Number.isFinite(amount) ? amount : 0)
  } catch {
    return `${normalized} ${(Number.isFinite(amount) ? amount : 0).toFixed(fractionDigits)}`
  }
}
