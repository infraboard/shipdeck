import API from '@/api'
import token from '@/stores/token'
import app from '@/stores/app'

/**
 * 当前工作空间「项目成员」路由（审批主战场）。
 * @param {Record<string, string>} [extraQuery]
 */
export async function currentNamespaceMembersRoute(extraQuery = {}) {
  const code = token.value?.namespace_name
  const resp = await API.mcenter.MyNamespaceList()
  const items = resp?.items || []
  const hit = (code && items.find((n) => n.code === code)) || items[0]
  if (!hit?.id) {
    const err = new Error('未找到当前空间')
    err.code = 'NAMESPACE_NOT_FOUND'
    throw err
  }
  return {
    name: 'ProjectDetail',
    params: { id: hit.id },
    query: { tab: 'members', ...extraQuery },
  }
}

/** 切到项目管理并打开当前空间成员 Tab（审批 / 加人） */
export async function goCurrentNamespaceMembers(router, extraQuery = {}) {
  const route = await currentNamespaceMembersRoute(extraQuery)
  app.value.current_system = 'ProjectSystem'
  await router.push(route)
  return route
}

/**
 * 当前工作空间「执行审批」页。
 */
export async function currentNamespaceExecutionApprovalsRoute(extraQuery = {}) {
  const code = token.value?.namespace_name
  const resp = await API.mcenter.MyNamespaceList()
  const items = resp?.items || []
  const hit = (code && items.find((n) => n.code === code)) || items[0]
  if (!hit?.id) {
    const err = new Error('未找到当前空间')
    err.code = 'NAMESPACE_NOT_FOUND'
    throw err
  }
  return {
    name: 'ProjectExecutionApprovals',
    params: { id: hit.id },
    query: { status: 'pending', ...extraQuery },
  }
}

export async function goCurrentNamespaceExecutionApprovals(router, extraQuery = {}) {
  const route = await currentNamespaceExecutionApprovalsRoute(extraQuery)
  app.value.current_system = 'ProjectSystem'
  await router.push(route)
  return route
}
