<template>
  <div class="space-y-4">
    <!-- ═══ Terminal States: show result, user clicks to return ═══ -->

    <!-- Success -->
    <template v-if="outcome === 'success'">
      <div class="card p-6">
        <div class="flex flex-col items-center space-y-4 py-4">
          <div class="flex h-16 w-16 items-center justify-center rounded-full bg-green-100 dark:bg-green-900/30">
            <Icon name="check" size="lg" class="text-green-500" />
          </div>
          <p class="text-lg font-bold text-gray-900 dark:text-white">{{ props.orderType === 'subscription' ? t('payment.result.subscriptionSuccess') : t('payment.result.success') }}</p>
          <div v-if="paidOrder" class="w-full rounded-xl bg-gray-50 p-4 dark:bg-dark-800">
            <div class="space-y-2 text-sm">
              <div class="flex justify-between">
                <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.orderId') }}</span>
                <span class="font-medium text-gray-900 dark:text-white">#{{ paidOrder.id }}</span>
              </div>
              <div v-if="paidOrder.out_trade_no" class="flex justify-between">
                <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.orderNo') }}</span>
                <span class="font-medium text-gray-900 dark:text-white">{{ paidOrder.out_trade_no }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.amount') }}</span>
                <span class="font-medium text-gray-900 dark:text-white">
                  {{ creditedAmountSymbol }}{{ paidOrder.amount.toFixed(2) }}
                  <span v-if="(paidOrder.bonus_amount ?? 0) > 0" class="ml-1 text-xs font-normal text-amber-600 dark:text-amber-400">
                    ({{ t('payment.orders.bonusIncluded', { amount: creditedAmountSymbol + (paidOrder.bonus_amount ?? 0).toFixed(2) }) }})
                  </span>
                </span>
              </div>
              <div class="flex justify-between">
                <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.payAmount') }}</span>
                <span class="font-medium text-gray-900 dark:text-white">{{ formatGatewayAmount(paidOrder.pay_amount, paidOrder.currency) }}</span>
              </div>
            </div>
          </div>
          <button class="btn btn-primary" @click="handleDone">{{ t('common.confirm') }}</button>
        </div>
      </div>
    </template>

    <!-- Cancelled -->
    <template v-else-if="outcome === 'cancelled'">
      <div class="card p-6">
        <div class="flex flex-col items-center space-y-4 py-4">
          <div class="flex h-16 w-16 items-center justify-center rounded-full bg-gray-100 dark:bg-dark-700">
            <svg class="h-8 w-8 text-gray-400 dark:text-gray-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </div>
          <p class="text-lg font-bold text-gray-900 dark:text-white">{{ t('payment.qr.cancelled') }}</p>
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('payment.qr.cancelledDesc') }}</p>
          <button class="btn btn-primary" @click="handleDone">{{ t('common.confirm') }}</button>
        </div>
      </div>
    </template>

    <!-- Expired / Failed -->
    <template v-else-if="outcome === 'expired' || awaitingConfirmation">
      <div class="card p-6">
        <div class="flex flex-col items-center space-y-4 py-4">
          <div class="flex h-16 w-16 items-center justify-center rounded-full bg-orange-100 dark:bg-orange-900/30">
            <svg class="h-8 w-8 text-orange-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M12 6v6h4.5m4.5 0a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
          </div>
          <p class="text-lg font-bold text-gray-900 dark:text-white">{{ t(awaitingConfirmation ? 'payment.qr.windowClosed' : 'payment.qr.expired') }}</p>
          <p role="status" class="text-center text-sm text-gray-500 dark:text-gray-400">
            {{ t(awaitingConfirmation ? 'payment.qr.awaitingConfirmation' : 'payment.qr.expiredDesc') }}
          </p>
          <div class="flex flex-wrap justify-center gap-3">
            <button v-if="awaitingConfirmation" class="btn btn-primary" :disabled="pollInFlight" @click="pollStatus">
              {{ t(pollInFlight ? 'common.processing' : 'common.refresh') }}
            </button>
            <button :class="awaitingConfirmation ? 'btn btn-secondary' : 'btn btn-primary'" @click="handleDone">
              {{ t(awaitingConfirmation ? 'common.back' : 'common.confirm') }}
            </button>
          </div>
        </div>
      </div>
    </template>

    <!-- ═══ Active States: QR or Popup waiting ═══ -->

    <!-- Mobile Alipay app handoff. The QR fallback stays hidden until launch timeout. -->
    <template v-else-if="isMobileAlipayDeepLink">
      <template v-if="!deepLinkFallbackVisible">
        <div class="card p-6">
          <div class="flex flex-col items-center space-y-4 py-4 text-center">
            <div
              v-if="deepLinkState === 'launching'"
              class="h-10 w-10 animate-spin rounded-full border-4 border-[#00AEEF] border-t-transparent"
            ></div>
            <div
              v-else
              class="flex h-12 w-12 items-center justify-center rounded-full bg-blue-50 dark:bg-blue-950/30"
            >
              <Icon name="checkCircle" size="lg" class="text-[#00AEEF]" />
            </div>
            <p class="text-lg font-semibold text-gray-900 dark:text-white">
              {{ deepLinkState === 'backgrounded' ? t('payment.qr.alipayContinueInApp') : t('payment.qr.alipayOpening') }}
            </p>
            <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('payment.qr.alipayWaitingHint') }}</p>
            <button
              v-if="deepLinkState === 'backgrounded'"
              data-test="reopen-alipay"
              class="btn btn-alipay inline-flex items-center gap-2 text-sm"
              @click="reopenAlipay"
            >
              <Icon name="externalLink" size="sm" />
              {{ t('payment.qr.reopenAlipay') }}
            </button>
          </div>
        </div>
        <div class="card p-4 text-center">
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('payment.qr.expiresIn') }}</p>
          <p class="mt-1 text-2xl font-bold tabular-nums text-gray-900 dark:text-white">{{ countdownDisplay }}</p>
          <p class="mt-1 text-xs text-gray-400 dark:text-gray-500">{{ t('payment.qr.waitingPayment') }}</p>
        </div>
        <button class="btn btn-secondary w-full" :disabled="cancelling" @click="handleCancel">
          {{ cancelling ? t('common.processing') : t('payment.qr.cancelOrder') }}
        </button>
      </template>
      <template v-else>
        <div data-test="alipay-qr-fallback" class="card p-6">
          <div class="flex flex-col items-center space-y-4">
            <div class="text-center">
              <p class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('payment.qr.alipayFallbackTitle') }}</p>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('payment.qr.alipayFallbackHint') }}</p>
            </div>
            <div class="w-full space-y-2 border-y border-gray-100 py-3 text-sm dark:border-dark-600">
              <div class="flex items-start justify-between gap-4">
                <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.payAmount') }}</span>
                <span class="font-semibold text-gray-900 dark:text-white">{{ displayPaymentAmount }}</span>
              </div>
              <div class="flex items-start justify-between gap-4">
                <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.orderNo') }}</span>
                <span class="max-w-[70%] break-all text-right font-mono text-xs text-gray-900 dark:text-white">
                  {{ displayOrderNumber }}
                </span>
              </div>
              <div class="flex items-start justify-between gap-4">
                <span class="text-gray-500 dark:text-gray-400">{{ t('payment.qr.expiresIn') }}</span>
                <span class="font-semibold tabular-nums text-gray-900 dark:text-white">{{ countdownDisplay }}</span>
              </div>
            </div>
            <div :class="['relative rounded-lg border-2 p-4', qrBorderClass]">
              <canvas ref="qrCanvas" class="mx-auto"></canvas>
              <div class="pointer-events-none absolute inset-0 flex items-center justify-center">
                <span :class="['rounded-full p-2 shadow ring-2 ring-white', qrLogoBgClass]">
                  <img :src="qrLogoIcon" alt="" class="h-5 w-5 brightness-0 invert" />
                </span>
              </div>
            </div>
            <p class="text-center text-sm leading-6 text-gray-600 dark:text-gray-300">
              {{ t('payment.qr.alipaySaveAndScanHint') }}
            </p>
            <div class="grid w-full gap-2 sm:grid-cols-2">
              <button
                data-test="reopen-alipay"
                class="btn btn-alipay inline-flex items-center justify-center gap-2"
                @click="reopenAlipay"
              >
                <Icon name="externalLink" size="sm" />
                {{ t('payment.qr.reopenAlipay') }}
              </button>
              <button
                data-test="save-alipay-qr"
                class="btn btn-secondary inline-flex items-center justify-center gap-2"
                @click="saveQRCode"
              >
                <Icon name="download" size="sm" />
                {{ t('payment.qr.saveQRCode') }}
              </button>
            </div>
            <button class="btn btn-secondary w-full" @click="handleDone">
              {{ t('payment.result.backToRecharge') }}
            </button>
          </div>
        </div>
      </template>
    </template>

    <!-- In-Page Payment Modal Mode (Popup QR or Embeddable Cashier) -->
    <template v-else-if="usesInPageModal">
      <div class="card p-6">
        <div class="flex flex-col items-center space-y-4 py-2 text-center">
          <div class="h-10 w-10 animate-spin rounded-full border-4 border-primary-500 border-t-transparent"></div>
          <p class="text-sm text-gray-600 dark:text-gray-300">{{ t('payment.qr.payInModalHint') }}</p>
          <div class="flex flex-wrap items-center justify-center gap-2.5">
            <button
              type="button"
              data-test="reopen-payment-modal"
              class="btn btn-primary text-sm"
              @click="openPaymentModal"
            >
              {{ t('payment.qr.reopenModal') }}
            </button>
            <button
              v-if="safePayUrl"
              type="button"
              data-test="open-external-payment"
              class="btn btn-secondary text-sm"
              @click="reopenPopup"
            >
              {{ t('payment.qr.openInNewTab') }}
            </button>
          </div>
        </div>
      </div>
      <div class="card p-4 text-center">
        <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('payment.qr.expiresIn') }}</p>
        <p class="mt-1 text-2xl font-bold tabular-nums text-gray-900 dark:text-white">{{ countdownDisplay }}</p>
        <p class="mt-1 text-xs text-gray-400 dark:text-gray-500">{{ t('payment.qr.waitingPayment') }}</p>
      </div>
      <button type="button" class="btn btn-secondary w-full" :disabled="cancelling" @click="handleCancel">
        {{ cancelling ? t('common.processing') : t('payment.qr.cancelOrder') }}
      </button>

      <!-- In-Page Checkout Modal -->
      <BaseDialog
        :show="showPaymentModal"
        :title="modalTitle"
        :width="useQrInsideModal ? 'narrow' : 'wide'"
        :close-on-click-outside="false"
        @close="closePaymentModal"
      >
        <template v-if="useQrInsideModal">
          <div class="flex flex-col items-center space-y-4">
            <div class="w-full space-y-1.5 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-4 py-3 text-sm">
              <div class="flex items-center justify-between gap-4">
                <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.payAmount') }}</span>
                <span class="vsve-mono-num font-mono font-semibold text-gray-900 dark:text-white">{{ displayPaymentAmount }}</span>
              </div>
              <div class="flex items-center justify-between gap-4">
                <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.orderNo') }}</span>
                <span class="max-w-[65%] break-all text-right font-mono text-xs text-gray-700 dark:text-gray-300">{{ displayOrderNumber }}</span>
              </div>
              <div class="flex items-center justify-between gap-4">
                <span class="text-gray-500 dark:text-gray-400">{{ t('payment.qr.expiresIn') }}</span>
                <span class="vsve-mono-num font-mono font-semibold tabular-nums text-gray-900 dark:text-white">{{ countdownDisplay }}</span>
              </div>
            </div>
            <div :class="['relative rounded-lg border-2 p-4', qrBorderClass]">
              <canvas ref="qrCanvas" class="mx-auto"></canvas>
              <div class="pointer-events-none absolute inset-0 flex items-center justify-center">
                <span :class="['rounded-full p-2 shadow ring-2 ring-white', qrLogoBgClass]">
                  <img :src="qrLogoIcon" alt="" class="h-5 w-5 brightness-0 invert" />
                </span>
              </div>
            </div>
            <p v-if="scanHint" class="text-center text-sm text-gray-500 dark:text-gray-400">{{ scanHint }}</p>
          </div>
        </template>
        <template v-else>
          <div class="space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-3.5 py-2.5 text-xs sm:text-sm">
              <div class="flex items-center gap-2">
                <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.payAmount') }}</span>
                <span class="vsve-mono-num font-mono font-semibold text-gray-900 dark:text-white">{{ displayPaymentAmount }}</span>
              </div>
              <div class="flex items-center gap-2">
                <span class="text-gray-500 dark:text-gray-400">{{ t('payment.qr.expiresIn') }}</span>
                <span class="vsve-mono-num font-mono font-semibold tabular-nums text-gray-900 dark:text-white">{{ countdownDisplay }}</span>
              </div>
            </div>
            <div class="relative h-[62vh] min-h-[280px] max-h-[680px] w-full overflow-hidden rounded-xl border border-[var(--vsve-kumo-hairline)] bg-white sm:h-[68vh] sm:min-h-[340px]">
              <div
                v-if="!iframeLoaded"
                class="pointer-events-none absolute inset-0 flex items-center justify-center bg-white/80 dark:bg-dark-900/80"
              >
                <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-500 border-t-transparent"></div>
              </div>
              <iframe
                v-if="showPaymentModal && safePayUrl"
                data-test="payment-modal-iframe"
                :src="safePayUrl"
                :title="modalTitle"
                referrerpolicy="no-referrer"
                sandbox="allow-scripts allow-forms allow-same-origin allow-popups allow-popups-to-escape-sandbox"
                class="h-full w-full border-0 bg-white"
                @load="iframeLoaded = true"
              />
            </div>
            <p class="text-center text-xs text-gray-500 dark:text-gray-400">
              {{ t('payment.qr.iframeFallbackHint') }}
            </p>
          </div>
        </template>
        <template #footer>
          <div class="flex flex-wrap items-center justify-between gap-2">
            <button
              type="button"
              class="btn btn-secondary text-sm"
              :disabled="cancelling"
              @click="handleCancel"
            >
              {{ cancelling ? t('common.processing') : t('payment.qr.cancelOrder') }}
            </button>
            <div class="flex flex-wrap items-center gap-2">
              <button
                v-if="safePayUrl"
                type="button"
                class="btn btn-secondary text-sm"
                @click="openInNewWindowFromModal"
              >
                {{ t('payment.qr.openInNewTab') }}
              </button>
              <button
                type="button"
                class="btn btn-primary text-sm"
                @click="closePaymentModal"
              >
                {{ t('payment.qr.collapseModal') }}
              </button>
            </div>
          </div>
        </template>
      </BaseDialog>
    </template>

    <!-- QR Code Mode -->
    <template v-else-if="showQRCode">
      <div class="card p-6">
        <div class="flex flex-col items-center space-y-4">
          <p class="text-lg font-semibold text-gray-900 dark:text-white">{{ scanTitle }}</p>
          <div :class="['relative rounded-lg border-2 p-4', qrBorderClass]">
            <canvas ref="qrCanvas" class="mx-auto"></canvas>
            <!-- Brand logo overlay -->
            <div class="pointer-events-none absolute inset-0 flex items-center justify-center">
              <span :class="['rounded-full p-2 shadow ring-2 ring-white', qrLogoBgClass]">
                <img :src="qrLogoIcon" alt="" class="h-5 w-5 brightness-0 invert" />
              </span>
            </div>
          </div>
          <p v-if="scanHint" class="text-center text-sm text-gray-500 dark:text-gray-400">{{ scanHint }}</p>
          <button v-if="payUrl" class="btn btn-secondary text-sm" @click="reopenPopup">
            {{ t('payment.qr.openPayWindow') }}
          </button>
        </div>
      </div>
      <div class="card p-4 text-center">
        <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('payment.qr.expiresIn') }}</p>
        <p class="mt-1 text-2xl font-bold tabular-nums text-gray-900 dark:text-white">{{ countdownDisplay }}</p>
        <p class="mt-1 text-xs text-gray-400 dark:text-gray-500">{{ t('payment.qr.waitingPayment') }}</p>
      </div>
      <button class="btn btn-secondary w-full" :disabled="cancelling" @click="handleCancel">
        {{ cancelling ? t('common.processing') : t('payment.qr.cancelOrder') }}
      </button>
    </template>

    <!-- Waiting for Popup/Redirect Mode -->
    <template v-else>
      <div class="card p-6">
        <div class="flex flex-col items-center space-y-4 py-4">
          <div class="h-10 w-10 animate-spin rounded-full border-4 border-primary-500 border-t-transparent"></div>
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('payment.qr.payInNewWindowHint') }}</p>
          <button v-if="payUrl" class="btn btn-secondary text-sm" @click="reopenPopup">
            {{ t('payment.qr.openPayWindow') }}
          </button>
        </div>
      </div>
      <div class="card p-4 text-center">
        <p class="mt-1 text-2xl font-bold tabular-nums text-gray-900 dark:text-white">{{ countdownDisplay }}</p>
        <p class="mt-1 text-xs text-gray-400 dark:text-gray-500">{{ t('payment.qr.waitingPayment') }}</p>
      </div>
      <button class="btn btn-secondary w-full" :disabled="cancelling" @click="handleCancel">
        {{ cancelling ? t('common.processing') : t('payment.qr.cancelOrder') }}
      </button>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePaymentStore } from '@/stores/payment'
