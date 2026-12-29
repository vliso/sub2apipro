/**
 * VSVE URL-Synced Auth Modal Composable
 *
 * Syncs global authentication modal state two-way with route query:
 *   ?auth=login | ?auth=register | ?auth=reset
 *   &redirect=/dashboard (sanitized internal path only)
 */

import { computed, type ComputedRef } from 'vue'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

export type AuthModalMode = 'login' | 'register' | 'reset'

const BLOCKED_REDIRECT_PREFIXES = ['/login', '/register', '/forgot-password']

/**
 * Parses `?auth=...` query value into a valid AuthModalMode or null.
 */
export function normalizeAuthModalMode(raw: unknown): AuthModalMode | null {
  const value = Array.isArray(raw) ? raw[0] : raw
  if (value === 'login' || value === 'register' || value === 'reset') {
    return value
  }
  return null
}

/**
 * Sanitizes an internal post-login redirect path.
 * Rejects external URLs, protocol-relative URLs (`//...`), and auth entry routes
 * to prevent open redirects and history infinite loops.
 */
function hasAsciiControlChar(input: string): boolean {
  for (let i = 0; i < input.length; i++) {
    const code = input.charCodeAt(i)
    if (code <= 0x1f || code === 0x7f) {
      return true
    }
  }
  return false
}

export function sanitizeAuthRedirect(raw: unknown): string | null {
  const value = Array.isArray(raw) ? raw[0] : raw
  if (typeof value !== 'string') {
    return null
  }
  const trimmed = value.trim()
  if (
    !trimmed.startsWith('/') ||
    trimmed.startsWith('//') ||
    trimmed.includes('\\') ||
    hasAsciiControlChar(trimmed)
  ) {
    return null
  }
  try {
    const parsed = new URL(trimmed, 'https://app.invalid')
    if (parsed.origin !== 'https://app.invalid') {
      return null
    }
  } catch {
    return null
  }

  const pathPart = trimmed.split(/[?#]/, 1)[0] || '/'
  if (BLOCKED_REDIRECT_PREFIXES.some((prefix) => pathPart === prefix || pathPart.startsWith(`${prefix}/`))) {
    return null
  }

  // Avoid redirecting back into an `?auth=...` modal URL
  const queryIndex = trimmed.indexOf('?')
  if (queryIndex >= 0) {
    const search = new URLSearchParams(trimmed.slice(queryIndex + 1))
    if (search.has('auth')) {
      search.delete('auth')
      search.delete('redirect')
      const cleaned = search.toString()
      return cleaned ? `${pathPart}?${cleaned}` : pathPart
    }
  }

  return trimmed
}

export interface UseAuthModalReturn {
  mode: ComputedRef<AuthModalMode | null>
  isOpen: ComputedRef<boolean>
  redirectPath: ComputedRef<string>
  openAuthModal: (targetMode?: AuthModalMode, redirect?: string) => Promise<void>
  switchAuthMode: (targetMode: AuthModalMode) => Promise<void>
  closeAuthModal: () => Promise<void>
  completeAuthNavigation: () => Promise<void>
}

export function useAuthModal(): UseAuthModalReturn {
  const route = useRoute()
  const router = useRouter()
  const authStore = useAuthStore()

  const mode = computed<AuthModalMode | null>(() => normalizeAuthModalMode(route.query.auth))

  const isOpen = computed<boolean>(() => mode.value !== null && !authStore.isAuthenticated)

  const redirectPath = computed<string>(() => {
    const sanitized = sanitizeAuthRedirect(route.query.redirect)
    if (sanitized) {
      return sanitized
    }
    return authStore.isAdmin ? '/admin/dashboard' : '/dashboard'
  })

  async function openAuthModal(targetMode: AuthModalMode = 'login', redirect?: string): Promise<void> {
    if (authStore.isAuthenticated) {
      const destination = sanitizeAuthRedirect(redirect) || (authStore.isAdmin ? '/admin/dashboard' : '/dashboard')
      await router.push(destination)
      return
    }

    const nextQuery: LocationQueryRaw = {
      ...route.query,
      auth: targetMode,
    }
    const sanitizedRedirect = sanitizeAuthRedirect(redirect ?? route.query.redirect)
    if (sanitizedRedirect) {
      nextQuery.redirect = sanitizedRedirect
    } else {
      delete nextQuery.redirect
    }

    await router.replace({
      path: route.path,
      query: nextQuery,
      hash: route.hash,
    })
  }

  async function switchAuthMode(targetMode: AuthModalMode): Promise<void> {
    const nextQuery: LocationQueryRaw = {
      ...route.query,
      auth: targetMode,
    }
    await router.replace({
      path: route.path,
      query: nextQuery,
      hash: route.hash,
    })
  }

  async function closeAuthModal(): Promise<void> {
    if (!route.query.auth && !route.query.redirect) {
      return
    }
    const nextQuery: LocationQueryRaw = { ...route.query }
    delete nextQuery.auth
    delete nextQuery.redirect
    await router.replace({
      path: route.path,
      query: nextQuery,
      hash: route.hash,
    })
  }

  async function completeAuthNavigation(): Promise<void> {
    const destination = redirectPath.value
    await router.replace(destination)
  }

  return {
    mode,
    isOpen,
    redirectPath,
    openAuthModal,
    switchAuthMode,
    closeAuthModal,
    completeAuthNavigation,
  }
}
