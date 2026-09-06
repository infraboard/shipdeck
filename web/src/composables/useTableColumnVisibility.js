import { computed, ref, watch } from 'vue'

/**
 * 表格列显示配置：与导出共用同一套可见列。
 * @param {object} options
 * @param {string} options.storageKey localStorage key
 * @param {{ key: string, title: string, defaultVisible?: boolean, alwaysVisible?: boolean, exportable?: boolean }[]} options.columns
 */
export function useTableColumnVisibility({ storageKey, columns }) {
  const allColumns = columns || []

  const loadStored = () => {
    try {
      const raw = localStorage.getItem(storageKey)
      if (!raw) return null
      const parsed = JSON.parse(raw)
      return Array.isArray(parsed) ? parsed.map(String) : null
    } catch {
      return null
    }
  }

  const defaultKeys = () =>
    allColumns.filter((c) => c.defaultVisible !== false).map((c) => c.key)

  const visibleKeys = ref(loadStored() || defaultKeys())

  watch(
    visibleKeys,
    (keys) => {
      try {
        localStorage.setItem(storageKey, JSON.stringify(keys))
      } catch {
        /* ignore quota */
      }
    },
    { deep: true },
  )

  const visibleKeySet = computed(() => new Set(visibleKeys.value))

  const isVisible = (key) => {
    const col = allColumns.find((c) => c.key === key)
    if (col?.alwaysVisible) return true
    return visibleKeySet.value.has(key)
  }

  const tableColumns = computed(() =>
    allColumns.filter((c) => {
      if (c.table === false) return false
      return isVisible(c.key)
    }),
  )

  /** 导出/模版用的列：可见且可导出（不含操作列） */
  const exportColumns = computed(() =>
    allColumns.filter((c) => {
      if (c.exportable === false) return false
      if (c.alwaysVisible && c.exportable === false) return false
      return isVisible(c.key)
    }),
  )

  /** 导入解析用：全部可导入字段（不受当前可见列限制，避免缺列无法建档） */
  const importColumns = computed(() =>
    allColumns.filter((c) => c.importable !== false && c.exportable !== false && c.key !== 'actions'),
  )

  const toggleColumn = (key, checked) => {
    const col = allColumns.find((c) => c.key === key)
    if (!col || col.alwaysVisible || col.lockVisibility) return
    const set = new Set(visibleKeys.value)
    if (checked) set.add(key)
    else set.delete(key)
    // 至少保留一列业务列（不含操作）
    const businessVisible = allColumns.filter(
      (c) => c.key !== 'actions' && c.exportable !== false && (set.has(c.key) || c.alwaysVisible),
    )
    if (!checked && !businessVisible.length) return
    visibleKeys.value = allColumns
      .filter((c) => c.alwaysVisible || set.has(c.key))
      .map((c) => c.key)
  }

  const resetColumns = () => {
    visibleKeys.value = defaultKeys()
  }

  const settingOptions = computed(() =>
    allColumns
      .filter((c) => c.key !== 'actions' && c.hideInSetting !== true)
      .map((c) => ({
        key: c.key,
        title: c.title,
        disabled: !!c.alwaysVisible || !!c.lockVisibility,
        checked: isVisible(c.key),
      })),
  )

  return {
    visibleKeys,
    tableColumns,
    exportColumns,
    importColumns,
    settingOptions,
    isVisible,
    toggleColumn,
    resetColumns,
  }
}