import { useAppStore } from '@/stores'
import { paymentAPI } from '@/api/payment'
import { isPaymentConfirmed } from './orderStatus'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { sanitizeUrl } from '@/utils/url'
import { isMobileDevice } from '@/utils/device'
import { openExternalPaymentWindow, resolveDesktopInPageModalMode } from './paymentFlow'
import { isBuiltInAlipayMethod, isBuiltInWxpayMethod } from '@/components/payment/providerConfig'
import { currencySymbol, formatPaymentAmount, normalizePaymentCurrency } from '@/components/payment/currency'
import type { PaymentOrder } from '@/types/payment'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import QRCode from 'qrcode'
import alipayIcon from '@/assets/icons/alipay.svg'
import wxpayIcon from '@/assets/icons/wxpay.svg'
import paymentIcon from '@/assets/icons/payment.svg'
import {
  createAlipayDeepLinkLauncher,
  type AlipayDeepLinkLauncher,
  type AlipayDeepLinkState,
} from './alipayDeepLink'

const props = defineProps<{
  orderId: number
  amount?: number
  payAmount?: number
  qrCode: string
  expiresAt: string
  paymentType: string
  payUrl?: string
  orderType?: string
  paymentMode?: string
  autoOpenModal?: boolean
  currency?: string
  outTradeNo?: string
  mobileAlipayDeepLink?: boolean
}>()

