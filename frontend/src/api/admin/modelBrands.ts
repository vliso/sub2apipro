import { apiClient } from '../client'
import { validateBrands, type ModelBrand } from '@/utils/modelBrand'
import { list } from './channels'
import { beginBrandRead, installSnapshot, notifyBrandChange } from '../modelBrands'

const path = '/admin/settings/model-brands'

export async function loadModelBrands(): Promise<ModelBrand[]> {
  const accept = beginBrandRead()
  const { data } = await apiClient.get<{ items: ModelBrand[] }>(path)
  return accept(data.items)
}

export async function saveModelBrands(items: ModelBrand[]): Promise<ModelBrand[]> {
  const error = validateBrands(items)
  if (error) throw new Error(error)
  const { data } = await apiClient.put<{ items: ModelBrand[] }>(path, { items })
  const saved = installSnapshot(data.items)
  notifyBrandChange()
  return saved
}

// Admin channel pricing is the inventory, not the public plaza or gateway API.
// Don't submit a partial list if a later page fails.
export async function listChannelModelIds(): Promise<string[]> {
  const ids = new Set<string>()
  let loaded = 0
  for (let page = 1; ; page++) {
    const { items, total } = await list(page, 100, { sort_by: 'id', sort_order: 'asc' })
    for (const channel of items) {
      for (const price of channel.model_pricing ?? []) {
        for (const model of price.models ?? []) {
          const id = model.trim()
          if (id && !/[?*]/.test(id)) ids.add(id)
        }
      }
    }
    loaded += items.length
    if (loaded >= total) break
    if (!items.length) throw new Error('Incomplete channel list')
  }
  return [...ids].sort()
}
