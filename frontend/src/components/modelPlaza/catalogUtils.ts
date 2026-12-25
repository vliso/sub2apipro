import type { ModelPlazaGroup, PlazaModel, PlazaTimePricing } from '@/api/modelPlaza'
import type { UserPricingInterval } from '@/api/channels'
import { getActiveSiteCurrencyOption, getActiveSiteCurrencyRate } from '@/composables/useSiteCurrency'

export type ModelCategory = 'all' | 'chat' | 'image' | 'video'

export type ModelVendorId =
  | 'openai'
  | 'anthropic'
  | 'google'
  | 'deepseek'
  | 'xai'
  | 'qwen'
  | 'kimi'
  | 'zhipu'
  | 'minimax'
  | 'meta'
  | 'mistral'
  | 'doubao'
  | 'hunyuan'
  | 'wenxin'
  | 'spark'
  | 'cohere'
  | 'perplexity'
  | 'yi'
  | 'stepfun'
  | 'baichuan'
  | 'midjourney'
  | 'flux'
  | 'stability'
  | 'kling'
  | 'suno'
  | 'runway'
  | 'luma'
  | 'ideogram'
  | 'amazon'
  | 'nvidia'
  | 'microsoft'
  | 'ollama'
  | 'jina'
  | 'other'

export type EndpointType = 'openai_chat' | 'openai_responses' | 'anthropic' | 'gemini'

export type BillingFilterType = 'token' | 'per_request' | 'image' | 'tiered'

export type CapabilityTag =
  | 'reasoning'
  | 'cache'
  | 'long_context'
  | 'time_pricing'
  | 'multimodal'
  | 'tools'

export type PriceMode = 'paid' | 'official'
export type TokenUnit = '1m' | '1k'
export type SortOption =
  | 'name_asc'
  | 'input_asc'
  | 'input_desc'
  | 'output_asc'
  | 'output_desc'
  | 'per_call_asc'

export type CodeLanguage = 'curl' | 'python' | 'typescript' | 'javascript'

export interface ResolvedTierRow {
  key: string
  tierLabel: string
  rangeLabel: string
  paidInput: number | null
  paidOutput: number | null
  paidCacheRead: number | null
  paidCacheWrite: number | null
  paidCacheWrite1h: number | null
  officialInput: number | null
  officialOutput: number | null
  officialCacheRead: number | null
  officialCacheWrite: number | null
  perRequest: number | null
}

export interface ModelGroupOffer {
  key: string
  groupId: number
  groupName: string
  groupDescription: string
  platform: string
  subscriptionType: string
  isExclusive: boolean
  effectiveRate: number
  isUserRate: boolean
  peakRateEnabled: boolean
  peakStart: string
  peakEnd: string
  peakRateMultiplier: number
  longContextPricingEnabled: boolean
  timePricing?: PlazaTimePricing
  longContextBasis?: 'whole_request' | 'marginal'
  billingMode: string
  isPerCall: boolean
  isImage: boolean
  isVideo: boolean
  /** USD per 1M tokens (or per call for perRequest) before group multiplier */
  baseInput: number | null
  baseOutput: number | null
  baseCacheRead: number | null
  baseCacheWrite: number | null
  baseCacheWrite1h: number | null
  baseCacheWrite12h: number | null
  basePerRequest: number | null
  /** USD per 1M tokens (or per call) after effective group multiplier */
  paidInput: number | null
  paidOutput: number | null
  paidCacheRead: number | null
  paidCacheWrite: number | null
  paidCacheWrite1h: number | null
  paidCacheWrite12h: number | null
  paidPerRequest: number | null
  /** LiteLLM official reference USD per 1M tokens */
  officialInput: number | null
  officialOutput: number | null
  officialCacheRead: number | null
  officialCacheWrite: number | null
  officialCacheWrite1h: number | null
  officialCacheWrite12h: number | null
  intervals: ResolvedTierRow[]
  endpoints: EndpointType[]
  rawModel: PlazaModel
}

export interface AggregatedModelItem {
  name: string
  vendor: ModelVendorId
  vendorLabel: string
  category: Exclude<ModelCategory, 'all'>
  billingTypes: BillingFilterType[]
  endpoints: EndpointType[]
  tags: CapabilityTag[]
  offers: ModelGroupOffer[]
  defaultOffer: ModelGroupOffer
  description: string
  savingsPercent: number | null
}

const VENDOR_LABELS: Record<ModelVendorId, string> = {
  openai: 'OpenAI',
  anthropic: 'Anthropic',
  google: 'Google',
  deepseek: 'DeepSeek',
  xai: 'xAI',
  qwen: 'Qwen',
  kimi: 'Moonshot',
  zhipu: 'Zhipu',
  minimax: 'MiniMax',
  meta: 'Meta',
  mistral: 'Mistral',
  doubao: 'ByteDance',
  hunyuan: 'Tencent',
  wenxin: 'Baidu',
  spark: 'iFlytek',
  cohere: 'Cohere',
  perplexity: 'Perplexity',
  yi: '01.AI',
  stepfun: 'StepFun',
  baichuan: 'Baichuan',
  midjourney: 'Midjourney',
  flux: 'Flux',
  stability: 'Stability AI',
  kling: 'Kling',
  suno: 'Suno',
  runway: 'Runway',
  luma: 'Luma',
  ideogram: 'Ideogram',
  amazon: 'Amazon',
  nvidia: 'NVIDIA',
  microsoft: 'Microsoft',
  ollama: 'Ollama',
  jina: 'Jina AI',
  other: 'Other',
}

