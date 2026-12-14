import { describe, expect, it } from 'vitest'
import { dailySpend, walletDates } from '../walletTrend'

describe('wallet spend trend', () => {
  it('covers 30 local dates through a leap day without modifying the input', () => {
    const end = new Date(2024, 2, 1, 0, 1)
    const dates = walletDates(end)
    expect(new Set(dates).size).toBe(30)
    expect(dates[0]).toBe('2024-02-01')
    expect(dates.slice(-2)).toEqual(['2024-02-29', '2024-03-01'])
    expect(end.getHours()).toBe(0)
  })

  it('keeps an isolated day at its actual position', () => {
    const dates = walletDates(new Date(2026, 0, 2))
    const costs = dailySpend(dates, [{ date: '2026-01-01', cost: 8, actual_cost: 3 }])
    expect(costs).toEqual([...Array(28).fill(0), 3, 0])
  })

  it('preserves zero actual charges and ignores out-of-range rows', () => {
    const costs = dailySpend(['a', 'b', 'c'], [{ date: 'c', cost: 1 }, { date: 'a', cost: 5, actual_cost: 0 }, { date: 'd', cost: 2 }])
    expect(costs).toEqual([0, 0, 1])
  })
})
