import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { detectVendor, getVendorLabel } from '@/components/modelPlaza/catalogUtils'
import ModelVendorIcon from '@/components/icons/ModelVendorIcon.vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { BRAND_ICONS } from '@/components/icons/brandIcons'

describe('detectVendor & brand marks', () => {
  const cases: Array<[string, string, string]> = [
    ['小米 MiMo', 'openai', 'mimo'],
    ['智谱 GLM-4.5', 'openai', 'zhipu'],
    ['通义万相-2.1', 'openai', 'qwen'],
    ['yi-spark', 'openai', 'yi'],
    ['muse-spark-1.3-contributor', '', 'other'],
    ['xiaomi-mimo-v2', 'openai', 'mimo'],
    ['deepseek-chat', 'openai', 'deepseek'],
    ['qwen3', 'openai', 'qwen'],
    ['claude-opus', 'gemini', 'anthropic'],
    ['custom', 'openai', 'openai'],
    ['custom', 'grok', 'xai'],
    ['unknown', 'custom', 'other'],
    ['gpt-5.4-codex', 'openai', 'openai'],
    ['o3-mini', '', 'openai'],
    ['openai/gpt-4o', '', 'openai'],
    ['openrouter/openai/gpt-4o', '', 'openai'],
    ['openrouter/anthropic/custom', '', 'anthropic'],
    ['claude-opus-4-6', 'anthropic', 'anthropic'],
    ['anthropic/claude-3-7-sonnet', '', 'anthropic'],
    ['gemini-2.5-pro', 'gemini', 'google'],
    ['gemma-3-27b-it', '', 'google'],
    ['nano-banana-pro', '', 'google'],
    ['veo-3-fast', '', 'google'],
    ['deepseek-ai/DeepSeek-R1', '', 'deepseek'],
    ['grok-4', 'grok', 'xai'],
    ['x-ai/grok-3-mini', '', 'xai'],
    ['Qwen/Qwen3-235B-A22B', '', 'qwen'],
    ['qwq-32b', '', 'qwen'],
    ['wan2.2-t2v', '', 'qwen'],
    ['wan-2.1', 'openai', 'qwen'],
    ['kimi-k2.5', '', 'kimi'],
    ['k3.1-pro', '', 'kimi'],
    ['k3.1-pro-highspeed', '', 'kimi'],
    ['glm-4.5', '', 'zhipu'],
    ['THUDM/chatglm3-6b', '', 'zhipu'],
    ['cogvideox-2', '', 'zhipu'],
    ['MiniMax-M2.5', '', 'minimax'],
    ['hailuo-02', '', 'minimax'],
    ['meta-llama/Llama-4-Maverick', '', 'meta'],
    ['mistralai/Mistral-Large-3', '', 'mistral'],
    ['pixtral-large-latest', '', 'mistral'],
    ['devstral-small', '', 'mistral'],
    ['doubao-1-5-pro-32k', '', 'doubao'],
    ['seedance-1-0-pro', '', 'doubao'],
    ['hunyuan-turbos-latest', '', 'hunyuan'],
    ['ernie-4.5-8k', '', 'wenxin'],
    ['spark-max', '', 'spark'],
    ['command-a-03-2025', '', 'cohere'],
    ['sonar-deep-research', '', 'perplexity'],
    ['01-ai/yi-lightning', '', 'yi'],
    ['step-2-16k', '', 'stepfun'],
    ['baichuan4-turbo', '', 'baichuan'],
    ['midjourney-v7', '', 'midjourney'],
    ['black-forest-labs/FLUX.1-pro', '', 'flux'],
    ['stable-diffusion-3.5-large', '', 'stability'],
    ['kling-v2-master', '', 'kling'],
    ['suno-v4', '', 'suno'],
    ['runway-gen-4', '', 'runway'],
    ['luma-ray-2', '', 'luma'],
    ['ideogram-v3', '', 'ideogram'],
    ['nova-pro-v1', '', 'amazon'],
    ['nvidia/llama-3.1-nemotron-70b', '', 'meta'],
    ['nvidia/nemotron-4-340b', '', 'nvidia'],
    ['phi-4-reasoning', '', 'microsoft'],
    ['jina-embeddings-v3', '', 'jina'],
    ['custom-unknown-model', 'unknown', 'other'],
  ]

  it.each(cases)('detects %s (platform=%s) as %s', (model, platform, expected) => {
    const vendor = detectVendor(model, platform)
    expect(vendor).toBe(expected)
    expect(getVendorLabel(vendor)).toBeTruthy()
    if (vendor !== 'other') {
      expect(BRAND_ICONS).toHaveProperty(vendor)
    }
  })

  it('renders local SVG with unique gradient IDs for ModelVendorIcon, ModelIcon, and PlatformIcon', () => {
    const g1 = mount(ModelVendorIcon, { props: { vendor: 'google', model: 'gemini-2.5-pro', branded: true } })
    const g2 = mount(ModelVendorIcon, { props: { vendor: 'google', model: 'gemini-2.5-pro', branded: true } })
    const vendor = mount(ModelVendorIcon, { props: { vendor: 'google' } })
    expect(vendor.get('svg').attributes('data-brand')).toBe('google')
    expect(g1.get('svg').attributes('data-brand')).toBe('gemini')
    const id1 = g1.find('linearGradient').attributes('id')
    const id2 = g2.find('linearGradient').attributes('id')
    expect(id1).toBeTruthy()
    expect(id2).toBeTruthy()
    expect(id1).not.toBe(id2)

    const mistral = mount(ModelVendorIcon, { props: { vendor: 'mistral', branded: true } })
    expect(mistral.findAll('path').length).toBeGreaterThanOrEqual(5)

    const mIcon = mount(ModelIcon, { props: { model: 'k3.1-pro' } })
    expect(mIcon.find('svg').exists()).toBe(true)

    const pIcon = mount(PlatformIcon, { props: { platform: 'gemini' } })
    expect(pIcon.find('svg path').attributes('d')).toContain('M20.616 10.835')
  })
})