type PaymentOutcome = 'success' | 'cancelled' | 'expired'

const emit = defineEmits<{ done: []; success: []; settled: [outcome: PaymentOutcome] }>()

const i18n = useI18n()
const { t } = i18n
const paymentStore = usePaymentStore()
const appStore = useAppStore()

const qrCanvas = ref<HTMLCanvasElement | null>(null)
const qrUrl = ref('')
const remainingSeconds = ref(0)
const cancelling = ref(false)
const paidOrder = ref<PaymentOrder | null>(null)
const deepLinkState = ref<AlipayDeepLinkState>('idle')
const deepLinkFallbackVisible = ref(false)
const showPaymentModal = ref(false)
const iframeLoaded = ref(false)
const paymentCurrency = computed(() => normalizePaymentCurrency(props.currency))
const creditedAmountSymbol = currencySymbol('USD')
const localeCode = computed(() => {
  const raw = i18n.locale as unknown
  if (typeof raw === 'string') return raw
  if (raw && typeof raw === 'object' && 'value' in raw) {
    return String((raw as { value?: string }).value || '')
  }
  return undefined
})

// Terminal outcome: null = still active, 'success' | 'cancelled' | 'expired'
const outcome = ref<PaymentOutcome | null>(null)

let pollTimer: ReturnType<typeof setInterval> | null = null
let countdownTimer: ReturnType<typeof setTimeout> | null = null
let externalPopupWindow: Window | null = null
let verifyAttempts = 0
let lastVerifyAt = 0
let alipayLauncher: AlipayDeepLinkLauncher | null = null

