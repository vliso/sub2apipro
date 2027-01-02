import type {
  CreateOrderRequest,
  CreateOrderResult,
  MethodLimit,
  OrderType,
  WechatJSAPIPayload,
  WechatOAuthInfo,
} from '@/types/payment'
import { sanitizeUrl } from '@/utils/url'
import { getPaymentPopupFeatures } from './providerConfig'

export const PAYMENT_RECOVERY_STORAGE_KEY = 'payment.recovery.current'

const VISIBLE_METHOD_ALIASES = {
  alipay: 'alipay',
  alipay_direct: 'alipay',
  wxpay: 'wxpay',
  wxpay_direct: 'wxpay',
  stripe: 'stripe',
  airwallex: 'airwallex',
} as const

export type VisiblePaymentMethod = 'alipay' | 'wxpay' | 'stripe' | 'airwallex'
export type StripeVisibleMethod = 'alipay' | 'wechat_pay'
export type PaymentLaunchKind =
  | 'qr_waiting'
  | 'alipay_deep_link'
  | 'redirect_waiting'
  | 'stripe_popup'
  | 'stripe_route'
  | 'airwallex_route'
  | 'wechat_oauth'
  | 'wechat_jsapi'
  | 'unhandled'

export interface PaymentRecoverySnapshot {
  orderId: number
  amount: number
  qrCode: string
  expiresAt: string
  paymentType: string
  payUrl: string
  outTradeNo: string
  clientSecret: string
  intentId: string
  currency: string
  countryCode: string
  paymentEnv: string
  payAmount: number
  orderType: OrderType | ''
  paymentMode: string
  resumeToken: string
  alipayMobilePrecreateDeepLink?: boolean
  createdAt: number
}

export interface PaymentLaunchContext {
  visibleMethod: string
  orderType: OrderType
  isMobile: boolean
  isWechatBrowser?: boolean
  /** When true, Alipay payments always use QR code regardless of device type */
  forceQRCode?: boolean
  /** When true, the new mobile Alipay precreate flow takes priority over forceQRCode */
  mobilePrecreateDeepLink?: boolean
  now?: number
  stripePopupUrl?: string
  stripeRouteUrl?: string
  airwallexRouteUrl?: string
}

export interface PaymentLaunchDecision {
  kind: PaymentLaunchKind
  paymentState: PaymentRecoverySnapshot
  recovery: PaymentRecoverySnapshot
  stripeMethod?: StripeVisibleMethod
  oauth?: WechatOAuthInfo
  jsapi?: WechatJSAPIPayload
}

export interface BuildCreateOrderPayloadInput {
  amount: number
  paymentType: string
  providerInstanceId?: number
  orderType: OrderType
  planId?: number
  origin?: string
  isMobile: boolean
  isWechatBrowser: boolean
  /** When true, Alipay payments always use QR code (passes is_mobile: false to backend) */
  forceQRCode?: boolean
  /** When true, keep the real mobile signal so the backend can select precreate */
  mobilePrecreateDeepLink?: boolean
}

type CreateOrderFlowResult = CreateOrderResult & {
  resume_token?: string
}

type StorageWriter = Pick<Storage, 'removeItem' | 'setItem'>

export function normalizeVisibleMethod(method: string): VisiblePaymentMethod | '' {
  const normalized = VISIBLE_METHOD_ALIASES[method.trim() as keyof typeof VISIBLE_METHOD_ALIASES]
  return normalized ?? ''
}

export function getVisibleMethods(methods: Record<string, MethodLimit>): Record<string, MethodLimit> {
  const visible: Record<string, MethodLimit> = {}

  Object.entries(methods).forEach(([type, limit]) => {
    const normalized = normalizeVisibleMethod(type) || type.trim()
    if (!normalized) return

    const isCanonical = type === normalized
    const existing = visible[normalized]
    if (!existing || isCanonical) {
      visible[normalized] = { ...limit }
    }
  })

  return visible
}

export function buildCreateOrderPayload(input: BuildCreateOrderPayloadInput): CreateOrderRequest {
  const visibleMethod = normalizeVisibleMethod(input.paymentType) || input.paymentType.trim()
  const normalizedOrigin = (input.origin || '').trim().replace(/\/+$/, '')
  // When forceQRCode is enabled for alipay, always tell the backend this is not a mobile
  // request so it generates a QR code instead of a mobile-redirect URL.
  const effectiveMobile = (input.forceQRCode && !input.mobilePrecreateDeepLink && visibleMethod === 'alipay')
    ? false
    : input.isMobile
  const payload: CreateOrderRequest = {
    amount: input.amount,
    payment_type: visibleMethod,
    order_type: input.orderType,
    is_mobile: effectiveMobile,
    payment_source: visibleMethod === 'wxpay' && input.isWechatBrowser
      ? 'wechat_in_app_resume'
      : 'hosted_redirect',
  }

  if (input.providerInstanceId && input.providerInstanceId > 0) {
    payload.provider_instance_id = input.providerInstanceId
  }
  if (input.planId) {
    payload.plan_id = input.planId
  }
  if (normalizedOrigin) {
    payload.return_url = `${normalizedOrigin}/payment/result`
  }

  return payload
}

