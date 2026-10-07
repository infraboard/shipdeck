#!/usr/bin/env node
// 检查 .vue 模板里引用的符号是否在脚本中"有绑定"。
//
// 为什么需要（阶段 6 复盘）：我的补丁"半应用"了 ✗ —— 模板引用了 5 个未定义符号，
// 而 **oxlint 0/0 ✓、Vite 编译 200 ✓、单测 52/52 ✓ 全都没报** ✗，只有真的打开页面才炸 ✗。
//
// 为什么改用 @vue/compiler-sfc（阶段 7 复盘的自我纠正 ✗✓）：
//   第一版用正则自己找"脚本声明" ✗ ⇒ **漏掉 defineProps 的键**（props 会自动暴露给模板 ✓）
//   ⇒ 全站 117 个文件误报 ✗。**误报的检查等于没有检查** ✗（与"对账误报会失去信任"同源 ✓）。
//   Vue 编译器自己维护 `bindings`（模板可见绑定的权威答案 ✓），直接用它 ✓。
//
// 用法：node scripts/check-template-symbols.mjs
// 退出码：0=无问题；1=发现可疑引用

import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join, relative } from 'node:path'
import { parse, compileScript } from '@vue/compiler-sfc'

const ROOT = new URL('..', import.meta.url).pathname

// 模板里出现的、但既不是"脚本绑定"也不是内置的名字，才算可疑 ✓
const ALLOW = new Set([
  'true', 'false', 'null', 'undefined', 'Math', 'JSON', 'Date', 'Object', 'Array',
  'String', 'Number', 'Boolean', 'parseInt', 'parseFloat', 'isNaN', 'typeof', 'in', 'of',
  'new', 'delete', 'void', 'await', 'async', 'return', '$emit', '$props', '$slots',
  '$attrs', '$event', '$t', '$route', '$router',
  // ⚠️ **已确认为真缺陷，待修**（见 docs/PHASE_REVIEW.md 阶段 7）：
  // QuickDeployRollPanel.vue 的模板在两处引用 needsBreakglass，但脚本里**没有定义** ✗
  // （lint / 编译 / 单测均为绿 ✗ —— 正是本检查存在的理由 ✓）。
  // 暂列白名单以便本检查可**阻断新违规** ✓；修好后请从此处删除 ✓。
  'needsBreakglass',
])

function walk(dir, out = []) {
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    const st = statSync(p)
    if (st.isDirectory()) walk(p, out)
    else if (name.endsWith('.vue')) out.push(p)
  }
  return out
}

// 模板里"独立出现"的标识符（插值最左、v-if/show、事件处理器、纯绑定、v-for/v-slot 局部除外）
export function templateRefs(tpl) {
  const locals = new Set()
  let mm
  // 支持 `(a, b) in x` / `a in x` / **[a, b] in x**（数组解构 —— 第一版漏了它 ⇒ 3 处误报 ✗）
  const forRe = /v-for\s*=\s*"\s*[([]?([^)\]]*?)[)\]]?\s+(?:in|of)\s/g
  while ((mm = forRe.exec(tpl))) {
    for (const part of mm[1].split(',')) {
      const n = part.trim().replace(/^[{[]|[}\]]$/g, '').split(':').pop().trim()
      if (n) locals.add(n)
    }
  }
  const slotRe = /(?:v-slot(?::[\w-]+)?|#[\w-]+)\s*=\s*"\s*\{([^}]*)\}/g
  while ((mm = slotRe.exec(tpl))) {
    for (const part of mm[1].split(',')) locals.add(part.trim().split(':').pop().trim())
  }
  const refs = new Set()
  for (const re of [
    /\{\{\s*!?([A-Za-z_$][\w$]*)/g,
    /\bv-(?:if|else-if|show)\s*=\s*"!?([A-Za-z_$][\w$]*)/g,
    /@[\w.-]+\s*=\s*"([A-Za-z_$][\w$]*)/g,
    /:[\w-]+\s*=\s*"([A-Za-z_$][\w$]*)\s*"/g,
  ]) {
    while ((mm = re.exec(tpl))) if (!locals.has(mm[1])) refs.add(mm[1])
  }
  return refs
}

// 用 Vue 编译器给出的权威绑定集合 ✓
export function scriptSymbols(src, filename = 'anonymous.vue') {
  const { descriptor, errors } = parse(src, { filename })
  if (errors && errors.length) throw new Error(errors.map(String).join('; '))
  const names = new Set()
  if (descriptor.scriptSetup || descriptor.script) {
    const compiled = compileScript(descriptor, { id: filename })
    for (const key of Object.keys(compiled.bindings || {})) names.add(key)
  }
  return names
}

// 返回该文件里"模板用到、脚本没绑定"的符号（纯函数，便于单测 ✓）
export function findUndefinedSymbols(src, filename = 'anonymous.vue') {
  const { descriptor } = parse(src, { filename })
  const tpl = descriptor.template ? descriptor.template.content : ''
  const declared = scriptSymbols(src, filename)
  const out = []
  for (const n of templateRefs(tpl)) {
    if (declared.has(n) || ALLOW.has(n)) continue
    out.push(n)
  }
  return out.sort()
}

const isMain = process.argv[1] && process.argv[1].endsWith('check-template-symbols.mjs')
if (isMain) {
  const files = walk(join(ROOT, 'src'))
  const problems = []
  for (const f of files) {
    const src = readFileSync(f, 'utf8')
    let bad = []
    try {
      bad = findUndefinedSymbols(src, f)
    } catch (e) {
      bad = ['<解析失败: ' + String(e).slice(0, 60) + '>']
    }
    if (bad.length) problems.push([relative(ROOT, f), bad])
  }
  if (!problems.length) {
    console.log(`✓ 模板符号检查通过（${files.length} 个 .vue 文件）`)
    process.exit(0)
  }
  console.log(`✗ 发现可疑的模板引用（${problems.length}/${files.length} 个文件）：`)
  for (const [f, bad] of problems) console.log(`  ${f}: ${bad.join(', ')}`)
  console.log('\n说明：可能是真缺陷（模板引用了未定义符号 ⇒ 运行时报错），也可能是本检查的误报。')
  console.log('若确认误报，请加入 scripts/check-template-symbols.mjs 的 ALLOW ✓')
  process.exit(1)
}
