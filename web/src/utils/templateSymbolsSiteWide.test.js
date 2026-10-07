import { describe, expect, it } from 'vitest'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join, relative } from 'node:path'
// @ts-ignore - 脚本为 .mjs，这里直接复用其纯函数
import { findUndefinedSymbols } from '../../scripts/check-template-symbols.mjs'

const ROOT = new URL('../..', import.meta.url).pathname

function walk(dir, out = []) {
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) walk(p, out)
    else if (name.endsWith('.vue')) out.push(p)
  }
  return out
}

// **阻断式检查**（阶段 7）：模板引用了脚本未绑定的符号 ⇒ 运行时报错 ✗，
// 而 lint / 编译 / 普通单测**都不会发现** ✗（阶段 6 的真实事故 ✓）。
describe('全站模板符号检查', () => {
  it('所有 .vue 模板引用的符号都已在脚本中绑定', () => {
    const files = walk(join(ROOT, 'src'))
    const problems = []
    for (const f of files) {
      const bad = findUndefinedSymbols(readFileSync(f, 'utf8'), f)
      if (bad.length) problems.push(`${relative(ROOT, f)}: ${bad.join(', ')}`)
    }
    expect(problems, `模板引用了未定义符号（运行时会报错）：\n${problems.join('\n')}`).toEqual([])
  })
})
