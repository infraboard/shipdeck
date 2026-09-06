/** 内置特殊空间：启动初始化，不允许删除 */

export const DEFAULT_NS_CODE = 'default'
export const SYSTEM_NS_CODE = 'system'

export function isProtectedNamespace(code) {
  return code === DEFAULT_NS_CODE || code === SYSTEM_NS_CODE
}

export function namespaceSystemTag(code) {
  if (code === SYSTEM_NS_CODE) return '系统'
  if (code === DEFAULT_NS_CODE) return '默认'
  return ''
}

/** 列表/详情展示用标签（过滤内置 system 标记） */
export function visibleNamespaceLabels(labels) {
  const out = {}
  Object.entries(labels || {}).forEach(([key, value]) => {
    if (key === 'system') return
    out[key] = value
  })
  return out
}
