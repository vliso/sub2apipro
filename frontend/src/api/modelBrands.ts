import { applyModelBrands, validateBrands, type ModelBrand } from '@/utils/modelBrand'
import { buildApiUrl } from './url'

const changeKey = 'vsve:model-brands:changed'
let sequence = 0
let installed = 0
let snapshot: ModelBrand[] = []

// Both admin and public reads can outlive a save or a newer successful read.
// Return the current snapshot to the editor too, so it never restores stale data.
export function beginBrandRead() {
  const request = ++sequence
  return (items: ModelBrand[]) => installSnapshot(items, request)
}

export function installSnapshot(items: ModelBrand[], request = ++sequence) {
  if (request < installed) return snapshot
  if (validateBrands(items)) throw new Error('Invalid brand settings')
  applyModelBrands(items)
  installed = request
  snapshot = items
  return items
}

export function notifyBrandChange() {
  try {
    // Only propagate the invalidation signal, never cache uploads in localStorage.
    localStorage.setItem(changeKey, String(Date.now()))
  } catch {
    // The active page already has the saved snapshot.
  }
}

export async function refreshModelBrands() {
  const accept = beginBrandRead()
  try {
    const response = await fetch(buildApiUrl('/settings/model-brands'), { cache: 'no-cache' })
    if (!response.ok) return
    const result = await response.json()
    if (result.code === 0) accept(result.data.items)
  } catch {
    // A public endpoint outage must not blank existing model icons.
  }
}

export function initModelBrands() {
  void refreshModelBrands()
  window.addEventListener('storage', event => {
    if (event.key === changeKey) void refreshModelBrands()
  })
}
