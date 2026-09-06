import { useRouter } from 'vue-router'

/**
 * 判断当前会话是否存在可返回的足迹（同窗口 history）。
 * Vue Router 4 会在 history.state 写入 back / current / forward。
 */
export function hasFootprint() {
  const state = window.history.state
  return state != null && state.back != null && state.back !== ''
}

/**
 * 足迹返回：有历史则 router.back()，否则跳到业务列表（fallback）。
 *
 * @param {import('vue-router').RouteLocationRaw} fallback 无足迹时的列表页路由
 * @returns {{ goBack: () => void, hasFootprint: () => boolean }}
 *
 * @example
 * const { goBack } = useFootprintBack({ name: 'AgentList' })
 */
export function useFootprintBack(fallback) {
  const router = useRouter()

  const goBack = () => {
    if (hasFootprint()) {
      router.back()
      return
    }
    router.push(fallback)
  }

  return {
    goBack,
    hasFootprint,
  }
}
