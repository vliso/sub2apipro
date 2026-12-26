import type { GroupPlatform } from '@/types'
import { buildCodexApiKeyAuthConfig } from '@/utils/codexAuthConfig'

export const OPENAI_CC_SWITCH_CODEX_MODEL = 'gpt-6.1-sol'
export const GROK_CC_SWITCH_MODEL = 'grok-4.5'

export type CcSwitchClientType =
  | 'claude'
  | 'claude-desktop'
  | 'gemini'
  | 'codex-http'
  | 'codex-websocket'
  | 'grokbuild'
  | 'opencode'
  | 'openclaw'
  | 'hermes'
  | 'dsh'
  | 'kimi'
  | 'mcode'
  | 'agy'

export type CcSwitchAppId =
  | 'claude'
  | 'claude-desktop'
  | 'codex'
  | 'gemini'
  | 'grokbuild'
  | 'opencode'
  | 'openclaw'
  | 'hermes'
  | 'dsh'
  | 'kimi'
  | 'mcode'
  | 'agy'

export type CcSwitchApiFormat =
  | 'anthropic'
  | 'openai_chat'
  | 'openai_responses'
  | 'gemini_native'

export type ClientOperatingSystem = 'macos' | 'windows' | 'linux' | 'other'

export interface CcSwitchClientOption {
  clientType: CcSwitchClientType
  app: CcSwitchAppId
  labelKey: string
  /** Exact top-bar tab name in CC Switch where the imported provider appears. */
  ccSwitchTab: string
  /** Whether CC Switch treats this app as additive (writes directly to live config). */
  additive?: boolean
  minVersion?: 'v3.12+' | 'v3.18+' | 'v4.0.26+'
  requiresModel?: boolean
}

export interface CcSwitchImportConfig {
  app: CcSwitchAppId
  endpoint: string
  homepage: string
  model?: string
  apiFormat?: CcSwitchApiFormat
  applyClaudeModelTiers?: boolean
}

export interface CcSwitchImportDeeplinkInput {
  baseUrl: string
  platform?: GroupPlatform | null
  clientType: CcSwitchClientType
  providerName: string
  apiKey: string
  usageScript: string
  model?: string
  haikuModel?: string
  sonnetModel?: string
  opusModel?: string
  enabled?: boolean
  iconUrl?: string
  notes?: string
}

/**
 * Minified balance query CC Switch runs against the imported provider
 * (aligned with farion1231/cc-switch official Sub2API integration guide).
 *
 * Kept compact (~684 raw bytes / ~912 Base64 chars) so every generated
 * `ccswitch://` deeplink stays well below Windows ShellExecute / browser
 * custom-protocol URL length limits (~2,048 chars).
 */
export const CC_SWITCH_USAGE_SCRIPT = `({request:{url:"{{baseUrl}}".replace(/\\/+$/,"").replace(/\\/v1$/i,"")+"/v1/usage",method:"GET",headers:{Authorization:"Bearer {{apiKey}}","User-Agent":"cc-switch/1.0"}},extractor:function(r){var q=r&&r.quota?r.quota:{},m=r&&r.remaining!==undefined?r.remaining:q.remaining!==undefined?q.remaining:r?r.balance:undefined,u=(r&&r.unit)||q.unit||"USD",ok=r&&r.is_active!==undefined?r.is_active:r&&r.isValid!==undefined?r.isValid:true,o={isValid:ok!==false,remaining:m,unit:u};if(r&&typeof r.planName==="string")o.planName=r.planName;if(typeof q.limit==="number"&&q.limit>0){o.used=q.used;o.total=q.limit}if(!o.isValid)o.invalidMessage=r&&r.status?String(r.status):"Query failed";return o}})`

const MODEL_REQUIRED_APPS = new Set<CcSwitchAppId>(['dsh', 'kimi', 'mcode'])

const PLATFORM_DEFAULT_MODELS: Record<string, string> = {
  openai: OPENAI_CC_SWITCH_CODEX_MODEL,
  grok: GROK_CC_SWITCH_MODEL,
  deepseek: 'deepseek-chat',
  kimi: 'kimi-k2.5',
  minimax: 'MiniMax-M2.5',
  zhipu: 'glm-5',
  ollama_cloud: 'llama-4-maverick'
}

