/**
 * 权限展示字典：从 GET /permission/catalog 加载。
 * 禁止再维护 ROLE_DISPLAY / PERM_APPLY_HINTS / PERM_DOMAIN_LABEL 硬编码。
 * 登录后 authz.load 会 ensure；页面也可自行 await ensurePermissionCatalog()。
 */
import { reactive } from 'vue'
import API from '@/api'
import { useAuthzStore } from '@/stores/authz'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

/** @type {import('vue').Reactive<Record<string, string>>} */
export const ROLE_DISPLAY = reactive({})

/** @type {import('vue').Reactive<Record<string, { role: string, label: string, reason: string }>>} */
export const PERM_APPLY_HINTS = reactive({})

/** @type {import('vue').Reactive<Record<string, string>>} */
const PERM_DOMAIN_LABEL = reactive({})

/** @type {import('vue').Reactive<Record<string, string>>} */
const PERM_ACTION_LABEL = reactive({})

/** @type {import('vue').Reactive<Record<string, string>>} */
const PERM_LABEL = reactive({})

export const PERM_DOMAIN_OPTIONS = reactive([])
export const PERM_ACTION_OPTIONS = reactive([])
export const PERM_BUILTIN_ROLE_OPTIONS = reactive([])
export const PERM_APPLY_HINT_OPTIONS = reactive([])
export const PERM_PERMISSION_OPTIONS = reactive([])

function clearObject(obj) {
  Object.keys(obj).forEach((k) => delete obj[k])
}

function assignMap(target, entries) {
  clearObject(target)
  for (const [k, v] of Object.entries(entries || {})) {
    if (k) target[k] = v
  }
}

const loader = createCatalogLoader(
  () => API.mcenter.PermissionCatalog(),
  (data) => {
    replaceArray(PERM_DOMAIN_OPTIONS, data.domains || [])
    replaceArray(PERM_ACTION_OPTIONS, data.actions || [])
    replaceArray(PERM_BUILTIN_ROLE_OPTIONS, data.builtin_roles || [])
    replaceArray(PERM_APPLY_HINT_OPTIONS, data.apply_hints || [])
    replaceArray(PERM_PERMISSION_OPTIONS, data.permissions || [])

    const domains = {}
    for (const o of data.domains || []) {
      if (o?.value) domains[o.value] = o.label || o.value
    }
    assignMap(PERM_DOMAIN_LABEL, domains)

    const actions = {}
    for (const o of data.actions || []) {
      if (o?.value) actions[o.value] = o.label || o.value
    }
    assignMap(PERM_ACTION_LABEL, actions)

    const roles = {}
    for (const o of data.builtin_roles || []) {
      if (o?.value) roles[o.value] = o.label || o.value
    }
    assignMap(ROLE_DISPLAY, roles)

    const perms = {}
    for (const o of data.permissions || []) {
      if (o?.value) perms[o.value] = o.label || o.value
    }
    assignMap(PERM_LABEL, perms)

    const hints = {}
    for (const h of data.apply_hints || []) {
      if (!h?.perm_code) continue
      hints[h.perm_code] = {
        role: h.apply_role || '',
        label: h.label || '',
        reason: h.reason || '',
      }
    }
    assignMap(PERM_APPLY_HINTS, hints)
  },
)

export async function ensurePermissionCatalog(force = false) {
  return loader.ensure(force)
}

/** 是否拥有指定能力码（需先 authzStore.load） */
export function hasPerm(code) {
  return useAuthzStore().hasPerm(code)
}

export function hasAnyPerm(...codes) {
  return useAuthzStore().hasAnyPerm(...codes)
}

export function roleDisplayName(name) {
  if (!name) return ''
  return ROLE_DISPLAY[name] || name
}

/** 能力码人话标签；未知则回退为简短域描述 */
export function permLabel(code) {
  if (!code) return ''
  if (PERM_LABEL[code]) return PERM_LABEL[code]
  const hint = PERM_APPLY_HINTS[code]
  if (hint?.label) return hint.label
  const [domain, rest] = String(code).split('.')
  const domainLabel = PERM_DOMAIN_LABEL[domain] || domain
  if (!rest) return domainLabel
  const [resource, action] = rest.split(':')
  const actionHint = PERM_ACTION_LABEL[action] || action || ''
  return `${domainLabel} · ${resource || ''}${actionHint ? `（${actionHint}）` : ''}`.trim()
}

export function permDomainLabel(code) {
  const domain = String(code || '').split('.')[0]
  return PERM_DOMAIN_LABEL[domain] || domain || '其他'
}

