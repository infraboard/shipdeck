/**
 * 应用配置 / 配置块展示工具：枚举从 GET /deploy_config/catalog 加载。
 * 页面 onMounted 先 await ensureDeployConfigCatalog()
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

export const CONFIG_BLOCK_KIND_OPTIONS = reactive([])
export const CONFIG_BLOCK_VISIBILITY_OPTIONS = reactive([])
export const CONFIG_BLOCK_SHARE_SCOPE_OPTIONS = reactive([])
export const CONFIG_BLOCK_WRITE_MODE_OPTIONS = reactive([])
export const CONFIG_FILE_FORMAT_OPTIONS = reactive([])
export const CONFIG_FILE_MODE_OPTIONS = reactive([])
export const CONFIG_VALUE_MODE_OPTIONS = reactive([])
export const CONFIG_BLOCK_STATUS_OPTIONS = reactive([])
export const CONFIG_RELEASE_STATUS_OPTIONS = reactive([])
export const CONFIG_RELEASE_SOURCE_OPTIONS = reactive([])
export const CONFIG_ROLLOUT_STATUS_OPTIONS = reactive([])
export const CONFIG_POLICY_SCOPE_OPTIONS = reactive([])
export const CONFIG_MOUNT_MERGE_MODE_OPTIONS = reactive([])

const loader = createCatalogLoader(
  () => API.mdeploy.DeployConfigCatalog(),
  (data) => {
    replaceArray(CONFIG_BLOCK_KIND_OPTIONS, data.kinds)
    replaceArray(CONFIG_BLOCK_VISIBILITY_OPTIONS, data.visibilities)
    replaceArray(CONFIG_BLOCK_SHARE_SCOPE_OPTIONS, data.share_scopes)
    replaceArray(CONFIG_BLOCK_WRITE_MODE_OPTIONS, data.write_modes)
    replaceArray(CONFIG_FILE_FORMAT_OPTIONS, data.file_formats)
    replaceArray(CONFIG_FILE_MODE_OPTIONS, data.file_modes)
    replaceArray(CONFIG_VALUE_MODE_OPTIONS, data.value_modes)
    replaceArray(CONFIG_BLOCK_STATUS_OPTIONS, data.block_statuses)
    replaceArray(CONFIG_RELEASE_STATUS_OPTIONS, data.release_statuses)
    replaceArray(CONFIG_RELEASE_SOURCE_OPTIONS, data.release_sources)
    replaceArray(CONFIG_ROLLOUT_STATUS_OPTIONS, data.rollout_statuses)
    replaceArray(CONFIG_POLICY_SCOPE_OPTIONS, data.policy_scopes)
    replaceArray(CONFIG_MOUNT_MERGE_MODE_OPTIONS, data.mount_merge_modes)
  },
)

export async function ensureDeployConfigCatalog(force = false) {
  return loader.ensure(force)
}

export function configBlockKindLabel(kind) {
  return labelOf(CONFIG_BLOCK_KIND_OPTIONS, kind)
}

export function configBlockVisibilityLabel(v) {
  return labelOf(CONFIG_BLOCK_VISIBILITY_OPTIONS, v)
}

export function configBlockShareScopeLabel(v) {
  return labelOf(CONFIG_BLOCK_SHARE_SCOPE_OPTIONS, v)
}

export function configBlockWriteModeLabel(v) {
  return labelOf(CONFIG_BLOCK_WRITE_MODE_OPTIONS, v)
}

export function configFileFormatLabel(v) {
  return labelOf(CONFIG_FILE_FORMAT_OPTIONS, v)
}

export function configFileModeLabel(v) {
  return labelOf(CONFIG_FILE_MODE_OPTIONS, v)
}

export function configValueModeLabel(v) {
  return labelOf(CONFIG_VALUE_MODE_OPTIONS, v)
}

export function configBlockStatusLabel(v) {
  return labelOf(CONFIG_BLOCK_STATUS_OPTIONS, v)
}

export function configReleaseStatusLabel(v) {
  return labelOf(CONFIG_RELEASE_STATUS_OPTIONS, v)
}

export function configReleaseSourceLabel(v) {
  return labelOf(CONFIG_RELEASE_SOURCE_OPTIONS, v)
}

export function configRolloutStatusLabel(v) {
  return labelOf(CONFIG_ROLLOUT_STATUS_OPTIONS, v)
}

export function configMountMergeModeLabel(v) {
  return labelOf(CONFIG_MOUNT_MERGE_MODE_OPTIONS, v)
}

/** 同路径多块合并支持的文件格式（与后端 IsMergeableFileFormat 一致） */
export function isMergeableConfigFileFormat(format) {
  const f = String(format || '').toLowerCase()
  return f === 'json' || f === 'yaml' || f === 'toml' || f === 'properties'
}

export function defaultMountMergeMode(format) {
  return isMergeableConfigFileFormat(format) ? 'merge' : 'overwrite'
}

/** 同路径后续块的有效合并策略 */
export function effectiveMountMergeMode(record) {
  if (!record?.mount_path || record.block_kind !== 'file') return ''
  if (String(record.mount_merge_mode || '').trim()) return record.mount_merge_mode
  return defaultMountMergeMode(record.block_file_format)
}

export function configBlockStatusColor(status) {
  const s = String(status || '').toLowerCase()
  if (s === 'active') return 'green'
  if (s === 'disabled') return 'gray'
  return 'arcoblue'
}

export function configRolloutStatusColor(status) {
  const s = String(status || '').toLowerCase()
  if (s === 'live') return 'green'
  if (s === 'pending_deploy') return 'orangered'
  if (s === 'current_not_live') return 'orangered'
  if (s === 'superseded') return 'gray'
  return 'arcoblue'
}

