import { ref } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import { useDisplayOrder } from '../useDisplayOrder'

const { put } = vi.hoisted(() => ({ put: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: { put } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('display order', () => {
  it('preserves IDs, ignores overlapping requests and rolls back failed saves', async () => {
    const rows = ref([{ id: 21 }, { id: 42 }])
    const reload = vi.fn()
    const { reorder, canDrag } = useDisplayOrder('users', rows, () => true, reload)
    put.mockRejectedValueOnce(new Error('stale'))
    const pending = reorder({ oldIndex: 0, newIndex: 1 })
    expect(rows.value[0].id).toBe(42)
    expect(canDrag.value).toBe(false)
    await reorder({ oldIndex: 0, newIndex: 1 })
    await pending
    expect(put).toHaveBeenCalledTimes(1)
    expect(put).toHaveBeenCalledWith('/admin/users/display-order', { before: [21, 42], after: [42, 21] })
    expect(rows.value[0].id).toBe(21)
    expect(reload).toHaveBeenCalledTimes(1)
    expect(canDrag.value).toBe(true)
  })
})
