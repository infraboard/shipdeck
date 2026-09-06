/** 发布会话详情路由（列表/创建页跳转复用） */
export function releaseSessionDetailRoute(id, query) {
  return {
    name: 'ReleaseSessionDetail',
    params: { id: String(id || '') },
    query: query || undefined,
  }
}
