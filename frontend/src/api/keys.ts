/**
 * API Keys management endpoints
 * Handles CRUD operations for user API keys
 */

import { apiClient } from './client'
import type { ApiKey, CreateApiKeyRequest, UpdateApiKeyRequest, PaginatedResponse } from '@/types'

/**
 * List all API keys for current user
 * @param page - Page number (default: 1)
 * @param pageSize - Items per page (default: 10)
 * @param filters - Optional filter parameters
 * @param options - Optional request options
 * @returns Paginated list of API keys
 */
export async function list(
  page: number = 1,
  pageSize: number = 10,
  filters?: {
    search?: string
    status?: string
    group_id?: number | string
    sort_by?: string
    sort_order?: 'asc' | 'desc'
  },
  options?: {
    signal?: AbortSignal
  }
): Promise<PaginatedResponse<ApiKey>> {
  const { data } = await apiClient.get<PaginatedResponse<ApiKey>>('/keys', {
    params: { page, page_size: pageSize, ...filters },
    signal: options?.signal
  })
  return data
}

/**
 * Get API key by ID
 * @param id - API key ID
 * @returns API key details
 */
export async function getById(id: number): Promise<ApiKey> {
  const { data } = await apiClient.get<ApiKey>(`/keys/${id}`)
  return data
}

/**
 * Create new API key using a typed named payload object.
 */
export async function createWithPayload(input: CreateApiKeyRequest): Promise<ApiKey> {
  const payload: CreateApiKeyRequest = { name: input.name }
  if (input.notes?.trim()) {
    payload.notes = input.notes.trim()
  }
  if (input.group_id !== undefined) {
    payload.group_id = input.group_id
  }
  if (input.custom_key) {
    payload.custom_key = input.custom_key
  }
  if (input.ip_whitelist && input.ip_whitelist.length > 0) {
    payload.ip_whitelist = input.ip_whitelist
  }
  if (input.ip_blacklist && input.ip_blacklist.length > 0) {
    payload.ip_blacklist = input.ip_blacklist
  }
  if (input.quota !== undefined && input.quota > 0) {
    payload.quota = input.quota
  }
  if (input.expires_at) {
    payload.expires_at = input.expires_at
  } else if (input.expires_in_days !== undefined && input.expires_in_days > 0) {
    payload.expires_in_days = input.expires_in_days
  }
  if (input.rate_limit_5h !== undefined && input.rate_limit_5h > 0) {
    payload.rate_limit_5h = input.rate_limit_5h
  }
  if (input.rate_limit_1d !== undefined && input.rate_limit_1d > 0) {
    payload.rate_limit_1d = input.rate_limit_1d
  }
  if (input.rate_limit_7d !== undefined && input.rate_limit_7d > 0) {
    payload.rate_limit_7d = input.rate_limit_7d
  }

  const { data } = await apiClient.post<ApiKey>('/keys', payload)
  return data
}

/**
 * Create new API key (legacy positional signature; prefer `createWithPayload`)
 */
export async function create(
  name: string,
  groupId?: number | null,
  customKey?: string,
  ipWhitelist?: string[],
  ipBlacklist?: string[],
  quota?: number,
  expiresInDays?: number,
  rateLimitData?: { rate_limit_5h?: number; rate_limit_1d?: number; rate_limit_7d?: number },
  extra?: { notes?: string; expires_at?: string }
): Promise<ApiKey> {
  return createWithPayload({
    name,
    notes: extra?.notes,
    group_id: groupId,
    custom_key: customKey,
    ip_whitelist: ipWhitelist,
    ip_blacklist: ipBlacklist,
    quota,
    expires_in_days: expiresInDays,
    expires_at: extra?.expires_at,
    rate_limit_5h: rateLimitData?.rate_limit_5h,
    rate_limit_1d: rateLimitData?.rate_limit_1d,
    rate_limit_7d: rateLimitData?.rate_limit_7d
  })
}

/**
 * Update API key
 * @param id - API key ID
 * @param updates - Fields to update
 * @returns Updated API key
 */
export async function update(id: number, updates: UpdateApiKeyRequest): Promise<ApiKey> {
  const { data } = await apiClient.put<ApiKey>(`/keys/${id}`, updates)
  return data
}

export interface BulkUpdateApiKeysResult {
  succeededIds: number[]
  failures: Array<{ id: number; error: unknown }>
}

/** Reuse per-key validation and permissions, with at most five requests in flight. */
export async function bulkUpdate(
  ids: number[],
  updates: UpdateApiKeyRequest
): Promise<BulkUpdateApiKeysResult> {
  const uniqueIds = [...new Set(ids)]
  const result: BulkUpdateApiKeysResult = { succeededIds: [], failures: [] }
  for (let offset = 0; offset < uniqueIds.length; offset += 5) {
    const batch = uniqueIds.slice(offset, offset + 5)
    const responses = await Promise.allSettled(batch.map((id) => update(id, updates)))
    responses.forEach((response, index) => {
      if (response.status === 'fulfilled') {
        result.succeededIds.push(batch[index])
      } else {
        result.failures.push({ id: batch[index], error: response.reason })
      }
    })
  }
  return result
}

/**
 * Delete API key
 * @param id - API key ID
 * @returns Success confirmation
 */
export async function deleteKey(id: number): Promise<{ message: string }> {
  const { data } = await apiClient.delete<{ message: string }>(`/keys/${id}`)
  return data
}

/**
 * Toggle API key status (active/inactive)
 * @param id - API key ID
 * @param status - New status
 * @returns Updated API key
 */
export async function toggleStatus(id: number, status: 'active' | 'inactive'): Promise<ApiKey> {
  return update(id, { status })
}

export const keysAPI = {
  list,
  getById,
  create,
  createWithPayload,
  update,
  bulkUpdate,
  delete: deleteKey,
  toggleStatus
}

export default keysAPI
