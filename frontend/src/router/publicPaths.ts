/**
 * Public (requiresAuth: false) route prefixes shared between router guards and API client 401 handling.
 * Keep in sync with `requiresAuth: false` routes in `frontend/src/router/index.ts`.
 */
export const PUBLIC_ROUTE_PREFIXES = [
  '/',
  '/home',
  '/setup',
  '/login',
  '/register',
  '/email-verify',
  '/auth',
  '/forgot-password',
  '/reset-password',
  '/key-usage',
  '/legal',
  '/pricing',
  '/model-plaza',
  '/quickstart',
  '/agent-setup',
  '/docs',
  '/status',
  '/payment/result',
  '/payment/stripe',
  '/payment/airwallex',
  '/payment/stripe-popup',
  '/error',
  '/loading',
] as const

export function isPublicRoutePath(pathname: string): boolean {
  return PUBLIC_ROUTE_PREFIXES.some(
    (prefix) => pathname === prefix || (prefix !== '/' && pathname.startsWith(`${prefix}/`))
  )
}
