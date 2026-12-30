import { shallowRef } from 'vue'
import { builtinBrands, type ModelBrand } from './brandDirectory'
import type { BrandIconId } from '@/components/icons/brandIcons'
import { matchModelVendor, normalizeModelName } from './modelVendor'

export { builtinBrands, mergeBrands, validateBrands, type ModelBrand } from './brandDirectory'

// The displayed product can differ from the catalog vendor (e.g. Google → Gemini / Veo).
const productAliases = new Map<string, BrandIconId>([
  ['gemini', 'gemini'], ['nano-banana', 'gemini'], ['nanobanana', 'gemini'],
  ['gemma', 'gemma'], ['veo', 'veo'], ['imagen', 'imagen'],
  ['claude', 'claude'], ['sora', 'sora'], ['grok', 'grok'],
  ['wan', 'wan'], ['wanx', 'wan'],
  ['seedance', 'seedance'], ['seedream', 'seedream'],
  ['mimo', 'mimo'], ['hailuo', 'hailuo'],
  ['360gpt', 'ai360'], ['ai360', 'ai360'],
])
const productFamily = new RegExp('^(?:' + [...productAliases.keys()].join('|') + ')(?=$|[-.:@0-9])')

/** Resolve a model ID only. A proxy or protocol is never evidence of product identity. */
function builtinId(model: string): BrandIconId | null {
  const name = normalizeModelName(model)

  const product = name.match(productFamily)?.[0]
  if (product) return productAliases.get(product) ?? null

  return matchModelVendor(name)
}

const defaults = new Map(builtinBrands.map(item => [item.id, item]))

export function builtinBrand(id: string) {
  return defaults.get(id)
}

type PrefixMatch = { item: ModelBrand, order: number }

function compileBrands(items: ModelBrand[]) {
  const overrides = new Map(items.map(item => [item.id, item]))
  const exact = new Map<string, ModelBrand>()
  const prefixes = new Map<number, Map<string, PrefixMatch>>()
  for (const [order, item] of items.entries()) {
    for (const alias of item.aliases) exact.set(alias.trim().toLowerCase(), item)
    for (const raw of item.prefixes) {
      const prefix = raw.trim().toLowerCase()
      if (!prefix) continue
      let bucket = prefixes.get(prefix.length)
      if (!bucket) {
        bucket = new Map()
        prefixes.set(prefix.length, bucket)
      }
      if (!bucket.has(prefix)) bucket.set(prefix, { item, order })
    }
  }
  const byLength = [...prefixes].sort(([a], [b]) => b - a)
  return {
    overrides,
    match(model: string): ModelBrand | null {
      if (!model) return null
      const full = model.trim().toLowerCase()
      const short = full.slice(full.lastIndexOf('/') + 1)
      const hit = exact.get(full) ?? exact.get(short)
      if (hit) return hit
      // Equal-length full ID and short name matches use configuration order.
      for (const [length, bucket] of byLength) {
        if (length > full.length) continue
        const a = bucket.get(full.slice(0, length))
        const b = full !== short && length <= short.length ? bucket.get(short.slice(0, length)) : undefined
        if (a && (!b || a.order <= b.order)) return a.item
        if (b) return b.item
      }
      const id = builtinId(model)
      return id ? overrides.get(id) ?? defaults.get(id) ?? null : null
    },
  }
}

const active = shallowRef(compileBrands([]))

// A successful save replaces the whole snapshot. Draft edits use matchBrand's
// second argument and never change the icons in the rest of the application.
export function applyModelBrands(items: ModelBrand[]) {
  active.value = compileBrands(items)
}

export function brandOverride(id: string) {
  return active.value.overrides.get(id)
}

export function createBrandMatcher(items: ModelBrand[]) {
  return compileBrands(items).match
}

export function matchBrand(model: string, items?: ModelBrand[]) {
  return (items ? compileBrands(items) : active.value).match(model)
}

export function resolveModelBrand(model: string): string | null {
  return matchBrand(model)?.id ?? null
}

export function customVendorMark(name: string) {
  for (const entry of active.value.overrides.values()) {
    if (entry.kind === 'vendor' && entry.name.toLowerCase() === name.toLowerCase()) return entry.id
  }
  return null
}