const PLATFORM_FALLBACK_MODEL_LISTS: Record<string, string[]> = {
  anthropic: [
    'claude-sonnet-4-6',
    'claude-opus-4-6',
    'claude-haiku-4-5-20251001',
    'claude-sonnet-4-5-20250929'
  ],
  openai: [
    OPENAI_CC_SWITCH_CODEX_MODEL,
    'gpt-5.4',
    'gpt-5.3-codex',
    'gpt-5-mini'
  ],
  gemini: [
    'gemini-2.5-pro',
    'gemini-2.5-flash',
    'gemini-3-pro-preview'
  ],
  antigravity: [
    'claude-sonnet-4-6',
    'claude-opus-4-6',
    'gemini-2.5-pro',
    'gemini-2.5-flash'
  ],
  deepseek: ['deepseek-chat', 'deepseek-reasoner'],
  kimi: ['kimi-k2.5', 'kimi-k2-thinking'],
  zhipu: ['glm-5', 'glm-4.7'],
  minimax: ['MiniMax-M2.5', 'MiniMax-M2.1'],
  grok: [GROK_CC_SWITCH_MODEL, 'grok-4', 'grok-3-mini'],
  ollama_cloud: ['llama-4-maverick', 'qwen3-coder']
}

export function getFallbackCcSwitchModels(platform: GroupPlatform | undefined | null): string[] {
  if (platform && PLATFORM_FALLBACK_MODEL_LISTS[platform]) {
    return PLATFORM_FALLBACK_MODEL_LISTS[platform]
  }
  return [
    'claude-sonnet-4-6',
    'claude-opus-4-6',
    'claude-haiku-4-5-20251001',
    OPENAI_CC_SWITCH_CODEX_MODEL,
    'gemini-2.5-pro',
    'deepseek-chat'
  ]
}

function encodeBase64Utf8(text: string): string {
  const bytes = new TextEncoder().encode(text)
  let binary = ''
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  return btoa(binary)
}

/**
 * Pure RFC 3986 percent-encoding (`%20` instead of `+` for spaces).
 * Avoids Windows ShellExecute / registry `%1` argv quirks and matches
 * CC Switch's Rust `url::Url` parser across macOS, Windows, and Linux.
 */
function encodeQueryEntries(entries: [string, string][]): string {
  return entries
    .map(([key, value]) => `${encodeURIComponent(key)}=${encodeURIComponent(value)}`)
    .join('&')
}

function withoutTrailingSlashes(baseUrl: string): string {
  return baseUrl.trim().replace(/\/+$/, '')
}

function stripV1Suffix(baseUrl: string): string {
  return withoutTrailingSlashes(baseUrl).replace(/\/v1$/i, '')
}

function withV1Endpoint(baseUrl: string): string {
  return `${stripV1Suffix(baseUrl)}/v1`
}

function withV1BetaEndpoint(baseUrl: string): string {
  const root = stripV1Suffix(baseUrl).replace(/\/v1beta$/i, '')
  return `${root}/v1beta`
}

function normalizeHomepage(baseUrl: string): string {
  const trimmed = baseUrl.trim()
  if (/\/v1\/?$/i.test(trimmed)) {
    return stripV1Suffix(trimmed)
  }
  return trimmed
}

export function detectClientOs(): ClientOperatingSystem {
  if (typeof navigator === 'undefined') return 'other'
  const ua = `${navigator.userAgent || ''} ${(navigator as { platform?: string }).platform || ''}`.toLowerCase()
  if (ua.includes('mac') || ua.includes('darwin')) return 'macos'
  if (ua.includes('win')) return 'windows'
  if (ua.includes('linux')) return 'linux'
  return 'other'
}

/**
 * Dispatches a `ccswitch://` custom protocol URL synchronously inside a user
 * click gesture. Uses a temporary `<a href="ccswitch://...">` click which is
 * reliable on both macOS (Safari, Chrome, Arc, Firefox) and Windows (Edge,
 * Chrome, Firefox) without triggering popup blockers or unloading the SPA.
 */
