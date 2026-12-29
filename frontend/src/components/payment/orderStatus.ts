export const paymentTerminalErrors: ReadonlyMap<string, string> = new Map([
  ['FAILED', 'payment.result.failed'],
  ['EXPIRED', 'payment.qr.expired'],
  ['CANCELLED', 'payment.status.cancelled'],
])

// Payment has been confirmed even if fulfillment is still in progress.
export function isPaymentConfirmed(status: string | undefined | null): boolean {
  const value = status?.trim().toUpperCase()
  return value === 'COMPLETED' || value === 'PAID' || value === 'RECHARGING'
}