export function getVendorLabel(vendor: ModelVendorId): string {
  return VENDOR_LABELS[vendor] ?? 'Other'
}

const VENDOR_WELL_CLASSES: Record<ModelVendorId, string> = {
  openai: 'border-emerald-500/20 bg-emerald-500/[0.08] dark:border-emerald-400/20 dark:bg-emerald-400/10',
  anthropic: 'border-[#D97757]/25 bg-[#D97757]/[0.09] dark:border-[#E58A6C]/25 dark:bg-[#D97757]/15',
  google: 'border-[#4285F4]/25 bg-[#4285F4]/[0.08] dark:border-[#60A5FA]/25 dark:bg-[#4285F4]/15',
  deepseek: 'border-[#4D6BFE]/25 bg-[#4D6BFE]/[0.08] dark:border-[#7C93FF]/25 dark:bg-[#4D6BFE]/15',
  xai: 'border-gray-300/80 bg-gray-100/90 dark:border-dark-700 dark:bg-dark-800',
  qwen: 'border-[#615EFF]/25 bg-[#615EFF]/[0.08] dark:border-[#818CF8]/25 dark:bg-[#615EFF]/15',
  kimi: 'border-[#027AFF]/20 bg-[#027AFF]/[0.06] dark:border-[#38BDF8]/20 dark:bg-dark-800',
  zhipu: 'border-gray-300/80 bg-gray-100/90 dark:border-dark-700 dark:bg-dark-800',
  minimax: 'border-[#F23F5D]/25 bg-[#F23F5D]/[0.08] dark:border-[#FB7185]/25 dark:bg-[#F23F5D]/15',
  meta: 'border-[#0668E1]/25 bg-[#0668E1]/[0.08] dark:border-[#3B82F6]/25 dark:bg-[#0668E1]/15',
  mistral: 'border-[#FA520F]/25 bg-[#FA520F]/[0.08] dark:border-[#FB923C]/25 dark:bg-[#FA520F]/15',
  doubao: 'border-[#1C64F2]/25 bg-[#1C64F2]/[0.08] dark:border-[#60A5FA]/25 dark:bg-[#1C64F2]/15',
  hunyuan: 'border-[#0053E0]/25 bg-[#0053E0]/[0.08] dark:border-[#60A5FA]/25 dark:bg-[#0053E0]/15',
  wenxin: 'border-[#167ADF]/25 bg-[#167ADF]/[0.08] dark:border-[#60A5FA]/25 dark:bg-[#167ADF]/15',
  spark: 'border-[#0070F0]/25 bg-[#0070F0]/[0.08] dark:border-[#60A5FA]/25 dark:bg-[#0070F0]/15',
  cohere: 'border-[#39594D]/25 bg-[#39594D]/[0.08] dark:border-[#6EE7B7]/25 dark:bg-[#39594D]/15',
  perplexity: 'border-[#22B8CD]/25 bg-[#22B8CD]/[0.08] dark:border-[#38BDF8]/25 dark:bg-[#22B8CD]/15',
  yi: 'border-emerald-500/20 bg-emerald-500/[0.06] dark:border-emerald-400/20 dark:bg-dark-800',
  stepfun: 'border-[#005AFF]/25 bg-[#005AFF]/[0.08] dark:border-[#60A5FA]/25 dark:bg-[#005AFF]/15',
  baichuan: 'border-[#FF6933]/25 bg-[#FF6933]/[0.08] dark:border-[#FB923C]/25 dark:bg-[#FF6933]/15',
  midjourney: 'border-gray-300/80 bg-gray-100/90 dark:border-dark-700 dark:bg-dark-800',
  flux: 'border-gray-300/80 bg-gray-100/90 dark:border-dark-700 dark:bg-dark-800',
  stability: 'border-violet-500/25 bg-violet-500/[0.08] dark:border-violet-400/25 dark:bg-violet-500/15',
  kling: 'border-emerald-500/25 bg-emerald-500/[0.08] dark:border-emerald-400/25 dark:bg-emerald-500/15',
  suno: 'border-gray-300/80 bg-gray-100/90 dark:border-dark-700 dark:bg-dark-800',
  runway: 'border-gray-300/80 bg-gray-100/90 dark:border-dark-700 dark:bg-dark-800',
  luma: 'border-gray-300/80 bg-gray-100/90 dark:border-dark-700 dark:bg-dark-800',
  ideogram: 'border-gray-300/80 bg-gray-100/90 dark:border-dark-700 dark:bg-dark-800',
  amazon: 'border-[#FF9900]/25 bg-[#FF9900]/[0.08] dark:border-[#FBBF24]/25 dark:bg-[#FF9900]/15',
  nvidia: 'border-[#76B900]/25 bg-[#76B900]/[0.08] dark:border-[#A3E635]/25 dark:bg-[#76B900]/15',
  microsoft: 'border-[#00A4EF]/25 bg-[#00A4EF]/[0.08] dark:border-[#38BDF8]/25 dark:bg-[#00A4EF]/15',
  ollama: 'border-gray-300/80 bg-gray-100/90 dark:border-dark-700 dark:bg-dark-800',
  jina: 'border-teal-500/25 bg-teal-500/[0.08] dark:border-teal-400/25 dark:bg-teal-500/15',
  other: 'border-gray-200 bg-gray-50 dark:border-dark-700 dark:bg-dark-800',
}