export function launchCcSwitchDeeplink(deeplink: string): boolean {
  if (!deeplink.startsWith('ccswitch://')) return false
  if (typeof document !== 'undefined' && document.body) {
    const anchor = document.createElement('a')
    anchor.href = deeplink
    anchor.rel = 'noopener noreferrer'
    anchor.style.display = 'none'
    document.body.appendChild(anchor)
    try {
      anchor.click()
      return true
    } finally {
      anchor.remove()
    }
  }
  if (typeof window !== 'undefined') {
    window.location.href = deeplink
    return true
  }
  return false
}

export function isValidCcSwitchIconUrl(url: string | undefined): boolean {
  if (!url) return false
  try {
    const parsed = new URL(url)
    if (parsed.protocol !== 'https:') return false
    if (parsed.port) return false
    if (parsed.username || parsed.password) return false
    const host = parsed.hostname.toLowerCase()
    if (!host || host === 'localhost' || host.endsWith('.local')) return false
    // Reject IPv4/IPv6 literals (CC Switch icon_fetch requires a public domain)
    if (/^\d{1,3}(\.\d{1,3}){3}$/.test(host) || host.includes(':')) return false
    return true
  } catch {
    return false
  }
}

/**
 * Mirrors CC Switch's `claude_desktop_config::is_claude_safe_model_id`:
 * Claude Desktop direct mode only accepts empty or `claude-*` model IDs.
 * Any other model (e.g. `deepseek-chat`) creates a Proxy-routed card that
 * rejects direct `enabled=true` switching (`desktop_needs_routing_error`).
 */
export function isClaudeDesktopDirectModel(model: string | undefined): boolean {
  const trimmed = (model || '').trim()
  if (!trimmed) return true
  return /^claude-/i.test(trimmed)
}

export function claudeDesktopRequiresRouting(
  clientType: CcSwitchClientType,
  model: string | undefined
): boolean {
  return clientType === 'claude-desktop' && !isClaudeDesktopDirectModel(model)
}

export function getDefaultCcSwitchModel(
  platform: GroupPlatform | undefined | null,
  clientType: CcSwitchClientType
): string {
  if (clientType === 'codex-http' || clientType === 'codex-websocket') {
    return platform === 'openai' || !platform
      ? OPENAI_CC_SWITCH_CODEX_MODEL
      : (PLATFORM_DEFAULT_MODELS[platform] || OPENAI_CC_SWITCH_CODEX_MODEL)
  }
  if (clientType === 'grokbuild') {
    return GROK_CC_SWITCH_MODEL
  }
  if (clientType === 'dsh') {
    return (platform && PLATFORM_DEFAULT_MODELS[platform]) || 'deepseek-chat'
  }
  if (clientType === 'kimi') {
    return (platform && PLATFORM_DEFAULT_MODELS[platform]) || 'kimi-k2.5'
  }
  if (clientType === 'mcode') {
    return (platform && PLATFORM_DEFAULT_MODELS[platform]) || 'MiniMax-M2.5'
  }
  // Native Anthropic / Gemini / Antigravity groups on their native clients leave
  // model empty so Claude Code / Gemini CLI use their built-in model catalog.
  if (
    !platform ||
    platform === 'anthropic' ||
    platform === 'gemini' ||
    platform === 'antigravity'
  ) {
    return ''
  }
  return PLATFORM_DEFAULT_MODELS[platform] || ''
}

