// Node 环境下没有 Web Storage API，而 `src/stores/token.js` 在**模块顶层**就调用
// `useStorage('token', {}, localStorage, ...)`。任何（间接）import 到 `@/api/client`
// 的用例一旦跑在 node 环境，导入期即抛 `ReferenceError: localStorage is not defined`，
// 整个文件 0 test 直接失败。
//
// 用法：**必须是测试文件的第一条 import**（ESM 按声明顺序求值依赖），例如
//   import '@/test/storageShim'
//   import { x } from './x'
//
// 只补最小内存实现，不引入 jsdom，也不影响生产代码。
class MemoryStorage implements Storage {
  private store = new Map<string, string>()

  get length(): number {
    return this.store.size
  }

  clear(): void {
    this.store.clear()
  }

  getItem(key: string): string | null {
    return this.store.has(key) ? (this.store.get(key) as string) : null
  }

  key(index: number): string | null {
    return Array.from(this.store.keys())[index] ?? null
  }

  removeItem(key: string): void {
    this.store.delete(key)
  }

  setItem(key: string, value: string): void {
    this.store.set(String(key), String(value))
  }
}

const g = globalThis as unknown as Record<string, unknown>
if (typeof g.localStorage === 'undefined') g.localStorage = new MemoryStorage()
if (typeof g.sessionStorage === 'undefined') g.sessionStorage = new MemoryStorage()