export function getVendorWellClass(vendor: ModelVendorId): string {
  return VENDOR_WELL_CLASSES[vendor] ?? VENDOR_WELL_CLASSES.other
}

const platformVendors = new Map<string, ModelVendorId>([
  ['anthropic', 'anthropic'], ['claude', 'anthropic'],
  ['openai', 'openai'],
  ['gemini', 'google'], ['google', 'google'], ['vertex', 'google'],
  ['deepseek', 'deepseek'], ['deepseek-ai', 'deepseek'],
  ['grok', 'xai'], ['xai', 'xai'], ['x-ai', 'xai'],
  ['qwen', 'qwen'], ['alibaba', 'qwen'], ['alibaba-cloud', 'qwen'], ['dashscope', 'qwen'], ['tongyi', 'qwen'],
  ['kimi', 'kimi'], ['moonshot', 'kimi'], ['moonshotai', 'kimi'],
  ['zhipu', 'zhipu'], ['zhipuai', 'zhipu'], ['thudm', 'zhipu'], ['zai', 'zhipu'], ['z-ai', 'zhipu'],
  ['minimax', 'minimax'], ['hailuo', 'minimax'],
  ['meta', 'meta'], ['meta-llama', 'meta'],
  ['mistral', 'mistral'], ['mistralai', 'mistral'],
  ['doubao', 'doubao'], ['bytedance', 'doubao'], ['bytedance-seed', 'doubao'], ['volcengine', 'doubao'],
  ['hunyuan', 'hunyuan'], ['tencent', 'hunyuan'],
  ['wenxin', 'wenxin'], ['baidu', 'wenxin'], ['qianfan', 'wenxin'],
  ['spark', 'spark'], ['iflytek', 'spark'], ['xfyun', 'spark'],
  ['cohere', 'cohere'], ['cohereforai', 'cohere'],
  ['perplexity', 'perplexity'],
  ['yi', 'yi'], ['01-ai', 'yi'], ['01ai', 'yi'],
  ['stepfun', 'stepfun'],
  ['baichuan', 'baichuan'], ['baichuan-inc', 'baichuan'],
  ['midjourney', 'midjourney'],
  ['flux', 'flux'], ['black-forest-labs', 'flux'], ['bfl', 'flux'],
  ['stability', 'stability'], ['stabilityai', 'stability'], ['stability-ai', 'stability'],
  ['kling', 'kling'], ['kuaishou', 'kling'],
  ['suno', 'suno'],
  ['runway', 'runway'], ['runwayml', 'runway'],
  ['luma', 'luma'], ['lumalabs', 'luma'],
  ['ideogram', 'ideogram'],
  ['amazon', 'amazon'], ['aws', 'amazon'], ['bedrock', 'amazon'],
  ['nvidia', 'nvidia'],
  ['microsoft', 'microsoft'],
  ['ollama', 'ollama'], ['ollama_cloud', 'ollama'],
  ['jina', 'jina'], ['jinaai', 'jina'],
])

