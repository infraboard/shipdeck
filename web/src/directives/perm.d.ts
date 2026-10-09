import type { Directive } from 'vue'

// `perm.js` 是运行时实现，这里补最小类型声明，避免 TS7016（隐式 any）阻断 `npm run type-check`。
// 运行时仍由 Vite 解析到同名的 `perm.js`。
export const vPerm: Directive<HTMLElement, string | { code?: string; perm?: string; mode?: 'hide' | 'disable' }>
export default vPerm
