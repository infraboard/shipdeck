import axios from 'axios'
import { Message } from '@arco-design/web-vue'
import token from '@/stores/token'
import { getRedirectFromRoute, isSafeRedirectPath } from '@/utils/authRedirect'
import { extractExecutionApproval } from '@/utils/executionApproval'
import {
  handleServiceUnavailable,
  installMessageErrorGuard,
  isServiceUnavailableError,
  notifyErrorOnce,
  serviceUnavailableLabel,
  httpStatusOf,
} from '@/utils/httpError'

installMessageErrorGuard()

const client = axios.create({
  timeout: 5000,
})

let redirectingToSessionExpired = false

function extractErrorMessage(error) {
  return (
    error?.response?.data?.message
    || error?.response?.data?.error
    || error?.message
    || ''
  )
}

function isSessionExpiredError(error) {
  const status = error?.response?.status
  const msg = String(extractErrorMessage(error))
  const lower = msg.toLowerCase()

  // 仅 Refresh 过期 / 明确未登录 / 会话冻结 → 整页会话失效
  // Access 过期应由后端 AutoRefresh 滑动续期，不应踢出登录
  if (/refresh\s*token/i.test(msg) && /过期|expired/i.test(msg)) return true
  if (msg.includes('请先登录') || msg.includes('会话已失效')) return true
  if (/access\s*token/i.test(msg) && /过期|expired/i.test(msg)) return false
  if (status === 401) return true
  if (lower.includes('unauthorized')) return true
  return false
}

async function redirectToSessionExpired() {
  if (redirectingToSessionExpired) return

  const { default: router } = await import('@/router')
  const route = router.currentRoute.value
  if (route.name === 'SessionExpiredPage' || route.name === 'LoginPage') return

  redirectingToSessionExpired = true
  token.value = {}

  const existing =
    typeof route.query?.redirect === 'string' ? route.query.redirect : ''
  const redirect = getRedirectFromRoute(route) || (isSafeRedirectPath(existing) ? existing : '')

  try {
    await router.replace({
      name: 'SessionExpiredPage',
      query: redirect ? { redirect } : undefined,
    })
  } finally {
    setTimeout(() => {
      redirectingToSessionExpired = false
    }, 800)
  }
}

async function redirectToServiceUnavailable(error) {
  const { default: router } = await import('@/router')
  handleServiceUnavailable(error, router)
}

client.interceptors.request.use((config) => {
  const accessToken = token.value?.access_token
  if (accessToken) {
    config.headers.Authorization = `Bearer ${accessToken}`
  }
  const method = String(config.method || 'get').toLowerCase()
  if (method !== 'get' && method !== 'head' && typeof window !== 'undefined') {
    const origin = `${window.location.pathname || ''}${window.location.search || ''}`
    if (
      origin.startsWith('/') &&
      !origin.startsWith('//') &&
      !config.headers?.['X-Execution-Origin']
    ) {
      config.headers['X-Execution-Origin'] = origin.slice(0, 512)
    }
  }
  return config
})

client.interceptors.response.use(
  (response) => {
    if (response.status === 202) {
      const pending = extractExecutionApproval(response.data)
      if (pending?.approval_id) {
        const err = new Error(pending.message || '该操作须执行审批')
        err.executionApproval = pending
        err.response = response
        err.config = response.config
        // 从 success 拦截器 reject 不会再进 error 拦截器，须在此提示
        if (!response.config?.skipErrorMessage) {
          Message.warning(pending.message || '该操作须执行审批：请到「执行审批」批准后再重试')
        }
        return Promise.reject(err)
      }
    }
    return response.data
  },
  (error) => {
    if (error?.executionApproval) {
      if (!error?.config?.skipErrorMessage) {
        Message.warning(error.executionApproval.message || '该操作须执行审批：请到「执行审批」批准后再重试')
      }
      return Promise.reject(error)
    }
    if (isSessionExpiredError(error)) {
      redirectToSessionExpired()
      return Promise.reject(error)
    }

    // 502/503/504 或网络中断：清 Toast 洪泛，跳统一异常页
    if (isServiceUnavailableError(error)) {
      if (!error?.config?.skipErrorMessage) {
        void redirectToServiceUnavailable(error)
      }
      return Promise.reject(error)
    }

    let msg = error.message
    if (error?.response?.data?.message) {
      msg = error.response.data.message
    }
    // axios 默认英文太糙，产品化一下
    const status = httpStatusOf(error)
    if (/Request failed with status code \d+/i.test(String(msg)) && status) {
      msg = `${serviceUnavailableLabel(status)}（HTTP ${status}）`
    }

    // 调用方可设 skipErrorMessage：由页面自行做空态/降级，避免双份 Toast
    if (error?.config?.skipErrorMessage) {
      return Promise.reject(error)
    }

    // 403：补一句产品化下一步（不打断原错误文案）
    if (error?.response?.status === 403) {
      void (async () => {
        let tip = msg
        try {
          const { useAuthzStore } = await import('@/stores/authz')
          const store = useAuthzStore()
          if (store.canCreateAccessRequest()) {
            tip = `${msg}（可前往「我的申请」申请角色）`
          } else if (store.loaded && !store.isAdmin) {
            tip = `${msg}（请联系空间负责人或空间管理员在「项目成员」中授权）`
          }
        } catch {
          /* ignore */
        }
        notifyErrorOnce(tip)
      })()
      return Promise.reject(error)
    }

    notifyErrorOnce(msg)
    return Promise.reject(error)
  },
)

export default client