const VERIFY_RETRY_INTERVAL_MS = 15000
const VERIFY_RETRY_MAX_ATTEMPTS = 6

const isAlipay = computed(() => isBuiltInAlipayMethod(props.paymentType))
const isWxpay = computed(() => isBuiltInWxpayMethod(props.paymentType))
const safePayUrl = computed(() => (props.payUrl ? sanitizeUrl(props.payUrl, { allowRelative: true }) : ''))
const isMobileAlipayDeepLink = computed(() => props.mobileAlipayDeepLink === true && isAlipay.value && !!qrUrl.value)
// 与 PaymentView 共享统一的桌面端页内弹窗模式判定，避免同时有 payUrl 与 qrCode 时父子状态不一致。
const desktopModalMode = computed(() => (
  isMobileAlipayDeepLink.value
    ? 'none'
    : resolveDesktopInPageModalMode({
      isMobile: isMobileDevice(),
      paymentMode: props.paymentMode,
      payUrl: safePayUrl.value,
      qrCode: qrUrl.value,
    })
))
const useQrInsideModal = computed(() => desktopModalMode.value === 'qr')
const usesInPageModal = computed(() => desktopModalMode.value !== 'none')
const showQRCode = computed(() => {
  if (!qrUrl.value) return false
  if (isMobileAlipayDeepLink.value) return deepLinkFallbackVisible.value
  if (usesInPageModal.value) return showPaymentModal.value
  return true
})
const modalTitle = computed(() => (useQrInsideModal.value ? scanTitle.value : t('payment.qr.modalTitle')))