export function detectVendor(modelName: string, platform: string): ModelVendorId {
  const raw = modelName.trim().toLowerCase()
  // Extract optional org prefix ("openai/gpt-4o", "deepseek-ai/DeepSeek-R1") and bare model name
  const slashIdx = raw.indexOf('/')
  const prefixOrg = slashIdx > 0 ? raw.slice(0, slashIdx) : ''
  const bare = slashIdx > 0 ? raw.slice(slashIdx + 1) : raw
  const n = bare

  // 1. Direct model-name matching takes precedence (handles proxy prefixes like openrouter/anthropic/claude)
  if (n.includes('claude')) return 'anthropic'
  if (
    n.startsWith('gpt') ||
    /^o[134]($|[-._\s])/.test(n) ||
    n.includes('chatgpt') ||
    n.includes('dall-e') ||
    n.includes('sora') ||
    n.includes('codex') ||
    n.includes('whisper') ||
    n.startsWith('tts-') ||
    n.startsWith('text-embedding') ||
    n.startsWith('text-moderation') ||
    n.startsWith('omni-moderation') ||
    n.startsWith('babbage') ||
    n.startsWith('davinci')
  ) {
    return 'openai'
  }
  if (
    n.includes('gemini') ||
    n.includes('gemma') ||
    n.includes('learnlm') ||
    n.includes('imagen') ||
    n.includes('nano-banana') ||
    /(^|[-_/])veo($|[-._0-9])/.test(n)
  ) {
    return 'google'
  }
  if (n.includes('deepseek')) return 'deepseek'
  if (n.includes('grok')) return 'xai'
  if (
    n.includes('qwen') ||
    n.includes('qwq') ||
    n.includes('qvq') ||
    n.includes('wanx') ||
    n.startsWith('wan2') ||
    n.includes('tongyi')
  ) {
    return 'qwen'
  }
  if (
    n.includes('kimi') ||
    n.includes('moonshot') ||
    /^k[23](\.[0-9]+)?(-|$)/.test(n)
  ) {
    return 'kimi'
  }
  if (
    n.includes('glm') ||
    n.includes('chatglm') ||
    n.includes('cogview') ||
    n.includes('cogvideo') ||
    n.includes('codegeex') ||
    n.includes('autoglm')
  ) {
    return 'zhipu'
  }
  if (n.includes('minimax') || n.includes('abab') || n.includes('hailuo')) {
    return 'minimax'
  }
  if (n.includes('llama')) return 'meta'
  if (
    n.includes('mistral') ||
    n.includes('mixtral') ||
    n.includes('codestral') ||
    n.includes('pixtral') ||
    n.includes('voxtral') ||
    n.includes('ministral') ||
    n.includes('magistral') ||
    n.includes('devstral')
  ) {
    return 'mistral'
  }
  if (
    n.includes('doubao') ||
    n.includes('seedance') ||
    n.includes('seedream') ||
    /^seed[-._0-9]/.test(n)
  ) {
    return 'doubao'
  }
  if (n.includes('hunyuan')) return 'hunyuan'
  if (n.includes('ernie') || n.includes('wenxin')) return 'wenxin'
  if (n.includes('spark')) return 'spark'
  if (n.startsWith('command') || n.startsWith('c4ai-') || n.startsWith('rerank-')) {
    return 'cohere'
  }
  if (n.includes('perplexity') || n.includes('pplx') || n.startsWith('sonar')) {
    return 'perplexity'
  }
  if (/^yi([-._\s]|$)/.test(n)) return 'yi'
  if (/^step[-._0-9]/.test(n) || n.includes('stepfun')) return 'stepfun'
  if (n.includes('baichuan')) return 'baichuan'
  if (n.includes('midjourney') || n.startsWith('mj_') || n.startsWith('mj-')) return 'midjourney'
  if (n.includes('flux')) return 'flux'
  if (
    n.includes('stable-diffusion') ||
    n.startsWith('sdxl') ||
    n.startsWith('sd3') ||
    n.startsWith('sd-')
  ) {
    return 'stability'
  }
  if (n.includes('kling')) return 'kling'
  if (n.includes('suno')) return 'suno'
  if (n.includes('runway') || /^gen-[34](-|$)/.test(n)) return 'runway'
  if (n.includes('luma') || n.startsWith('ray-2')) return 'luma'
  if (n.includes('ideogram')) return 'ideogram'
  if (n.startsWith('nova-') || n.startsWith('titan-')) return 'amazon'
  if (n.includes('nemotron') || n.includes('nvidia')) return 'nvidia'
  if (/^phi[-._0-9]/.test(n)) return 'microsoft'
  if (n.includes('jina')) return 'jina'
  if (n.includes('ollama')) return 'ollama'

  // 2. Org namespace prefix ("deepseek-ai/...", "THUDM/...", "black-forest-labs/...")
  if (prefixOrg) {
    const orgVendor = platformVendors.get(prefixOrg)
    if (orgVendor) return orgVendor
  }

  // 3. Fallback to channel platform
  return platformVendors.get(platform.trim().toLowerCase()) ?? 'other'
}

export function detectCategory(model: PlazaModel): Exclude<ModelCategory, 'all'> {
  const n = model.name.toLowerCase()
  const mode = model.pricing?.billing_mode ?? 'token'

  if (
    n.includes('sora') ||
    n.includes('veo') ||
    n.includes('kling') ||
    n.includes('runway') ||
    n.includes('video') ||
    n.includes('wan2') ||
    n.includes('seedance') ||
    n.includes('hailuo') ||
    n.includes('luma')
  ) {
    return 'video'
  }

  if (
    mode === 'image' ||
    n.includes('dall-e') ||
    n.includes('gpt-image') ||
    n.includes('imagen') ||
    n.includes('nano-banana') ||
    n.includes('seedream') ||
    n.includes('flux') ||
    n.includes('midjourney') ||
    n.includes('cogview') ||
    n.includes('ideogram') ||
    n.includes('stable-diffusion')
  ) {
    return 'image'
  }

  return 'chat'
}

export function detectEndpoints(platform: string, modelName: string): EndpointType[] {
  const p = platform.toLowerCase()
  const n = modelName.toLowerCase()

  if (p === 'anthropic' || n.includes('claude')) {
    return ['anthropic', 'openai_chat']
  }
  if (p === 'gemini' || n.includes('gemini')) {
    return ['gemini', 'openai_chat']
  }
  if (p === 'antigravity') {
    return ['anthropic', 'gemini', 'openai_chat']
  }
  if (p === 'openai' || n.startsWith('gpt-5') || n.startsWith('o3') || n.startsWith('o4')) {
    return ['openai_chat', 'openai_responses']
  }
  return ['openai_chat']
}

function toPerMillion(perToken: number | null | undefined): number | null {
  if (perToken == null || !Number.isFinite(perToken)) return null
  return perToken * 1_000_000
}

function applyRate(value: number | null, rate: number): number | null {
  if (value == null || !Number.isFinite(value)) return null
  return value * rate
}

