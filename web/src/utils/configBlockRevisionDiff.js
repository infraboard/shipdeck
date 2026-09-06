import { formatConfigBlockRevision } from '@/utils/deployConfig'
import { buildTextDiffHunk, countDiffLineChanges } from '@/utils/textLineDiff'

function fileEntryLabel(entry) {
  if (!entry) return '（空）'
  const path = entry.mount_path || '（未设置路径）'
  const mode = entry.file_mode || '0644'
  return `${path} · ${mode}`
}

export function formatEnvEntry(e) {
  if (!e) return '（空）'
  const mode = e.value_mode === 'secret' ? `secret:${e.secret_name || ''}` : String(e.value ?? '')
  const remark = e.remark ? ` · ${e.remark}` : ''
  const en = e.enabled === false ? ' [停用]' : ''
  return `${mode}${remark}${en}`
}

/** 将 BlockRevisionDiff API 结果转为统一 hunk 结构 */
export function blockRevisionDiffToHunks(diff) {
  if (!diff) {
    return { hunks: [], summary: '无差异' }
  }
  const hunks = []
  const pushHunk = (hunk) => {
    if (hunk) hunks.push(hunk)
  }
  const buildHunk = (field, before, after) => buildTextDiffHunk(field, before, after)

  for (const e of diff.env_added || []) {
    pushHunk(buildHunk(`env.${e.key}`, null, formatEnvEntry(e)))
  }
  for (const e of diff.env_removed || []) {
    pushHunk(buildHunk(`env.${e.key}`, formatEnvEntry(e), null))
  }
  for (const c of diff.env_changed || []) {
    pushHunk(buildHunk(`env.${c.key}`, formatEnvEntry(c.from), formatEnvEntry(c.to)))
  }

  for (const e of diff.files_added || []) {
    pushHunk(buildHunk(`文件 · 新增 · ${fileEntryLabel(e)}`, null, e.content || ''))
  }
  for (const e of diff.files_removed || []) {
    pushHunk(buildHunk(`文件 · 删除 · ${fileEntryLabel(e)}`, e.content || '', null))
  }
  for (const c of diff.files_modified || []) {
    const label = `文件 · ${c.mount_path || fileEntryLabel(c.to)}`
    pushHunk(buildHunk(label, c.from?.content ?? '', c.to?.content ?? ''))
  }

  if (
    diff.file_changed &&
    !(diff.files_added || []).length &&
    !(diff.files_removed || []).length &&
    !(diff.files_modified || []).length
  ) {
    pushHunk(buildHunk('文件内容', diff.from_file ?? '', diff.to_file ?? ''))
  }

  const lineChanges = hunks.reduce((sum, hunk) => sum + countDiffLineChanges(hunk.lines), 0)
  const summary = hunks.length
    ? lineChanges > 0
      ? `共 ${hunks.length} 处差异，${lineChanges} 行变更`
      : `共 ${hunks.length} 处差异`
    : `${formatConfigBlockRevision(diff.from)} 与 ${formatConfigBlockRevision(diff.to)} 内容一致`
  return { hunks, summary }
}