const qrBorderClass = computed(() => {
  if (isAlipay.value) return 'border-[#00AEEF] bg-blue-50 dark:border-[#00AEEF]/70 dark:bg-blue-950/20'
  if (isWxpay.value) return 'border-[#2BB741] bg-green-50 dark:border-[#2BB741]/70 dark:bg-green-950/20'
  return 'border-gray-200 bg-white dark:border-dark-600 dark:bg-dark-800'
})

const qrLogoBgClass = computed(() => {
  if (isAlipay.value) return 'bg-[#00AEEF]'
  if (isWxpay.value) return 'bg-[#2BB741]'
  return 'bg-gray-400'
})

const qrLogoIcon = computed(() => {
  if (isAlipay.value) return alipayIcon
  if (isWxpay.value) return wxpayIcon
  return paymentIcon
})

const scanTitle = computed(() => {
  if (isAlipay.value) return t('payment.qr.scanAlipay')
  if (isWxpay.value) return t('payment.qr.scanWxpay')
  return t('payment.qr.scanToPay')
})

const scanHint = computed(() => {
  if (isAlipay.value) return t('payment.qr.scanAlipayHint')
  if (isWxpay.value) return t('payment.qr.scanWxpayHint')
  return ''
})

const countdownDisplay = computed(() => {
  const m = Math.floor(remainingSeconds.value / 60)
  const s = remainingSeconds.value % 60
  return m.toString().padStart(2, '0') + ':' + s.toString().padStart(2, '0')
})

