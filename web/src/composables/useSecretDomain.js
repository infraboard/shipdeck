import { computed } from 'vue'
import { useRoute } from 'vue-router'

/** @typedef {'delivery' | 'ops'} SecretDomain */

/**
 * 从路由 meta 解析产品域；缺省 delivery（研发交付入口）。
 * @param {{ meta?: Record<string, unknown> } | null | undefined} route
 * @returns {SecretDomain}
 */
export function resolveSecretDomain(route) {
  return route?.meta?.secretDomain === 'ops' ? 'ops' : 'delivery'
}

/**
 * 按产品域返回 Secret 相关路由名（研发交付 vs 运维部署）。
 * @param {SecretDomain} domain
 */
export function secretRouteNames(domain) {
  if (domain === 'ops') {
    return {
      list: 'OpsSecretList',
      create: 'OpsSecretCreate',
      edit: 'OpsSecretEdit',
      detail: 'OpsSecretDetail',
      rotation: 'OpsSecretRotationEdit',
      access: 'OpsSecretAccessEdit',
      share: 'OpsSecretShareEdit',
      lifecycle: 'OpsSecretLifecycleEdit',
      inbox: 'OpsSecretNotifyInbox',
      version: 'OpsSecretVersionDetail',
    }
  }
  return {
    list: 'SecretList',
    create: 'SecretCreate',
    edit: 'SecretEdit',
    detail: 'SecretDetail',
    rotation: 'SecretRotationEdit',
    access: 'SecretAccessEdit',
    share: 'SecretShareEdit',
    lifecycle: 'SecretLifecycleEdit',
    inbox: 'SecretNotifyInbox',
    version: 'SecretVersionDetail',
  }
}

/**
 * 当前页 Secret 产品域与路由名。
 */
export function useSecretDomain() {
  const route = useRoute()
  const domain = computed(() => resolveSecretDomain(route))
  const routes = computed(() => secretRouteNames(domain.value))
  const isOps = computed(() => domain.value === 'ops')
  return { domain, routes, isOps }
}
