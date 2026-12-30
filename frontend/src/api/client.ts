/**
 * Axios HTTP Client Configuration
 * Base client with interceptors for authentication, token refresh, and error handling
 */

import axios, { AxiosInstance, AxiosError, InternalAxiosRequestConfig, AxiosResponse } from 'axios'
import type { ApiResponse } from '@/types'
import { getLocale } from '@/i18n'
import {
  ADMIN_UI_REQUEST_HEADER,
  USER_UI_REQUEST_HEADER,
  shouldMarkAdminUIRequest,
  shouldMarkUserUIRequest,
} from './adminUIRequest'
import { refreshAuthTokens } from './tokenRefresh'
import { getAPIBaseURL } from './url'
import { resetPlaygroundSession } from '@/composables/usePlaygroundSession'
import { isPublicRoutePath } from '@/router/publicPaths'
export { buildApiUrl, buildGatewayUrl } from './url'

// ==================== Axios Instance Configuration ====================

export const apiClient: AxiosInstance = axios.create({
  baseURL: getAPIBaseURL(),
  withCredentials: true,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// ==================== Request Interceptor ====================

// Cache user's timezone once per page load to avoid instantiating Intl.DateTimeFormat on every GET
const USER_TIMEZONE: string = (() => {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
})()

const getUserTimezone = (): string => USER_TIMEZONE

const safeStorageGet = (key: string): string | null => {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

const safeStorageRemove = (key: string): void => {
  try {
    localStorage.removeItem(key)
  } catch {
    // ignore storage errors in private/restricted contexts
  }
}

const safeSessionSet = (key: string, value: string): void => {
  try {
    sessionStorage.setItem(key, value)
  } catch {
    // ignore storage errors in private/restricted contexts
  }
}

const clearAuthClientStorage = (): void => {
  let uid: number | string | null = null
  const rawUser = safeStorageGet('auth_user')
  if (rawUser) {
    try {
      const parsedId = JSON.parse(rawUser)?.id
      if (parsedId !== undefined && parsedId !== null && String(parsedId).trim() !== '') {
        uid = parsedId
      }
    } catch {
      // ignore malformed user JSON
    }
  }
  resetPlaygroundSession({ clearStorage: true, userId: uid })
  safeStorageRemove('auth_token')
  safeStorageRemove('refresh_token')
  safeStorageRemove('auth_user')
  safeStorageRemove('token_expires_at')
  try {
    window.dispatchEvent(new CustomEvent('auth-session-cleared'))
  } catch {
    // ignore event dispatch errors in restricted environments
  }
}

const expireAuthSession = (options: { markExpired: boolean; allowRedirect: boolean }): void => {
  clearAuthClientStorage()
  if (options.markExpired) {
    safeSessionSet('auth_expired', '1')
  }
  if (options.allowRedirect && !isPublicRoutePath(window.location.pathname)) {
    window.location.href = '/login'
  }
}

apiClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    // Attach token from localStorage
    const token = safeStorageGet('auth_token')
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`
    }

    // Attach locale for backend translations
    if (config.headers) {
      config.headers['Accept-Language'] = getLocale()
    }

    // Attach timezone for all GET requests (backend may use it for default date ranges)
    if (config.method?.toLowerCase() === 'get') {
      const tz = getUserTimezone()
      if (config.params instanceof URLSearchParams) {
        const nextParams = new URLSearchParams(config.params)
        if (!nextParams.has('timezone')) {
          nextParams.set('timezone', tz)
        }
        config.params = nextParams
      } else if (config.params && typeof config.params === 'object') {
        const existing = config.params as Record<string, unknown>
        if (existing.timezone === undefined || existing.timezone === null || existing.timezone === '') {
          config.params = { ...existing, timezone: tz }
        }
      } else {
        config.params = { timezone: tz }
      }
    }

    if (config.headers) {
      const requestURL = String(config.url || '')
      if (shouldMarkAdminUIRequest(requestURL)) {
        config.headers[ADMIN_UI_REQUEST_HEADER] = '1'
      }
      if (shouldMarkUserUIRequest(requestURL)) {
        config.headers[USER_UI_REQUEST_HEADER] = '1'
      }
    }

    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// ==================== Response Interceptor ====================

// Retry-After 只接受整数秒；跨域部署未暴露该头或为 HTTP-date 形式时返回 undefined。
const parseRetryAfterSeconds = (headers: unknown): number | undefined => {
  const raw = (headers as Record<string, unknown> | undefined)?.['retry-after']
  if (typeof raw !== 'string' || !/^\d+$/.test(raw.trim())) return undefined
  return Number(raw.trim())
}

async function parseBlobJson(data: unknown): Promise<Record<string, unknown> | undefined> {
  if (typeof data !== 'object' || data === null) return undefined

  try {
    let raw: string
    const blob = data as Blob & { text?: () => Promise<string> }
    if (typeof blob.text === 'function') {
      raw = await blob.text()
    } else if (typeof FileReader !== 'undefined') {
      raw = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(typeof reader.result === 'string' ? reader.result : '')
        reader.onerror = () => reject(reader.error || new Error('failed to read blob response'))
        reader.readAsText(blob)
      })
    } else {
      return undefined
    }

    const parsed: unknown = JSON.parse(raw)
    if (typeof parsed !== 'object' || parsed === null) return undefined
    return parsed as Record<string, unknown>
  } catch {
    return undefined
  }
}

apiClient.interceptors.response.use(
  (response: AxiosResponse) => {
    // Unwrap standard API response format { code, message, data }
    const apiResponse = response.data as ApiResponse<unknown>
    if (apiResponse && typeof apiResponse === 'object' && 'code' in apiResponse) {
      if (apiResponse.code === 0) {
        // Success - return the data portion
        response.data = apiResponse.data
      } else {
        // API error
        const resp = apiResponse as unknown as Record<string, unknown>
        return Promise.reject({
          status: response.status,
          code: apiResponse.code,
          message: apiResponse.message || 'Unknown error',
          reason: resp.reason,
          metadata: resp.metadata,
        })
      }
    }
    return response
  },
  async (error: AxiosError<ApiResponse<unknown>>) => {
    // Request cancellation: keep the original axios cancellation error so callers can ignore it.
    // Otherwise we'd misclassify it as a generic "network error".
    if (error.code === 'ERR_CANCELED' || axios.isCancel(error)) {
      return Promise.reject(error)
    }

    const originalRequest = error.config as InternalAxiosRequestConfig & { _retry?: boolean }

    // Handle common errors
    if (error.response) {
      const { status } = error.response
      const url = String(error.config?.url || '')
      let data: unknown = error.response.data
      // Axios keeps an error response as a Blob when the request asked for a
      // download. Decode the JSON envelope so callers can still react to
      // semantic errors such as STEP_UP_REQUIRED.
      if (Object.prototype.toString.call(data) === '[object Blob]') {
        data = await parseBlobJson(data) || {}
      }

      // Validate `data` shape to avoid HTML error pages breaking our error handling.
      const apiData = (typeof data === 'object' && data !== null ? data : {}) as Record<string, any>

      // Ops monitoring disabled: treat as feature-flagged 404, and proactively redirect away
      // from ops pages to avoid broken UI states.
      if (status === 404 && apiData.message === 'Ops monitoring is disabled') {
        try {
          localStorage.setItem('ops_monitoring_enabled_cached', 'false')
        } catch {
          // ignore localStorage failures
        }
        try {
          window.dispatchEvent(new CustomEvent('ops-monitoring-disabled'))
        } catch {
          // ignore event failures
        }

        if (window.location.pathname.startsWith('/admin/ops')) {
          window.location.href = '/admin/settings'
        }

        return Promise.reject({
          status,
          code: 'OPS_DISABLED',
          message: apiData.message || error.message,
          url
        })
      }

      if (status === 423 && apiData.code === 'ADMIN_COMPLIANCE_ACK_REQUIRED') {
        try {
          window.dispatchEvent(new CustomEvent('admin-compliance-required', {
            detail: apiData.metadata || {}
          }))
        } catch {
          // ignore event failures
        }

        return Promise.reject({
          status,
          code: apiData.code,
          message: apiData.message || error.message,
          metadata: apiData.metadata,
        })
      }

      // 401: Try to refresh the token if we have a refresh token
      // This handles TOKEN_EXPIRED, INVALID_TOKEN, TOKEN_REVOKED, etc.
      // The upstream account can lose authorization while the admin session is valid.
      const quotaAuthFailure = apiData.reason === 'OPENAI_QUOTA_UPSTREAM_ERROR' ||
        apiData.reason === 'OPENAI_QUOTA_RESET_UPSTREAM_ERROR'
      if (status === 401 && !quotaAuthFailure && originalRequest && !originalRequest._retry) {
        const refreshToken = safeStorageGet('refresh_token')
        const isAuthEndpoint =
          url.includes('/auth/login') ||
          url.includes('/auth/register') ||
          url.includes('/auth/refresh') ||
          url.includes('/auth/oauth/') ||
          url.includes('/auth/geetest-onelogin') ||
          url.includes('/auth/passkey/login')

        // If we have a refresh token and this is not an auth endpoint, try to refresh
        if (refreshToken && !isAuthEndpoint) {
          const refreshSessionUser = safeStorageGet('auth_user')
          originalRequest._retry = true

          try {
            const headers = originalRequest.headers as Record<string, unknown> | undefined
            const authHeader = headers?.Authorization ?? headers?.authorization
            const failedAccessToken =
              typeof authHeader === 'string' && authHeader.startsWith('Bearer ')
                ? authHeader.slice('Bearer '.length)
                : null
            const tokens = await refreshAuthTokens({ failedAccessToken })

            // Retry the original request with the refreshed token
            if (originalRequest.headers) {
              originalRequest.headers.Authorization = `Bearer ${tokens.access_token}`
            }
            return apiClient(originalRequest)
          } catch (refreshError) {
            // A stale request must never destroy a session that was logged out or replaced while
            // its refresh was in flight (for example, when another tab signs in as another user).
            const sessionChanged =
              safeStorageGet('refresh_token') !== refreshToken ||
              safeStorageGet('auth_user') !== refreshSessionUser
            if (sessionChanged) {
              return Promise.reject({
                status: 401,
                code: 'AUTH_SESSION_CHANGED',
                message: 'Authentication session changed while refreshing.'
              })
            }

            if (axios.isAxiosError(refreshError)) {
              const refreshStatus = refreshError.response?.status ?? 0
              if (refreshStatus === 0 || refreshStatus === 429 || refreshStatus >= 500) {
                return Promise.reject({
                  status: refreshStatus,
                  code: 'TOKEN_REFRESH_UNAVAILABLE',
                  message: refreshError.response?.data?.message || refreshError.message
                })
              }
            }

            // Clear tokens, scoped session snapshots, and redirect to login when on a protected page
            expireAuthSession({ markExpired: true, allowRedirect: true })

            return Promise.reject({
              status: 401,
              code: 'TOKEN_REFRESH_FAILED',
              message: 'Session expired. Please log in again.'
            })
          }
        }

        // No refresh token or is auth endpoint - clear auth and redirect
        const hasToken = !!safeStorageGet('auth_token')
        const headers = error.config?.headers as Record<string, unknown> | undefined
        const authHeader = headers?.Authorization ?? headers?.authorization
        const sentAuth =
          typeof authHeader === 'string'
            ? authHeader.trim() !== ''
            : Array.isArray(authHeader)
              ? authHeader.length > 0
              : !!authHeader

        // A failed login or public portal view must not force-navigate away to /login.
        expireAuthSession({
          markExpired: (hasToken || sentAuth) && !isAuthEndpoint,
          allowRedirect: !isAuthEndpoint,
        })
      }

      // Return structured error
      return Promise.reject({
        status,
        code: apiData.code,
        reason: apiData.reason,
        error: apiData.error,
        message: apiData.message || apiData.detail || error.message,
        metadata: apiData.metadata,
        retry_after_seconds: parseRetryAfterSeconds(error.response.headers),
      })
    }

    // Network error
    return Promise.reject({
      status: 0,
      code: error.code || 'ERR_NETWORK',
      message: 'Network error. Please check your connection.'
    })
  }
)

export default apiClient
