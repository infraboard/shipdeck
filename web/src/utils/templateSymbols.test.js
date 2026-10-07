import { describe, expect, it } from 'vitest'
// @ts-ignore - 脚本是 .mjs，直接引入其纯函数做夹具验证
import { findUndefinedSymbols } from '../../scripts/check-template-symbols.mjs'

// 用夹具证明检查器**确实能抓到**阶段 6 那类缺陷 ✓
// （当时模板引用了 5 个未定义符号 ✗，而 lint/编译/单测全绿 ✗）
describe('模板符号检查器', () => {
  it('抓到模板引用但脚本未定义的符号', () => {
    const src = `
<template>
  <a-alert v-if="reconcile" :type="reconcile.ready ? 'success' : 'warning'">
    <a-button @click="runReconcileConverge">一键修复</a-button>
  </a-alert>
</template>
<script setup>
const somethingElse = 1
</script>`
    const bad = findUndefinedSymbols(src)
    expect(bad).toContain('reconcile')
    expect(bad).toContain('runReconcileConverge')
  })

  it('脚本已定义时不报（避免噪声，噪声会被忽略）', () => {
    const src = `
<template>
  <a-alert v-if="reconcile && !reconcile.ready">
    <a-button @click="runReconcileConverge">修复</a-button>
  </a-alert>
</template>
<script setup>
import { ref } from 'vue'
const reconcile = ref(null)
async function runReconcileConverge() {}
</script>`
    expect(findUndefinedSymbols(src)).toEqual([])
  })

  it('v-for / v-slot 的局部变量不算未定义', () => {
    const src = `
<template>
  <div v-for="(row, idx) in rows" :key="idx">{{ row.name }}</div>
  <template #extra="{ hint }">{{ hint }}</template>
</template>
<script setup>
const rows = []
</script>`
    expect(findUndefinedSymbols(src)).toEqual([])
  })
})