export function formatTokenThreshold(tokens: number): string {
  if (tokens >= 1_000_000) {
    const m = tokens / 1_000_000
    return `${Number.isInteger(m) ? m : m.toFixed(1)}M`
  }
  if (tokens >= 1_000) {
    const k = tokens / 1_000
    return `${Number.isInteger(k) ? k : k.toFixed(0)}K`
  }
  return String(tokens)
}

function formatRangeLabel(iv: UserPricingInterval): string {
  if (iv.tier_label) return iv.tier_label
  if (iv.min_tokens === 0 && iv.max_tokens == null) return '0 – ∞'
  if (iv.max_tokens == null) return `> ${formatTokenThreshold(iv.min_tokens)}`
  if (iv.min_tokens === 0) return `≤ ${formatTokenThreshold(iv.max_tokens)}`
  return `${formatTokenThreshold(iv.min_tokens)} – ${formatTokenThreshold(iv.max_tokens)}`
}

function resolveIntervalPerMillion(
  explicitPrice: number | null | undefined,
  multiplier: number | null | undefined,
  basePerMillion: number | null
): number | null {
  if (explicitPrice != null && Number.isFinite(explicitPrice)) {
    return explicitPrice * 1_000_000
  }
  if (multiplier != null && Number.isFinite(multiplier) && basePerMillion != null) {
    return basePerMillion * multiplier
  }
  return basePerMillion
}

function getEffectiveRateForOffer(
  group: ModelPlazaGroup,
  category: Exclude<ModelCategory, 'all'>
): { rate: number; isUserRate: boolean } {
  if (category === 'image' && group.image_rate_independent && group.image_rate_multiplier > 0) {
    return { rate: group.image_rate_multiplier, isUserRate: false }
  }
  if (category === 'video' && group.video_rate_independent && group.video_rate_multiplier > 0) {
    return { rate: group.video_rate_multiplier, isUserRate: false }
  }
  if (group.user_rate_multiplier != null) {
    return { rate: group.user_rate_multiplier, isUserRate: true }
  }
  return { rate: group.rate_multiplier ?? 1, isUserRate: false }
}

function cleanDescription(raw: string): string {
  return raw.replace(/^\[DEMO\]\s*/i, '').trim()
}

function buildOffer(group: ModelPlazaGroup, model: PlazaModel): ModelGroupOffer {
  const category = detectCategory(model)
  const { rate, isUserRate } = getEffectiveRateForOffer(group, category)
  const pricing = model.pricing
  const official = model.official_pricing
  const billingMode = pricing?.billing_mode ?? 'token'
  const isPerCall = billingMode === 'per_request' || billingMode === 'image'

  const baseInput = toPerMillion(pricing?.input_price)
  const baseOutput = toPerMillion(pricing?.output_price)
  const baseCacheRead = toPerMillion(pricing?.cache_read_price)
  const baseCacheWrite = toPerMillion(pricing?.cache_write_price)
  const baseCacheWrite1h = toPerMillion(pricing?.cache_write_1h_price)
  const baseCacheWrite12h = toPerMillion(pricing?.cache_write_12h_price)
  const basePerRequest =
    pricing?.per_request_price != null && Number.isFinite(pricing.per_request_price)
      ? pricing.per_request_price
      : null

  const officialInput = toPerMillion(official?.input_price)
  const officialOutput = toPerMillion(official?.output_price)
  const officialCacheRead = toPerMillion(official?.cache_read_price)
  const officialCacheWrite = toPerMillion(official?.cache_write_price)
  const officialCacheWrite1h = toPerMillion(official?.cache_write_1h_price)
  const officialCacheWrite12h = toPerMillion(official?.cache_write_12h_price)

  const rawIntervals = pricing?.intervals ?? []
  const officialIntervals = official?.intervals ?? []
  const intervals: ResolvedTierRow[] = rawIntervals.map((iv, idx) => {
    const offIv = officialIntervals[idx]
    const tierBaseInput = resolveIntervalPerMillion(iv.input_price, iv.input_multiplier, baseInput)
    const tierBaseOutput = resolveIntervalPerMillion(iv.output_price, iv.output_multiplier, baseOutput)
    const tierBaseCacheRead = resolveIntervalPerMillion(
      iv.cache_read_price,
      iv.cache_read_multiplier,
      baseCacheRead
    )
    const tierBaseCacheWrite = resolveIntervalPerMillion(
      iv.cache_write_price,
      iv.cache_write_multiplier,
      baseCacheWrite
    )
    const tierBaseCacheWrite1h = resolveIntervalPerMillion(
      iv.cache_write_1h_price,
      undefined,
      baseCacheWrite1h
    )

    return {
      key: `${idx}-${iv.min_tokens}-${iv.max_tokens ?? 'inf'}`,
      tierLabel: iv.tier_label || (idx === 0 ? 'Base' : `Tier ${idx + 1}`),
      rangeLabel: formatRangeLabel(iv),
      paidInput: applyRate(tierBaseInput, rate),
      paidOutput: applyRate(tierBaseOutput, rate),
      paidCacheRead: applyRate(tierBaseCacheRead, rate),
      paidCacheWrite: applyRate(tierBaseCacheWrite, rate),
      paidCacheWrite1h: applyRate(tierBaseCacheWrite1h, rate),
      officialInput: toPerMillion(offIv?.input_price),
      officialOutput: toPerMillion(offIv?.output_price),
      officialCacheRead: toPerMillion(offIv?.cache_read_price),
      officialCacheWrite: toPerMillion(offIv?.cache_write_price),
      perRequest:
        iv.per_request_price != null && Number.isFinite(iv.per_request_price)
          ? iv.per_request_price * rate
          : null,
    }
  })

  return {
    key: `${group.id}:${model.name}`,
    groupId: group.id,
    groupName: group.name,
    groupDescription: cleanDescription(group.description || ''),
    platform: model.platform || group.platform,
    subscriptionType: group.subscription_type,
    isExclusive: group.is_exclusive,
    effectiveRate: rate,
    isUserRate,
    peakRateEnabled: group.peak_rate_enabled,
    peakStart: group.peak_start,
    peakEnd: group.peak_end,
    peakRateMultiplier: group.peak_rate_multiplier,
    longContextPricingEnabled: group.long_context_pricing_enabled,
    timePricing: model.time_pricing,
    longContextBasis: model.long_context_basis,
    billingMode,
    isPerCall,
    isImage: category === 'image',
    isVideo: category === 'video',
    baseInput,
    baseOutput,
    baseCacheRead,
    baseCacheWrite,
    baseCacheWrite1h,
    baseCacheWrite12h,
    basePerRequest,
    paidInput: applyRate(baseInput, rate),
    paidOutput: applyRate(baseOutput, rate),
    paidCacheRead: applyRate(baseCacheRead, rate),
    paidCacheWrite: applyRate(baseCacheWrite, rate),
    paidCacheWrite1h: applyRate(baseCacheWrite1h, rate),
    paidCacheWrite12h: applyRate(baseCacheWrite12h, rate),
    paidPerRequest: applyRate(basePerRequest, rate),
    officialInput,
    officialOutput,
    officialCacheRead,
    officialCacheWrite,
    officialCacheWrite1h,
    officialCacheWrite12h,
    intervals,
    endpoints: detectEndpoints(model.platform || group.platform, model.name),
    rawModel: model,
  }
}

