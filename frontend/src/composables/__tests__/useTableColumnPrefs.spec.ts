import { describe, expect, it } from 'vitest'
import { useTableColumnPrefs } from '../useTableColumnPrefs'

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

describe('useTableColumnPrefs', () => {
  it('persists column visibility, respects locked columns, and resets cleanly', () => {
    const storage = createMemoryStorage()
    const prefs = useTableColumnPrefs({
      tableKey: 'usage_table',
      allKeys: ['model', 'group', 'cost', 'actions'],
      lockedKeys: ['actions'],
      storage
    })

    expect(prefs.isVisible('model')).toBe(true)
    prefs.toggleColumn('group')
    expect(prefs.isVisible('group')).toBe(false)

    // Locked column cannot be hidden
    prefs.toggleColumn('actions')
    expect(prefs.isVisible('actions')).toBe(true)

    // Restores persisted selection on fresh instance
    const prefsReloaded = useTableColumnPrefs({
      tableKey: 'usage_table',
      allKeys: ['model', 'group', 'cost', 'actions'],
      lockedKeys: ['actions'],
      storage
    })
    expect(prefsReloaded.isVisible('group')).toBe(false)
    expect(prefsReloaded.isVisible('model')).toBe(true)

    prefsReloaded.resetColumns()
    expect(prefsReloaded.isVisible('group')).toBe(true)
  })
})
