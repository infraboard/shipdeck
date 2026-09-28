/**
 * 通用 catalog 加载器：后端 GET /{module}/catalog 为枚举唯一数据源。
 * 用 splice 填充导出数组，保持页面 import 引用稳定。
 */

/** @param {unknown[]} target @param {unknown[]} next */
export function replaceArray(target, next) {
  if (!Array.isArray(target)) return
  target.splice(0, target.length, ...(Array.isArray(next) ? next : []))
}

/**
 * @param {() => Promise<object>} fetcher
 * @param {(data: object) => void} apply
 */
export function createCatalogLoader(fetcher, apply) {
  let cache = null
  let promise = null
  return {
    async ensure(force = false) {
      if (cache && !force) return cache
      if (promise && !force) return promise
      promise = (async () => {
        try {
          const data = (await fetcher()) || {}
          cache = data
          apply(data)
        } catch {
          if (!cache) cache = {}
        } finally {
          promise = null
        }
        return cache
      })()
      return promise
    },
    get() {
      return cache || {}
    },
  }
}

export function labelOf(options, value, fallback = '-') {
  const hit = (options || []).find((o) => o.value === value)
  return hit?.label || value || fallback
}

export function colorOf(options, value, fallback = 'gray') {
  const hit = (options || []).find((o) => o.value === value)
  return hit?.color || fallback
}
