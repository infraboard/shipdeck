import { watch } from 'vue'
import { hasPerm, permDenyReason } from '@/utils/perm'
import { useAuthzStore } from '@/stores/authz'

function normalize(binding) {
  const raw = binding?.value
  if (typeof raw === 'string') {
    return { code: raw, mode: 'disable' }
  }
  if (raw && typeof raw === 'object') {
    return {
      code: raw.code || raw.perm || '',
      mode: raw.mode === 'hide' ? 'hide' : 'disable',
    }
  }
  return { code: '', mode: 'disable' }
}

function applyPerm(el, binding) {
  const { code, mode } = normalize(binding)
  const ok = !code || hasPerm(code)

  if (mode === 'hide') {
    el.style.display = ok ? '' : 'none'
    el.removeAttribute('disabled')
    el.classList.remove('is-perm-denied')
    if (el.__permTitleBackup != null) {
      if (el.__permTitleBackup) el.setAttribute('title', el.__permTitleBackup)
      else el.removeAttribute('title')
      el.__permTitleBackup = null
    }
    return
  }

  // disable：保留可见，禁止点击并写原因（disabled-button-reason）
  if (ok) {
    if (el.tagName === 'BUTTON' || el.getAttribute('role') === 'button') {
      el.disabled = false
    }
    el.removeAttribute('aria-disabled')
    el.classList.remove('is-perm-denied')
    el.style.pointerEvents = ''
    el.style.opacity = ''
    if (el.__permTitleBackup != null) {
      if (el.__permTitleBackup) el.setAttribute('title', el.__permTitleBackup)
      else el.removeAttribute('title')
      el.__permTitleBackup = null
    }
    return
  }

  const reason = permDenyReason(code)
  if (el.__permTitleBackup == null) {
    el.__permTitleBackup = el.getAttribute('title') || ''
  }
  if (el.tagName === 'BUTTON' || el.getAttribute('role') === 'button') {
    el.disabled = true
  } else {
    el.setAttribute('aria-disabled', 'true')
    el.style.pointerEvents = 'none'
    el.style.opacity = '0.55'
  }
  el.classList.add('is-perm-denied')
  el.setAttribute('title', reason)
}

/**
 * v-perm="'flow.pipeline:run'"
 * v-perm="{ code: 'flow.pipeline:run', mode: 'hide' | 'disable' }"
 *
 * disable（默认）：无权限时禁用并 title 说明原因。
 * hide：无权限时隐藏。
 */
export const vPerm = {
  mounted(el, binding) {
    applyPerm(el, binding)
    const store = useAuthzStore()
    el.__permStop = watch(
      () => [store.permissions, store.isAdmin, store.loaded],
      () => applyPerm(el, binding),
      { deep: true },
    )
  },
  updated(el, binding) {
    applyPerm(el, binding)
  },
  unmounted(el) {
    el.__permStop?.()
    el.__permStop = null
  },
}

export default vPerm