/** 无权限时的可读原因（用于 Tooltip / disabled 文案）——对用户说「做什么」+「申请什么角色」 */
export function permDenyReason(code) {
  if (!code || hasPerm(code)) return ''
  const hint = PERM_APPLY_HINTS[code]
  const what = hint?.label || permLabel(code)
  const store = useAuthzStore()
  if (!store.canCreateAccessRequest()) {
    return `暂无「${what}」权限，请联系空间负责人或空间管理员在「项目成员」中为你绑定角色`
  }
  if (hint?.role) {
    return `暂无「${what}」权限，可申请「${roleDisplayName(hint.role)}」角色`
  }
  return `暂无「${what}」权限，可前往「我的申请」提交角色申请`
}

/** 缺权后的下一步：可申请则去申请；否则去项目成员（让负责人处理） */
export function permDenyNextRoute(code) {
  const store = useAuthzStore()
  if (store.canCreateAccessRequest()) {
    return accessRequestRoute(code || {})
  }
  return { name: 'ProjectList' }
}

/**
 * 跳转权限申请页；传入能力码时自动预填角色/理由并打开弹窗。
 * @param {string|Record<string,string>} codeOrQuery
 */
export function accessRequestRoute(codeOrQuery = {}) {
  const query = { open: '1', mine: 'true' }
  if (typeof codeOrQuery === 'string' && codeOrQuery) {
    const hint = PERM_APPLY_HINTS[codeOrQuery]
    query.perm = codeOrQuery
    if (hint?.role) query.role = hint.role
    if (hint?.reason) query.reason = hint.reason
  } else if (codeOrQuery && typeof codeOrQuery === 'object') {
    Object.assign(query, codeOrQuery)
  }
  return {
    name: 'AccessRequestList',
    query,
  }
}

/**
 * 按 menu.perm / menu.anyPerm 过滤侧栏；无 perm 字段则保留。
 * 子菜单全部被滤空时，父级一并隐藏。
 */
export function filterMenusByPerm(menus = [], checker = hasPerm) {
  const out = []
  for (const menu of menus) {
    if (!menu) continue
    const children = menu.children?.length
      ? filterMenusByPerm(menu.children, checker)
      : menu.children
    if (menu.children?.length && (!children || !children.length)) {
      continue
    }
    if (menu.perm && !checker(menu.perm)) {
      continue
    }
    if (menu.anyPerm?.length && !menu.anyPerm.some((c) => checker(c))) {
      continue
    }
    out.push(children !== menu.children ? { ...menu, children } : menu)
  }
  return out
}

/** 与后端 MenuCatalog 对齐的系统；占位域（测试/安全等）不在此列 */
export const AUTHZ_MENU_SYSTEM_KEYS = [
  'DashBoard',
  'ProjectSystem',
  'ResourceSystem',
  'DevelopSystem',
  'OpsSystem',
  'SettingsSystem',
  'ProfileSystem',
]

/**
 * 解析当前系统侧栏菜单。
 * - authz 已加载且系统在 menu_tree：直接用服务端树（结构/标题/图标权威）
 * - 占位域（不在 MenuCatalog）：保留本地 menus
 * - catalog 系统但不在用户树：空（无权限）
 * - 无 menu_tree：回退 filterMenusByPerm(本地)
 */
export function resolveMenusForSystem(localMenus = [], systemKey, authz) {
  if (!authz?.loaded) return localMenus
  const tree = authz.menuTree
  if (!tree?.length) {
    return filterMenusByPerm(localMenus, (c) => authz.hasPerm(c))
  }
  const sys = tree.find((s) => s.key === systemKey)
  if (sys) {
    return normalizeServerMenus(sys.menus || [])
  }
  if (!AUTHZ_MENU_SYSTEM_KEYS.includes(systemKey)) {
    return localMenus
  }
  return []
}

/** @deprecated 使用 resolveMenusForSystem */
export function filterMenusByAuthz(localMenus = [], systemKey, authz) {
  return resolveMenusForSystem(localMenus, systemKey, authz)
}

/** 顶栏系统是否可见（依据 menu_tree；未收录的系统保持可见，如测试/安全占位） */
export function isSystemVisibleInAuthz(systemKey, authz) {
  if (!authz?.loaded) return true
  const tree = authz.menuTree
  if (!tree?.length) return true
  if (!AUTHZ_MENU_SYSTEM_KEYS.includes(systemKey)) return true
  return tree.some((s) => s.key === systemKey)
}

function normalizeServerMenus(menus = []) {
  return (menus || [])
    .filter((m) => m?.key)
    .map((m) => ({
      key: m.key,
      title: m.title,
      icon: m.icon,
      children: m.children?.length ? normalizeServerMenus(m.children) : undefined,
    }))
}
