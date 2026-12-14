<template>
  <AppLayout hide-page-header compact-top>
    <div class="mx-auto max-w-[1160px] space-y-4">
      <!-- Balance card and 30-day spend trend -->
      <section class="relative overflow-hidden rounded-xl bg-[#09090b] px-5 py-4 text-white ring-1 ring-white/10 sm:px-6 sm:py-4.5">
        <div
          aria-hidden="true"
          class="pointer-events-none absolute inset-0 bg-[radial-gradient(ellipse_at_top_right,rgba(255,255,255,0.09),transparent_58%)]"
        />
        <div class="relative grid grid-cols-1 items-end gap-5 xl:grid-cols-[minmax(0,1fr)_320px]">
          <!-- Left: Balance Readout & Burn Stats -->
          <div>
            <div class="flex flex-wrap items-center gap-2 text-xs font-medium text-white/60">
              <span class="rounded-md bg-white/10 px-2 py-0.5 text-[11px] font-medium text-white/90">
                {{ isZh ? '钱包管理' : 'Wallet' }}
              </span>
              <span>{{ isZh ? '当前可用余额' : 'Available Balance' }}</span>
              <span
                v-if="frozenBalance > 0"
                class="inline-flex items-center rounded bg-amber-500/20 px-1.5 py-0.5 font-mono text-[11px] text-amber-300"
              >
                {{ isZh ? `冻结 ${formatSiteMoney(frozenBalance)}` : `Held ${formatSiteMoney(frozenBalance)}` }}
              </span>
            </div>

            <div class="vsve-mono-num mt-1.5 flex items-baseline gap-0.5 font-mono">
              <span class="text-xl font-medium text-white/75 sm:text-2xl">{{ balanceParts.sign }}{{ balanceParts.symbol }}</span>
              <span class="text-3xl font-semibold tracking-tight text-white sm:text-[42px] sm:leading-none">
                {{ balanceParts.integer }}
              </span>
              <span v-if="balanceParts.fraction" class="text-xl font-medium text-white/55 sm:text-2xl">
                {{ balanceParts.fraction }}
              </span>
            </div>

            <div class="mt-3 flex flex-wrap items-center gap-x-6 gap-y-1.5 text-xs text-white/65">
              <div class="flex items-center gap-1.5">
                <span class="text-white/45">{{ isZh ? '30 天日均消耗' : '30d Avg / Day' }}</span>
                <span class="vsve-mono-num font-mono font-medium text-white">
                  {{ trendState === 'ready' ? formatSiteMoney(dailyAvgSpend) : '—' }}
                </span>
              </div>
              <div class="flex items-center gap-1.5">
                <span class="text-white/45">{{ isZh ? '预计可用' : 'Est. Runway' }}</span>
                <span class="vsve-mono-num font-mono font-medium text-white">
                  {{ estimatedRunwayLabel }}
                </span>
              </div>
              <div class="flex items-center gap-1.5">
                <span class="text-white/45">{{ isZh ? '30 天累计消耗' : '30d Total Spend' }}</span>
                <span class="vsve-mono-num font-mono font-medium text-white">
                  {{ trendState === 'ready' ? formatSiteMoney(total30dSpend) : '—' }}
                </span>
              </div>
            </div>
          </div>

          <!-- Right: 30-Day Spend Trend Inline SVG Sparkline -->
          <div class="flex flex-col justify-between rounded-lg bg-white/[0.04] p-3 ring-1 ring-white/10">
            <div class="flex items-center justify-between text-[11px] text-white/55">
              <span>{{ isZh ? '30 天消费走势' : '30-Day Spend Trend' }}</span>
              <span v-if="trendState === 'ready'" class="vsve-mono-num font-mono text-white/75">
                {{ formatSiteMoney(sparkRange.first) }} &rarr; {{ formatSiteMoney(sparkRange.last) }}
              </span>
            </div>
            <div v-if="trendState !== 'ready'" class="flex h-[68px] items-center text-xs text-white/75" role="status">
              {{ trendState === 'loading' ? (isZh ? '加载中…' : 'Loading…') : (isZh ? '消费数据暂不可用' : 'Spend data unavailable') }}
            </div>
            <svg
              v-else
              class="mt-1.5 h-[68px] w-full overflow-visible"
              viewBox="0 0 280 88"
              preserveAspectRatio="none"
              aria-hidden="true"
            >
              <defs>
                <linearGradient id="vsve-wallet-spark-fill" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stop-color="#ffffff" stop-opacity="0.22" />
                  <stop offset="100%" stop-color="#ffffff" stop-opacity="0.0" />
                </linearGradient>
              </defs>
              <line x1="0" y1="84" x2="280" y2="84" stroke="rgba(255,255,255,0.08)" stroke-width="1" />
              <path :d="sparkAreaPath" fill="url(#vsve-wallet-spark-fill)" />
              <path
                :d="sparkLinePath"
                fill="none"
                stroke="#ffffff"
                stroke-width="1.75"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
          </div>
        </div>
      </section>

      <!-- 4 Underlined Sub-Tabs (LLMoxy Wallet IA) -->
      <VsveUnderlineTabs v-model="activeTab" :tabs="walletTabs" />

      <!-- Active Tab Pane (Apple cross-dissolve) -->
      <div class="min-h-[320px]">
        <Transition name="vsve-tab-fade" mode="out-in">
          <PaymentView v-if="activeTab === 'recharge' && paymentEnabled" key="recharge" embedded />
          <UserOrdersView v-else-if="activeTab === 'orders' && paymentEnabled" key="orders" embedded />
          <RedeemView v-else-if="activeTab === 'redeem'" key="redeem" embedded />
          <AffiliateView v-else-if="activeTab === 'affiliate' && affiliateEnabled" key="affiliate" embedded />
        </Transition>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import VsveUnderlineTabs, { type UnderlineTabItem } from '@/components/console/VsveUnderlineTabs.vue'
