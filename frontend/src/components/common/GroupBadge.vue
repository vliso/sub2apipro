<template>
  <span
    :class="[
      'inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset transition-colors',
      badgeClass
    ]"
  >
    <!-- Platform logo -->
    <PlatformIcon v-if="platform" :platform="platform" size="sm" branded />
    <!-- Group name -->
    <span :title="truncate ? name : undefined" :class="truncate ? 'truncate whitespace-nowrap' : 'min-w-0 whitespace-normal [overflow-wrap:anywhere]'">{{ name }}</span>
    <!-- Right side label -->
    <span v-if="showLabel" class="group-rate" :class="labelClass">
      <template v-if="hasCustomRate">
        <!-- 原倍率删除线 + 专属倍率高亮 -->
        <span class="line-through opacity-50 mr-0.5">{{ rateMultiplier }}x</span>
        <span class="font-bold">{{ userRateMultiplier }}x</span>
      </template>
      <template v-else>
        {{ labelText }}
      </template>
    </span>
    <span v-if="hasPeakRate" :class="peakRateClass" :title="peakRateTitle">
      {{ peakRateText }}
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SubscriptionType, GroupPlatform } from '@/types'
import { useAppStore } from '@/stores/app'
import { formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import PlatformIcon from './PlatformIcon.vue'

interface Props {
  /** Let the logo carry platform color on neutral model and key surfaces. */
  neutral?: boolean
  name: string
  platform?: GroupPlatform
  subscriptionType?: SubscriptionType
  rateMultiplier?: number
  userRateMultiplier?: number | null // 用户专属倍率
  peakRateEnabled?: boolean
  peakStart?: string
  peakEnd?: string
  peakRateMultiplier?: number
  showRate?: boolean
  /** Allow full group names to wrap in layouts that have room for multiple lines. */
  truncate?: boolean
  daysRemaining?: number | null // 剩余天数（订阅类型时使用）
  /**
   * 订阅分组默认在右侧 label 展示"订阅"或剩余天数；
   * 开启后订阅分组也改为显示倍率（保留订阅主题色 label，配合可用渠道这类
   * 只关心费率、不关心有效期的场景）。
   */
  alwaysShowRate?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  subscriptionType: 'standard',
  showRate: true,
  truncate: true,
  daysRemaining: null,
  userRateMultiplier: null,
  peakRateEnabled: false,
  alwaysShowRate: false
})

const { t } = useI18n()

const isSubscription = computed(() => props.subscriptionType === 'subscription')

// 是否有专属倍率（且与默认倍率不同）
const hasCustomRate = computed(() => {
  return (
    props.userRateMultiplier !== null &&
    props.userRateMultiplier !== undefined &&
    props.rateMultiplier !== undefined &&
    props.userRateMultiplier !== props.rateMultiplier
  )
})

const appStore = useAppStore()

const hasPeakRate = computed(() => {
  return Boolean(props.showRate && props.peakRateEnabled && props.peakStart && props.peakEnd)
})

const peakRateText = computed(() => {
  return formatPeakRateWindow(
    {
      peak_rate_enabled: props.peakRateEnabled,
      peak_start: props.peakStart,
      peak_end: props.peakEnd,
      peak_rate_multiplier: props.peakRateMultiplier
    },
    serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset)
  )
})

const peakRateTitle = computed(() => {
  return t('common.peakRateTooltip', { window: peakRateText.value })
})

// 是否显示右侧标签
const showLabel = computed(() => {
  if (!props.showRate) return false
  // 订阅类型：显示天数或"订阅"
  if (isSubscription.value) return true
  // 标准类型：显示倍率（包括专属倍率）
  return props.rateMultiplier !== undefined || hasCustomRate.value
})

// Label text
const labelText = computed(() => {
  const rateLabel = props.rateMultiplier !== undefined ? `${props.rateMultiplier}x` : ''
  if (isSubscription.value && !props.alwaysShowRate) {
    // 如果有剩余天数，显示天数
    if (props.daysRemaining !== null && props.daysRemaining !== undefined) {
      if (props.daysRemaining <= 0) {
        return t('admin.users.expired')
      }
      return t('admin.users.daysRemaining', { days: props.daysRemaining })
    }
    // 否则显示"订阅"
    return t('groups.subscription')
  }
  return rateLabel
})

