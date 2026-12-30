import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import shell from '../../../index.html?raw'
import App from '@/App.vue'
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
  it('starts with a themed, empty app root and no splash screen', () => {
    const page = new DOMParser().parseFromString(shell, 'text/html')
    expect(page.querySelector('#app')?.childElementCount).toBe(0)
    expect(page.body.querySelector(':scope > :not(script, #app)')).toBeNull()
    expect(page.body.textContent?.trim()).toBe('')
    expect(page.head.querySelector('style[nonce]')?.textContent).toContain('html.dark')
  })

  it('redirects old loading links to the public home page', async () => {
    vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    await router.push('/loading')
    expect(router.currentRoute.value.path).toBe('/')
    expect(router.currentRoute.value.redirectedFrom?.path).toBe('/loading')
    expect(router.resolve('/error/503').name).toBe('ErrorStatus')
  })

  it('keeps the current view visible during slow navigation and preserves local feedback', async () => {
    vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    await router.push('/')
    let finish!: () => void
    const pending = new Promise<void>(resolve => { finish = resolve })
    const remove = router.addRoute({
      path: '/test-slow-page',
      meta: { requiresAuth: false },
      component: async () => {
        await pending
        return defineComponent({ template: '<main><p role="status">Refreshing table</p></main>' })
      }
    })
    const wrapper = mount(App, {
      attachTo: document.body,
      global: {
        plugins: [router],
        stubs: { AuthModalHost: true, VsveTargetCursor: true, Toast: true, AnnouncementPopup: true }
      }
    })
    try {
      await flushPromises()
      prefetch.mockClear()
      const navigation = router.push('/test-slow-page')
      await flushPromises()
      await vi.advanceTimersByTimeAsync(4000)
      expect(wrapper.get('main').text()).toBe('Home')
      expect(document.querySelector('[role="progressbar"], [role="status"]')).toBeNull()
      finish()
      await navigation
      await flushPromises()
      expect(wrapper.get('main [role="status"]').text()).toBe('Refreshing table')
      expect(prefetch).toHaveBeenCalledWith(expect.objectContaining({ path: '/test-slow-page' }))
    } finally {
      finish()
      wrapper.unmount()
      remove()
    }
  })
})