const displayPaymentAmount = computed(() => formatGatewayAmount(props.payAmount || props.amount || 0))
const displayOrderNumber = computed(() => props.outTradeNo || `#${props.orderId}`)

function formatGatewayAmount(value: number, currency?: string | null): string {
  return formatPaymentAmount(value, currency || paymentCurrency.value, localeCode.value)
}

function openPaymentModal() {
  if (outcome.value || awaitingConfirmation.value) return
  iframeLoaded.value = false
  showPaymentModal.value = true
  if (useQrInsideModal.value) {
    void renderQR()
  }
}

function closePaymentModal() {
  showPaymentModal.value = false
  // 关闭页内支付弹窗后立刻拉取一次订单状态，确保若已付款能第一时间完成确认。
  if (!disposed && !outcome.value) {
    void pollStatus()
  }
}

function openInNewWindowFromModal() {
  showPaymentModal.value = false
  reopenPopup()
}

function reopenPopup() {
  if (!props.payUrl) return
  const safe = sanitizeUrl(props.payUrl, { allowRelative: true })
  if (!safe) {
    appStore.showError(t('payment.qr.invalidLink'))
    return
  }
  const sameOriginStripe = safe.startsWith('/payment/stripe')
  const result = openExternalPaymentWindow(safe, {
    allowRelative: true,
    allowOpener: sameOriginStripe,
  })
  if (!result.valid) {
    appStore.showError(t('payment.qr.invalidLink'))
    return
  }
  if (!result.opened) {
    appStore.showInfo?.(t('payment.qr.popupBlockedHint'))
    return
  }
  externalPopupWindow = result.popupWindow
}

