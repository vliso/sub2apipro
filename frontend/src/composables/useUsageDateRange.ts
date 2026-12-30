import { ref } from 'vue'

export interface UsageRangeSelection {
  startDate: string
  endDate: string
  preset: string | null
}

export const quickRangeOptions = [
  { value: '24h', label: '24H' },
  { value: '7d', label: '7D' },
  { value: '30d', label: '30D' },
]

export function localDateLabel(date: Date): string {
  return [date.getFullYear(), String(date.getMonth() + 1).padStart(2, '0'), String(date.getDate()).padStart(2, '0')].join('-')
}

export function rollingDay(end = new Date()) {
  const start = new Date(end.getTime() - 86_400_000)
  return {
    start: localDateLabel(start),
    end: localDateLabel(end),
    times: { start_time: start.toISOString(), end_time: end.toISOString() },
  }
}

// Capture one immutable window per selection. Pagination, charts and export
// must use the same bounds even when their requests run several seconds apart.
export function useUsageDateRange() {
  const initial = rollingDay()
  const startDate = ref(initial.start)
  const endDate = ref(initial.end)
  const quickRange = ref('24h')
  const exactTimes = ref<Partial<typeof initial.times>>(initial.times)

  function selectRollingDay(end = new Date()) {
    const range = rollingDay(end)
    startDate.value = range.start
    endDate.value = range.end
    exactTimes.value = range.times
    quickRange.value = '24h'
  }

  function selectRange(range: UsageRangeSelection) {
    if (range.preset === 'last24Hours') {
      selectRollingDay()
      return
    }
    startDate.value = range.startDate
    endDate.value = range.endDate
    exactTimes.value = {}
    quickRange.value = range.preset === '7days' ? '7d' : range.preset === '30days' ? '30d' : ''
  }

  function selectQuickRange(value: string) {
    if (value === '24h') {
      selectRollingDay()
      return
    }
    const end = new Date()
    const start = new Date(end)
    start.setDate(start.getDate() - (value === '30d' ? 29 : 6))
    selectRange({
      startDate: localDateLabel(start),
      endDate: localDateLabel(end),
      preset: value === '30d' ? '30days' : '7days',
    })
  }

  return { startDate, endDate, exactTimes, quickRange, selectRange, selectQuickRange, selectRollingDay }
}