export function decidePaymentLaunch(
  result: CreateOrderFlowResult,
  context: PaymentLaunchContext,
): PaymentLaunchDecision {
  const visibleMethod = normalizeVisibleMethod(context.visibleMethod) || context.visibleMethod
  const baseState = createPaymentRecoverySnapshot({
    orderId: result.order_id,
    amount: result.amount,
    qrCode: result.qr_code || '',
    expiresAt: result.expires_at || '',
    paymentType: visibleMethod,
    payUrl: result.pay_url || '',
    outTradeNo: result.out_trade_no || '',
    clientSecret: result.client_secret || '',
    intentId: result.intent_id || '',
    currency: result.currency || '',
    countryCode: result.country_code || '',
    paymentEnv: result.payment_env || '',
    payAmount: result.pay_amount,
    orderType: context.orderType,
    paymentMode: (result.payment_mode || '').trim(),
    resumeToken: result.resume_token || '',
    alipayMobilePrecreateDeepLink: result.alipay_mobile_precreate_deep_link === true,
  }, context.now)

  if (visibleMethod === 'airwallex' && baseState.clientSecret && baseState.intentId) {
    if (!context.airwallexRouteUrl) {
      return { kind: 'unhandled', paymentState: baseState, recovery: baseState }
    }
    const paymentState = { ...baseState, payUrl: context.airwallexRouteUrl || '' }
    return { kind: 'airwallex_route', paymentState, recovery: paymentState }
  }

  if (baseState.clientSecret) {
    // visibleMethod === 'stripe' means the user clicked the dedicated Stripe button
    // and should land on the full Payment Element to choose a sub-method themselves.
    const isStripeButton = visibleMethod === 'stripe'
    const stripeMethod: StripeVisibleMethod | undefined = isStripeButton
      ? undefined
      : visibleMethod === 'wxpay' ? 'wechat_pay' : 'alipay'
    const kind: PaymentLaunchKind = stripeMethod === 'alipay' && !context.isMobile
      ? 'stripe_popup'
      : 'stripe_route'
    const payUrl = kind === 'stripe_popup'
      ? context.stripePopupUrl || context.stripeRouteUrl || ''
      : context.stripeRouteUrl || context.stripePopupUrl || ''
    const paymentState = { ...baseState, payUrl }
    return { kind, paymentState, recovery: paymentState, stripeMethod }
  }

  if (result.result_type === 'oauth_required' && result.oauth?.authorize_url) {
    return { kind: 'wechat_oauth', paymentState: baseState, recovery: baseState, oauth: result.oauth }
  }

  const jsapiPayload = result.jsapi ?? result.jsapi_payload
  if (result.result_type === 'jsapi_ready' && jsapiPayload) {
    return { kind: 'wechat_jsapi', paymentState: baseState, recovery: baseState, jsapi: jsapiPayload }
  }

  if (
    visibleMethod === 'alipay'
    && context.isMobile
    && baseState.alipayMobilePrecreateDeepLink
    && baseState.qrCode
  ) {
    return { kind: 'alipay_deep_link', paymentState: baseState, recovery: baseState }
  }

  const normalizedPaymentMode = baseState.paymentMode.trim().toLowerCase()
  // When forceQRCode is on for alipay, treat the device as desktop so the mobile-redirect
  // branch is bypassed and we fall through to qr_waiting.
  const effectiveMobile = (context.forceQRCode && !context.mobilePrecreateDeepLink && visibleMethod === 'alipay')
    ? false
    : context.isMobile
  const prefersRedirect = normalizedPaymentMode === 'redirect'
    || normalizedPaymentMode === 'popup'
    || (effectiveMobile && !!baseState.payUrl)
  const prefersQr = normalizedPaymentMode === 'qrcode'
    || normalizedPaymentMode === 'native'
    || (!prefersRedirect && !!baseState.qrCode)

  if (visibleMethod === 'wxpay' && context.isWechatBrowser && baseState.payUrl && !baseState.qrCode) {
    return { kind: 'redirect_waiting', paymentState: baseState, recovery: baseState }
  }

  if (prefersRedirect && baseState.payUrl) {
    return { kind: 'redirect_waiting', paymentState: baseState, recovery: baseState }
  }

  if (prefersQr && baseState.qrCode) {
    return { kind: 'qr_waiting', paymentState: baseState, recovery: baseState }
  }

  if (baseState.payUrl) {
    return { kind: 'redirect_waiting', paymentState: baseState, recovery: baseState }
  }

  if (baseState.qrCode) {
    return { kind: 'qr_waiting', paymentState: baseState, recovery: baseState }
  }

  return { kind: 'unhandled', paymentState: baseState, recovery: baseState }
}