function setOutcome(next: PaymentOutcome) {
  if (outcome.value === next) return
  showPaymentModal.value = false
  awaitingConfirmation.value = false
  outcome.value = next
  emit('settled', next)
}

async function renderQR() {
  await nextTick()
  if (!showQRCode.value || !qrCanvas.value || !qrUrl.value) return
  try {
    await QRCode.toCanvas(qrCanvas.value, qrUrl.value, {
      width: 220, margin: 2,
      errorCorrectionLevel: 'M',
    })
  } catch {
    // Prevent unhandled promise rejections on oversized or malformed upstream QR payloads.
  }
}

function updateDeepLinkState(state: AlipayDeepLinkState) {
  deepLinkState.value = state
  if (state === 'fallback') {
    deepLinkFallbackVisible.value = true
    renderQR()
  } else if (state === 'backgrounded') {
    deepLinkFallbackVisible.value = false
  }
}

function reopenAlipay() {
  alipayLauncher?.launch()
}

function saveQRCode() {
  const canvas = qrCanvas.value
  if (!canvas) return
  const link = document.createElement('a')
  link.href = canvas.toDataURL('image/png')
  link.download = `alipay-${props.outTradeNo || props.orderId}.png`
  document.body.appendChild(link)
  link.click()
  link.remove()
}

async function tryRecoverPendingOrder(order: PaymentOrder): Promise<PaymentOrder> {
  if (!isWxpay.value && !isAlipay.value) return order
  const outTradeNo = String(order.out_trade_no || '').trim()
  if (!outTradeNo) return order
  const normalizedStatus = String(order.status || '').trim().toUpperCase()
  if (normalizedStatus !== 'PENDING') return order
  const now = Date.now()
  if (verifyAttempts >= VERIFY_RETRY_MAX_ATTEMPTS || now - lastVerifyAt < VERIFY_RETRY_INTERVAL_MS) {
    return order
  }

  lastVerifyAt = now
  verifyAttempts += 1
  try {
    const result = await paymentAPI.verifyOrder(outTradeNo)
    return result.data ?? order
  } catch {
    return order
  }
}

const awaitingConfirmation = ref(false)
const pollInFlight = ref(false)
let disposed = false
async function pollStatus() {
  const orderId = props.orderId
  if (!orderId || disposed || outcome.value) return
  // 防重入：接口（含 verifyOrder 二次确认）响应慢于 3 秒轮询间隔时避免并发重叠请求。
  if (pollInFlight.value) return
  pollInFlight.value = true
  try {
    let order = await paymentStore.pollOrderStatus(orderId)
    if (!order || disposed || outcome.value || orderId !== props.orderId || order.id !== orderId) return
    order = await tryRecoverPendingOrder(order)
    if (disposed || outcome.value || orderId !== props.orderId || order.id !== orderId) return
    const normalizedStatus = String(order.status || '').trim().toUpperCase()
    if (isPaymentConfirmed(normalizedStatus)) {
      cleanup()
      paidOrder.value = order
      setOutcome('success')
      emit('success')
    } else if (normalizedStatus === 'CANCELLED') {
      cleanup()
      setOutcome('cancelled')
    } else if (normalizedStatus === 'EXPIRED' || normalizedStatus === 'FAILED') {
      cleanup()
      setOutcome('expired')
    }
  } finally {
    pollInFlight.value = false
  }
}

