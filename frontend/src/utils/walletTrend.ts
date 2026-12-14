import { formatDateLocalInput } from './format'

export function walletDates(end: Date): string[] {
  const day = new Date(end)
  day.setHours(12, 0, 0, 0)
  day.setDate(day.getDate() - 29)
  return Array.from({ length: 30 }, () => {
    const date = formatDateLocalInput(day)
    day.setDate(day.getDate() + 1)
    return date
  })
}

interface SpendRow {
  date: string
  actual_cost?: number | null
  cost: number
}

export function dailySpend(dates: string[], rows: SpendRow[]): number[] {
  const costs = new Map(rows.map((row) => [row.date, row.actual_cost ?? row.cost]))
  return dates.map((date) => costs.get(date) ?? 0)
}