function detectCapabilitiesForModel(name: string, offers: ModelGroupOffer[]): CapabilityTag[] {
  const n = name.toLowerCase()
  const tags = new Set<CapabilityTag>()

  if (
    n.includes('reasoner') ||
    n.includes('r1') ||
    n.startsWith('o1') ||
    n.startsWith('o3') ||
    n.startsWith('o4') ||
    n.includes('thinking') ||
    n.includes('opus') ||
    n.includes('gpt-5') ||
    n.includes('grok-4')
  ) {
    tags.add('reasoning')
  }

  if (offers.some((o) => o.paidCacheRead != null || o.paidCacheWrite != null)) {
    tags.add('cache')
  }

  if (offers.some((o) => o.intervals.length > 1 || o.longContextBasis != null)) {
    tags.add('long_context')
  }

  if (
    offers.some(
      (o) =>
        (o.timePricing && o.timePricing.periods.length > 0) ||
        (o.peakRateEnabled && o.peakRateMultiplier !== 1)
    )
  ) {
    tags.add('time_pricing')
  }

  if (
    n.includes('4o') ||
    n.includes('gpt-5') ||
    n.includes('claude') ||
    n.includes('gemini') ||
    n.includes('vl') ||
    n.includes('vision') ||
    n.includes('grok-4') ||
    n.includes('kimi') ||
    n.includes('llama-4')
  ) {
    tags.add('multimodal')
  }

  if (offers.some((o) => !o.isImage && !o.isVideo)) {
    tags.add('tools')
  }

  return Array.from(tags)
}

function compareOffersByCost(a: ModelGroupOffer, b: ModelGroupOffer): number {
  const costA = a.isPerCall ? (a.paidPerRequest ?? Number.MAX_SAFE_INTEGER) : (a.paidInput ?? Number.MAX_SAFE_INTEGER)
  const costB = b.isPerCall ? (b.paidPerRequest ?? Number.MAX_SAFE_INTEGER) : (b.paidInput ?? Number.MAX_SAFE_INTEGER)
  if (costA !== costB) return costA - costB
  if (a.effectiveRate !== b.effectiveRate) return a.effectiveRate - b.effectiveRate
  return a.groupName.localeCompare(b.groupName)
}