const CLIENT_OPTION_CATALOG: Record<CcSwitchClientType, CcSwitchClientOption> = {
  claude: {
    clientType: 'claude',
    app: 'claude',
    labelKey: 'claudeCode',
    ccSwitchTab: 'Claude'
  },
  'codex-http': {
    clientType: 'codex-http',
    app: 'codex',
    labelKey: 'codexHttp',
    ccSwitchTab: 'Codex'
  },
  'codex-websocket': {
    clientType: 'codex-websocket',
    app: 'codex',
    labelKey: 'codexWebSocket',
    ccSwitchTab: 'Codex'
  },
  gemini: {
    clientType: 'gemini',
    app: 'gemini',
    labelKey: 'geminiCli',
    ccSwitchTab: 'Gemini'
  },
  opencode: {
    clientType: 'opencode',
    app: 'opencode',
    labelKey: 'openCode',
    ccSwitchTab: 'OpenCode',
    additive: true,
    minVersion: 'v3.12+'
  },
  openclaw: {
    clientType: 'openclaw',
    app: 'openclaw',
    labelKey: 'openClaw',
    ccSwitchTab: 'OpenClaw',
    additive: true,
    minVersion: 'v3.12+'
  },
  grokbuild: {
    clientType: 'grokbuild',
    app: 'grokbuild',
    labelKey: 'grokBuild',
    ccSwitchTab: 'Grok Build',
    minVersion: 'v3.18+'
  },
  hermes: {
    clientType: 'hermes',
    app: 'hermes',
    labelKey: 'hermes',
    ccSwitchTab: 'Hermes',
    additive: true,
    minVersion: 'v3.18+'
  },
  'claude-desktop': {
    clientType: 'claude-desktop',
    app: 'claude-desktop',
    labelKey: 'claudeDesktop',
    ccSwitchTab: 'Claude Desktop',
    minVersion: 'v4.0.26+'
  },
  agy: {
    clientType: 'agy',
    app: 'agy',
    labelKey: 'antigravityCli',
    ccSwitchTab: 'Antigravity',
    minVersion: 'v4.0.26+'
  },
  dsh: {
    clientType: 'dsh',
    app: 'dsh',
    labelKey: 'deepseekHarness',
    ccSwitchTab: 'DeepSeek Harness',
    additive: true,
    minVersion: 'v4.0.26+',
    requiresModel: true
  },
  kimi: {
    clientType: 'kimi',
    app: 'kimi',
    labelKey: 'kimiCode',
    ccSwitchTab: 'Kimi Code',
    additive: true,
    minVersion: 'v4.0.26+',
    requiresModel: true
  },
  mcode: {
    clientType: 'mcode',
    app: 'mcode',
    labelKey: 'minimaxCode',
    ccSwitchTab: 'MiniMax Code',
    additive: true,
    minVersion: 'v4.0.26+',
    requiresModel: true
  }
}

/**
 * Returns ordered CC Switch target client options for a given VSVE group platform.
 * Universal v3.7+ options are always available alongside newer v3.12+/v4.0.26+
 * targets so both legacy and latest CC Switch installations can import smoothly.
 */
export function getCcSwitchClientOptionsForPlatform(
  platform: GroupPlatform | undefined | null
): CcSwitchClientOption[] {
  let keys: CcSwitchClientType[]
  switch (platform || 'anthropic') {
    case 'openai':
      keys = ['codex-http', 'codex-websocket', 'opencode', 'claude']
      break
    case 'gemini':
      keys = ['gemini', 'opencode', 'claude']
      break
    case 'antigravity':
      keys = ['claude', 'gemini', 'agy']
      break
    case 'grok':
      keys = ['grokbuild', 'claude', 'opencode', 'codex-http']
      break
    case 'deepseek':
      keys = ['claude', 'dsh', 'opencode', 'codex-http', 'claude-desktop']
      break
    case 'kimi':
      keys = ['claude', 'kimi', 'opencode', 'codex-http', 'claude-desktop']
      break
    case 'minimax':
      keys = ['claude', 'mcode', 'opencode', 'codex-http', 'claude-desktop']
      break
    case 'anthropic':
      keys = ['claude', 'claude-desktop', 'opencode']
      break
    default:
      keys = ['claude', 'opencode', 'codex-http', 'gemini', 'claude-desktop']
      break
  }
  return keys.map((key) => CLIENT_OPTION_CATALOG[key])
}

