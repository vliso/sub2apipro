import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { announcementsAPI } from '@/api'
import type { UserAnnouncement } from '@/types'

const THROTTLE_MS = 60_000

export const useAnnouncementStore = defineStore('announcements', () => {
  // State
  const announcements = ref<UserAnnouncement[]>([])
  const loading = ref(false)
  const lastFetchTime = ref(0)
  const popupQueue = ref<UserAnnouncement[]>([])
  const currentPopup = ref<UserAnnouncement | null>(null)

  // Session-scoped dedup set — not reactive, used as plain lookup only
  let shownPopupIds = new Set<number>()
  let fetchGeneration = 0
  let session = 0
  let popupTimer: ReturnType<typeof setTimeout> | undefined

  // Getters
  const unreadCount = computed(() =>
    announcements.value.filter((a) => !a.read_at).length
  )

  // Actions
  async function fetchAnnouncements(force = false) {
    const now = Date.now()
    if (!force && lastFetchTime.value > 0 && now - lastFetchTime.value < THROTTLE_MS) {
      return
    }

    // Set immediately to prevent concurrent duplicate requests
    lastFetchTime.value = now
    const generation = ++fetchGeneration

    try {
      loading.value = true
      const all = await announcementsAPI.list(false)
      if (generation !== fetchGeneration) return
      // A refresh started before a read acknowledgement must not resurrect its unread dot.
      const read = new Map(announcements.value.filter(a => a.read_at).map(a => [a.id, a.read_at]))
      announcements.value = all.map(a =>
        !a.read_at && read.has(a.id) ? { ...a, read_at: read.get(a.id) } : a
      )
      enqueueNewPopups()
    } catch (err: any) {
      if (generation !== fetchGeneration) return
      // Revert throttle timestamp on failure so retry is allowed
      lastFetchTime.value = 0
      console.error('Failed to fetch announcements:', err)
    } finally {
      if (generation === fetchGeneration) loading.value = false
    }
  }

  function enqueueNewPopups() {
    const eligible = announcements.value.filter(a => a.notify_mode === 'popup' && !a.read_at)
    if (currentPopup.value) {
      const currentId = currentPopup.value.id
      currentPopup.value = eligible.find(a => a.id === currentId) ?? null
    }
    popupQueue.value = eligible.filter(a => !shownPopupIds.has(a.id))
    if (!currentPopup.value && !popupTimer) showNextPopup()
  }

  function showNextPopup() {
    if (popupQueue.value.length === 0) {
      currentPopup.value = null
      return
    }
    currentPopup.value = popupQueue.value.shift()!
    shownPopupIds.add(currentPopup.value.id)
  }

  async function dismissPopup() {
    if (!currentPopup.value) return
    const id = currentPopup.value.id
    currentPopup.value = null

    // Mark as read (fire-and-forget, UI already updated)
    markAsRead(id)

    // Show next popup after a short delay
    if (popupQueue.value.length > 0) {
      popupTimer = setTimeout(() => {
        popupTimer = undefined
        showNextPopup()
      }, 300)
    }
  }

  async function markAsRead(id: number) {
    const owner = session
    try {
      await announcementsAPI.markRead(id)
      if (owner !== session) return false
      const ann = announcements.value.find((a) => a.id === id)
      if (ann) {
        ann.read_at = new Date().toISOString()
        enqueueNewPopups()
      }
      return true
    } catch (err: any) {
      console.error('Failed to mark announcement as read:', err)
      return false
    }
  }

  async function markAllAsRead() {
    const unread = announcements.value.filter((a) => !a.read_at)
    if (unread.length === 0) return

    const owner = session
    try {
      loading.value = true
      // The API returns up to 200 items. Keep read acknowledgements bounded.
      let failure: PromiseRejectedResult | undefined
      for (let i = 0; i < unread.length && owner === session; i += 5) {
        const results = await Promise.allSettled(unread.slice(i, i + 5).map(async (a) => {
          await announcementsAPI.markRead(a.id)
          if (owner !== session) return
          const current = announcements.value.find(item => item.id === a.id)
          if (current) current.read_at = new Date().toISOString()
        }))
        failure ??= results.find((result): result is PromiseRejectedResult => result.status === 'rejected')
      }
      if (owner !== session) return
      enqueueNewPopups()
      if (failure) throw failure.reason
    } finally {
      if (owner === session) loading.value = false
    }
  }

  function reset() {
    session++
    clearTimeout(popupTimer)
    popupTimer = undefined
    fetchGeneration++
    announcements.value = []
    lastFetchTime.value = 0
    shownPopupIds = new Set()
    popupQueue.value = []
    currentPopup.value = null
    loading.value = false
  }

  return {
    // State
    announcements,
    loading,
    currentPopup,
    // Getters
    unreadCount,
    // Actions
    fetchAnnouncements,
    dismissPopup,
    markAsRead,
    markAllAsRead,
    reset,
  }
})
