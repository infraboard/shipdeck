import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

/**
 * 详情页 Tab URL 锚定：activeTab ↔ route.query.tab 双向同步。
 * 刷新 / 分享链接可恢复当前标签；浏览器前进后退也会同步。
 *
 * @param {string[]} tabs 合法 tab key 列表（须含 defaultTab）
 * @param {{ defaultTab?: string, queryKey?: string, legacyTabMap?: Record<string, string> }} [options]
 * @returns {{ activeTab: import('vue').Ref<string> }}
 *
 * @example
 * const { activeTab } = useTabAnchor(['basic', 'events', 'versions'])
 */
export function useTabAnchor(tabs, options = {}) {
  const route = useRoute()
  const router = useRouter()
  const defaultTab = options.defaultTab || 'basic'
  const queryKey = options.queryKey || 'tab'
  const legacyTabMap = options.legacyTabMap || {}
  const allowed = new Set(tabs?.length ? tabs : [defaultTab])
  if (!allowed.has(defaultTab)) allowed.add(defaultTab)

  const resolveTab = (raw) => {
    let tab = String(raw || defaultTab)
    if (legacyTabMap[tab]) tab = legacyTabMap[tab]
    return allowed.has(tab) ? tab : defaultTab
  }

  const rawQueryTab = route.query[queryKey] ? String(route.query[queryKey]) : ''
  if (rawQueryTab && legacyTabMap[rawQueryTab]) {
    const query = { ...route.query, [queryKey]: legacyTabMap[rawQueryTab] }
    router.replace({ query })
  }

  const activeTab = ref(resolveTab(route.query[queryKey]))

  watch(
    () => route.query[queryKey],
    (tab) => {
      const next = resolveTab(tab)
      if (activeTab.value !== next) activeTab.value = next
    },
  )

  watch(activeTab, (tab) => {
    const desired = tab === defaultTab ? undefined : tab
    const current = route.query[queryKey] ? String(route.query[queryKey]) : undefined
    if (desired === current) return
    const query = { ...route.query }
    if (desired) query[queryKey] = desired
    else delete query[queryKey]
    router.replace({ query })
  })

  return { activeTab }
}
