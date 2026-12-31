import type { PaginatedResponse } from '@/types'

// Freeze the server's effective page size and exact total for both CSV and Excel.
// An offset shift can also repeat a row without changing either value.
export async function* usageExportPages<T extends { id: number }>(
  query: (page: number, pageSize: number) => Promise<PaginatedResponse<T>>,
  requestedSize: number,
  signal: AbortSignal
) {
  const seen = new Set<number>()
  let pageSize = requestedSize
  let total = 0
  let pages = 1
  for (let page = 1; page <= pages; page++) {
    signal.throwIfAborted()
    const response = await query(page, pageSize)
    signal.throwIfAborted()
    if (page === 1) {
      total = response.total
      pageSize = response.page_size ?? requestedSize
      if (!Number.isSafeInteger(total) || total < 0 || !Number.isSafeInteger(pageSize) || pageSize < 1) {
        throw new Error('Invalid usage export pagination')
      }
      pages = Math.ceil(total / pageSize)
    }
    const expectedRows = Math.min(pageSize, total - (page - 1) * pageSize)
    if (
      response.total !== total ||
      response.total_is_lower_bound ||
      (response.page != null && response.page !== page) ||
      (response.page_size != null && response.page_size !== pageSize) ||
      (response.pages != null && response.pages !== pages && !(total === 0 && response.pages === 1)) ||
      response.items.length !== expectedRows
    ) {
      throw new Error('Inconsistent usage export page')
    }
    for (const item of response.items) {
      if (item.id == null) continue
      if (seen.has(item.id)) throw new Error('Duplicate usage export row')
      seen.add(item.id)
    }
    yield response
  }
}
