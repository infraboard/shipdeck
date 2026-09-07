/**
 * 应用列表：表格展示值与导出/导入共用同一套字段映射。
 * 可见列配置同时约束导出列，保证「页面看到的 = 导出的」。
 */
import API from '@/api'

const NAME_PATTERN = /^[a-z0-9][a-z0-9_-]*$/

export function formatAppStatus(status) {
  return status === 'active' ? '启用' : status === 'disabled' ? '停用' : status || '-'
}

export function parseAppStatus(text) {
  const v = String(text || '').trim().toLowerCase()
  if (!v) return ''
  if (v === '启用' || v === 'active' || v === 'enable' || v === 'enabled') return 'active'
  if (v === '停用' || v === 'disabled' || v === 'disable') return 'disabled'
  return v
}

export function formatAppTime(time) {
  if (!time) return '-'
  try {
    return new Date(time).toLocaleString('zh-CN')
  } catch {
    return String(time)
  }
}

/**
 * 列定义：table 渲染与 exportValue 同源。
 * - exportable:false → 不进导出（如操作列）
 * - importable:false → 导入时忽略（如创建人/时间）
 * - fieldGroup: 组合列在导出时展开为多个逻辑字段（仍跟随该列可见性）
 */
export const APP_LIST_COLUMN_DEFS = [
  {
    key: 'app',
    title: '应用',
    defaultVisible: true,
    slotName: 'name',
    // 导出展开为用户在该格里能看到的信息
    exportFields: [
      {
        key: 'display_name',
        title: '展示名称',
        aliases: ['display_name', '显示名称'],
        getValue: (r) => r.display_name || '',
      },
      {
        key: 'name',
        title: '应用标识',
        aliases: ['name', '标识', '应用名称'],
        getValue: (r) => r.name || '',
      },
    ],
  },
  {
    key: 'description',
    title: '描述',
    defaultVisible: false,
    dataIndex: 'description',
    ellipsis: true,
    exportFields: [
      {
        key: 'description',
        title: '描述',
        aliases: ['description', '用途说明'],
        getValue: (r) => r.description || '',
      },
    ],
  },
  {
    key: 'repo',
    title: '代码仓库',
    defaultVisible: true,
    slotName: 'repo',
    exportFields: [
      {
        key: 'repo_url',
        title: '仓库地址',
        aliases: ['repo_url', '仓库', '仓库 URL'],
        getValue: (r) => r.repo_url || '',
      },
      {
        key: 'repo_branch',
        title: '默认分支',
        aliases: ['repo_branch', '分支'],
        getValue: (r) => r.repo_branch || 'main',
      },
    ],
  },
  {
    key: 'status',
    title: '状态',
    defaultVisible: true,
    slotName: 'status',
    width: 100,
    align: 'center',
    exportFields: [
      {
        key: 'status',
        title: '状态',
        aliases: ['status'],
        getValue: (r) => formatAppStatus(r.status),
      },
    ],
  },
  {
    key: 'create_by',
    title: '创建人',
    defaultVisible: true,
    dataIndex: 'create_by',
    width: 120,
    importable: false,
    exportFields: [
      {
        key: 'create_by',
        title: '创建人',
        aliases: ['create_by'],
        getValue: (r) => r.create_by || '',
        importable: false,
      },
    ],
  },
  {
    key: 'create_at',
    title: '创建时间',
    defaultVisible: true,
    slotName: 'create_at',
    width: 170,
    importable: false,
    exportFields: [
      {
        key: 'create_at',
        title: '创建时间',
        aliases: ['create_at', '创建于'],
        getValue: (r) => formatAppTime(r.create_at),
        importable: false,
      },
    ],
  },
  {
    key: 'actions',
    title: '操作',
    defaultVisible: true,
    alwaysVisible: true,
    exportable: false,
    importable: false,
    hideInSetting: true,
    slotName: 'actions',
    width: 112,
    align: 'center',
  },
]

/** 由可见的表格列展开为导出字段列（后代导出复用） */
export function resolveExportFields(columnDefs, visibleKeys) {
  const keySet = new Set(visibleKeys)
  const fields = []
  const seen = new Set()
  for (const col of columnDefs) {
    if (col.exportable === false) continue
    if (col.key === 'actions') continue
    if (!keySet.has(col.key)) continue
    for (const f of col.exportFields || []) {
      if (seen.has(f.key)) continue
      seen.add(f.key)
      fields.push(f)
    }
  }
  return fields
}

/** 导入解析用：全部可导入字段（含当前隐藏列对应字段，便于模版补全） */
export function resolveImportFields(columnDefs) {
  const fields = []
  const seen = new Set()
  for (const col of columnDefs) {
    if (col.exportable === false || col.key === 'actions') continue
    for (const f of col.exportFields || []) {
      if (f.importable === false) continue
      if (col.importable === false) continue
      if (seen.has(f.key)) continue
      seen.add(f.key)
      fields.push(f)
    }
  }
  // 导入建档还需要描述；即便表格未开描述列也允许模版带上
  if (!seen.has('description')) {
    fields.push({
      key: 'description',
      title: '描述',
      aliases: ['description', '用途说明'],
      getValue: (r) => r.description || '',
    })
  }
  return fields
}

export function recordsToExportRows(records, exportFields) {
  return (records || []).map((record) => {
    const row = {}
    for (const f of exportFields) {
      row[f.key] = f.getValue(record)
    }
    return row
  })
}

/**
 * 按当前筛选条件拉取全部分页（导出模版 / 全量导出共用）
 */
