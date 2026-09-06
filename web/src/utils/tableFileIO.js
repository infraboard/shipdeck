/**
 * 列表页通用文件导入/导出：JSON / CSV / XLS(XLSX)。
 * 与表格列定义共用同一套 rows → 表头映射，保证「看见的列 = 导出的列」。
 */
import * as XLSX from 'xlsx'

export const TABLE_FILE_FORMATS = [
  { value: 'json', label: 'JSON', ext: 'json', mime: 'application/json;charset=utf-8' },
  { value: 'csv', label: 'CSV', ext: 'csv', mime: 'text/csv;charset=utf-8' },
  { value: 'xlsx', label: 'Excel (xlsx)', ext: 'xlsx', mime: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' },
]

export function detectTableFileFormat(filename = '', mime = '') {
  const name = String(filename || '').toLowerCase()
  const type = String(mime || '').toLowerCase()
  if (name.endsWith('.json') || type.includes('json')) return 'json'
  if (name.endsWith('.csv') || type.includes('csv')) return 'csv'
  if (name.endsWith('.xlsx') || name.endsWith('.xls') || type.includes('sheet') || type.includes('excel')) {
    return 'xlsx'
  }
  return ''
}

/** @param {{ key: string, title: string }[]} columns */
export function rowsToMatrix(columns, rows) {
  const headers = columns.map((c) => c.title)
  const body = (rows || []).map((row) =>
    columns.map((col) => {
      const raw = row?.[col.key]
      if (raw == null) return ''
      return String(raw)
    }),
  )
  return [headers, ...body]
}

/** matrix[0] = headers；按 title 匹配列定义，输出 { [key]: value }[] */
export function matrixToKeyedRows(columns, matrix) {
  if (!Array.isArray(matrix) || matrix.length < 1) return []
  const headers = (matrix[0] || []).map((h) => String(h ?? '').trim())
  const titleToKey = new Map()
  for (const col of columns) {
    titleToKey.set(String(col.title).trim(), col.key)
    if (col.aliases) {
      for (const a of col.aliases) titleToKey.set(String(a).trim(), col.key)
    }
  }
  const keyIndex = headers.map((h) => titleToKey.get(h) || '')
  if (!keyIndex.some(Boolean)) {
    throw new Error('未识别到有效表头，请使用导出文件或下载模版后再导入')
  }
  const out = []
  for (let i = 1; i < matrix.length; i += 1) {
    const line = matrix[i] || []
    const row = {}
    let hasValue = false
    keyIndex.forEach((key, idx) => {
      if (!key) return
      const val = line[idx] == null ? '' : String(line[idx]).trim()
      row[key] = val
      if (val) hasValue = true
    })
    if (hasValue) out.push(row)
  }
  return out
}

function escapeCsvCell(value) {
  const s = String(value ?? '')
  if (/[",\n\r]/.test(s)) return `"${s.replace(/"/g, '""')}"`
  return s
}

export function matrixToCsv(matrix) {
  const lines = (matrix || []).map((row) => row.map(escapeCsvCell).join(','))
  // Excel 打开 UTF-8 CSV 需要 BOM
  return `\uFEFF${lines.join('\n')}`
}

export function csvToMatrix(text) {
  const raw = String(text || '').replace(/^\uFEFF/, '')
  const rows = []
  let cell = ''
  let row = []
  let inQuotes = false
  for (let i = 0; i < raw.length; i += 1) {
    const ch = raw[i]
    const next = raw[i + 1]
    if (inQuotes) {
      if (ch === '"' && next === '"') {
        cell += '"'
        i += 1
      } else if (ch === '"') {
        inQuotes = false
      } else {
        cell += ch
      }
      continue
    }
    if (ch === '"') {
      inQuotes = true
      continue
    }
    if (ch === ',') {
      row.push(cell)
      cell = ''
      continue
    }
    if (ch === '\n') {
      row.push(cell)
      rows.push(row)
      row = []
      cell = ''
      continue
    }
    if (ch === '\r') continue
    cell += ch
  }
  if (cell.length || row.length) {
    row.push(cell)
    rows.push(row)
  }
  return rows.filter((r) => r.some((c) => String(c || '').trim()))
}

export function matrixToWorkbookBlob(matrix, sheetName = 'Sheet1') {
  const ws = XLSX.utils.aoa_to_sheet(matrix)
  const wb = XLSX.utils.book_new()
  XLSX.utils.book_append_sheet(wb, ws, sheetName.slice(0, 31) || 'Sheet1')
  const buf = XLSX.write(wb, { bookType: 'xlsx', type: 'array' })
  return new Blob([buf], {
    type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  })
}

export function workbookArrayToMatrix(data) {
  const wb = XLSX.read(data, { type: 'array' })
  const sheetName = wb.SheetNames[0]
  if (!sheetName) return []
  const sheet = wb.Sheets[sheetName]
  return XLSX.utils.sheet_to_json(sheet, { header: 1, defval: '', raw: false })
}

export function downloadBlob(blob, filename) {
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  URL.revokeObjectURL(url)
}

/**
 * @param {{ key: string, title: string }[]} columns
 * @param {Record<string, string>[]} rows keyed by column.key
 * @param {'json'|'csv'|'xlsx'} format
 */
export function exportTableFile({ columns, rows, format, filenameBase, sheetName }) {
  const fmt = TABLE_FILE_FORMATS.find((f) => f.value === format)
  if (!fmt) throw new Error(`不支持的导出格式: ${format}`)
  if (!columns?.length) throw new Error('当前没有可导出的列，请先在列设置中勾选')

  const base = filenameBase || 'export'
  const filename = `${base}.${fmt.ext}`

  if (format === 'json') {
    const list = (rows || []).map((row) => {
      const obj = {}
      for (const col of columns) obj[col.title] = row?.[col.key] ?? ''
      return obj
    })
    const blob = new Blob([`${JSON.stringify(list, null, 2)}\n`], { type: fmt.mime })
    downloadBlob(blob, filename)
    return filename
  }

  const matrix = rowsToMatrix(columns, rows)
  if (format === 'csv') {
    const blob = new Blob([matrixToCsv(matrix)], { type: fmt.mime })
    downloadBlob(blob, filename)
    return filename
  }

  const blob = matrixToWorkbookBlob(matrix, sheetName || base)
  downloadBlob(blob, filename)
  return filename
}

/**
 * 解析导入文件为 keyed rows（与 export 表头对齐）
 * @param {File} file
 * @param {{ key: string, title: string, aliases?: string[] }[]} columns
 */
export async function parseTableFile(file, columns) {
  if (!file) throw new Error('请选择文件')
  const format = detectTableFileFormat(file.name, file.type)
  if (!format) throw new Error('仅支持 JSON / CSV / Excel（.xlsx / .xls）')

  if (format === 'json') {
    const text = await file.text()
    let data
    try {
      data = JSON.parse(text)
    } catch {
      throw new Error('JSON 解析失败，请检查文件格式')
    }
    if (data && typeof data === 'object' && !Array.isArray(data)) {
      data = data.items || data.apps || data.applications || data.data || []
    }
    if (!Array.isArray(data)) throw new Error('JSON 需为对象数组，或含 items 数组')

    // 支持 { "展示名称": "..." } 或 { display_name: "..." } / { key: "..." }
    const titleToKey = new Map(columns.map((c) => [c.title, c.key]))
    for (const col of columns) {
      titleToKey.set(col.key, col.key)
      if (col.aliases) col.aliases.forEach((a) => titleToKey.set(a, col.key))
    }
    return data.map((item) => {
      if (!item || typeof item !== 'object') return {}
      const row = {}
      for (const [k, v] of Object.entries(item)) {
        const key = titleToKey.get(k) || titleToKey.get(String(k).trim())
        if (key) row[key] = v == null ? '' : String(v).trim()
      }
      return row
    }).filter((r) => Object.values(r).some((v) => String(v || '').trim()))
  }

  if (format === 'csv') {
    const text = await file.text()
    return matrixToKeyedRows(columns, csvToMatrix(text))
  }

  const buf = await file.arrayBuffer()
  return matrixToKeyedRows(columns, workbookArrayToMatrix(buf))
}
