import { ref, computed } from 'vue'

const STORAGE_PREFIX = 'vsve_table_cols:'

export interface TableColumnPrefsOptions {
  tableKey: string
  allKeys: string[]
  defaultVisibleKeys?: string[]
  lockedKeys?: string[]
  storage?: Storage
}

function getStorage(custom?: Storage): Storage | null {
  if (custom) return custom
  if (typeof window === 'undefined') return null
  try {
    return window.localStorage
  } catch {
    return null
  }
}

export function useTableColumnPrefs(options: TableColumnPrefsOptions) {
  const storageKey = `${STORAGE_PREFIX}${options.tableKey}`
  const allowed = new Set(options.allKeys)
  const locked = new Set(options.lockedKeys ?? [])
  const defaults = (options.defaultVisibleKeys ?? options.allKeys).filter((k) => allowed.has(k))

  function readInitial(): string[] {
    const store = getStorage(options.storage)
    if (!store) return [...defaults]
    try {
      const raw = store.getItem(storageKey)
      if (!raw) return [...defaults]
      const parsed = JSON.parse(raw)
      if (!Array.isArray(parsed)) return [...defaults]
      const valid = parsed.filter((k): k is string => typeof k === 'string' && allowed.has(k))
      for (const lk of locked) {
        if (allowed.has(lk) && !valid.includes(lk)) valid.push(lk)
      }
      return valid.length > 0 ? valid : [...defaults]
    } catch {
      return [...defaults]
    }
  }

  const visibleKeys = ref<string[]>(readInitial())

  function persist(keys: string[]) {
    const store = getStorage(options.storage)
    if (!store) return
    try {
      store.setItem(storageKey, JSON.stringify(keys))
    } catch {
      // Ignore quota errors
    }
  }

  const visibleKeySet = computed(() => new Set(visibleKeys.value))

  function isVisible(key: string): boolean {
    return visibleKeySet.value.has(key)
  }

  function toggleColumn(key: string): void {
    if (!allowed.has(key) || locked.has(key)) return
    const next = visibleKeys.value.includes(key)
      ? visibleKeys.value.filter((k) => k !== key)
      : [...visibleKeys.value, key]
    if (next.length === 0) return
    visibleKeys.value = next
    persist(next)
  }

  function resetColumns(): void {
    visibleKeys.value = [...defaults]
    const store = getStorage(options.storage)
    if (!store) return
    try {
      store.removeItem(storageKey)
    } catch {
      // Ignore
    }
  }

  return {
    visibleKeys,
    isVisible,
    toggleColumn,
    resetColumns
  }
}
