import { describe, expect, it } from 'vitest'
import { resolveModelBrand } from '@/utils/modelBrand'

describe('resolveModelBrand', () => {
  it.each([
    ['composer-2.5', 'grok'],
    ['llama-3-sonar-large-32k-online', 'perplexity'],
    ['openrouter/perplexity/llama-3-sonar-small-32k-chat', 'perplexity'],
    ['gemini-4-carbon-low', 'gemini'],
    ['google-gemini-2.5-flash', 'gemini'],
    ['  OpenRouter/Google/GeMini-4-Carbon-Low:free  ', 'gemini'],
    ['models/nano-banana-pro', 'gemini'],
    ['Nano Banana 2', 'gemini'],
    ['google/gemma4:31b', 'gemma'],
    ['google/veo3.1-fast', 'veo'],
    ['google/imagen-4.0-generate-001', 'imagen'],
    ['openai/claude-opus-4-6', 'claude'],
    ['us.anthropic.claude-sonnet-4-5-20250929-v1:0', 'claude'],
    ['anthropic/claude-3-5-sonnet@20241022', 'claude'],
    ['openrouter:claude-kiro', 'claude'],
    ['openrouter:anthropic:claude-sonnet-4', 'claude'],
    ['gemini:claude-sonnet-4', 'claude'],
    ['gemini:2.5', 'gemini'],
    ['智谱 GLM-4.5', 'zhipu'],
    ['智谱GLM-4.5', 'zhipu'],
    ['小米 MiMo', 'mimo'],
    ['小米MiMo-V2', 'mimo'],
    ['通义千问-Plus', 'qwen'],
    ['腾讯混元', 'hunyuan'],
    ['可灵-2.1', 'kling'],
    ['豆包 Seedance-1.0', 'seedance'],
    ['openai/sora-2', 'sora'],
    ['alibaba/wan2.2-t2v', 'wan'],
    ['wanx2.1-t2i-turbo', 'wan'],
    ['通义万相-2.1', 'wan'],
    ['bytedance/seedance-1-0-pro', 'seedance'],
    ['doubao-seedance-1-5-pro-251215', 'seedance'],
    ['doubao_seedream_4_0', 'seedream'],
    ['xiaomi/mimo-v2.5-pro', 'mimo'],
    ['xiaomi-mimo-v2-flash', 'mimo'],
    ['MiniMax-Hailuo-02', 'hailuo'],
    ['minimax/hailuo-2.3', 'hailuo'],
  ])('recognizes %s as %s independently of routing', (model, expected) => {
    expect(resolveModelBrand(model)).toBe(expected)
  })

  it.each([
    ['openrouter/openai/gpt-4o', 'openai'],
    ['gpt-5.3-codex-spark', 'openai'],
    ['gpt-oss:120b', 'openai'],
    ['o3-mini', 'openai'],
    ['tts-1-hd', 'openai'],
    ['text-embedding-3-small', 'openai'],
    ['o4-mini:free', 'openai'],
    ['@cf/meta/llama-3.1-8b-instruct', 'meta'],
    ['codellama-70b-instruct', 'meta'],
    ['ollama/deepseek-r1-distill-qwen-32b', 'deepseek'],
    ['openai/qwen3.5:397b', 'qwen'],
    ['k3.1-pro-highspeed', 'kimi'],
    ['x-ai/grok-4', 'grok'],
    ['THUDM/chatglm3-6b', 'zhipu'],
    ['MiniMax-M2.5', 'minimax'],
    ['doubao-pro-32k', 'doubao'],
    ['yi-spark', 'yi'],
    ['open-mixtral-8x7b', 'mistral'],
    ['amazon/nova-pro-v1', 'amazon'],
    ['01-ai/yi-lightning', 'yi'],
    ['step-2-16k', 'stepfun'],
    ['phi-4-reasoning', 'microsoft'],
    ['command-a-03-2025', 'cohere'],
    ['c4ai-aya-23-35b', 'cohere'],
    ['black-forest-labs/FLUX.1-pro', 'flux'],
    ['360gpt-pro', 'ai360'],
  ])('preserves the family of %s', (model, expected) => {
    expect(resolveModelBrand(model)).toBe(expected)
  })

  it.each([
    '', '   ', 'openrouter/', 'openrouter/auto', 'openai/custom', 'openai-compatible',
    'anthropic/private', 'models/gemini/unknown', '@cf/custom/private', 'cloudflare',
    'ollama/custom', 'coze', 'dify', 'custom-gemini', 'notclaude', 'gptless',
    'waning', 'soraka', 'imagination', 'mimosa', 'muse-spark-1.3-contributor',
    'Magi', 'Muse', '360p-video', 'o123', 'k30', 'command-code', 'tts-custom',
  ])('does not invent a product identity for "%s"', (model) => {
    expect(resolveModelBrand(model)).toBeNull()
  })
})
