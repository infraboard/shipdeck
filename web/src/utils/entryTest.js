/** 入口测试：预发/灰度按槽；正式槽按环境类型。取值不是筛选项，不进 catalog。 */

export const ENTRY_TEST_PRE = 'pre'
export const ENTRY_TEST_GRAY = 'gray'
export const ENTRY_TEST_SERVING = 'serving'

/** 与 environment catalog types 短名对齐，只用于拼按钮文案。 */
const ENV_TYPE_SHORT = {
  dev: '开发',
  test: '测试',
  staging: '集成',
  pre: '预发',
  prod: '生产',
  dr: '灾备',
}

export function entryTestKindFromUnit(unit) {
  const shape = String(unit?.release_shape || '').toLowerCase()
  const slot = String(unit?.slot_role || '').toLowerCase()
  if (shape === 'pre_release' || slot === 'pre_release') return ENTRY_TEST_PRE
  if (shape === 'gray' || slot === 'gray' || unit?._ephemeral) return ENTRY_TEST_GRAY
  return ENTRY_TEST_SERVING
}

export function envTypeOf(unit, fallback = '') {
  const raw =
    unit?.env_type ||
    unit?.environment_type ||
    unit?.environment?.type ||
    unit?.environment?.env_type ||
    fallback
  return String(raw || '').toLowerCase()
}

function envTypeShortName(envType) {
  const t = String(envType || '').toLowerCase()
  if (!t) return ''
  return ENV_TYPE_SHORT[t] || ''
}

/** 正式槽按钮：开发测试 / 测试入口 / 生产测试。标签已以「测试」结尾时改用「入口」，避免「测试测试」。 */
export function servingTestLabel(envType) {
  const name = envTypeShortName(envType)
  if (!name) return '正式测试'
  if (name.endsWith('测试')) return `${name}入口`
  return `${name}测试`
}

export function entryTestLabel(kind, envType) {
  switch (kind) {
    case ENTRY_TEST_PRE:
      return '预发测试'
    case ENTRY_TEST_GRAY:
      return '灰度白名单测试'
    default:
      return servingTestLabel(envType)
  }
}

export function entryTestModalTitle(kind, { slotProbe, envType } = {}) {
  if (kind === ENTRY_TEST_PRE && slotProbe) return '预发测试 · 打 Pod'
  return entryTestLabel(kind, envType)
}

export function entryTestUrlExtra(kind) {
  switch (kind) {
    case ENTRY_TEST_PRE:
      return '经本环境网关打独立预发 Host（Host 头由平台带上）。默认 GET /<service>/version。地址里的 * 是匹配符，请求不会带上它。'
    case ENTRY_TEST_GRAY:
      return '与正式同一对外 URL。必须带白名单头才会进灰度白名单验证槽；不带头仍走当前线上。默认 GET /<service>/version。'
    default:
      return '经本环境正式对外入口。请求落到当前接流槽。默认 GET /<service>/version。地址里的 * 是匹配符，请求不会带上它。'
  }
}
