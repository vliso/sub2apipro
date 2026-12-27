/**
 * Lightweight sessionStorage-backed state persistence for admin list views.
 * Only store non-sensitive UI state (filter values, page number, page size, scroll position).
 * Never store credentials, tokens, or personal data.
 */

const STORAGE_PREFIX = 'vsve_list_state:'

export interface ListViewStateOptions<T extends Record<string, unknown>> {
  key: string
  defaults: T
  storage?: Storage
}

function getStorage(custom?: Storage): Storage | null {
  if (custom) return custom
  if (typeof window === 'undefined') return null
  try {
    return window.sessionStorage
  } catch {
    return null
  }
}

export function useListViewState<T extends Record<string, unknown>>(options: ListViewStateOptions<T>) {
  const storageKey = `${STORAGE_PREFIX}${options.key}`

  function load(): T {
    const store = getStorage(options.storage)
    if (!store) return { ...options.defaults }
    try {
      const raw = store.getItem(storageKey)
      if (!raw) return { ...options.defaults }
      const parsed = JSON.parse(raw)
      if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
        return { ...options.defaults }
      }
      const merged = { ...options.defaults } as Record<string, unknown>
      for (const k of Object.keys(options.defaults)) {
        if (Object.prototype.hasOwnProperty.call(parsed, k)) {
          merged[k] = (parsed as Record<string, unknown>)[k]
        }
      }
      return merged as T
    } catch {
      return { ...options.defaults }
    }
  }

  function save(partial: Partial<T>): void {
    const store = getStorage(options.storage)
    if (!store) return
    try {
      const current = load()
      const next = { ...current, ...partial }
      store.setItem(storageKey, JSON.stringify(next))
    } catch {
      // Ignore quota / private-mode storage errors
    }
  }

  function clear(): void {
    const store = getStorage(options.storage)
    if (!store) return
    try {
      store.removeItem(storageKey)
    } catch {
      // Ignore
    }
  }

  return { load, save, clear }
}
