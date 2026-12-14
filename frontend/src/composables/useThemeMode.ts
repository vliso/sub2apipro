/**
 * VSVE Three-State Theme & Brand Asset Engine
 * Supports: 'light' (default) | 'dark' | 'system' (auto-follow OS)
 */

import { ref, computed } from 'vue'

export type ThemeMode = 'light' | 'dark' | 'system'

export const THEME_MODE_STORAGE_KEY = 'vsve_theme_mode'
const LEGACY_THEME_STORAGE_KEY = 'theme'

const DEFAULT_LOGO_LIGHT = '/brand/vsve-logo-light.png'
const DEFAULT_LOGO_DARK = '/brand/vsve-logo-dark.png'

// Module-level reactive singletons so TopNavbar, AppHeader, Sidebar, and AuthModal stay synchronized.
const userExplicitMode = ref<ThemeMode | null>(readStoredThemeMode())
const serverDefaultMode = ref<ThemeMode>('light')
const systemPrefersDark = ref<boolean>(getSystemPrefersDark())

let mediaQueryBound = false

export function normalizeThemeMode(raw?: string | null): ThemeMode {
  const val = (raw || '').trim().toLowerCase()
  if (val === 'dark' || val === 'system' || val === 'light') {
    return val
  }
  return 'light'
}

function readStoredThemeMode(): ThemeMode | null {
  if (typeof window === 'undefined') return null
  try {
    const saved = localStorage.getItem(THEME_MODE_STORAGE_KEY)
    if (saved === 'light' || saved === 'dark' || saved === 'system') {
      return saved
    }
    const legacy = localStorage.getItem(LEGACY_THEME_STORAGE_KEY)
    if (legacy === 'light' || legacy === 'dark') {
      return legacy
    }
  } catch {
    // Ignore storage access errors in restricted webviews
  }
  return null
}

function getSystemPrefersDark(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return false
  }
  return window.matchMedia('(prefers-color-scheme: dark)').matches
}

function bindSystemMediaListener(): void {
  if (mediaQueryBound || typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return
  }
  mediaQueryBound = true
  const mq = window.matchMedia('(prefers-color-scheme: dark)')
  systemPrefersDark.value = mq.matches
  const handler = (e: MediaQueryListEvent) => {
    systemPrefersDark.value = e.matches
    syncDomDarkClass()
  }
  if (typeof mq.addEventListener === 'function') {
    mq.addEventListener('change', handler)
  } else if (typeof mq.addListener === 'function') {
    mq.addListener(handler)
  }
}

export function resolveEffectiveTheme(mode: ThemeMode, osDark: boolean): 'light' | 'dark' {
  if (mode === 'system') {
    return osDark ? 'dark' : 'light'
  }
  return mode
}

export function syncDomDarkClass(): 'light' | 'dark' {
  const activeMode = userExplicitMode.value ?? serverDefaultMode.value
  const effective = resolveEffectiveTheme(activeMode, systemPrefersDark.value)
  if (typeof document !== 'undefined') {
    document.documentElement.classList.toggle('dark', effective === 'dark')
    document.documentElement.dataset.themeMode = activeMode
  }
  if (typeof window !== 'undefined') {
    try {
      localStorage.setItem(LEGACY_THEME_STORAGE_KEY, effective)
    } catch {
      // Ignore storage errors
    }
  }
  return effective
}

/**
 * Bootstrap theme synchronously before Vue mounts to eliminate FOUC.
 */
export function bootstrapThemeEngine(injectedDefaultMode?: string | null): void {
  if (injectedDefaultMode) {
    serverDefaultMode.value = normalizeThemeMode(injectedDefaultMode)
  }
  bindSystemMediaListener()
  syncDomDarkClass()
}

export function useThemeMode() {
  bindSystemMediaListener()

  const themeMode = computed<ThemeMode>(() => userExplicitMode.value ?? serverDefaultMode.value)

  const resolvedTheme = computed<'light' | 'dark'>(() =>
    resolveEffectiveTheme(themeMode.value, systemPrefersDark.value)
  )

  const isDark = computed<boolean>(() => resolvedTheme.value === 'dark')

  function setThemeMode(mode: ThemeMode): void {
    const normalized = normalizeThemeMode(mode)
    userExplicitMode.value = normalized
    if (typeof window !== 'undefined') {
      try {
        localStorage.setItem(THEME_MODE_STORAGE_KEY, normalized)
      } catch {
        // Ignore storage errors
      }
    }
    syncDomDarkClass()
  }

  function cycleThemeMode(): ThemeMode {
    const order: ThemeMode[] = ['light', 'dark', 'system']
    const idx = order.indexOf(themeMode.value)
    const next = order[(idx + 1) % order.length]
    setThemeMode(next)
    return next
  }

  function applyServerDefaultThemeMode(mode?: string | null): void {
    serverDefaultMode.value = normalizeThemeMode(mode)
    syncDomDarkClass()
  }

  function resolveBrandLogo(
    logoLight?: string | null,
    logoDark?: string | null,
    legacyLogo?: string | null
  ): string {
    if (isDark.value) {
      return (logoDark || '').trim() || (legacyLogo || '').trim() || DEFAULT_LOGO_DARK
    }
    return (logoLight || '').trim() || (legacyLogo || '').trim() || DEFAULT_LOGO_LIGHT
  }

  return {
    themeMode,
    resolvedTheme,
    isDark,
    setThemeMode,
    cycleThemeMode,
    applyServerDefaultThemeMode,
    resolveBrandLogo
  }
}
