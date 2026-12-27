import { describe, expect, it } from 'vitest'
import { useListViewState } from '../useListViewState'

function createMemoryStorage(): Storage {
  const map = new Map<string, string>()
  return {
    get length() {
      return map.size
    },
    clear: () => map.clear(),
    getItem: (key: string) => map.get(key) ?? null,
    key: (index: number) => Array.from(map.keys())[index] ?? null,
    removeItem: (key: string) => {
      map.delete(key)
    },
    setItem: (key: string, value: string) => {
      map.set(key, value)
    }
  }
}

describe('useListViewState', () => {
  it('saves, restores, and ignores unknown or corrupted entries', () => {
    const storage = createMemoryStorage()
    const state = useListViewState({
      key: 'test_list',
      defaults: { search: '', status: '', page: 1 },
      storage
    })

    expect(state.load()).toEqual({ search: '', status: '', page: 1 })

    state.save({ search: 'openai', page: 3 })
    expect(state.load()).toEqual({ search: 'openai', status: '', page: 3 })

    // Corrupted JSON falls back cleanly to defaults
    storage.setItem('vsve_list_state:test_list', '{bad-json')
    expect(state.load()).toEqual({ search: '', status: '', page: 1 })

    state.save({ status: 'active' })
    state.clear()
    expect(state.load()).toEqual({ search: '', status: '', page: 1 })
  })
})