export function buildAggregatedCatalog(groups: ModelPlazaGroup[]): AggregatedModelItem[] {
  const byName = new Map<string, ModelGroupOffer[]>()

  for (const group of groups) {
    for (const model of group.models ?? []) {
      const offer = buildOffer(group, model)
      const list = byName.get(model.name)
      if (list) {
        list.push(offer)
      } else {
        byName.set(model.name, [offer])
      }
    }
  }

  const items: AggregatedModelItem[] = []
  for (const [name, rawOffers] of byName.entries()) {
    const offers = [...rawOffers].sort(compareOffersByCost)
    const defaultOffer = offers[0]
    const vendor = detectVendor(name, defaultOffer.platform)
    const category = detectCategory(defaultOffer.rawModel)

    const endpointSet = new Set<EndpointType>()
    const billingSet = new Set<BillingFilterType>()
    for (const offer of offers) {
      for (const ep of offer.endpoints) endpointSet.add(ep)
      if (offer.isImage) {
        billingSet.add('image')
      } else if (offer.isPerCall) {
        billingSet.add('per_request')
      } else {
        billingSet.add('token')
      }
      if (offer.intervals.length > 1) {
        billingSet.add('tiered')
      }
    }

    let savingsPercent: number | null = null
    if (
      !defaultOffer.isPerCall &&
      defaultOffer.paidInput != null &&
      defaultOffer.officialInput != null &&
      defaultOffer.officialInput > 0 &&
      defaultOffer.paidInput < defaultOffer.officialInput
    ) {
      const pct = Math.round(((defaultOffer.officialInput - defaultOffer.paidInput) / defaultOffer.officialInput) * 100)
      if (pct >= 1 && pct <= 99) {
        savingsPercent = pct
      }
    }

    const description =
      offers.find((o) => o.groupDescription)?.groupDescription || ''

    items.push({
      name,
      vendor,
      vendorLabel: getVendorLabel(vendor),
      category,
      billingTypes: Array.from(billingSet),
      endpoints: Array.from(endpointSet),
      tags: detectCapabilitiesForModel(name, offers),
      offers,
      defaultOffer,
      description,
      savingsPercent,
    })
  }

  return items.sort((a, b) => a.name.localeCompare(b.name))
}

export function getActiveOffer(
  item: AggregatedModelItem,
  selectedGroupId: number | 'all'
): ModelGroupOffer {
  if (selectedGroupId !== 'all') {
    const matched = item.offers.find((o) => o.groupId === selectedGroupId)
    if (matched) return matched
  }
  return item.defaultOffer
}

export function formatRateMultiplier(rate: number): string {
  const rounded = Number(rate.toFixed(4))
  return `${rounded}x`
}

export function formatUsdPrice(
  perMillionOrPerCall: number | null,
  unit: TokenUnit,
  isPerCall = false
): string {
  if (perMillionOrPerCall == null || !Number.isFinite(perMillionOrPerCall)) {
    return '—'
  }
  const option = getActiveSiteCurrencyOption()
  const rate = getActiveSiteCurrencyRate()
  const rawScaled = isPerCall
    ? perMillionOrPerCall
    : unit === '1k'
      ? perMillionOrPerCall / 1000
      : perMillionOrPerCall
  const scaled = rawScaled * rate
  if (scaled === 0) return `${option.symbol}0`
  if (option.zeroDecimalDisplay && scaled >= 100) {
    return `${option.symbol}${Math.round(scaled).toLocaleString('en-US')}`
  }
  if (scaled >= 100) return `${option.symbol}${scaled.toFixed(2).replace(/\.?0+$/, '')}`
  if (scaled >= 1) return `${option.symbol}${scaled.toFixed(3).replace(/\.?0+$/, '')}`
  if (scaled >= 0.01) return `${option.symbol}${scaled.toFixed(4).replace(/\.?0+$/, '')}`
  if (scaled >= 0.0001) return `${option.symbol}${scaled.toFixed(5).replace(/\.?0+$/, '')}`
  return `${option.symbol}${scaled.toFixed(6).replace(/\.?0+$/, '')}`
}

export function getDisplayPrice(
  offer: ModelGroupOffer,
  field: 'input' | 'output' | 'cacheRead' | 'cacheWrite' | 'cacheWrite1h' | 'perRequest',
  mode: PriceMode
): number | null {
  if (field === 'perRequest') {
    return mode === 'official' ? offer.basePerRequest : offer.paidPerRequest
  }
  if (mode === 'official') {
    switch (field) {
      case 'input':
        return offer.officialInput ?? offer.baseInput
      case 'output':
        return offer.officialOutput ?? offer.baseOutput
      case 'cacheRead':
        return offer.officialCacheRead ?? offer.baseCacheRead
      case 'cacheWrite':
        return offer.officialCacheWrite ?? offer.baseCacheWrite
      case 'cacheWrite1h':
        return offer.officialCacheWrite1h ?? offer.baseCacheWrite1h
    }
  }
  switch (field) {
    case 'input':
      return offer.paidInput
    case 'output':
      return offer.paidOutput
    case 'cacheRead':
      return offer.paidCacheRead
    case 'cacheWrite':
      return offer.paidCacheWrite
    case 'cacheWrite1h':
      return offer.paidCacheWrite1h
  }
}

