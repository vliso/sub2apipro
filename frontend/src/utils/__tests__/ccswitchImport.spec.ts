import { describe, expect, it, vi } from 'vitest'
import {
  CC_SWITCH_USAGE_SCRIPT,
  GROK_CC_SWITCH_MODEL,
  OPENAI_CC_SWITCH_CODEX_MODEL,
  buildCcSwitchImportDeeplink,
  claudeDesktopRequiresRouting,
  getCcSwitchClientOptionsForPlatform,
  launchCcSwitchDeeplink
} from '@/utils/ccswitchImport'
import type { GroupPlatform } from '@/types'

function paramsFromDeeplink(deeplink: string): URLSearchParams {
  const query = deeplink.split('?')[1] || ''
  return new URLSearchParams(query)
}

describe('ccswitchImport utils', () => {
  it('defaults OpenAI CC Switch imports to the current Codex model', () => {
    expect(OPENAI_CC_SWITCH_CODEX_MODEL).toBe('gpt-6.1-sol')
  })

  it('defaults Grok Build imports to the current Grok model', () => {
    expect(GROK_CC_SWITCH_MODEL).toBe('grok-4.5')
  })

  const baseInput = {
    baseUrl: 'https://api.example.com',
    providerName: 'Sub2API',
    apiKey: 'sk-test',
    usageScript: 'return true'
  }

  it.each([
    ['https://api.example.com', 'https://api.example.com'],
    ['https://api.example.com/', 'https://api.example.com'],
    ['https://api.example.com/v1', 'https://api.example.com/v1'],
    ['https://api.example.com/v1/', 'https://api.example.com/v1']
  ])('keeps Codex imports on the configured endpoint for base URL %s', (baseUrl, endpoint) => {
    const params = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl,
        platform: 'openai',
        clientType: 'claude'
      })
    )

    expect(params.get('resource')).toBe('provider')
    expect(params.get('app')).toBe('codex')
    expect(params.get('endpoint')).toBe(endpoint)
    expect(params.get('model')).toBe(OPENAI_CC_SWITCH_CODEX_MODEL)
    expect(atob(params.get('usageScript') || '')).toBe(baseInput.usageScript)
    const payload = JSON.parse(atob(params.get('config') || '')) as {
      auth?: { OPENAI_API_KEY?: string }
      config: string
    }
    expect(params.get('configFormat')).toBe('json')
    expect(payload.auth?.OPENAI_API_KEY).toBe('sk-test')
    expect(payload.config).toContain(`base_url = "${endpoint}"`)
    expect(payload.config).toContain(`model = "${OPENAI_CC_SWITCH_CODEX_MODEL}"`)
    expect(payload.config.split('[model_providers.')[0]).toContain('web_search = "live"')
    expect(payload.config).toContain('requires_openai_auth = false')
    expect(payload.config).not.toContain('supports_websockets')
    expect(payload.config).toContain('experimental_bearer_token = "sk-test"')
    expect(payload.config).toContain('"x-openai-actor-authorization" = "local-image-extension"')
    // Global feature choices are preserved by CC Switch, not imported per provider.
    expect(payload.config).not.toContain('[features]')
  })

  it('encodes embedded Codex configuration as UTF-8 and escapes TOML strings', () => {
    const apiKey = 'sk-"test\\key'
    const params = paramsFromDeeplink(buildCcSwitchImportDeeplink({
      ...baseInput,
      apiKey,
      baseUrl: 'https://example.com/网关',
      platform: 'openai',
      clientType: 'claude'
    }))
    const bytes = Uint8Array.from(atob(params.get('config') || ''), (char) => char.charCodeAt(0))
    const payload = JSON.parse(new TextDecoder().decode(bytes)) as { config: string }
    expect(payload.config).toContain('base_url = "https://example.com/网关"')
    expect(payload.config).toContain(`experimental_bearer_token = ${JSON.stringify(apiKey)}`)
    expect(params.get('apiKey')).toBe(apiKey)
  })

  it.each([
    'https://api.example.com',
    'https://api.example.com/',
    'https://api.example.com/v1',
    'https://api.example.com/v1/'
  ])('imports Grok Build with one /v1 suffix for base URL %s', (baseUrl) => {
    const params = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl,
        platform: 'grok',
        clientType: 'claude'
      })
    )

    expect(params.get('app')).toBe('grokbuild')
    expect(params.get('endpoint')).toBe('https://api.example.com/v1')
    expect(params.get('model')).toBe(GROK_CC_SWITCH_MODEL)
    expect(params.has('config')).toBe(false)
  })

  it.each([
    { platform: 'anthropic' as GroupPlatform, clientType: 'claude' as const, app: 'claude' },
    { platform: 'gemini' as GroupPlatform, clientType: 'gemini' as const, app: 'gemini' }
  ])('does not add a model parameter for $platform imports', ({ platform, clientType, app }) => {
    const params = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        platform,
        clientType
      })
    )

    expect(params.get('app')).toBe(app)
    expect(params.get('endpoint')).toBe(baseInput.baseUrl)
    expect(params.has('model')).toBe(false)
    expect(params.has('config')).toBe(false)
  })

  it('keeps Antigravity imports on the selected client endpoint without a model parameter', () => {
    const params = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        platform: 'antigravity',
        clientType: 'gemini'
      })
    )

    expect(params.get('app')).toBe('gemini')
    expect(params.get('endpoint')).toBe(`${baseInput.baseUrl}/antigravity`)
    expect(params.has('model')).toBe(false)
    expect(params.has('config')).toBe(false)
    expect(params.has('configFormat')).toBe(false)
  })

  it('strips /v1 from homepage and native endpoints when api_base_url includes /v1', () => {
    const claudeParams = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl: 'https://open.vsve.cn/v1',
        platform: 'anthropic',
        clientType: 'claude',
        enabled: true,
        iconUrl: 'https://open.vsve.cn/brand/vsve-logo-light.png'
      })
    )
    expect(claudeParams.get('app')).toBe('claude')
    expect(claudeParams.get('homepage')).toBe('https://open.vsve.cn')
    expect(claudeParams.get('endpoint')).toBe('https://open.vsve.cn')
    expect(claudeParams.get('enabled')).toBe('true')
    expect(claudeParams.get('iconUrl')).toBe('https://open.vsve.cn/brand/vsve-logo-light.png')
    expect(claudeParams.has('configFormat')).toBe(false)

    const geminiParams = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl: 'https://open.vsve.cn/v1',
        platform: 'gemini',
        clientType: 'gemini'
      })
    )
    expect(geminiParams.get('endpoint')).toBe('https://open.vsve.cn')

    const agyParams = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl: 'https://open.vsve.cn/v1',
        platform: 'antigravity',
        clientType: 'claude'
      })
    )
    expect(agyParams.get('endpoint')).toBe('https://open.vsve.cn/antigravity')
  })

  it('supports DeepSeek imports on both legacy CC Switch (claude) and v4.0.26+ (dsh)', () => {
    const legacyClaude = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl: 'https://open.vsve.cn/v1',
        platform: 'deepseek',
        clientType: 'claude',
        providerName: 'VSVE - DeepSeek',
        enabled: true
      })
    )
    expect(legacyClaude.get('app')).toBe('claude')
    expect(legacyClaude.get('endpoint')).toBe('https://open.vsve.cn')
    expect(legacyClaude.get('model')).toBe('deepseek-chat')
    expect(legacyClaude.get('haikuModel')).toBe('deepseek-chat')
    expect(legacyClaude.get('sonnetModel')).toBe('deepseek-chat')
    expect(legacyClaude.get('opusModel')).toBe('deepseek-chat')
    expect(legacyClaude.get('usageEnabled')).toBe('true')

    const dshNew = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl: 'https://open.vsve.cn',
        platform: 'deepseek',
        clientType: 'dsh',
        providerName: 'VSVE - DeepSeek',
        enabled: true
      })
    )
    expect(dshNew.get('app')).toBe('dsh')
    expect(dshNew.get('endpoint')).toBe('https://open.vsve.cn/v1')
    expect(dshNew.get('model')).toBe('deepseek-chat')
    expect(dshNew.get('apiFormat')).toBe('openai_chat')
    expect(dshNew.get('enabled')).toBe('true')
  })

  it('omits iconUrl when origin is non-HTTPS, localhost, or IP address', () => {
    for (const badIcon of [
      'http://open.vsve.cn/brand/vsve-logo-light.png',
      'https://localhost/brand/vsve-logo-light.png',
      'https://127.0.0.1/brand/vsve-logo-light.png',
      'https://108.186.168.102/brand/vsve-logo-light.png'
    ]) {
      const params = paramsFromDeeplink(
        buildCcSwitchImportDeeplink({
          ...baseInput,
          platform: 'anthropic',
          clientType: 'claude',
          iconUrl: badIcon
        })
      )
      expect(params.has('iconUrl')).toBe(false)
    }
  })

  it('uses RFC 3986 %20 space encoding and keeps all platform URLs safely below Windows 2048-char protocol limits', () => {
    const platforms: GroupPlatform[] = ['anthropic', 'openai', 'deepseek', 'gemini', 'grok', 'kimi', 'minimax', 'antigravity']
    for (const platform of platforms) {
      for (const option of getCcSwitchClientOptionsForPlatform(platform)) {
        const deeplink = buildCcSwitchImportDeeplink({
          baseUrl: 'https://open.vsve.cn/v1',
          platform,
          clientType: option.clientType,
          providerName: 'VSVE - DeepSeek 0.5x',
          apiKey: 'sk-test-1234567890abcdef1234567890abcdef',
          usageScript: CC_SWITCH_USAGE_SCRIPT,
          iconUrl: 'https://open.vsve.cn/brand/vsve-logo-light.png'
        })
        expect(deeplink).toContain('name=VSVE%20-%20DeepSeek%200.5x')
        expect(deeplink).not.toContain('VSVE+-+DeepSeek')
        expect(deeplink.length).toBeLessThan(2048)
      }
    }
  })

  it('omits enabled by default and never enables direct switch on Claude Desktop proxy cards', () => {
    const defaultClaude = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl: 'https://open.vsve.cn/v1',
        platform: 'deepseek',
        clientType: 'claude'
      })
    )
    expect(defaultClaude.has('enabled')).toBe(false)

    // Non-Claude model on Claude Desktop requires local routing, so enabled=true must be suppressed
    expect(claudeDesktopRequiresRouting('claude-desktop', 'deepseek-chat')).toBe(true)
    expect(claudeDesktopRequiresRouting('claude-desktop', 'claude-sonnet-4-5')).toBe(false)
    const desktopDeepseek = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl: 'https://open.vsve.cn/v1',
        platform: 'deepseek',
        clientType: 'claude-desktop',
        enabled: true
      })
    )
    expect(desktopDeepseek.get('app')).toBe('claude-desktop')
    expect(desktopDeepseek.has('enabled')).toBe(false)

    const desktopNative = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl: 'https://open.vsve.cn/v1',
        platform: 'anthropic',
        clientType: 'claude-desktop',
        enabled: true
      })
    )
    expect(desktopNative.get('enabled')).toBe('true')
  })

  it('selects matching apiFormat and endpoint for OpenCode across platforms', () => {
    const anthropicOc = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({ ...baseInput, baseUrl: 'https://open.vsve.cn', platform: 'anthropic', clientType: 'opencode' })
    )
    expect(anthropicOc.get('apiFormat')).toBe('anthropic')
    expect(anthropicOc.get('endpoint')).toBe('https://open.vsve.cn/v1')

    const openaiOc = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({ ...baseInput, baseUrl: 'https://open.vsve.cn', platform: 'openai', clientType: 'opencode' })
    )
    expect(openaiOc.get('apiFormat')).toBe('openai_responses')
    expect(openaiOc.get('endpoint')).toBe('https://open.vsve.cn/v1')

    const geminiOc = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({ ...baseInput, baseUrl: 'https://open.vsve.cn/v1', platform: 'gemini', clientType: 'opencode' })
    )
    expect(geminiOc.get('apiFormat')).toBe('gemini_native')
    expect(geminiOc.get('endpoint')).toBe('https://open.vsve.cn/v1beta')

    const deepseekOc = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({ ...baseInput, baseUrl: 'https://open.vsve.cn', platform: 'deepseek', clientType: 'opencode' })
    )
    expect(deepseekOc.get('apiFormat')).toBe('openai_chat')
    expect(deepseekOc.get('endpoint')).toBe('https://open.vsve.cn/v1')
  })

  it('supports explicit independent Claude Haiku, Sonnet, and Opus model tiers', () => {
    const nativeWithTiers = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl: 'https://open.vsve.cn/v1',
        platform: 'anthropic',
        clientType: 'claude',
        model: 'claude-sonnet-4-6',
        haikuModel: 'claude-haiku-4-5-20251001',
        sonnetModel: 'claude-sonnet-4-6',
        opusModel: 'claude-opus-4-6'
      })
    )
    expect(nativeWithTiers.get('model')).toBe('claude-sonnet-4-6')
    expect(nativeWithTiers.get('haikuModel')).toBe('claude-haiku-4-5-20251001')
    expect(nativeWithTiers.get('sonnetModel')).toBe('claude-sonnet-4-6')
    expect(nativeWithTiers.get('opusModel')).toBe('claude-opus-4-6')

    const deepseekPartialOverride = paramsFromDeeplink(
      buildCcSwitchImportDeeplink({
        ...baseInput,
        baseUrl: 'https://open.vsve.cn/v1',
        platform: 'deepseek',
        clientType: 'claude',
        model: 'deepseek-chat',
        opusModel: 'deepseek-reasoner'
      })
    )
    expect(deepseekPartialOverride.get('haikuModel')).toBe('deepseek-chat')
    expect(deepseekPartialOverride.get('sonnetModel')).toBe('deepseek-chat')
    expect(deepseekPartialOverride.get('opusModel')).toBe('deepseek-reasoner')

    // Even with 4 very long model IDs + long key + iconUrl + notes, URL stays safely below Windows 2048-char limit
    const longUrl = buildCcSwitchImportDeeplink({
      baseUrl: 'https://gateway.enterprise-example-domain.com/v1',
      platform: 'anthropic',
      clientType: 'claude',
      providerName: 'Enterprise Production Gateway - Anthropic Primary',
      apiKey: 'sk-' + 'a'.repeat(64),
      usageScript: CC_SWITCH_USAGE_SCRIPT,
      model: 'claude-sonnet-4-6-20260514-thinking',
      haikuModel: 'claude-haiku-4-5-20251001-fast',
      sonnetModel: 'claude-sonnet-4-6-20260514-thinking',
      opusModel: 'claude-opus-4-6-20260514-extended',
      iconUrl: 'https://gateway.enterprise-example-domain.com/brand/vsve-logo-light.png',
      notes: 'Long enterprise routing notes '.repeat(15)
    })
    expect(longUrl.length).toBeLessThan(2048)
    const longParams = paramsFromDeeplink(longUrl)
    expect(longParams.get('opusModel')).toBe('claude-opus-4-6-20260514-extended')
  })

  it('launches ccswitch:// deeplinks via temporary anchor click and cleans up DOM', () => {
    let capturedHref = ''
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
      capturedHref = this.href
    })
    try {
      expect(launchCcSwitchDeeplink('https://example.com')).toBe(false)
      expect(clickSpy).not.toHaveBeenCalled()

      const link = 'ccswitch://v1/import?resource=provider&app=claude&name=VSVE'
      expect(launchCcSwitchDeeplink(link)).toBe(true)
      expect(clickSpy).toHaveBeenCalledTimes(1)
      expect(capturedHref).toBe(link)
      expect(document.querySelectorAll('a[href^="ccswitch://"]')).toHaveLength(0)
    } finally {
      clickSpy.mockRestore()
    }
  })
})

