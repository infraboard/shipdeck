import { inject, computed } from 'vue'

/** 流水线编辑器等全屏工作区 overlay 上下文 */
export const EDITOR_OVERLAY_KEY = Symbol('editorOverlay')

/** 与 PipelineTemplateEditorPage `.editor-workspace.is-fullscreen` 保持一致 */
export const EDITOR_FULLSCREEN_Z = 1100

/** 全屏工作区之上弹出层（Modal / Dropdown / Tooltip）最低 z-index */
export const EDITOR_POPUP_Z = 1300

export function useEditorOverlay() {
  return inject(EDITOR_OVERLAY_KEY, null)
}

/** Arco popup-container：全屏时将弹层挂载到工作区根节点，避免被全屏层遮挡 */
export function useEditorPopupContainer() {
  const overlay = useEditorOverlay()
  return computed(() => {
    if (overlay?.isFullscreen?.value) {
      const el = overlay.getPopupContainer?.()
      if (el) return el
    }
    return document.body
  })
}

/** 全屏模式下为 Modal 等显式抬高 z-index（挂载 body 时的兜底） */
export function useEditorPopupZIndex() {
  const overlay = useEditorOverlay()
  return computed(() => (overlay?.isFullscreen?.value ? EDITOR_POPUP_Z : undefined))
}
