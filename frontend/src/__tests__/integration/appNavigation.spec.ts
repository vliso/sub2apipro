import { useNavigationLoadingState } from '@/composables/useNavigationLoading'
import { afterEach, describe, expect, it, vi } from 'vitest'
import shell from '../../../index.html?raw'
import router from '@/router'

const { appStore, authStore, prefetch } = vi.hoisted(() => ({
  appStore: { siteName: 'VSVE', cachedPublicSettings: null, fetchPublicSettings: vi.fn() },
  authStore: { checkAuth: vi.fn(), isAuthenticated: false, isAdmin: false },
  prefetch: vi.fn()
}))

vi.mock('@/stores', () => ({
  useAppStore: () => appStore,
  useAuthStore: () => authStore,
  useAdminSettingsStore: () => ({ customMenuItems: [] }),
  useSubscriptionStore: () => ({ clear: vi.fn() })
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => appStore }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => authStore }))
vi.mock('@/stores/adminSettings', () => ({ useAdminSettingsStore: () => ({ customMenuItems: [] }) }))
vi.mock('@/api/setup', () => ({ getSetupStatus: async () => ({ needs_setup: false }) }))
vi.mock('@/composables/useAnnouncementSync', () => ({ useAnnouncementSync: vi.fn() }))
vi.mock('@/composables/useRoutePrefetch', () => ({ useRoutePrefetch: () => ({ triggerPrefetch: prefetch }) }))
vi.mock('@/views/portal/PortalHomeView.vue', () => ({ default: { template: '<main>Home</main>' } }))

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('application navigation', () => {
  it('keeps the splash inert until a non-home path activates it', () => {
    const page = new DOMParser().parseFromString(shell, 'text/html')
    expect(page.querySelector('#vsve-boot-loader')).toBeNull()
    expect(page.querySelector('template')?.content.querySelector('#vsve-boot-loader')).toBeTruthy()
    expect(page.head.querySelector('meta[charset]')?.nextElementSibling?.tagName).toBe('TITLE')
    expect(router.resolve('/loading').name).toBe('LoadingPreview')
  })

  it('keeps the index document on the home route', async () => {
    vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    await router.push('/index.html?auth=login#top')
    expect(router.currentRoute.value.fullPath).toBe('/?auth=login#top')
    expect(router.currentRoute.value.name).toBe('Home')
  })

  it('skips the loading indicator only when navigating home', async () => {
    vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    const loading = useNavigationLoadingState()
    const states: boolean[] = []
    const unregister = router.beforeResolve(() => { states.push(loading.isNavigating.value) })
    const remove = router.addRoute({
      path: '/test-other',
      meta: { requiresAuth: false },
      component: { template: '<main>Other</main>' }
    })
    try {
      await router.push('/test-other')
      await router.push('/')
      expect(states).toEqual([true, false])
      expect(loading.isLoading.value).toBe(false)
    } finally {
      unregister()
      remove()
    }
  })
})