export function resolveCcSwitchImportConfig(
  platform: GroupPlatform | undefined | null,
  clientType: CcSwitchClientType,
  baseUrl: string,
  customModel?: string
): CcSwitchImportConfig {
  const effectivePlatform = platform || 'anthropic'
  const homepage = normalizeHomepage(baseUrl)
  const explicitModel = customModel?.trim() || ''

  // Antigravity groups route through the dedicated `/antigravity` prefix
  if (effectivePlatform === 'antigravity') {
    const app: CcSwitchAppId =
      clientType === 'gemini' ? 'gemini' : clientType === 'agy' ? 'agy' : 'claude'
    const endpoint = `${stripV1Suffix(baseUrl)}/antigravity`
    return {
      app,
      endpoint,
      homepage,
      ...(explicitModel ? { model: explicitModel } : {})
    }
  }

  // Legacy call signature compatibility: platform === 'openai' with clientType 'claude'
  // (used by existing callers) still routes to Codex unless an explicit model param is passed
  if (
    clientType === 'codex-http' ||
    clientType === 'codex-websocket' ||
    (effectivePlatform === 'openai' && clientType === 'claude' && customModel === undefined)
  ) {
    return {
      app: 'codex',
      // Keep baseUrl without trailing slash: VSVE accepts both `/responses` and `/v1/responses`.
      endpoint: withoutTrailingSlashes(baseUrl),
      homepage,
      model: explicitModel || getDefaultCcSwitchModel(effectivePlatform, 'codex-http')
    }
  }

  if (
    clientType === 'grokbuild' ||
    (effectivePlatform === 'grok' && clientType === 'claude' && customModel === undefined)
  ) {
    return {
      app: 'grokbuild',
      endpoint: withV1Endpoint(baseUrl),
      homepage,
      model: explicitModel || GROK_CC_SWITCH_MODEL
    }
  }

  if (clientType === 'gemini') {
    return {
      app: 'gemini',
      endpoint: stripV1Suffix(baseUrl),
      homepage,
      ...(explicitModel ? { model: explicitModel } : {})
    }
  }

  if (clientType === 'agy') {
    return {
      app: 'agy',
      endpoint: stripV1Suffix(baseUrl),
      homepage,
      ...(explicitModel ? { model: explicitModel } : {})
    }
  }

  if (clientType === 'opencode') {
    let apiFormat: CcSwitchApiFormat = 'openai_chat'
    let endpoint = withV1Endpoint(baseUrl)
    if (effectivePlatform === 'anthropic') {
      apiFormat = 'anthropic'
    } else if (effectivePlatform === 'openai') {
      apiFormat = 'openai_responses'
    } else if (effectivePlatform === 'gemini') {
      apiFormat = 'gemini_native'
      endpoint = withV1BetaEndpoint(baseUrl)
    }
    const resolvedModel = explicitModel || getDefaultCcSwitchModel(effectivePlatform, 'opencode')
    return {
      app: 'opencode',
      endpoint,
      homepage,
      apiFormat,
      ...(resolvedModel ? { model: resolvedModel } : {})
    }
  }

  if (
    clientType === 'openclaw' ||
    clientType === 'hermes' ||
    clientType === 'dsh' ||
    clientType === 'kimi' ||
    clientType === 'mcode'
  ) {
    const fallbackModel =
      explicitModel ||
      getDefaultCcSwitchModel(effectivePlatform, clientType) ||
      (MODEL_REQUIRED_APPS.has(clientType) ? 'deepseek-chat' : '')
    return {
      app: clientType,
      endpoint: withV1Endpoint(baseUrl),
      homepage,
      apiFormat: 'openai_chat',
      ...(fallbackModel ? { model: fallbackModel } : {})
    }
  }

  // Claude Code / Claude Desktop (Anthropic Messages protocol — endpoint MUST NOT end with `/v1`)
  const app: CcSwitchAppId = clientType === 'claude-desktop' ? 'claude-desktop' : 'claude'
  const isNonNativeClaudePlatform = effectivePlatform !== 'anthropic'
  const resolvedModel =
    explicitModel || (isNonNativeClaudePlatform ? getDefaultCcSwitchModel(effectivePlatform, app) : '')

  return {
    app,
    endpoint: stripV1Suffix(baseUrl),
    homepage,
    ...(resolvedModel ? { model: resolvedModel, applyClaudeModelTiers: isNonNativeClaudePlatform } : {})
  }
}