export function configReleaseStatusColor(status) {
  const s = String(status || '').toLowerCase()
  if (s === 'published') return 'green'
  if (s === 'draft') return 'orangered'
  return 'gray'
}

/** 配置文件内 Secret 引用：`${secret:name}` / `${secret:name.metadata.key}` */
export function parseConfigFileSecretRef(raw) {
  const s = String(raw || '').trim()
  const m = s.match(/^\$\{secret:([a-z0-9_]+)(?:\.(metadata\.[a-zA-Z0-9_]+))?\}$/)
  if (!m) return null
  return { secretName: m[1], field: m[2] || 'value' }
}

export function formatConfigFileSecretRef(secretName, field = 'value') {
  const name = String(secretName || '').trim()
  if (!name) return ''
  const f = String(field || 'value').trim()
  if (!f || f === 'value') return `\${secret:${name}}`
  if (f.startsWith('metadata.')) return `\${secret:${name}.${f}}`
  return `\${secret:${name}}`
}

export function configFileSecretRefFieldOptions(secret) {
  const opts = [{ value: 'value', label: 'value（密钥值）' }]
  const meta = secret?.metadata || {}
  Object.keys(meta)
    .filter((k) => String(k || '').trim())
    .sort()
    .forEach((key) => {
      opts.push({
        value: `metadata.${key}`,
        label: `metadata.${key}`,
      })
    })
  return opts
}

/** 配置相关时间：紧凑本地展示，避免 ISO 长串折行 */
export function formatConfigTime(time) {
  if (!time) return '-'
  const d = new Date(time)
  if (Number.isNaN(d.getTime())) return String(time)
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

/** 配置块修订号（递增序号，与凭证 v{n}、Nacos/Apollo 等配置中心习惯一致） */
export function formatConfigBlockRevision(rev) {
  const n = Number(rev)
  if (!Number.isFinite(n) || n <= 0) return '-'
  return `v${n}`
}

/** 两版修订号区间，用于 diff / 回滚提示 */
export function formatConfigBlockRevisionRange(from, to) {
  return `${formatConfigBlockRevision(from)} → ${formatConfigBlockRevision(to)}`
}

/** 单元钉住版本：未钉住则跟随块头最新版 */
export function formatConfigBlockPinRevision(rev) {
  if (rev == null || rev === '') return '跟随最新'
  return formatConfigBlockRevision(rev)
}

/** 关联是否钉在旧版（块头已升版但 pin 未跟上） */
export function isConfigBlockPinStale(pinRevision, blockRevision) {
  const pin = Number(pinRevision)
  const head = Number(blockRevision)
  if (!Number.isFinite(pin) || pin <= 0) return false
  if (!Number.isFinite(head) || head <= 0) return false
  return pin < head
}

/** 钉住列展示：落后时提示可升级目标版本 */
export function formatConfigBlockPinRevisionHint(pinRevision, blockRevision) {
  if (isConfigBlockPinStale(pinRevision, blockRevision)) {
    return `块头 ${formatConfigBlockRevision(blockRevision)}`
  }
  return ''
}

/** 关联挂载路径是否落后于配置块 default_mount_path */
export function isAttachmentMountPathStale(mountPath, defaultMountPath, kind, fileEntryCount = 1) {
  if (String(kind || '') !== 'file') return false
  if (Number(fileEntryCount) > 1) return false
  const def = String(defaultMountPath || '').trim()
  const cur = String(mountPath || '').trim()
  if (!def || !cur) return false
  return cur !== def
}

/** 解析配置块文件条目（含 legacy 单文件回退） */
export function resolveConfigBlockFileEntries(block) {
  if (!block || block.kind !== 'file') return []
  if (block.file_entries?.length) {
    return block.file_entries.map((e) => ({
      mount_path: e.mount_path || '',
      file_mode: e.file_mode || '0644',
      content: e.content || '',
    }))
  }
  if (block.file_content) {
    return [{
      mount_path: block.default_mount_path || '',
      file_mode: block.file_mode || '0644',
      content: block.file_content || '',
    }]
  }
  return []
}

export function isMultiFileConfigBlock(block) {
  return resolveConfigBlockFileEntries(block).length > 1
}

/** 关联快照/列表中的挂载列展示 */
export function formatConfigAttachmentMountLabel(item) {
  if (!item || String(item.kind || '') !== 'file') return '—'
  const paths = Array.isArray(item.file_entry_paths) ? item.file_entry_paths.filter(Boolean) : []
  const count = Number(item.file_entry_count || paths.length || 0)
  if (count > 1 || paths.length > 1) {
    return `${count || paths.length} 个文件`
  }
  const path = String(item.mount_path || paths[0] || '').trim()
  return path || '—'
}

export function configAttachmentMountTooltip(item) {
  if (!item || String(item.kind || '') !== 'file') return ''
  const paths = Array.isArray(item.file_entry_paths) ? item.file_entry_paths.filter(Boolean) : []
  if (paths.length > 1) return paths.join('\n')
  const path = String(item.mount_path || paths[0] || '').trim()
  return path
}

/** 版本列表悬停说明（修订号 + 内容摘要） */
export function configBlockRevisionTooltip(record) {
  if (!record) return ''
  const parts = [`修订号 ${record.revision ?? '-'}`]
  const digest = String(record.content_digest || '').trim()
  if (digest) parts.push(`内容摘要 ${digest.slice(0, 8)}`)
  return parts.join(' · ')
}
