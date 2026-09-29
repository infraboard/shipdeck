import type { NavigationGuard } from 'vue-router'
import token from '@/stores/token'
import { getRedirectFromRoute } from '@/utils/authRedirect'

const whiteList = [
  'ProductPage',
  'DocsPage',
  'LoginPage',
  'SessionExpiredPage',
  'ServiceUnavailablePage',
  'NotFoundPage',
]

export const beforeEach: NavigationGuard = async (to) => {
  // 白名单
  for (const name of whiteList) {
    if (name === to.name) {
      return true
    }
  }

  // 检查用户是否已登录
  if (token.value.access_token) {
    return true
  }

  const redirect = getRedirectFromRoute(to)
  return {
    name: 'LoginPage',
    query: redirect ? { redirect } : undefined,
  }
}