// Label style based on type and days remaining
const labelClass = computed(() => {
  const base = 'px-1.5 py-0.5 rounded text-[10px] font-semibold'

  if (!isSubscription.value) {
    // Standard: subtle background (不再为专属倍率使用不同的背景色)
    return `${base} bg-black/10 dark:bg-white/10`
  }

  // 订阅类型：根据剩余天数显示不同颜色
  if (props.daysRemaining !== null && props.daysRemaining !== undefined) {
    if (props.daysRemaining <= 0 || props.daysRemaining <= 3) {
      // 已过期或紧急（<=3天）：红色
      return `${base} bg-red-200/80 text-red-800 dark:bg-red-800/50 dark:text-red-300`
    }
    if (props.daysRemaining <= 7) {
      // 警告（<=7天）：橙色
      return `${base} bg-amber-200/80 text-amber-800 dark:bg-amber-800/50 dark:text-amber-300`
    }
  }

  if (props.neutral) return `${base} bg-black/5 dark:bg-white/10`

  // 正常状态或无天数：根据平台显示主题色
  if (props.platform === 'anthropic') {
    return `${base} bg-orange-200/60 text-orange-800 dark:bg-orange-800/40 dark:text-orange-300`
  }
  if (props.platform === 'openai') {
    return `${base} bg-emerald-200/60 text-emerald-800 dark:bg-emerald-800/40 dark:text-emerald-300`
  }
  if (props.platform === 'gemini') {
    return `${base} bg-blue-200/60 text-blue-800 dark:bg-blue-800/40 dark:text-blue-300`
  }
  if (props.platform === 'antigravity') {
    return `${base} bg-purple-200/60 text-purple-800 dark:bg-purple-800/40 dark:text-purple-300`
  }
  if (props.platform === 'grok') {
    return `${base} bg-zinc-300/70 text-zinc-800 dark:bg-zinc-700/60 dark:text-zinc-200`
  }
  if (props.platform === 'kimi') {
    return `${base} bg-pink-200/60 text-pink-800 dark:bg-pink-800/40 dark:text-pink-300`
  }
  if (props.platform === 'zhipu') {
    return `${base} bg-indigo-200/60 text-indigo-800 dark:bg-indigo-800/40 dark:text-indigo-300`
  }
  if (props.platform === 'deepseek') {
    return `${base} bg-teal-200/60 text-teal-800 dark:bg-teal-800/40 dark:text-teal-300`
  }
  if (props.platform === 'minimax') {
    return `${base} bg-rose-200/60 text-rose-800 dark:bg-rose-800/40 dark:text-rose-300`
  }
  if (props.platform === 'composite') {
    return `${base} bg-cyan-200/70 text-cyan-900 dark:bg-cyan-900/50 dark:text-cyan-300`
  }
  if (props.platform === 'opencode_go') {
    return `${base} bg-amber-200/70 text-amber-900 dark:bg-amber-800/40 dark:text-amber-200`
  }
  if (props.platform === 'ollama_cloud') {
    return `${base} bg-stone-200/80 text-stone-800 dark:bg-stone-700/60 dark:text-stone-200`
  }
  return `${base} bg-violet-200/60 text-violet-800 dark:bg-violet-800/40 dark:text-violet-300`
})

const peakRateClass = computed(() => {
  return 'px-1.5 py-0.5 rounded text-[10px] font-semibold bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
})

