import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import type { Driver } from 'driver.js'
import { useOnboardingStore } from '../onboarding'
import { useAuthStore } from '../auth'

vi.mock('@/api', async (original) => {
  const actual = await original<typeof import('@/api')>()
  return {
    ...actual,
    authAPI: {
      ...actual.authAPI,
      logout: vi.fn().mockResolvedValue(undefined),
    },
  }
})

describe('onboarding store teardown on logout', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('destroys active driver instance and clears store state on destroyActiveTour and auth logout', async () => {
    const onboardingStore = useOnboardingStore()
    const destroyMock = vi.fn()
    const fakeDriver = {
      isActive: () => true,
      destroy: destroyMock,
    } as unknown as Driver

    onboardingStore.setDriverInstance(fakeDriver)
    expect(onboardingStore.isDriverActive()).toBe(true)

    const authStore = useAuthStore()
    await authStore.logout()

    expect(destroyMock).toHaveBeenCalledTimes(1)
    expect(onboardingStore.getDriverInstance()).toBeNull()
    expect(onboardingStore.isDriverActive()).toBe(false)
  })
})
