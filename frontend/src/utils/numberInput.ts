export type NumericInputValue = number | string | null | undefined

export function isBlankNumericInput(value: NumericInputValue): boolean {
  if (value === null || value === undefined) return true
  if (typeof value === 'string') return value.trim() === ''
  return Number.isNaN(value)
}

function parseFiniteInput(value: NumericInputValue): number | null {
  if (isBlankNumericInput(value)) return null
  const num = typeof value === 'number' ? value : Number(value)
  return Number.isFinite(num) ? num : null
}

export function resolvePositiveIntInput(value: NumericInputValue, fallback = 1): number {
  return normalizePositiveIntOnBlur(value) ?? fallback
}

export function normalizePositiveIntOnBlur(value: NumericInputValue): number | null {
  const num = parseFiniteInput(value)
  return num === null ? null : Math.max(1, Math.trunc(num))
}

export function resolveOptionalPositiveIntInput(value: NumericInputValue): number | null {
  const num = parseFiniteInput(value)
  return num === null || num < 1 ? null : Math.trunc(num)
}

export function resolveNonNegativeNumberInput(value: NumericInputValue, fallback = 1): number {
  return normalizeNonNegativeNumberOnBlur(value) ?? fallback
}

export function normalizeNonNegativeNumberOnBlur(value: NumericInputValue): number | null {
  const num = parseFiniteInput(value)
  return num === null ? null : Math.max(0, num)
}
