import { loadAll } from 'js-yaml'
import { parse as parseToml } from 'smol-toml'

import { validateNginxConfig } from '@/utils/nginxConfigSyntax'
import { validateLuaConfig } from '@/utils/luaConfigSyntax'

export const CONFIG_FILE_FORMAT_LABELS = {
  text: '文本',
  json: 'JSON',
  yaml: 'YAML',
  properties: 'Properties',
  toml: 'TOML',
  xml: 'XML',
  nginx: 'Nginx',
  lua: 'Lua',
  other: '文本',
}

export function normalizeConfigFileFormat(format) {
  const fmt = String(format || 'text').toLowerCase()
  return fmt === 'other' ? 'text' : fmt
}

export function stripConfigSecretPlaceholders(text, asJsonString = false) {
  return String(text || '').replace(
    /\$\{secret:[^}]+\}/g,
    asJsonString ? '"__SECRET__"' : '__SECRET__',
  )
}

/** @throws {Error} */
export function parseConfigFileContent(format, text) {
  const raw = String(text || '')
  const fmt = normalizeConfigFileFormat(format)

  if (!raw.trim()) {
    if (fmt === 'text') return
    throw new Error(`${CONFIG_FILE_FORMAT_LABELS[fmt] || '内容'} 不能为空`)
  }

  switch (fmt) {
    case 'json':
      JSON.parse(stripConfigSecretPlaceholders(raw, true))
      return
    case 'yaml': {
      const docs = loadAll(stripConfigSecretPlaceholders(raw))
      if (!docs.length || docs.every((d) => d == null)) {
        throw new Error('YAML 解析结果为空')
      }
      return
    }
    case 'toml':
      parseToml(stripConfigSecretPlaceholders(raw))
      return
    case 'xml': {
      const doc = new DOMParser().parseFromString(stripConfigSecretPlaceholders(raw), 'application/xml')
      const parseError = doc.querySelector('parsererror')
      if (parseError) {
        throw new Error(parseError.textContent?.trim() || 'XML 语法错误')
      }
      return
    }
    case 'properties': {
      const lines = raw.split(/\r?\n/)
      for (let i = 0; i < lines.length; i += 1) {
        const line = lines[i].trim()
        if (!line || line.startsWith('#') || line.startsWith('!')) continue
        if (!/^[^=:#\s][^=:]*\s*[:=]\s*.+$/.test(line)) {
          throw new Error(`第 ${i + 1} 行不符合 key=value 格式`)
        }
      }
      return
    }
    case 'nginx':
      validateNginxConfig(stripConfigSecretPlaceholders(raw))
      return
    case 'lua':
      validateLuaConfig(stripConfigSecretPlaceholders(raw))
      return
    default:
      return
  }
}

export function validateConfigFileContent(format, text) {
  try {
    parseConfigFileContent(format, text)
    return { ok: true, error: '' }
  } catch (e) {
    return {
      ok: false,
      error: e?.message || `${CONFIG_FILE_FORMAT_LABELS[normalizeConfigFileFormat(format)] || '内容'}语法错误`,
    }
  }
}

export function locateConfigLintRange(editorView, err) {
  const lineNo = Number(err?.mark?.line ?? err?.lineNumber ?? err?.line)
  if (Number.isFinite(lineNo) && lineNo >= 0) {
    const lineInfo = editorView.state.doc.line(
      Math.min(lineNo + 1, editorView.state.doc.lines),
    )
    const col = Math.max(0, Number(err?.mark?.column ?? err?.column) || 0)
    const from = Math.min(lineInfo.from + col, lineInfo.to)
    return { from, to: Math.min(from + 1, lineInfo.to) || from }
  }
  return { from: 0, to: 1 }
}