const NON_EMBEDDABLE_PAYMENT_HOST_SUFFIXES = [
  'alipay.com',
  'alipaydev.com',
  'stripe.com',
  'tenpay.com',
  'weixin.qq.com',
  'airwallex.com',
  'paypal.com',
] as const

/**
 * 判断外部支付收银台链接是否适合嵌入页内弹窗 iframe。
 * - 拒绝与当前站点同源的 URL（避免 sandbox="allow-scripts allow-same-origin" 逃逸）；
 * - 在 HTTPS 页面下拒绝 http:// 混合内容链接（会被浏览器静默拦截为空白框）；
 * - 支付宝官方/微信官方/Stripe/Airwallex/PayPal 等明确禁止内嵌的域名返回 false；
 * - 易支付等自托管收银台返回 true（由后端动态注入对应 apiBase 到 CSP frame-src）。
 */
export function canEmbedPaymentUrlInModal(rawUrl: string): boolean {
  const safe = sanitizeUrl(rawUrl, { allowRelative: false })
  if (!safe) return false
  try {
    const parsed = new URL(safe)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return false
    if (typeof window !== 'undefined' && window.location) {
      if (parsed.origin === window.location.origin) return false
      if (window.location.protocol === 'https:' && parsed.protocol === 'http:') return false
    }
    const host = parsed.hostname.toLowerCase()
    return !NON_EMBEDDABLE_PAYMENT_HOST_SUFFIXES.some(
      (suffix) => host === suffix || host.endsWith(`.${suffix}`),
    )
  } catch {
    return false
  }
}

export type DesktopInPageModalMode = 'none' | 'qr' | 'iframe'

/**
 * 统一桌面端页内支付弹窗的展示模式判定，供 PaymentView 与 PaymentStatusPanel 共享，
 * 避免同时存在 payUrl 与 qrCode 时父子组件判定不一致。
 */
export function resolveDesktopInPageModalMode(input: {
  isMobile: boolean
  paymentMode?: string
  payUrl?: string
  qrCode?: string
}): DesktopInPageModalMode {
  if (input.isMobile) return 'none'
  const isPopupMode = (input.paymentMode || '').trim().toLowerCase() === 'popup'
  const hasQr = Boolean((input.qrCode || '').trim())
  const canEmbedIframe = canEmbedPaymentUrlInModal(input.payUrl || '')
  if (isPopupMode && hasQr) return 'qr'
  if (!hasQr && canEmbedIframe) return 'iframe'
  return 'none'
}

export interface OpenExternalPaymentWindowOptions {
  allowRelative?: boolean
  allowOpener?: boolean
  windowName?: string
}

export interface OpenExternalPaymentWindowResult {
  valid: boolean
  opened: boolean
  popupWindow: Window | null
}

/**
 * 安全打开外部支付窗口。
 * 不向 window.open features 传入 noopener（按 HTML 规范传 noopener 即使成功也会恒返 null，
 * 导致调用方误判弹窗被拦截并把当前钱包页劫持跳转），而是同步拿到句柄后立刻断开 opener。
 * 当弹窗真正被浏览器拦截时绝不强行劫持当前页，留由支付状态页按钮供用户同步点击打开。
 */
export function openExternalPaymentWindow(
  rawUrl: string,
  options: OpenExternalPaymentWindowOptions = {},
): OpenExternalPaymentWindowResult {
  const safe = sanitizeUrl(rawUrl, { allowRelative: options.allowRelative })
  if (!safe) {
    return { valid: false, opened: false, popupWindow: null }
  }
  const win = window.open(safe, options.windowName || 'paymentPopup', getPaymentPopupFeatures())
  if (!win || win.closed) {
    return { valid: true, opened: false, popupWindow: null }
  }
  if (!options.allowOpener) {
    try {
      win.opener = null
    } catch {
      // Ignore read-only opener in restricted environments.
    }
  }
  try {
    win.focus()
  } catch {
    // Ignore focus restrictions.
  }
  return { valid: true, opened: true, popupWindow: win }
}

export function createPaymentRecoverySnapshot(
  state: Omit<PaymentRecoverySnapshot, 'createdAt'>,
  now = Date.now(),
): PaymentRecoverySnapshot {
  return {
    ...state,
    createdAt: now,
  }
}

