import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'

enableAutoUnmount(afterEach)

const authStore = vi.hoisted(() => ({
  user: { id: 1, balance: 25, frozen_balance: 0, concurrency: 5 } as {
    id: number
    balance: number
    frozen_balance: number
    concurrency: number
  } | null,
  isSimpleMode: false,
  refreshUser: vi.fn(),
}))

const reactiveAuthStore = reactive(authStore)

const usageAPI = vi.hoisted(() => ({
  getDashboardStats: vi.fn(),
  getDashboardTrend: vi.fn(),
  getDashboardModels: vi.fn(),
  getByDateRange: vi.fn(),
}))

const getMyPlatformQuotas = vi.hoisted(() => vi.fn())

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
      locale: { value: 'zh-CN' },
    }),
  }
})

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => reactiveAuthStore,
}))

vi.mock('@/api/usage', () => ({
  usageAPI,
}))

vi.mock('@/api/user', () => ({
  getMyPlatformQuotas,
}))

import DashboardView from '../DashboardView.vue'

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

const baseStats = {
  total_api_keys: 2,
  active_api_keys: 2,
  total_requests: 10,
  today_requests: 2,
  total_tokens: 1000,
  total_cost: 0.5,
  total_actual_cost: 0.25,
  today_actual_cost: 0.05,
  average_duration_ms: 850,
  rpm: 1.2,
}

function mountDashboard() {
  return mount(DashboardView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        VsvePageHeader: { template: '<div><slot name="actions" /></div>' },
        VsveLayerCard: { template: '<div><slot name="header-extra" /><slot /><slot name="footer" /></div>' },
        VsveMetricStrip: true,
        VsveSegmentedTabs: {
          name: 'VsveSegmentedTabs',
          props: ['modelValue', 'options'],
          emits: ['update:modelValue'],
          template: '<div class="seg-tabs" />',
        },
        TokenUsageTrend: {
          props: ['trendData', 'loading'],
          template: '<div data-testid="trend-chart">{{ JSON.stringify(trendData) }}</div>',
        },
        LoadingSpinner: true,
        Icon: true,
        ModelVendorIcon: true,
        RouterLink: { template: '<a><slot /></a>' },
      },
    },
  })
}

describe('user DashboardView fault isolation & race guards', () => {
  beforeEach(() => {
    reactiveAuthStore.user = { id: 1, balance: 25, frozen_balance: 0, concurrency: 5 }
    reactiveAuthStore.refreshUser.mockReset().mockResolvedValue(undefined)
    usageAPI.getDashboardStats.mockReset().mockResolvedValue(baseStats)
    usageAPI.getDashboardTrend.mockReset().mockResolvedValue({ trend: [] })
    usageAPI.getDashboardModels.mockReset().mockResolvedValue({ models: [] })
    usageAPI.getByDateRange.mockReset().mockResolvedValue({ items: [] })
    getMyPlatformQuotas.mockReset().mockResolvedValue({ platform_quotas: [] })
  })

  it('isolates trend failure so model ranking still renders and retries only the failed trend request', async () => {
    usageAPI.getDashboardTrend
      .mockRejectedValueOnce(new Error('trend timeout'))
      .mockResolvedValueOnce({
        trend: [{ date: '2026-12-27', input_tokens: 10, output_tokens: 5, cache_creation_tokens: 0, cache_read_tokens: 0 }],
      })
    usageAPI.getDashboardModels.mockResolvedValueOnce({
      models: [{ model: 'gemini-4-neon-high', requests: 6, total_tokens: 500, actual_cost: 0.12, cost: 0.24 }],
    })

    const wrapper = mountDashboard()
    await flushPromises()

    expect(wrapper.find('[data-testid="dashboard-trend-error"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="dashboard-models-error"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('gemini-4-neon-high')

    await wrapper.get('[data-testid="dashboard-trend-retry"]').trigger('click')
    await flushPromises()

    expect(usageAPI.getDashboardTrend).toHaveBeenCalledTimes(2)
    expect(usageAPI.getDashboardModels).toHaveBeenCalledTimes(1)
    expect(wrapper.find('[data-testid="dashboard-trend-error"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="trend-chart"]').text()).toContain('2026-12-27')
  })

  it('ignores stale range responses when user switches date presets quickly', async () => {
    const firstTrend = deferred<{ trend: Array<{ date: string }> }>()
    const secondTrend = deferred<{ trend: Array<{ date: string }> }>()
    usageAPI.getDashboardTrend
      .mockReturnValueOnce(firstTrend.promise)
      .mockReturnValueOnce(secondTrend.promise)

    const wrapper = mountDashboard()
    await flushPromises()

    const tabs = wrapper.findAllComponents({ name: 'VsveSegmentedTabs' })
    tabs[0].vm.$emit('update:modelValue', '30d')
    await flushPromises()

    // 新请求先返回，旧请求后返回，最终结果必须保留 30d 的新数据
    secondTrend.resolve({ trend: [{ date: '2026-12-27-new' }] })
    await flushPromises()
    firstTrend.resolve({ trend: [{ date: '2026-12-01-stale' }] })
    await flushPromises()

    const chartText = wrapper.get('[data-testid="trend-chart"]').text()
    expect(chartText).toContain('2026-12-27-new')
    expect(chartText).not.toContain('2026-12-01-stale')
  })

  it('clears cached dashboard state immediately when authenticated user changes', async () => {
    usageAPI.getDashboardModels.mockResolvedValueOnce({
      models: [{ model: 'user-one-secret-model', requests: 3, total_tokens: 300, actual_cost: 0.1, cost: 0.1 }],
    })

    const wrapper = mountDashboard()
    await flushPromises()
    expect(wrapper.text()).toContain('user-one-secret-model')

    // 切换到新用户且新用户请求挂起时，旧用户数据必须立即清空
    usageAPI.getDashboardStats.mockReturnValueOnce(deferred<typeof baseStats>().promise)
    usageAPI.getDashboardModels.mockReturnValueOnce(deferred<{ models: unknown[] }>().promise)
    reactiveAuthStore.user = { id: 2, balance: 0, frozen_balance: 0, concurrency: 2 }
    await flushPromises()

    expect(wrapper.text()).not.toContain('user-one-secret-model')
  })
})
