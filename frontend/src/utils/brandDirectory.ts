import type { BrandIconId } from '@/components/icons/brandIcons'

export interface ModelBrand {
  id: string
  kind: 'vendor' | 'product'
  name: string
  vendor: string
  light_png: string
  dark_png: string
  aliases: string[]
  prefixes: string[]
}

// The second column identifies the parent company for products. Provider-only
// marks remain available to platform selectors, never inferred from a group name.
const directory: Record<BrandIconId, [string, string?]> = {
  ai360: ['360 AI'], alibaba: ['Alibaba'], amazon: ['Amazon'], anthropic: ['Anthropic'],
  antigravity: ['Antigravity', 'Google'], baichuan: ['Baichuan'], baidu: ['Baidu'],
  bytedance: ['ByteDance'], claude: ['Claude', 'Anthropic'], cline: ['Cline'],
  cloudflare: ['Cloudflare'], cohere: ['Cohere'], command_code: ['Command Code'],
  coze: ['Coze', 'ByteDance'], deepseek: ['DeepSeek'], dify: ['Dify'],
  doubao: ['Doubao', 'ByteDance'], flux: ['FLUX', 'Black Forest Labs'],
  gemini: ['Gemini', 'Google'], gemma: ['Gemma', 'Google'], google: ['Google'],
  grok: ['Grok', 'xAI'], hailuo: ['Hailuo', 'MiniMax'], hunyuan: ['Hunyuan', 'Tencent'],
  ideogram: ['Ideogram'], imagen: ['Imagen', 'Google'], jina: ['Jina AI'],
  kimi: ['Kimi', 'Moonshot'], kling: ['Kling', 'Kuaishou'], luma: ['Luma'],
  meta: ['Meta'], microsoft: ['Microsoft'], midjourney: ['Midjourney'],
  mimo: ['MiMo', 'Xiaomi'], minimax: ['MiniMax'], mistral: ['Mistral'],
  moonshot: ['Moonshot'], nvidia: ['NVIDIA'], ollama: ['Ollama'], openai: ['OpenAI'],
  opencode_go: ['OpenCode Go', 'OpenCode'], openrouter: ['OpenRouter'],
  perplexity: ['Perplexity'], qwen: ['Qwen', 'Alibaba'], runway: ['Runway'],
  seedance: ['Seedance', 'ByteDance'], seedream: ['Seedream', 'ByteDance'],
  sora: ['Sora', 'OpenAI'], spark: ['Spark', 'iFlytek'], stability: ['Stability AI'],
  stepfun: ['StepFun'], suno: ['Suno'], tencent: ['Tencent'], veo: ['Veo', 'Google'],
  wan: ['Wan', 'Alibaba'], wenxin: ['ERNIE', 'Baidu'], xai: ['xAI'],
  yi: ['Yi', '01.AI'], zhipu: ['Zhipu'],
}

export const builtinBrands: ModelBrand[] = Object.entries(directory).map(([id, [name, vendor]]) => ({
  id, kind: vendor ? 'product' : 'vendor', name, vendor: vendor ?? '',
  light_png: '', dark_png: '', aliases: [], prefixes: [],
}))

export function mergeBrands(items: ModelBrand[]): ModelBrand[] {
  const all = new Map(builtinBrands.map(item => [item.id, item]))
  for (const item of items) all.set(item.id, item)
  return [...all.values()]
}

export function validateBrands(items: ModelBrand[]): 'duplicate' | 'invalid' | 'limit' | null {
  if (!Array.isArray(items)) return 'invalid'
  if (items.length > 100 || new Blob([JSON.stringify({ items })]).size > 2 * 1024 * 1024) return 'limit'
  const ids = new Set<string>()
  const seen = { aliases: new Set<string>(), prefixes: new Set<string>() }
  for (const item of items) {
    if (!item || typeof item.id !== 'string' || !['vendor', 'product'].includes(item.kind)) return 'invalid'
    if (ids.has(item.id)) return 'duplicate'
    ids.add(item.id)
    if (!Object.prototype.hasOwnProperty.call(directory, item.id) &&
        (!/^custom-[a-z0-9_-]{1,57}$/.test(item.id) || !item.light_png)) return 'invalid'
    if (typeof item.name !== 'string' || !item.name.trim() || [...item.name].length > 64 ||
        typeof item.vendor !== 'string' || [...item.vendor].length > 64 ||
        (item.kind === 'product' && !item.vendor.trim())) return 'invalid'
    for (const src of [item.light_png, item.dark_png]) {
      if (typeof src !== 'string' || (src && !/^data:image\/png;base64,[a-zA-Z0-9+/]+={0,2}$/.test(src))) return 'invalid'
      if (src.length > 22 + Math.ceil(131072 / 3) * 4) return 'limit'
    }
    for (const key of ['aliases', 'prefixes'] as const) {
      if (!Array.isArray(item[key])) return 'invalid'
      if (item[key].length > 64) return 'limit'
      for (const value of item[key]) {
        if (typeof value !== 'string' || /\p{Cc}/u.test(value)) return 'invalid'
        const rule = value.trim().toLowerCase()
        if (!rule || [...rule].length > 128 || /[\s*?\p{Cc}]/u.test(rule)) return 'invalid'
        if (seen[key].has(rule)) return 'duplicate'
        seen[key].add(rule)
      }
    }
  }
  return null
}
