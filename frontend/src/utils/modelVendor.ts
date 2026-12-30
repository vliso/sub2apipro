// Shared catalog classification. The channel fallback is never used to choose product artwork.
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
  | 'mimo'
  | 'jina'
  | 'other'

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

const localizedFamilies: Record<string, string> = {
  '智谱清言': 'glm', '智谱': 'glm', '阿里通义千问': 'qwen', '通义千问': 'qwen', '千问': 'qwen',
  '阿里通义万相': 'wan', '通义万相': 'wan', '万相': 'wan', '腾讯混元': 'hunyuan', '混元': 'hunyuan',
  '字节豆包': 'doubao', '豆包': 'doubao', '快手可灵': 'kling', '可灵': 'kling',
  '讯飞星火': 'spark', '百度文心一言': 'wenxin', '文心一言': 'wenxin', '百度文心': 'wenxin',
  '深度求索': 'deepseek', '月之暗面': 'kimi', '海螺': 'hailuo', '阶跃星辰': 'stepfun', '百川': 'baichuan',
}
const localizedPrefix = new RegExp('^(?:' + Object.keys(localizedFamilies).join('|') + ')(?=$|[-.:@0-9])')

// Strip transport wrappers before classifying either the catalog or the displayed product.
export function normalizeModelName(model: string): string {
  const name = model.slice(model.lastIndexOf('/') + 1).trim().toLowerCase()
    .replace(/^(?:(?:openrouter|ollama|cloudflare|openai|anthropic|google|gemini):(?=[a-z\u4e00-\u9fff]))+/, '')
    .replace(/^(?:(?:us|eu|apac|global)\.)?anthropic\./, '')
    .replace(/[_\s]+/g, '-')
    .replace(/^小米-?(?=mimo)|^智谱-?(?=glm)|^(?:字节)?豆包-?(?=seedance|seedream)/, '')
    .replace(localizedPrefix, prefix => localizedFamilies[prefix])
    .replace(/^(?:doubao|bytedance)-(?=seedance|seedream)|^minimax-(?=hailuo)|^xiaomi-(?=mimo)/, '')
    .replace(/^open-(?=mi[xs]tral)|^meta-(?=llama)|^google-(?=gemini|gemma|veo|imagen)/, '')

  // This specific alias is defined in backend/internal/pkg/xai/models.go.
  if (name === 'composer-2.5') return 'grok-composer-2.5-fast'
  // The whitelist's Perplexity Sonar models describe their base model first.
  return name.replace(/^llama-3-(?=sonar-)/, '')
}

// Match only an initial model family with a version or separator boundary.
// Product marks and vendor filters share this table. Neither searches arbitrary
// substrings, so suffixes such as -distill-qwen or -spark can't change identity.
type KnownVendor = Exclude<ModelVendorId, 'other'>
const families: Array<[KnownVendor, string]> = [
  ['openai', 'gpt|chatgpt|sora|dall-e|codex|whisper|tts-1|text-embedding|text-moderation|omni-moderation|babbage|davinci|o[134](?![0-9])'],
  ['anthropic', 'claude'],
  ['google', 'gemini|gemma|learnlm|imagen|veo|nano-banana|nanobanana'],
  ['deepseek', 'deepseek'],
  ['xai', 'grok'],
  ['qwen', 'qwen|qwq|qvq|tongyi|wanx?'],
  ['kimi', 'kimi|moonshot|k[23](?![0-9])'],
  ['zhipu', 'glm|chatglm|cogview|cogvideox?|codegeex|autoglm'],
  ['minimax', 'minimax|abab|hailuo'],
  ['meta', 'llama|codellama'],
  ['mistral', 'mistral|mixtral|codestral|pixtral|voxtral|ministral|magistral|devstral'],
  ['doubao', 'doubao|seedance|seedream|seed-?[0-9]+'],
  ['hunyuan', 'hunyuan'],
  ['wenxin', 'ernie|wenxin'],
  ['spark', 'spark'],
  ['cohere', 'command(?!-code)|c4ai-aya|rerank-(?:english|multilingual|v[0-9])'],
  ['perplexity', 'perplexity|pplx|sonar'],
  ['yi', 'yi'],
  ['stepfun', 'stepfun|step-?[0-9]+'],
  ['baichuan', 'baichuan'],
  ['midjourney', 'midjourney|mj-[a-z]+'],
  ['flux', 'flux'],
  ['stability', 'stable-diffusion|sdxl|sd3|sd-[a-z0-9]+'],
  ['kling', 'kling'],
  ['suno', 'suno'],
  ['runway', 'runway|gen-[34]'],
  ['luma', 'luma|ray-2'],
  ['ideogram', 'ideogram'],
  ['amazon', 'nova-[a-z]+|titan-[a-z]+'],
  ['nvidia', 'nemotron'],
  ['microsoft', 'phi-?[0-9]+'],
  ['mimo', 'mimo'],
  ['jina', 'jina'],
]
const familyMatchers = families.map(([vendor, pattern]) => ({
  vendor,
  pattern: new RegExp('^(?:' + pattern + ')(?=$|[-.:@0-9])'),
}))

/** Only use a normalized model ID here. A channel cannot identify a product. */
export function matchModelVendor(name: string): KnownVendor | null {
  return familyMatchers.find(rule => rule.pattern.test(name))?.vendor ?? null
}

export function detectVendor(modelName: string, platform: string): ModelVendorId {
  const vendor = matchModelVendor(normalizeModelName(modelName))
  if (vendor) return vendor

  // Only the catalog can fall back to an organization namespace or a channel.
  const raw = modelName.trim().toLowerCase()
  const slashIdx = raw.lastIndexOf('/')
  const prefixOrg = slashIdx > 0 ? raw.slice(raw.lastIndexOf('/', slashIdx - 1) + 1, slashIdx) : ''
  return platformVendors.get(prefixOrg) ?? platformVendors.get(platform.trim().toLowerCase()) ?? 'other'
}
