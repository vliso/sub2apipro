<template>
  <div class="inline-block min-w-0 max-w-full">
    <button
      ref="triggerEl"
      type="button"
      class="inline-flex max-w-full items-center gap-1 rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-2 py-0.5 text-left text-xs font-medium text-gray-700 hover:border-gray-400 aria-expanded:border-gray-950 dark:text-dark-200 dark:aria-expanded:border-white [@media(pointer:coarse)]:min-h-11"
      :aria-expanded="show"
      :aria-describedby="show ? tooltipId : undefined"
      @pointerenter="onHover"
      @pointerleave="scheduleDismiss"
      @focus="onFocus"
      @blur="dismiss"
      @click="toggle"
      @keydown="scrollPrices"
    >
      <ModelIcon :model="model.name" size="16px" />
      <span
        v-if="showPlatform && model.platform"
        class="rounded bg-gray-200/60 px-1 text-[10px] uppercase text-gray-600 dark:bg-dark-700 dark:text-gray-400"
      >
        {{ model.platform }}
      </span>
      <span class="min-w-0 [overflow-wrap:anywhere]">{{ model.name }}</span>
    </button>

    <!-- Teleport to body so the popover is not clipped by card/overflow-hidden
         ancestors. Fixed-position coords are computed from the trigger's
         bounding rect; re-measured on enter / scroll / resize. -->
    <Teleport to="body">
      <div
        v-if="show"
        :id="tooltipId"
        ref="popoverEl"
        role="tooltip"
        class="fixed z-[99999] w-80 max-w-[calc(100vw-1rem)] overflow-y-auto overscroll-contain rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-xs shadow-lg [overflow-wrap:anywhere]"
        @pointerenter="cancelDismiss"
        @pointerleave="scheduleDismiss"
        @mousedown.prevent
      >
        <div class="flex items-center gap-2 border-b border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-3 py-2 text-gray-900 dark:text-white">
          <ModelIcon :model="model.name" size="18px" />
          <span class="min-w-0 flex-1 font-semibold">{{ model.name }}</span>
          <span
            v-if="effectivePlatform"
            class="max-w-[40%] rounded bg-[var(--vsve-kumo-base)] px-1.5 py-0.5 text-[10px] uppercase tracking-wide text-gray-600 dark:text-dark-300"
          >
            {{ effectivePlatform }}
          </span>
        </div>

        <div class="p-3">
          <div v-if="!model.pricing" class="text-gray-500 dark:text-gray-400">
            {{ noPricingLabel }}
          </div>

          <div v-else class="space-y-2 text-gray-700 dark:text-gray-300">
            <div class="flex justify-between">
              <span class="text-gray-500 dark:text-gray-400">{{ t(prefixKey('billingMode')) }}</span>
              <span>{{ billingModeLabel }}</span>
            </div>

            <template v-if="model.pricing.billing_mode === BILLING_MODE_TOKEN">
              <PricingRow
                :label="t(prefixKey('inputPrice'))"
                :value="model.pricing.input_price"
                :unit="t(prefixKey('unitPerMillion'))"
                :scale="perMillionScale"
              />
              <PricingRow
                :label="t(prefixKey('outputPrice'))"
                :value="model.pricing.output_price"
                :unit="t(prefixKey('unitPerMillion'))"
                :scale="perMillionScale"
              />
              <PricingRow
                :label="t(prefixKey('cacheWrite5mPrice'))"
                :value="model.pricing.cache_write_price"
                :unit="t(prefixKey('unitPerMillion'))"
                :scale="perMillionScale"
              />
              <PricingRow
                v-if="model.pricing.cache_write_1h_price != null"
                :label="t(prefixKey('cacheWrite1hPrice'))"
                :value="model.pricing.cache_write_1h_price"
                :unit="t(prefixKey('unitPerMillion'))"
                :scale="perMillionScale"
              />
              <PricingRow
                v-if="model.pricing.cache_write_12h_price != null"
                :label="t(prefixKey('cacheWrite12hPrice'))"
                :value="model.pricing.cache_write_12h_price"
                :unit="t(prefixKey('unitPerMillion'))"
                :scale="perMillionScale"
              />
              <PricingRow
                :label="t(prefixKey('cacheReadPrice'))"
                :value="model.pricing.cache_read_price"
                :unit="t(prefixKey('unitPerMillion'))"
                :scale="perMillionScale"
              />
              <PricingRow
                v-if="model.pricing.image_input_price != null && model.pricing.image_input_price > 0"
                :label="t(prefixKey('imageInputPrice'))"
                :value="model.pricing.image_input_price"
                :unit="t(prefixKey('unitPerMillion'))"
                :scale="perMillionScale"
              />
              <PricingRow
                v-if="model.pricing.image_output_price != null && model.pricing.image_output_price > 0"
                :label="t(prefixKey('imageOutputPrice'))"
                :value="model.pricing.image_output_price"
                :unit="t(prefixKey('unitPerMillion'))"
                :scale="perMillionScale"
              />
            </template>

            <PricingRow
              v-if="
                model.pricing.billing_mode === BILLING_MODE_PER_REQUEST &&
                model.pricing.per_request_price != null
              "
              :label="t(prefixKey('perRequestPrice'))"
              :value="model.pricing.per_request_price"
              :unit="t(prefixKey('unitPerRequest'))"
              :scale="1"
            />

            <PricingRow
              v-if="
                model.pricing.billing_mode === BILLING_MODE_IMAGE &&
                model.pricing.image_output_price != null
              "
              :label="t(prefixKey('imageOutputPrice'))"
              :value="model.pricing.image_output_price"
              :unit="t(prefixKey('unitPerRequest'))"
              :scale="1"
            />

            <PricingRow
              v-if="model.pricing.billing_mode === BILLING_MODE_VIDEO && model.pricing.per_request_price != null"
              :label="t(prefixKey('videoPrice'))"
              :value="model.pricing.per_request_price"
              :unit="t(prefixKey('unitPerSecond'))"
              :scale="1"
            />

            <div
              v-if="model.pricing.intervals && model.pricing.intervals.length > 0"
              class="mt-2 border-t border-[var(--vsve-kumo-hairline)] pt-2"
            >
              <div class="mb-1 font-medium text-gray-600 dark:text-gray-400">
                {{ t(prefixKey('intervals')) }}
              </div>
              <div class="space-y-1">
                <div
                  v-for="(iv, idx) in model.pricing.intervals"
                  :key="idx"
                  class="flex justify-between text-[11px]"
                >
                  <span class="text-gray-500 dark:text-gray-400">
                    <template v-if="iv.tier_label">{{ iv.tier_label }}</template>
                    <template v-else>{{ formatRange(iv.min_tokens, iv.max_tokens) }}</template>
                  </span>
                  <span>{{ formatInterval(iv, model.pricing) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script lang="ts">
// Only the currently displayed price panel owns listeners and dismissal state.
let closeActivePrices: (() => void) | undefined
</script>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import PricingRow from './PricingRow.vue'
import { formatScaled, resolveIntervalPrices } from '@/utils/pricing'
import {
  BILLING_MODE_TOKEN,
  BILLING_MODE_PER_REQUEST,
  BILLING_MODE_IMAGE,
  BILLING_MODE_VIDEO
} from '@/constants/channel'
// 复用 api/channels.ts 的用户侧最小形态 DTO。
// admin 侧 ChannelModelPricing 字段更多，但结构上是用户 DTO 的超集，admin 视图传入可直接通过结构化子类型检查。
import type { UserPricingInterval, UserSupportedModel, UserSupportedModelPricing } from '@/api/channels'
import ModelIcon from '@/components/common/ModelIcon.vue'
import { positionPanel } from '@/composables/useAnchoredPanel'
import { getTopDialogElement } from '@/utils/dialogStack'

const props = withDefaults(
  defineProps<{
    model: UserSupportedModel
    /** i18n 前缀：管理端传 `admin.availableChannels.pricing`，用户端传 `availableChannels.pricing`。 */
    pricingKeyPrefix?: string
    noPricingLabel?: string
    showPlatform?: boolean
    /** Missing platform metadata can use the parent row's label, never its logo. */
    platformHint?: string
  }>(),
  {
    pricingKeyPrefix: 'availableChannels.pricing',
    noPricingLabel: '',
    showPlatform: true,
    platformHint: ''
  }
)

const effectivePlatform = computed<string>(() => props.model.platform || props.platformHint || '')

const { t } = useI18n()

/** 按 token 定价展示时的换算单位：每百万 token。 */
const perMillionScale = 1_000_000

function prefixKey(k: string): string {
  return `${props.pricingKeyPrefix}.${k}`
}

const billingModeLabel = computed(() => {
  const mode = props.model.pricing?.billing_mode
  switch (mode) {
    case BILLING_MODE_TOKEN:
      return t(prefixKey('billingModeToken'))
    case BILLING_MODE_PER_REQUEST:
      return t(prefixKey('billingModePerRequest'))
    case BILLING_MODE_IMAGE:
      return t(prefixKey('billingModeImage'))
    case BILLING_MODE_VIDEO:
      return t(prefixKey('billingModeVideo'))
    default:
      return '-'
  }
})

function formatRange(min: number, max: number | null): string {
  const maxLabel = max == null ? '∞' : String(max)
  return `(${min}, ${maxLabel}]`
}

function formatInterval(iv: UserPricingInterval, pricing: UserSupportedModelPricing): string {
  if (pricing.billing_mode === BILLING_MODE_VIDEO) {
    return `${formatScaled(iv.per_request_price, 1)} ${t(prefixKey('unitPerSecond'))}`
  }
  if (pricing.billing_mode === BILLING_MODE_PER_REQUEST || pricing.billing_mode === BILLING_MODE_IMAGE) {
    return formatScaled(iv.per_request_price, 1)
  }
  const resolved = resolveIntervalPrices(iv, pricing)
  const input = formatScaled(resolved.input_price, perMillionScale)
  const output = formatScaled(resolved.output_price, perMillionScale)
  return `${input} / ${output}`
}

const tooltipId = useId()
const show = ref(false)
const triggerEl = ref<HTMLButtonElement | null>(null)
const popoverEl = ref<HTMLElement | null>(null)
let pinned = false
let leaveTimer: ReturnType<typeof setTimeout> | undefined

function cancelDismiss() {
  clearTimeout(leaveTimer)
}

function dismiss() {
  cancelDismiss()
  show.value = false
  pinned = false
  if (closeActivePrices === dismiss) closeActivePrices = undefined
}

function open() {
  cancelDismiss()
  if (show.value) return
  closeActivePrices?.()
  closeActivePrices = dismiss
  show.value = true
}

function onHover(event: PointerEvent) {
  // Touch devices also dispatch pointerenter immediately before a tap.
  if (event.pointerType === 'mouse') open()
}

function onFocus() {
  if (triggerEl.value?.matches(':focus-visible')) open()
}

function toggle() {
  if (pinned) return dismiss()
  pinned = true
  open()
}

function scheduleDismiss() {
  if (!show.value || pinned || triggerEl.value?.matches(':focus-visible')) return
  // Let the pointer cross the gap to scroll a long price list.
  cancelDismiss()
  leaveTimer = setTimeout(dismiss, 150)
}

function scrollPrices(event: KeyboardEvent) {
  const panel = popoverEl.value
  if (!panel || event.altKey || event.ctrlKey || event.metaKey || panel.scrollHeight <= panel.clientHeight) return
  const amount: Record<string, number> = {
    ArrowDown: 40, ArrowUp: -40, PageDown: panel.clientHeight, PageUp: -panel.clientHeight,
    Home: -panel.scrollHeight, End: panel.scrollHeight,
  }
  if (typeof amount[event.key] !== 'number') return
  event.preventDefault()
  panel.scrollTop += amount[event.key]
}

watch(popoverEl, (panel, _, onCleanup) => {
  const trigger = triggerEl.value
  if (!panel || !trigger) return
  const viewport = window.visualViewport
  const position = () => {
    const anchor = trigger.getBoundingClientRect()
    const left = viewport?.offsetLeft ?? 0
    const top = viewport?.offsetTop ?? 0
    const right = left + (viewport?.width ?? window.innerWidth)
    const bottom = top + (viewport?.height ?? window.innerHeight)
    if (anchor.width && (anchor.right <= left || anchor.bottom <= top || anchor.left >= right || anchor.top >= bottom)) {
      dismiss()
      return
    }
    const height = panel.scrollHeight + panel.offsetHeight - panel.clientHeight
    const box = positionPanel(anchor, { left, top, right, bottom }, 320, height, 'start')
    Object.assign(panel.style, {
      width: box.width + 'px', maxHeight: box.maxHeight + 'px',
      left: box.left + 'px', top: box.top + 'px',
    })
  }
  const onScroll = (event: Event) => {
    if (event.target !== panel) position()
  }
  const outside = (event: Event) => {
    if (event.target instanceof Node && !trigger.contains(event.target) && !panel.contains(event.target)) dismiss()
  }
  const escape = (event: KeyboardEvent) => {
    if (event.key !== 'Escape' || event.isComposing || !show.value) return
    const dialog = getTopDialogElement()
    if (dialog && !dialog.contains(trigger)) return
    event.preventDefault()
    event.stopPropagation()
    dismiss()
  }

  position()
  const observer = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(position)
  observer?.observe(trigger)
  observer?.observe(panel)
  document.addEventListener('pointerdown', outside, true)
  document.addEventListener('focusin', outside, true)
  document.addEventListener('keydown', escape, true)
  window.addEventListener('scroll', onScroll, true)
  window.addEventListener('resize', position)
  viewport?.addEventListener('scroll', position)
  viewport?.addEventListener('resize', position)
  onCleanup(() => {
    observer?.disconnect()
    document.removeEventListener('pointerdown', outside, true)
    document.removeEventListener('focusin', outside, true)
    document.removeEventListener('keydown', escape, true)
    window.removeEventListener('scroll', onScroll, true)
    window.removeEventListener('resize', position)
    viewport?.removeEventListener('scroll', position)
    viewport?.removeEventListener('resize', position)
  })
}, { flush: 'post' })

onBeforeUnmount(dismiss)
</script>