// Badge color aligned 1:1 with GroupsView platform pills for instant visual recognition
const badgeClass = computed(() => {
  if (props.neutral) {
    return 'min-w-0 max-w-full bg-[var(--vsve-kumo-elevated)] ring-[var(--vsve-kumo-hairline)] text-gray-700 dark:text-dark-200'
  }
  if (props.platform === 'anthropic') {
    return isSubscription.value
      ? 'bg-orange-100 text-orange-800 ring-orange-300/80 dark:bg-orange-900/40 dark:text-orange-300 dark:ring-orange-500/40'
      : 'bg-orange-100/80 text-orange-700 ring-orange-200/80 dark:bg-orange-900/30 dark:text-orange-400 dark:ring-orange-500/30'
  }
  if (props.platform === 'openai') {
    return isSubscription.value
      ? 'bg-emerald-100 text-emerald-800 ring-emerald-300/80 dark:bg-emerald-900/40 dark:text-emerald-300 dark:ring-emerald-500/40'
      : 'bg-emerald-100/80 text-emerald-700 ring-emerald-200/80 dark:bg-emerald-900/30 dark:text-emerald-400 dark:ring-emerald-500/30'
  }
  if (props.platform === 'gemini') {
    return isSubscription.value
      ? 'bg-blue-100 text-blue-800 ring-blue-300/80 dark:bg-blue-900/40 dark:text-blue-300 dark:ring-blue-500/40'
      : 'bg-blue-100/80 text-blue-700 ring-blue-200/80 dark:bg-blue-900/30 dark:text-blue-400 dark:ring-blue-500/30'
  }
  if (props.platform === 'antigravity') {
    return isSubscription.value
      ? 'bg-purple-100 text-purple-800 ring-purple-300/80 dark:bg-purple-900/40 dark:text-purple-300 dark:ring-purple-500/40'
      : 'bg-purple-100/80 text-purple-700 ring-purple-200/80 dark:bg-purple-900/30 dark:text-purple-400 dark:ring-purple-500/30'
  }
  if (props.platform === 'grok') {
    return isSubscription.value
      ? 'bg-zinc-200 text-zinc-900 ring-zinc-300 dark:bg-zinc-700 dark:text-zinc-100 dark:ring-zinc-500/50'
      : 'bg-zinc-200/80 text-zinc-800 ring-zinc-300/80 dark:bg-zinc-700/80 dark:text-zinc-100 dark:ring-zinc-600/50'
  }
  if (props.platform === 'kimi') {
    return isSubscription.value
      ? 'bg-pink-100 text-pink-800 ring-pink-300/80 dark:bg-pink-900/40 dark:text-pink-300 dark:ring-pink-500/40'
      : 'bg-pink-100/80 text-pink-700 ring-pink-200/80 dark:bg-pink-900/30 dark:text-pink-400 dark:ring-pink-500/30'
  }
  if (props.platform === 'zhipu') {
    return isSubscription.value
      ? 'bg-indigo-100 text-indigo-800 ring-indigo-300/80 dark:bg-indigo-900/40 dark:text-indigo-300 dark:ring-indigo-500/40'
      : 'bg-indigo-100/80 text-indigo-700 ring-indigo-200/80 dark:bg-indigo-900/30 dark:text-indigo-400 dark:ring-indigo-500/30'
  }
  if (props.platform === 'deepseek') {
    return isSubscription.value
      ? 'bg-teal-100 text-teal-800 ring-teal-300/80 dark:bg-teal-900/40 dark:text-teal-300 dark:ring-teal-500/40'
      : 'bg-teal-100/80 text-teal-700 ring-teal-200/80 dark:bg-teal-900/30 dark:text-teal-400 dark:ring-teal-500/30'
  }
  if (props.platform === 'minimax') {
    return isSubscription.value
      ? 'bg-rose-100 text-rose-800 ring-rose-300/80 dark:bg-rose-900/40 dark:text-rose-300 dark:ring-rose-500/40'
      : 'bg-rose-100/80 text-rose-700 ring-rose-200/80 dark:bg-rose-900/30 dark:text-rose-400 dark:ring-rose-500/30'
  }
  if (props.platform === 'opencode_go') {
    return isSubscription.value
      ? 'bg-amber-100 text-amber-900 ring-amber-300/80 dark:bg-amber-900/40 dark:text-amber-200 dark:ring-amber-500/40'
      : 'bg-amber-100/80 text-amber-800 ring-amber-200/80 dark:bg-amber-900/30 dark:text-amber-300 dark:ring-amber-500/30'
  }
  if (props.platform === 'ollama_cloud') {
    return isSubscription.value
      ? 'bg-stone-200 text-stone-900 ring-stone-300 dark:bg-stone-800 dark:text-stone-200 dark:ring-stone-600/50'
      : 'bg-stone-100 text-stone-800 ring-stone-200/90 dark:bg-stone-900/50 dark:text-stone-300 dark:ring-stone-600/40'
  }
  if (props.platform === 'composite') {
    return isSubscription.value
      ? 'bg-cyan-100 text-cyan-900 ring-cyan-300/80 dark:bg-cyan-900/40 dark:text-cyan-200 dark:ring-cyan-500/40'
      : 'bg-cyan-100/80 text-cyan-800 ring-cyan-200/80 dark:bg-cyan-900/30 dark:text-cyan-300 dark:ring-cyan-500/30'
  }
  // Fallback
  return isSubscription.value
    ? 'bg-violet-100 text-violet-700 ring-violet-200/80 dark:bg-violet-900/30 dark:text-violet-400 dark:ring-violet-500/30'
    : 'bg-emerald-100/80 text-emerald-700 ring-emerald-200/80 dark:bg-emerald-900/30 dark:text-emerald-400 dark:ring-emerald-500/30'
})
</script>
