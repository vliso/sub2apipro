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

export interface CcSwitchClientOption {
  clientType: CcSwitchClientType
  app: CcSwitchAppId
  labelKey: string
  minVersion?: 'v3.18+' | 'v4.0.26+'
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
  enabled?: boolean
  iconUrl?: string
  notes?: string
}

/**
 * Balance query CC Switch runs against the imported provider (aligned with
 * farion1231/cc-switch official Sub2API integration guide).
 *
 * Strips trailing slashes and any existing `/v1` before appending `/v1/usage`
 * so it works identically whether the stored provider endpoint ends with `/v1`
 * or not, and populates `planName`, `remaining`, `used`, `total`, and `unit`.
 */
export const CC_SWITCH_USAGE_SCRIPT = `({
    request: {
      url: "{{baseUrl}}".replace(/\\/+$/, "").replace(/\\/v1$/i, "") + "/v1/usage",
      method: "GET",
      headers: {
        "Authorization": "Bearer {{apiKey}}",
        "User-Agent": "cc-switch/1.0"
      }
    },
    extractor: function(response) {
      var quota = response && response.quota ? response.quota : {};
      var remaining = response && response.remaining !== undefined
        ? response.remaining
        : (quota.remaining !== undefined ? quota.remaining : (response ? response.balance : undefined));
      var unit = (response && response.unit) || quota.unit || "USD";
      var isValid = response && response.is_active !== undefined
        ? response.is_active
        : (response && response.isValid !== undefined ? response.isValid : true);
      var result = {
        isValid: isValid !== false,
        remaining: remaining,
        unit: unit
      };
      if (response && typeof response.planName === "string") {
        result.planName = response.planName;
      }
      if (typeof quota.limit === "number" && quota.limit > 0) {
        result.used = quota.used;
        result.total = quota.limit;
      }
      if (!result.isValid) {
        result.invalidMessage = response && response.status ? String(response.status) : "Query failed";
      }
      return result;
    }
  })`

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

function encodeBase64Utf8(text: string): string {
  const bytes = new TextEncoder().encode(text)
  let binary = ''
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  return btoa(binary)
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

function normalizeHomepage(baseUrl: string): string {
  const trimmed = baseUrl.trim()
  if (/\/v1\/?$/i.test(trimmed)) {
    return stripV1Suffix(trimmed)
  }
  return trimmed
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
  claude: { clientType: 'claude', app: 'claude', labelKey: 'claudeCode' },
  'codex-http': { clientType: 'codex-http', app: 'codex', labelKey: 'codexHttp' },
  'codex-websocket': { clientType: 'codex-websocket', app: 'codex', labelKey: 'codexWebSocket' },
  gemini: { clientType: 'gemini', app: 'gemini', labelKey: 'geminiCli' },
  grokbuild: { clientType: 'grokbuild', app: 'grokbuild', labelKey: 'grokBuild', minVersion: 'v3.18+' },
  opencode: { clientType: 'opencode', app: 'opencode', labelKey: 'openCode', minVersion: 'v3.18+' },
  openclaw: { clientType: 'openclaw', app: 'openclaw', labelKey: 'openClaw', minVersion: 'v3.18+' },
  hermes: { clientType: 'hermes', app: 'hermes', labelKey: 'hermes', minVersion: 'v3.18+' },
  'claude-desktop': {
    clientType: 'claude-desktop',
    app: 'claude-desktop',
    labelKey: 'claudeDesktop',
    minVersion: 'v4.0.26+'
  },
  agy: { clientType: 'agy', app: 'agy', labelKey: 'antigravityCli', minVersion: 'v4.0.26+' },
  dsh: {
    clientType: 'dsh',
    app: 'dsh',
    labelKey: 'deepseekHarness',
    minVersion: 'v4.0.26+',
    requiresModel: true
  },
  kimi: {
    clientType: 'kimi',
    app: 'kimi',
    labelKey: 'kimiCode',
    minVersion: 'v4.0.26+',
    requiresModel: true
  },
  mcode: {
    clientType: 'mcode',
    app: 'mcode',
    labelKey: 'minimaxCode',
    minVersion: 'v4.0.26+',
    requiresModel: true
  }
}

/**
 * Returns ordered CC Switch target client options for a given VSVE group platform.
 * Universal v3.7+ options are always available alongside newer v3.18+/v4.0.26+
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
  // (used by existing tests / callers) still routes to Codex unless user picked an explicit non-claude app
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

  if (clientType === 'grokbuild' || (effectivePlatform === 'grok' && clientType === 'claude' && customModel === undefined)) {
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

  if (
    clientType === 'opencode' ||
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

  if (config.applyClaudeModelTiers && config.model) {
    entries.push(
      ['haikuModel', config.model],
      ['sonnetModel', config.model],
      ['opusModel', config.model]
    )
  }

  if (config.apiFormat) {
    entries.push(['apiFormat', config.apiFormat])
  }

  if (input.enabled !== undefined) {
    entries.push(['enabled', String(input.enabled)])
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

  return `ccswitch://v1/import?${new URLSearchParams(entries).toString()}`
}
