import client from './client'

var MCENTER_API = {
  Login: (data) => {
    return client.post('/api/devops-server/v1/token', data)
  },
  ChangeNamespace: (data) => {
    return client.put('/api/devops-server/v1/token/namespace', data)
  },
  MyNamespaceList: () => {
    return client.get('/api/devops-server/v1/namespace/mine')
  },
  LabelList: (params) => {
    return client.get('/api/devops-server/v1/labels', { params })
  },
  RoleList: (params) => {
    return client.get('/api/devops-server/v1/role', { params })
  },
  RoleDetail: (id) => {
    return client.get(`/api/devops-server/v1/role/${id}`)
  },
  CreateRole: (data) => {
    return client.post('/api/devops-server/v1/role', data)
  },
  UpdateRole: (data) => {
    return client.put('/api/devops-server/v1/role', data)
  },
  DeleteRole: (id) => {
    return client.delete('/api/devops-server/v1/role', { data: { id } })
  },
  UserList: (params) => {
    return client.get('/api/devops-server/v1/user', { params })
  },
  UserDetail: (id) => {
    return client.get(`/api/devops-server/v1/user/${id}`)
  },
  CreateUser: (data) => {
    return client.post('/api/devops-server/v1/user', data)
  },
  UpdateUser: (data) => {
    return client.put('/api/devops-server/v1/user', data)
  },
  DeleteUser: (id) => {
    return client.delete('/api/devops-server/v1/user', { data: { id: String(id) } })
  },
  UserProfile: () => {
    return client.get('/api/devops-server/v1/user/me')
  },
  // 当前空间有效角色与能力（前后端一体鉴权）
  AuthzMe: (params) => {
    return client.get('/api/devops-server/v1/authz/me', { params })
  },
  // 跨空间角色总览（个人中心 / 我的权限；仅展示）
  AuthzMeOverview: () => {
    return client.get('/api/devops-server/v1/authz/me/overview')
  },
  AuthzUIPreview: (data) => {
    return client.post('/api/devops-server/v1/authz/ui_preview', data)
  },
  PermissionCatalog: () => {
    return client.get('/api/devops-server/v1/permission/catalog')
  },
  PermissionList: (params) => {
    return client.get('/api/devops-server/v1/permission', { params })
  },
  RolePermissions: (id) => {
    return client.get(`/api/devops-server/v1/role/${id}/permissions`)
  },
  SetRolePermissions: (id, data) => {
    return client.put(`/api/devops-server/v1/role/${id}/permissions`, data)
  },
  EndpointList: (params) => {
    return client.get('/api/devops-server/v1/endpoint', { params })
  },
  AccessRequestCatalog: () => {
    return client.get('/api/devops-server/v1/access_request/catalog')
  },
  AccessRequestList: (params) => {
    return client.get('/api/devops-server/v1/access_request', { params })
  },
  AccessRequestRoleOptions: (params) => {
    return client.get('/api/devops-server/v1/access_request/role_options', { params })
  },
  CreateAccessRequest: (data) => {
    return client.post('/api/devops-server/v1/access_request', data)
  },
  ApproveAccessRequest: (id, data) => {
    return client.post(`/api/devops-server/v1/access_request/${id}/approve`, data || {})
  },
  RejectAccessRequest: (id, data) => {
    return client.post(`/api/devops-server/v1/access_request/${id}/reject`, data || {})
  },
  CancelAccessRequest: (id) => {
    return client.post(`/api/devops-server/v1/access_request/${id}/cancel`)
  },
  ChangePassword: (data) => {
    return client.put('/api/devops-server/v1/user/password', data)
  },
  // 个人访问凭证：PAT（有过期）/ API Token（无过期）
  CredentialList: (params, opts = {}) => {
    return client.get('/api/devops-server/v1/token/credentials', {
      params,
      skipErrorMessage: !!opts.skipErrorMessage,
    })
  },
  CreateCredential: (data) => {
    return client.post('/api/devops-server/v1/token/credentials', data)
  },
  RevokeCredential: (id) => {
    return client.delete(`/api/devops-server/v1/token/credentials/${id}`)
  },
  PolicyList: (params) => {
    return client.get('/api/devops-server/v1/policy', { params })
  },
  PolicyDetail: (id) => {
    return client.get(`/api/devops-server/v1/policy/${id}`)
  },
  CreatePolicy: (data) => {
    return client.post('/api/devops-server/v1/policy', data)
  },
  UpdatePolicy: (data) => {
    return client.put('/api/devops-server/v1/policy', data)
  },
  DeletePolicy: (id) => {
    return client.delete('/api/devops-server/v1/policy', { data: { id } })
  },
  NamespaceList: (params) => {
    return client.get('/api/devops-server/v1/namespace', { params })
  },
  NamespaceDetail: (id) => {
    return client.get(`/api/devops-server/v1/namespace/${id}`)
  },
  NamespaceMemberList: (id) => {
    return client.get(`/api/devops-server/v1/namespace/${id}/members`)
  },
  NamespaceMemberOptions: (id) => {
    return client.get(`/api/devops-server/v1/namespace/${id}/members/options`)
  },
  AddNamespaceMember: (id, data) => {
    return client.post(`/api/devops-server/v1/namespace/${id}/members`, data)
  },
  UpdateNamespaceMember: (id, data) => {
    return client.put(`/api/devops-server/v1/namespace/${id}/members`, data)
  },
  DeleteNamespaceMember: (id, memberId) => {
    return client.delete(`/api/devops-server/v1/namespace/${id}/members`, {
      data: { id: memberId },
    })
  },
  // Service Account（空间服务账号）
  ServiceAccountList: (nsId, params) => {
    return client.get(`/api/devops-server/v1/namespace/${nsId}/service_accounts`, { params })
  },
  ServiceAccountDetail: (nsId, saId) => {
    return client.get(`/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}`)
  },
  CreateServiceAccount: (nsId, data) => {
    return client.post(`/api/devops-server/v1/namespace/${nsId}/service_accounts`, data)
  },
  UpdateServiceAccount: (nsId, saId, data) => {
    return client.put(`/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}`, data)
  },
  DeleteServiceAccount: (nsId, saId) => {
    return client.delete(`/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}`)
  },
  ServiceAccountWorkloadIdentities: (nsId, saId) => {
    return client.get(`/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/workload_identities`)
  },
  CreateServiceAccountWorkloadIdentity: (nsId, saId, data) => {
    return client.post(`/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/workload_identities`, data)
  },
  DeleteServiceAccountWorkloadIdentity: (nsId, saId, bindingId) => {
    return client.delete(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/workload_identities/${bindingId}`,
    )
  },
  ServiceAccountAPIKeyList: (nsId, saId) => {
    return client.get(`/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys`)
  },
  ServiceAccountAPIKeyDetail: (nsId, saId, keyId) => {
    return client.get(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys/${keyId}`,
    )
  },
  ServiceAccountAPIKeyUsage: (nsId, saId, keyId) => {
    return client.get(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys/${keyId}/usage`,
    )
  },
  ServiceAccountAPIKeyScopeOptions: (nsId, saId) => {
    return client.get(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys/scope_options`,
    )
  },
  CreateServiceAccountAPIKey: (nsId, saId, data) => {
    return client.post(`/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys`, data)
  },
  UpdateServiceAccountAPIKey: (nsId, saId, keyId, data) => {
    return client.put(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys/${keyId}`,
      data,
    )
  },
  RevokeServiceAccountAPIKey: (nsId, saId, keyId) => {
    return client.delete(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys/${keyId}`,
    )
  },
  RotateServiceAccountAPIKey: (nsId, saId, keyId) => {
    return client.post(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys/${keyId}/rotate`,
    )
  },
  ServiceAccountEncryptionCatalog: (nsId) => {
    return client.get(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/encryption_catalog`,
    )
  },
  ServiceAccountAPIKeyEncryption: (nsId, saId, keyId) => {
    return client.get(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys/${keyId}/encryption`,
    )
  },
  PutServiceAccountAPIKeyEncryption: (nsId, saId, keyId, data) => {
    return client.put(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys/${keyId}/encryption`,
      data,
    )
  },
  DeleteServiceAccountAPIKeyEncryption: (nsId, saId, keyId) => {
    return client.delete(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys/${keyId}/encryption`,
    )
  },
  RotateServiceAccountAPIKeyEncryption: (nsId, saId, keyId, data) => {
    return client.post(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys/${keyId}/encryption:rotate`,
      data,
    )
  },
  TestServiceAccountAPIKeyEncryption: (nsId, saId, keyId, data) => {
    return client.post(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/api_keys/${keyId}/encryption:test`,
      data || {},
    )
  },
  IssueServiceAccountRuntimeToken: (nsId, saId, data) => {
    return client.post(
      `/api/devops-server/v1/namespace/${nsId}/service_accounts/${saId}/runtime_token`,
      data,
    )
  },
  CreateNamespace: (data) => {
    return client.post('/api/devops-server/v1/namespace', data)
  },
  UpdateNamespace: (data) => {
    return client.put('/api/devops-server/v1/namespace', data)
  },
  DeleteNamespace: (id) => {
    return client.delete('/api/devops-server/v1/namespace', { data: { id } })
  },
  GetStorageRetention: () => {
    return client.get('/api/devops-server/v1/sysconfig/storage_retention')
  },
  GetStorageStock: () => {
    return client.get('/api/devops-server/v1/sysconfig/storage_retention/stock', { timeout: 30000 })
  },
  UpdateStorageRetention: (data) => {
    return client.put('/api/devops-server/v1/sysconfig/storage_retention', data)
  },
  RunStoragePurge: () => {
    // 空 POST 不带 Content-Type，go-restful 会回 415。
    return client.post('/api/devops-server/v1/sysconfig/storage_retention/purge', {}, { timeout: 120000 })
  },
  FavoriteList: (params, opts = {}) => {
    return client.get('/api/devops-server/v1/favorites', {
      params,
      skipErrorMessage: !!opts.skipErrorMessage,
    })
  },
  CreateFavorite: (data) => {
    return client.post('/api/devops-server/v1/favorites', data)
  },
  DeleteFavorite: (id) => {
    return client.delete(`/api/devops-server/v1/favorites/${id}`)
  },

  /** 高危 API 执行审批（通用） */
  ExecutionApprovalList: (params) =>
    client.get('/api/devops-server/v1/execution_approval', { params }),
  ExecutionApprovalDetail: (id) =>
    client.get(`/api/devops-server/v1/execution_approval/${id}`),
  ExecutionApprovalForActor: (id, opts = {}) =>
    client.get(`/api/devops-server/v1/execution_approval/${id}/for_actor`, {
      skipErrorMessage: !!opts.skipErrorMessage,
    }),
  ClaimExecutionApproval: (id, opts = {}) =>
    client.post(`/api/devops-server/v1/execution_approval/${id}/claim`, {}, {
      skipErrorMessage: !!opts.skipErrorMessage,
    }),
  AbandonExecutionApproval: (id, opts = {}) =>
    client.post(`/api/devops-server/v1/execution_approval/${id}/abandon`, {}, {
      skipErrorMessage: !!opts.skipErrorMessage,
    }),
  ApproveExecutionApproval: (id, data) =>
    client.post(`/api/devops-server/v1/execution_approval/${id}/approve`, data || {}),
  RejectExecutionApproval: (id, data) =>
    client.post(`/api/devops-server/v1/execution_approval/${id}/reject`, data || {}),
}

export default MCENTER_API