import { apiClient } from './client'

export type SiteChangeTypeFilter = 'all' | 'added' | 'removed' | 'price_changed'
export type SiteChangeDirection = 'up' | 'down' | 'mixed' | 'none'

export interface SiteChangePricingTier {
  label: string
  min_tokens?: number
  max_tokens?: number | null
  input?: number | null
  output?: number | null
  cache_read?: number | null
  cache_write?: number | null
  per_request?: number | null
}

export interface SiteChangePricingSnapshot {
  billing_mode: 'token' | 'per_request' | 'image' | string
  rate_multiplier: number
  independent_rate?: boolean
  input?: number | null
  output?: number | null
  cache_read?: number | null
  cache_write?: number | null
  per_request?: number | null
  tiers?: SiteChangePricingTier[]
}

export interface SiteModelChange {
  id: number
  batch_id: string
  occurred_at: string
  group_id: number
  group_name: string
  group_platform: string
  is_exclusive: boolean
  model_name: string
  change_type: 'added' | 'removed' | 'price_changed'
  direction: SiteChangeDirection
  billing_mode: string
  old_pricing?: SiteChangePricingSnapshot | null
  new_pricing?: SiteChangePricingSnapshot | null
}

export interface SiteChangeCounts {
  all: number
  added: number
  removed: number
  price_changed: number
}

export interface SiteChangeListResponse {
  updated_at: string | null
  counts: SiteChangeCounts
  items: SiteModelChange[]
  total: number
  page: number
  page_size: number
}

export interface GetSiteChangesParams {
  type?: SiteChangeTypeFilter
  q?: string
  page?: number
  page_size?: number
  refresh?: boolean
}

export async function getSiteChanges(
  params: GetSiteChangesParams = {},
  options?: { signal?: AbortSignal }
): Promise<SiteChangeListResponse> {
  const query: Record<string, string | number> = {}
  if (params.type && params.type !== 'all') query.type = params.type
  if (params.q && params.q.trim()) query.q = params.q.trim()
  if (params.page && params.page > 1) query.page = params.page
  if (params.page_size) query.page_size = params.page_size
  if (params.refresh) query.refresh = 1

  const { data } = await apiClient.get<SiteChangeListResponse>('/site-changes', {
    params: query,
    signal: options?.signal,
  })
  return data
}

export type ClearSiteChangesRequest = {
  reset_baseline?: boolean
  group_id?: number
} & (
  | { mode: 'before'; before_days: number; change_type?: SiteChangeTypeFilter }
  | { mode: 'all'; change_type: Exclude<SiteChangeTypeFilter, 'all'> }
  | { mode: 'all'; confirm_all: true }
)

export interface ClearSiteChangesResponse {
  deleted_count: number
  baseline_reset: boolean
}

export async function clearSiteChanges(
  payload: ClearSiteChangesRequest,
): Promise<ClearSiteChangesResponse> {
  const { data } = await apiClient.delete<ClearSiteChangesResponse>('/admin/site-changes', {
    data: payload,
  })
  return data
}

export async function deleteSiteChange(id: number): Promise<{ deleted: boolean; id: number }> {
  const { data } = await apiClient.delete<{ deleted: boolean; id: number }>(`/admin/site-changes/${id}`)
  return data
}
