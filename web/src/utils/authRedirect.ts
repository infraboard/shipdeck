import type { RouteLocationNormalizedLoaded } from 'vue-router'

const IGNORE_REDIRECT_PATHS = new Set([
  '/',
  '/product',
  '/login',
  '/session-expired',
  '/service-unavailable',
])

const IGNORE_REDIRECT_NAMES = new Set([
  'Frontend',
  'ProductPage',
  'LoginPage',
  'SessionExpiredPage',
  'ServiceUnavailablePage',
  'NotFoundPage',
])

/**
 * 判断是否可作为登录后回跳地址
 */
export function isSafeRedirectPath(path: unknown): path is string {
  if (!path || typeof path !== 'string') return false
  const value = path.trim()
  if (!value.startsWith('/') || value.startsWith('//')) return false
  const pathname = (value.split('?')[0] ?? value).split('#')[0] || '/'
  if (IGNORE_REDIRECT_PATHS.has(pathname)) return false
  if (pathname.startsWith('/login')) return false
  if (pathname.startsWith('/session-expired')) return false
  if (pathname.startsWith('/service-unavailable')) return false
  return true
}

type RedirectRouteLike = Pick<RouteLocationNormalizedLoaded, 'fullPath' | 'name'> | null | undefined

/**
 * 从当前路由提取可用于登录后回跳的路径
 */
export function getRedirectFromRoute(route: RedirectRouteLike): string {
  if (!route) return ''
  const name = typeof route.name === 'string' ? route.name : ''
  if (name && IGNORE_REDIRECT_NAMES.has(name)) return ''
  const fullPath = route.fullPath || ''
  return isSafeRedirectPath(fullPath) ? fullPath : ''
}
