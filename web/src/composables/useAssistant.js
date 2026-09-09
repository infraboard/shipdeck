import { inject, provide, ref } from 'vue'

export const ASSISTANT_KEY = Symbol('shipdeck-assistant')

/**
 * 在 BackendLayout 提供全局助手：各页只传 Context Ref，不传敏感全文。
 */
export function provideAssistant() {
  const visible = ref(false)
  const contextRef = ref(null)

  const open = (refPayload) => {
    contextRef.value = refPayload || null
    visible.value = true
  }
  const close = () => {
    visible.value = false
  }

  const api = { open, close, visible, contextRef }
  provide(ASSISTANT_KEY, api)
  return api
}

export function useAssistant() {
  return inject(ASSISTANT_KEY, {
    open: () => {},
    close: () => {},
    visible: ref(false),
    contextRef: ref(null),
  })
}