export async function fetchAllApplications({ keywords, status, pageSize = 100, onProgress } = {}) {
  const page_size = Math.min(Math.max(Number(pageSize) || 100, 1), 200)
  let page_number = 1
  let total = Infinity
  const items = []

  while (items.length < total) {
    const resp = await API.flow.ApplicationList({
      page_size,
      page_number,
      keywords: keywords || undefined,
      status: status || undefined,
    })
    const batch = resp?.items || []
    total = Number(resp?.total ?? items.length + batch.length)
    items.push(...batch)
    if (typeof onProgress === 'function') {
      onProgress({ loaded: items.length, total })
    }
    if (!batch.length) break
    page_number += 1
    if (page_number > 500) break
  }
  return items
}

export function keyedRowToCreatePayload(row) {
  const name = String(row.name || row['应用标识'] || '').trim()
  const displayName = String(row.display_name || row['展示名称'] || '').trim()
  const description = String(row.description || row['描述'] || '').trim()
  const repoUrl = String(row.repo_url || row['仓库地址'] || '').trim()
  const repoBranch = String(row.repo_branch || row['默认分支'] || '').trim() || 'main'

  if (!name) throw new Error('缺少应用标识')
  if (!NAME_PATTERN.test(name)) {
    throw new Error(`应用标识格式不正确: ${name}`)
  }
  if (!repoUrl) throw new Error(`「${name}」缺少仓库地址`)

  const services = normalizeImportServices(row.services || row['服务'] || [])
  if (services.length) {
    return {
      name,
      display_name: displayName,
      description: description || displayName || name,
      repo_url: repoUrl,
      repo_branch: repoBranch,
      create_default_service: false,
      services,
    }
  }

  return {
    name,
    display_name: displayName,
    description: description || displayName || name,
    repo_url: repoUrl,
    repo_branch: repoBranch,
    create_default_service: true,
    services: [],
  }
}

function pick(obj, ...keys) {
  for (const k of keys) {
    if (obj?.[k] !== undefined && obj?.[k] !== null && String(obj[k]).trim() !== '') {
      return obj[k]
    }
  }
  return undefined
}

function normalizeImportServices(raw) {
  if (!Array.isArray(raw) || !raw.length) return []
  return raw.map((svc, idx) => {
    if (!svc || typeof svc !== 'object') {
      throw new Error(`services[${idx}] 无效`)
    }
    const name = String(pick(svc, 'name', '服务标识') || '').trim()
    const path = String(pick(svc, 'path', '路径', '仓库内路径') || '').trim()
    if (!name) throw new Error(`services[${idx}] 缺少服务标识`)
    if (!NAME_PATTERN.test(name)) {
      throw new Error(`服务标识格式不正确: ${name}`)
    }
    if (!path) throw new Error(`服务「${name}」缺少 path`)
    const portRaw = pick(svc, 'port', '端口')
    const port =
      portRaw === undefined || portRaw === null || portRaw === ''
        ? null
        : Number(portRaw)
    return {
      name,
      display_name: String(pick(svc, 'display_name', '展示名称') || '').trim(),
      description: String(pick(svc, 'description', '描述') || '').trim(),
      path,
      language: String(pick(svc, 'language', '语言') || '').trim(),
      tech_stack: String(pick(svc, 'tech_stack', '技术栈') || '').trim(),
      criticality: String(pick(svc, 'criticality', '业务关键级') || '').trim(),
      build_command: String(pick(svc, 'build_command', '构建命令') || '').trim(),
      dockerfile_path: String(pick(svc, 'dockerfile_path', 'Dockerfile') || '').trim(),
      build_context: String(pick(svc, 'build_context', '构建上下文') || '').trim(),
      artifact_path: String(pick(svc, 'artifact_path', '产物路径') || '').trim(),
      port: Number.isFinite(port) ? port : null,
      health_check: String(pick(svc, 'health_check', '健康检查') || '').trim(),
    }
  })
}

/**
 * 解析应用导入 JSON：
 * - 单对象：{ name, repo_url, services: [...] }（一应用多服务 monorepo）
 * - 数组：多应用；元素可带 services
 */
export function parseApplicationImportJSON(text) {
  const data = JSON.parse(text)
  if (Array.isArray(data)) {
    if (!data.length) return []
    return data.map((item, i) => {
      if (!item || typeof item !== 'object') {
        throw new Error(`第 ${i + 1} 项不是对象`)
      }
      return keyedRowToCreatePayload(item)
    })
  }
  if (data && typeof data === 'object') {
    return [keyedRowToCreatePayload(data)]
  }
  throw new Error('JSON 须为应用对象或应用数组')
}

/**
 * 逐条创建；返回 { ok, fail, errors }
 * row 可为表格行，或已归一化的 CreateApplication 载荷（含 services）
 */
export async function importApplicationsFromRows(rows, { createFn } = {}) {
  const create = createFn || ((payload) => API.flow.CreateApplication(payload))
  let ok = 0
  const errors = []
  for (let i = 0; i < rows.length; i += 1) {
    const row = rows[i]
    try {
      const payload =
        row?.__payload && typeof row.__payload === 'object'
          ? row.__payload
          : keyedRowToCreatePayload(row)
      await create(payload)
      ok += 1
    } catch (err) {
      errors.push({
        index: i + 1,
        name: row?.name || row?.display_name || row?.__payload?.name || `#${i + 1}`,
        message: err?.message || String(err),
      })
    }
  }
  return { ok, fail: errors.length, errors }
}