export function generateApiSnippet(
  protocol: EndpointType,
  lang: CodeLanguage,
  modelName: string,
  originUrl: string
): string {
  const base = originUrl.replace(/\/+$/, '')

  if (protocol === 'anthropic') {
    if (lang === 'curl') {
      return `curl -X POST "${base}/v1/messages" \\
  -H "Content-Type: application/json" \\
  -H "x-api-key: $VSVE_API_KEY" \\
  -H "anthropic-version: 2023-06-01" \\
  -d '{
    "model": "${modelName}",
    "max_tokens": 1024,
    "messages": [
      { "role": "user", "content": "Hello, briefly introduce yourself." }
    ]
  }'`
    }
    if (lang === 'python') {
      return `import os
import anthropic

client = anthropic.Anthropic(
    api_key=os.environ["VSVE_API_KEY"],
    base_url="${base}",
)

message = client.messages.create(
    model="${modelName}",
    max_tokens=1024,
    messages=[
        {"role": "user", "content": "Hello, briefly introduce yourself."}
    ],
)
print(message.content[0].text)`
    }
    if (lang === 'typescript') {
      return `import Anthropic from '@anthropic-ai/sdk'

const client = new Anthropic({
  apiKey: process.env.VSVE_API_KEY,
  baseURL: '${base}',
})

const message = await client.messages.create({
  model: '${modelName}',
  max_tokens: 1024,
  messages: [{ role: 'user', content: 'Hello, briefly introduce yourself.' }],
})

console.log(message.content)`
    }
    return `const res = await fetch('${base}/v1/messages', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'x-api-key': process.env.VSVE_API_KEY,
    'anthropic-version': '2023-06-01',
  },
  body: JSON.stringify({
    model: '${modelName}',
    max_tokens: 1024,
    messages: [{ role: 'user', content: 'Hello, briefly introduce yourself.' }],
  }),
})

console.log(await res.json())`
  }

  if (protocol === 'gemini') {
    if (lang === 'curl') {
      return `curl -X POST "${base}/v1beta/models/${modelName}:generateContent" \\
  -H "Content-Type: application/json" \\
  -H "x-goog-api-key: $VSVE_API_KEY" \\
  -d '{
    "contents": [
      {
        "parts": [{ "text": "Hello, briefly introduce yourself." }]
      }
    ]
  }'`
    }
    if (lang === 'python') {
      return `import os
from google import genai

client = genai.Client(
    api_key=os.environ["VSVE_API_KEY"],
    http_options={"base_url": "${base}"},
)

response = client.models.generate_content(
    model="${modelName}",
    contents="Hello, briefly introduce yourself.",
)
print(response.text)`
    }
    if (lang === 'typescript') {
      return `import { GoogleGenAI } from '@google/genai'

const ai = new GoogleGenAI({
  apiKey: process.env.VSVE_API_KEY,
  httpOptions: { baseUrl: '${base}' },
})

const response = await ai.models.generateContent({
  model: '${modelName}',
  contents: 'Hello, briefly introduce yourself.',
})

console.log(response.text)`
    }
    return `const res = await fetch(
  '${base}/v1beta/models/${modelName}:generateContent',
  {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'x-goog-api-key': process.env.VSVE_API_KEY,
    },
    body: JSON.stringify({
      contents: [{ parts: [{ text: 'Hello, briefly introduce yourself.' }] }],
    }),
  }
)

console.log(await res.json())`
  }

  if (protocol === 'openai_responses') {
    if (lang === 'curl') {
      return `curl -X POST "${base}/v1/responses" \\
  -H "Content-Type: application/json" \\
  -H "Authorization: Bearer $VSVE_API_KEY" \\
  -d '{
    "model": "${modelName}",
    "input": "Hello, briefly introduce yourself."
  }'`
    }
    if (lang === 'python') {
      return `import os
from openai import OpenAI

client = OpenAI(
    api_key=os.environ["VSVE_API_KEY"],
    base_url="${base}/v1",
)

response = client.responses.create(
    model="${modelName}",
    input="Hello, briefly introduce yourself.",
)
print(response.output_text)`
    }
    if (lang === 'typescript') {
      return `import OpenAI from 'openai'

const client = new OpenAI({
  apiKey: process.env.VSVE_API_KEY,
  baseURL: '${base}/v1',
})

const response = await client.responses.create({
  model: '${modelName}',
  input: 'Hello, briefly introduce yourself.',
})

console.log(response.output_text)`
    }
    return `const res = await fetch('${base}/v1/responses', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    Authorization: \`Bearer \${process.env.VSVE_API_KEY}\`,
  },
  body: JSON.stringify({
    model: '${modelName}',
    input: 'Hello, briefly introduce yourself.',
  }),
})

console.log(await res.json())`
  }

  // Default: OpenAI Chat Completions
  if (lang === 'curl') {
    return `curl -X POST "${base}/v1/chat/completions" \\
  -H "Content-Type: application/json" \\
  -H "Authorization: Bearer $VSVE_API_KEY" \\
  -d '{
    "model": "${modelName}",
    "messages": [
      { "role": "user", "content": "Hello, briefly introduce yourself." }
    ]
  }'`
  }
  if (lang === 'python') {
    return `import os
from openai import OpenAI

client = OpenAI(
    api_key=os.environ["VSVE_API_KEY"],
    base_url="${base}/v1",
)

completion = client.chat.completions.create(
    model="${modelName}",
    messages=[
        {"role": "user", "content": "Hello, briefly introduce yourself."}
    ],
)
print(completion.choices[0].message.content)`
  }
  if (lang === 'typescript') {
    return `import OpenAI from 'openai'

const client = new OpenAI({
  apiKey: process.env.VSVE_API_KEY,
  baseURL: '${base}/v1',
})

const completion = await client.chat.completions.create({
  model: '${modelName}',
  messages: [{ role: 'user', content: 'Hello, briefly introduce yourself.' }],
})

console.log(completion.choices[0]?.message?.content)`
  }
  return `const res = await fetch('${base}/v1/chat/completions', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    Authorization: \`Bearer \${process.env.VSVE_API_KEY}\`,
  },
  body: JSON.stringify({
    model: '${modelName}',
    messages: [{ role: 'user', content: 'Hello, briefly introduce yourself.' }],
  }),
})

console.log(await res.json())`
}
