/**
 * HTTP / 网关层错误：统一分类、Toast 去重、跳转服务不可用页。
 */
import { Message } from '@arco-design/web-vue'
import { getRedirectFromRoute } from '@/utils/authRedirect'

const GATEWAY_STATUSES = new Set([502, 503, 504])
const TOAST_DEDUP_MS = 4000

let redirectingToUnavailable = false
let lastToastKey = ''
let lastToastAt = 0
let suppressToastsUntil = 0
let messageGuardInstalled = false

export function httpStatusOf(error) {
  const status = Number(error?.response?.status || 0)
  return Number.isFinite(status) ? status : 0
}

/** 没有在线 Agent 是任务排队，不是服务进程挂了。 */
export function isAgentOfflineError(error) {
  const data = error?.response?.data
  const msg = [data?.message, data?.reason, error?.message].filter(Boolean).join(' ')
  return /没有在线的\s*Agent|没有启用的\s*Agent|no live session|no enabled agent|no_agent/i.test(msg)
}

/**
 * 只有网关明确返回 502/503/504，或连接被拒绝，才算服务不可用。
 * 请求超时说明这一次没在时限内返回，进程还在，不能当成 502。
 */
export function isServiceUnavailableError(error) {
  if (isAgentOfflineError(error)) return false
  const status = httpStatusOf(error)
  if (GATEWAY_STATUSES.has(status)) return true
  if (error?.response) return false
  const code = String(error?.code || '')
  const msg = String(error?.message || '')
  if (code === 'ECONNABORTED' || /timeout/i.test(msg)) return false
  if (code === 'ERR_NETWORK' || /network error/i.test(msg)) return true
  if (/Request failed with status code 50[234]/i.test(msg)) return true
  return false
}

export function serviceUnavailableLabel(status) {
  const code = Number(status) || 0
  if (code === 502) return '网关错误'
  if (code === 503) return '服务暂时不可用'
  if (code === 504) return '网关超时'
  if (code === 0) return '无法连接服务'
  return '服务异常'
}

function isGatewayToastText(text) {
  const s = String(text || '')
  if (/Request failed with status code 50[234]/i.test(s)) return true
  if (/HTTP\s*50[234]/.test(s)) return true
  if (/网关错误|网关超时|服务暂时不可用|无法连接服务/.test(s)) return true
  if (/Network Error/i.test(s)) return true
  return false
}

export function suppressErrorToasts(ms = 6000) {
  suppressToastsUntil = Math.max(suppressToastsUntil, Date.now() + ms)
}

/**
 * 同类 Toast 去重：短窗口内同文案只弹一次；服务不可用跳转期间全部压制。
 * @returns {boolean} 是否真正弹出
 */
export function notifyErrorOnce(message, options = {}) {
  if (Date.now() < suppressToastsUntil) return false
  const text = String(message || '请求失败').trim() || '请求失败'
  const now = Date.now()
  if (text === lastToastKey && now - lastToastAt < TOAST_DEDUP_MS) {
    return false
  }
  lastToastKey = text
  lastToastAt = now
  Message.error({
    content: text,
    duration: options.duration ?? 4000,
    ...options,
  })
  return true
}

/**
 * 拦截页面 catch 里零散 Message.error，避免 502 洪泛。
 * 幂等，可在 client 加载时调用一次。
 */
export function installMessageErrorGuard() {
  if (messageGuardInstalled) return
  messageGuardInstalled = true
  const raw = Message.error.bind(Message)
  Message.error = (input) => {
    if (Date.now() < suppressToastsUntil) return
    const text = typeof input === 'string' ? input : input?.content
    if (isGatewayToastText(text)) {
      notifyErrorOnce(text)
      return
    }
    return raw(input)
  }
}

/**
 * 处理服务不可用：清掉已刷 Toast，整页跳到统一异常页（幂等）。
 * @returns {boolean} 是否已接管（调用方勿再 Toast）
 */
export function handleServiceUnavailable(error, router) {
  if (!router) return false
  const route = router.currentRoute?.value
  if (route?.name === 'ServiceUnavailablePage') return true
  if (redirectingToUnavailable) return true

  redirectingToUnavailable = true
  suppressErrorToasts(8000)
  try {
    Message.clear?.()
  } catch {
    /* ignore */
  }

  const status = httpStatusOf(error) || 0
  const redirect = getRedirectFromRoute(route)
  router
    .replace({
      name: 'ServiceUnavailablePage',
      query: {
        ...(status ? { status: String(status) } : { status: 'network' }),
        ...(redirect ? { redirect } : {}),
      },
    })
    .catch(() => {})
    .finally(() => {
      setTimeout(() => {
        redirectingToUnavailable = false
      }, 1200)
    })
  return true
}