// Local expiry closes payment entry. Only the server can settle the order.
function updateCountdown() {
  const remainingMs = deadline - Date.now()
  remainingSeconds.value = Math.max(0, Math.ceil(remainingMs / 1000))
  if (remainingMs > 0) {
    countdownTimer = setTimeout(updateCountdown, remainingMs % 1000 || 1000)
    return
  }
  cleanup()
  showPaymentModal.value = false
  awaitingConfirmation.value = true
  void pollStatus()
}

async function handleCancel() {
  if (!props.orderId || cancelling.value) return
  const orderId = props.orderId
  cancelling.value = true
  try {
    const response = await paymentAPI.cancelOrder(props.orderId)
    if (disposed || outcome.value || props.orderId !== orderId) return
    cleanup()
    if (response.data.message === 'already_paid') {
      setOutcome('success')
      emit('success')
      return
    }
    setOutcome('cancelled')
  } catch (err: unknown) {
    if (disposed || outcome.value || props.orderId !== orderId) return
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    cancelling.value = false
  }
}

function handleDone() { disposed = true; cleanup(); emit('done') }

function handleWindowReturn() {
  if (disposed || outcome.value || awaitingConfirmation.value) return
  if (externalPopupWindow && externalPopupWindow.closed) {
    externalPopupWindow = null
  }
  void pollStatus()
}

function handleVisibilityChange() {
  if (typeof document !== 'undefined' && !document.hidden) {
    handleWindowReturn()
  }
}

function cleanup() {
  if (pollTimer) { clearInterval(pollTimer); pollTimer = null }
  if (countdownTimer) { clearTimeout(countdownTimer); countdownTimer = null }
  alipayLauncher?.dispose()
  alipayLauncher = null
  externalPopupWindow = null
}

// Initialize on mount
qrUrl.value = props.qrCode
verifyAttempts = 0
lastVerifyAt = 0
const deadline = props.expiresAt ? Date.parse(props.expiresAt) : Date.now() + 30 * 60_000
if (!Number.isFinite(deadline) || deadline <= Date.now()) {
  awaitingConfirmation.value = true
} else {
  if (usesInPageModal.value && props.autoOpenModal) {
    showPaymentModal.value = true
  }
  pollTimer = setInterval(pollStatus, 3000)
  updateCountdown()
  renderQR()
}

watch([qrCanvas, () => qrUrl.value, showQRCode], () => { void renderQR() }, { flush: 'post' })
onMounted(() => {
  if (typeof window !== 'undefined') {
    window.addEventListener('focus', handleWindowReturn)
  }
  if (typeof document !== 'undefined') {
    document.addEventListener('visibilitychange', handleVisibilityChange)
  }
  if (outcome.value || awaitingConfirmation.value || !isMobileAlipayDeepLink.value) return
  alipayLauncher = createAlipayDeepLinkLauncher({
    qrCode: qrUrl.value,
    document,
    lifecycleTarget: window,
    userAgent: window.navigator.userAgent,
    assignLocation: (url) => window.location.assign(url),
    onStateChange: updateDeepLinkState,
  })
  alipayLauncher.launch()
})
onUnmounted(() => {
  disposed = true
  if (typeof window !== 'undefined') {
    window.removeEventListener('focus', handleWindowReturn)
  }
  if (typeof document !== 'undefined') {
    document.removeEventListener('visibilitychange', handleVisibilityChange)
  }
  cleanup()
})
</script>
