import { computed, ref, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'
import { useAppStore } from '@/stores/app'

export function useDisplayOrder<T extends { id: number }>(
  resource: 'users' | 'channels' | 'proxies' | 'groups',
  rows: Ref<T[]>,
  enabled: () => boolean,
  reload: () => Promise<void>
) {
  const { t } = useI18n()
  const store = useAppStore()
  const saving = ref(false)
  const canDrag = computed(() => !saving.value && enabled() && rows.value.length > 1)
  const orderColumn = { key: 'sort_order', label: '#', sortable: true, class: 'w-12' }

  async function reorder({ oldIndex, newIndex }: { oldIndex: number; newIndex: number }) {
    const previous = rows.value
    if (!canDrag.value || oldIndex === newIndex || !previous[oldIndex] || !previous[newIndex]) return
    const next = [...previous]
    next.splice(newIndex, 0, ...next.splice(oldIndex, 1))
    saving.value = true
    rows.value = next
    const optimistic = rows.value
    try {
      await apiClient.put('/admin/' + resource + '/display-order', {
        before: previous.map(row => row.id),
        after: next.map(row => row.id)
      })
      store.showSuccess(t('common.saved'))
    } catch {
      if (rows.value === optimistic) rows.value = previous
      store.showError(t('common.orderFailed'))
      try {
        await reload()
      } catch {
        // Reload error is already handled or non-fatal after optimistic rollback.
      }
    } finally {
      saving.value = false
    }
  }

  return { canDrag, orderColumn, reorder }
}
