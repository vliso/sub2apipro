import { watch } from 'vue'
import { useAnnouncementStore } from '@/stores/announcements'

// One visibility-aware poll per signed-in tab, independent of the current layout.
export function useAnnouncementSync(userId: () => number | undefined) {
  const store = useAnnouncementStore()
  watch(userId, (id, _, onCleanup) => {
    if (id == null) return

    let timer: ReturnType<typeof setInterval> | undefined
    function syncVisibility() {
      clearInterval(timer)
      if (document.visibilityState !== 'visible') return
      const refresh = () => {
        if (!store.loading) void store.fetchAnnouncements(true)
      }
      refresh()
      timer = setInterval(refresh, 60_000)
    }

    document.addEventListener('visibilitychange', syncVisibility)
    syncVisibility()
    onCleanup(() => {
      clearInterval(timer)
      document.removeEventListener('visibilitychange', syncVisibility)
      store.reset()
    })
  }, { immediate: true })
}