export function writePaymentRecoverySnapshot(
  storage: StorageWriter,
  snapshot: PaymentRecoverySnapshot,
  key = PAYMENT_RECOVERY_STORAGE_KEY,
): void {
  try {
    storage.setItem(key, JSON.stringify(snapshot))
  } catch {
    // Ignore storage quota or restricted-mode errors (private browsing / sandboxed iframes).
  }
}

export function clearPaymentRecoverySnapshot(
  storage: Pick<Storage, 'removeItem'>,
  key = PAYMENT_RECOVERY_STORAGE_KEY,
): void {
  try {
    storage.removeItem(key)
  } catch {
    // Ignore restricted-mode storage errors.
  }
}

export interface ReadPaymentRecoveryOptions {
  now?: number
  resumeToken?: string
  allowExpired?: boolean
}

export function safeReadPaymentRecoverySnapshot(
  options: ReadPaymentRecoveryOptions = {},
  key = PAYMENT_RECOVERY_STORAGE_KEY,
): PaymentRecoverySnapshot | null {
  if (typeof window === 'undefined') return null
  try {
    return readPaymentRecoverySnapshot(window.localStorage.getItem(key), options)
  } catch {
    return null
  }
}

export function safeWritePaymentRecoverySnapshot(
  snapshot: PaymentRecoverySnapshot,
  key = PAYMENT_RECOVERY_STORAGE_KEY,
): void {
  if (typeof window === 'undefined') return
  try {
    writePaymentRecoverySnapshot(window.localStorage, snapshot, key)
  } catch {
    // Ignore restricted-mode storage errors when accessing window.localStorage itself throws.
  }
}

export function safeClearPaymentRecoverySnapshot(
  key = PAYMENT_RECOVERY_STORAGE_KEY,
): void {
  if (typeof window === 'undefined') return
  try {
    clearPaymentRecoverySnapshot(window.localStorage, key)
  } catch {
    // Ignore restricted-mode storage errors when accessing window.localStorage itself throws.
  }
}

export function readPaymentRecoverySnapshot(
  raw: string | null | undefined,
  options: ReadPaymentRecoveryOptions = {},
): PaymentRecoverySnapshot | null {
  if (!raw) return null

  try {
    const parsed = JSON.parse(raw) as Partial<PaymentRecoverySnapshot>
    if (
      typeof parsed.orderId !== 'number'
      || typeof parsed.amount !== 'number'
      || typeof parsed.qrCode !== 'string'
      || typeof parsed.expiresAt !== 'string'
      || typeof parsed.paymentType !== 'string'
      || typeof parsed.payUrl !== 'string'
      || (parsed.outTradeNo != null && typeof parsed.outTradeNo !== 'string')
      || typeof parsed.clientSecret !== 'string'
      || (parsed.intentId != null && typeof parsed.intentId !== 'string')
      || (parsed.currency != null && typeof parsed.currency !== 'string')
      || (parsed.countryCode != null && typeof parsed.countryCode !== 'string')
      || (parsed.paymentEnv != null && typeof parsed.paymentEnv !== 'string')
      || typeof parsed.payAmount !== 'number'
      || typeof parsed.paymentMode !== 'string'
      || typeof parsed.resumeToken !== 'string'
      || (parsed.alipayMobilePrecreateDeepLink != null && typeof parsed.alipayMobilePrecreateDeepLink !== 'boolean')
      || typeof parsed.createdAt !== 'number'
    ) {
      return null
    }

    const now = options.now ?? Date.now()
    const expiresAt = Date.parse(parsed.expiresAt)
    if (!options.allowExpired && Number.isFinite(expiresAt) && expiresAt <= now) {
      return null
    }
    if (options.resumeToken && parsed.resumeToken !== options.resumeToken) {
      return null
    }

    return {
      orderId: parsed.orderId,
      amount: parsed.amount,
      qrCode: parsed.qrCode,
      expiresAt: parsed.expiresAt,
      paymentType: parsed.paymentType,
      payUrl: parsed.payUrl,
      outTradeNo: parsed.outTradeNo || '',
      clientSecret: parsed.clientSecret,
      intentId: parsed.intentId || '',
      currency: parsed.currency || '',
      countryCode: parsed.countryCode || '',
      paymentEnv: parsed.paymentEnv || '',
      payAmount: parsed.payAmount,
      orderType: parsed.orderType === 'subscription' ? 'subscription' : 'balance',
      paymentMode: parsed.paymentMode,
      resumeToken: parsed.resumeToken,
      alipayMobilePrecreateDeepLink: parsed.alipayMobilePrecreateDeepLink === true,
      createdAt: parsed.createdAt,
    }
  } catch {
    return null
  }
}