import PaymentView from '@/views/user/PaymentView.vue'
import UserOrdersView from '@/views/user/UserOrdersView.vue'
import RedeemView from '@/views/user/RedeemView.vue'
import AffiliateView from '@/views/user/AffiliateView.vue'
import { useAuthStore } from '@/stores/auth'
import { usageAPI } from '@/api/usage'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { walletDates, dailySpend } from '@/utils/walletTrend'
import { formatSiteMoney, formatSiteMoneyParts } from '@/composables/useSiteCurrency'

type WalletTab = 'recharge' | 'orders' | 'redeem' | 'affiliate'

const route = useRoute()
const router = useRouter()
const { locale } = useI18n()
const authStore = useAuthStore()

const isZh = computed(() => locale.value.toLowerCase().startsWith('zh'))
const paymentEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.payment))
const affiliateEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.affiliate))

const walletTabs = computed<UnderlineTabItem<WalletTab>[]>(() => {
  const list: UnderlineTabItem<WalletTab>[] = []
  if (paymentEnabled.value) {
    list.push({ value: 'recharge', label: isZh.value ? '充值' : 'Recharge' })
    list.push({ value: 'orders', label: isZh.value ? '账单记录' : 'Billing History' })
  }
  list.push({ value: 'redeem', label: isZh.value ? '兑换码' : 'Redeem Code' })
  if (affiliateEnabled.value) {
    list.push({ value: 'affiliate', label: isZh.value ? '邀请好友' : 'Referrals' })
  }
  return list
})

function resolveInitialTab(): WalletTab {
  const raw = typeof route.query.tab === 'string' ? route.query.tab.toLowerCase() : ''
  const available = new Set(walletTabs.value.map((t) => t.value))
  if (raw && available.has(raw as WalletTab)) {
    return raw as WalletTab
  }
  return paymentEnabled.value ? 'recharge' : 'redeem'
}

const activeTab = ref<WalletTab>(resolveInitialTab())

watch(activeTab, (tab) => {
  if (route.path === '/wallet' && route.query.tab !== tab) {
    void router.replace({ query: { ...route.query, tab } })
  }
})

watch(
  () => route.query.tab,
  () => {
    const resolved = resolveInitialTab()
    if (resolved !== activeTab.value) {
      activeTab.value = resolved
    }
  }
)

watch(walletTabs, (tabs) => {
  if (!tabs.some((t) => t.value === activeTab.value)) {
    activeTab.value = tabs[0]?.value || 'redeem'
  }
})

// ==================== Hero Balance & 30-Day Trend ====================

const availableBalance = computed(() => Number(authStore.user?.balance || 0))
const frozenBalance = computed(() => Number(authStore.user?.frozen_balance || 0))

const balanceParts = computed(() => formatSiteMoneyParts(availableBalance.value, 2))

const trendState = ref<'loading' | 'ready' | 'error'>('loading')
const dailyCosts = ref<number[]>([])

const total30dSpend = computed(() => dailyCosts.value.reduce((acc, v) => acc + v, 0))
const dailyAvgSpend = computed(() => (dailyCosts.value.length > 0 ? total30dSpend.value / dailyCosts.value.length : 0))
const estimatedRunwayLabel = computed(() => {
  if (dailyAvgSpend.value <= 0.0001) return '—'
  const days = Math.floor(availableBalance.value / dailyAvgSpend.value)
  if (days >= 365) return isZh.value ? '> 365 天' : '> 365d'
  return isZh.value ? `${days} 天` : `${days}d`
})

const sparkPoints = computed(() => {
  const values = dailyCosts.value
  const max = Math.max(...values, 0.01)
  const w = 280
  const h = 76
  const topPad = 6
  return values.map((v, i) => {
    const x = values.length > 1 ? (i / (values.length - 1)) * w : w
    const y = topPad + (1 - v / max) * (h - topPad)
    return { x, y, v }
  })
})

const sparkRange = computed(() => {
  const vals = dailyCosts.value
  if (vals.length === 0) return { first: 0, last: 0 }
  return { first: vals[0] || 0, last: vals[vals.length - 1] || 0 }
})

const sparkLinePath = computed(() => {
  return sparkPoints.value
    .map((p, idx) => `${idx === 0 ? 'M' : 'L'}${p.x.toFixed(1)},${p.y.toFixed(1)}`)
    .join(' ')
})

const sparkAreaPath = computed(() => {
  const pts = sparkPoints.value
  if (pts.length === 0) return ''
  const line = sparkLinePath.value
  return `${line} L${pts[pts.length - 1].x.toFixed(1)},84 L${pts[0].x.toFixed(1)},84 Z`
})

onMounted(async () => {
  void authStore.refreshUser().catch(() => {})
  try {
    const dates = walletDates(new Date())
    const res = await usageAPI.getDashboardTrend({ start_date: dates[0], end_date: dates[dates.length - 1], granularity: 'day' })
    dailyCosts.value = dailySpend(dates, res.trend ?? [])
    trendState.value = 'ready'
  } catch {
    trendState.value = 'error'
  }
})
</script>