export function buildCcSwitchImportDeeplink(input: CcSwitchImportDeeplinkInput): string {
  const config = resolveCcSwitchImportConfig(
    input.platform,
    input.clientType,
    input.baseUrl,
    input.model
  )
  const entries: [string, string][] = [
    ['resource', 'provider'],
    ['app', config.app],
    ['name', input.providerName],
    ['homepage', config.homepage],
    ['endpoint', config.endpoint],
    ['apiKey', input.apiKey],
    // Explicitly pass usageEnabled=true for both legacy (v3.9-v4.0.9) and v4.0.10+
    ['usageEnabled', 'true'],
    ['usageScript', encodeBase64Utf8(input.usageScript)],
    ['usageAutoInterval', '30']
  ]

  if (config.model) {
    entries.splice(2, 0, ['model', config.model])
  }

  if (config.app === 'claude' || config.app === 'claude-desktop') {
    const fallbackTier = config.applyClaudeModelTiers && config.model ? config.model : ''
    const haiku = input.haikuModel?.trim() || fallbackTier
    const sonnet = input.sonnetModel?.trim() || fallbackTier
    const opus = input.opusModel?.trim() || fallbackTier
    if (haiku) entries.push(['haikuModel', haiku])
    if (sonnet) entries.push(['sonnetModel', sonnet])
    if (opus) entries.push(['opusModel', opus])
  }

  if (config.apiFormat) {
    entries.push(['apiFormat', config.apiFormat])
  }

  // Guard against `desktop_needs_routing_error` on Claude Desktop proxy cards,
  // and omit `enabled` unless explicitly requested (per CC Switch site integration guide).
  const canAutoActivate =
    input.enabled === true && !claudeDesktopRequiresRouting(input.clientType, config.model)
  if (canAutoActivate) {
    entries.push(['enabled', 'true'])
  }

  if (input.notes?.trim()) {
    entries.push(['notes', input.notes.trim()])
  }

  if (isValidCcSwitchIconUrl(input.iconUrl)) {
    entries.push(['iconUrl', input.iconUrl!])
  }

  if (config.app === 'codex') {
    // Include both `auth.OPENAI_API_KEY` (legacy v3.8-v4.0.9 compatibility) and
    // allowlisted `config.toml` (v4.0.10+ compatibility), while URL params also
    // carry endpoint, apiKey, and model.
    const transport =
      input.clientType === 'codex-http' || input.clientType === 'codex-websocket'
        ? `supports_websockets = ${input.clientType === 'codex-websocket'}\n`
        : ''
    const codexConfig = `model_provider = "vsve"
model = ${JSON.stringify(config.model)}
web_search = "live"

[model_providers.vsve]
name = "VSVE"
base_url = ${JSON.stringify(config.endpoint)}
wire_api = "responses"
${transport}${buildCodexApiKeyAuthConfig(input.apiKey)}
`
    const payload = JSON.stringify({
      auth: { OPENAI_API_KEY: input.apiKey },
      config: codexConfig
    })
    entries.push(['configFormat', 'json'])
    entries.push(['config', encodeBase64Utf8(payload)])
  }

  let deeplink = `ccswitch://v1/import?${encodeQueryEntries(entries)}`
  // Windows ShellExecute custom-protocol URLs truncate around ~2,048 chars.
  // If optional decorative fields push the URL near that ceiling, trim them first so core config stays intact.
  const MAX_SAFE_DEEPLINK_LENGTH = 1980
  if (deeplink.length > MAX_SAFE_DEEPLINK_LENGTH) {
    const withoutIcon = entries.filter(([k]) => k !== 'iconUrl')
    deeplink = `ccswitch://v1/import?${encodeQueryEntries(withoutIcon)}`
    if (deeplink.length > MAX_SAFE_DEEPLINK_LENGTH) {
      const withoutIconAndNotes = withoutIcon.filter(([k]) => k !== 'notes')
      deeplink = `ccswitch://v1/import?${encodeQueryEntries(withoutIconAndNotes)}`
      if (deeplink.length > MAX_SAFE_DEEPLINK_LENGTH) {
        const withoutUsage = withoutIconAndNotes.filter(
          ([k]) => k !== 'usageScript' && k !== 'usageEnabled' && k !== 'usageAutoInterval'
        )
        deeplink = `ccswitch://v1/import?${encodeQueryEntries(withoutUsage)}`
      }
    }
  }
  return deeplink
}