describe('CC Switch usage script', () => {
  // Mirrors CC Switch: substitute the template vars as text, evaluate, read request.url.
  function usageUrlFor(baseUrl: string): string {
    const script = CC_SWITCH_USAGE_SCRIPT.split('{{baseUrl}}').join(baseUrl).split('{{apiKey}}').join('sk-test')
    // eslint-disable-next-line no-new-func
    const config = new Function(`return ${script}`)() as { request: { url: string } }
    return config.request.url
  }

  it.each([
    'https://api.example.com',
    'https://api.example.com/',
    'https://api.example.com/v1',
    'https://api.example.com/v1/'
  ])('queries exactly one /v1/usage for base URL %s', (baseUrl) => {
    expect(usageUrlFor(baseUrl)).toBe('https://api.example.com/v1/usage')
  })

  it('works against the endpoint every platform import stores', () => {
    for (const platform of ['anthropic', 'openai', 'grok', 'gemini'] as GroupPlatform[]) {
      const endpoint = paramsFromDeeplink(
        buildCcSwitchImportDeeplink({
          baseUrl: 'https://api.example.com',
          platform,
          clientType: platform === 'gemini' ? 'gemini' : 'claude',
          providerName: 'Sub2API',
          apiKey: 'sk-test',
          usageScript: CC_SWITCH_USAGE_SCRIPT
        })
      ).get('endpoint') as string
      expect(usageUrlFor(endpoint)).toBe('https://api.example.com/v1/usage')
    }
  })
})
