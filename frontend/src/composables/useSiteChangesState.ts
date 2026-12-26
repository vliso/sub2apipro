import { computed, ref } from 'vue'
import { getSiteChanges, type SiteChangeCounts } from '@/api/siteChanges'

const LAST_SEEN_STORAGE_KEY = 'vsve_site_changes_last_seen_at'

function readLastSeen(): string | null {
  if (typeof window === 'undefined') return null
  try {
    return window.localStorage.getItem(LAST_SEEN_STORAGE_KEY)
  } catch {
    return null
  }
}

const emptyCounts = (): SiteChangeCounts => ({
  all: 0,
  added: 0,
  removed: 0,
  price_changed: 0,
})

// Module-level shared reactive state so navbar popover and full /changes view stay in sync.
const lastSeenAt = ref<string | null>(readLastSeen())
const latestUpdatedAt = ref<string | null>(null)
const latestCounts = ref<SiteChangeCounts>(emptyCounts())
let indicatorInFlight: Promise<void> | null = null
let indicatorLoaded = false

export function isSiteChangesAbortError(error: unknown): boolean {
  if (!error || typeof error !== 'object') return false
  const err = error as { name?: string; code?: string }
  return err.name === 'CanceledError' || err.name === 'AbortError' || err.code === 'ERR_CANCELED'
}

export function markSiteChangesSeen(ts: string | null): void {
  if (!ts) return
  lastSeenAt.value = ts
  if (typeof window === 'undefined') return
  try {
    window.localStorage.setItem(LAST_SEEN_STORAGE_KEY, ts)
  } catch {
    // ignore storage quota errors
  }
}

export function resetSiteChangesState(): void {
  latestUpdatedAt.value = null
  latestCounts.value = emptyCounts()
  indicatorLoaded = false
  indicatorInFlight = null
}

export function syncSiteChangesSummary(
  updatedAt: string | null | undefined,
  counts?: SiteChangeCounts | null
): void {
  if (updatedAt !== undefined) {
    latestUpdatedAt.value = updatedAt || null
  }
  if (counts) {
    latestCounts.value = counts
  }
  indicatorLoaded = true
}

export async function prefetchSiteChangesIndicator(): Promise<void> {
  if (indicatorLoaded) return
  if (indicatorInFlight) {
    await indicatorInFlight
    return
  }
  indicatorInFlight = (async () => {
    try {
      const res = await getSiteChanges({ page: 1, page_size: 1 })
      syncSiteChangesSummary(res.updated_at || null, res.counts || emptyCounts())
    } catch {
      // Non-fatal for navbar indicator; keep indicatorLoaded=false so next open can retry.
    } finally {
      indicatorInFlight = null
    }
  })()
  await indicatorInFlight
}

export function formatSiteChangeUpdatedAt(
  iso: string | null,
  t: (key: string) => string,
  options?: { includeTodayPrefix?: boolean; includeYear?: boolean }
): string {
  if (!iso) return ''
  const dt = new Date(iso)
  if (Number.isNaN(dt.getTime())) return ''
  const now = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  const hm = `${pad(dt.getHours())}:${pad(dt.getMinutes())}`
  const isToday =
    dt.getFullYear() === now.getFullYear() &&
    dt.getMonth() === now.getMonth() &&
    dt.getDate() === now.getDate()
  if (isToday) {
    return options?.includeTodayPrefix ? `${t('siteChanges.today')} ${hm}` : hm
  }
  const yesterday = new Date(now)
  yesterday.setDate(now.getDate() - 1)
  const isYesterday =
    dt.getFullYear() === yesterday.getFullYear() &&
    dt.getMonth() === yesterday.getMonth() &&
    dt.getDate() === yesterday.getDate()
  if (isYesterday) return `${t('siteChanges.yesterday')} ${hm}`
  const md = `${pad(dt.getMonth() + 1)}-${pad(dt.getDate())} ${hm}`
  return options?.includeYear ? `${dt.getFullYear()}-${md}` : md
}

export function useSiteChangesState() {
  const hasUnread = computed(() => {
    if (!latestUpdatedAt.value || latestCounts.value.all === 0) return false
    const latestMs = new Date(latestUpdatedAt.value).getTime()
    if (Number.isNaN(latestMs)) return false
    if (!lastSeenAt.value) return true
    const seenMs = new Date(lastSeenAt.value).getTime()
    if (Number.isNaN(seenMs)) return true
    return latestMs > seenMs
  })

  return {
    lastSeenAt,
    latestUpdatedAt,
    latestCounts,
    hasUnread,
    markSiteChangesSeen,
    resetSiteChangesState,
    syncSiteChangesSummary,
    prefetchSiteChangesIndicator,
    formatSiteChangeUpdatedAt,
  }
}
