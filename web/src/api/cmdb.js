import client from './client'

const CMDB_API = {
  EnvironmentCatalog: () => {
    return client.get('/api/devops-server/v1/environment/catalog')
  },
  EnvironmentList: (params) => {
    return client.get('/api/devops-server/v1/environment', { params })
  },
  EnvironmentDetail: (id) => {
    return client.get(`/api/devops-server/v1/environment/${id}`)
  },
  CreateEnvironment: (data) => {
    return client.post('/api/devops-server/v1/environment', data)
  },
  UpdateEnvironment: (id, data) => {
    return client.put(`/api/devops-server/v1/environment/${id}`, data)
  },
  DeleteEnvironment: (id) => {
    return client.delete(`/api/devops-server/v1/environment/${id}`)
  },
  ListAssetSyncJobs: (envId, params) => {
    return client.get(`/api/devops-server/v1/environment/${envId}/asset-sync/jobs`, { params })
  },
  RunAssetSync: (envId, data) => {
    return client.post(`/api/devops-server/v1/environment/${envId}/asset-sync/run`, data)
  },
  AssetSyncTaskList: (envId, params) => {
    return client.get(`/api/devops-server/v1/environment/${envId}/asset-sync/tasks`, { params })
  },
  AssetSyncTaskDetail: (envId, taskId) => {
    return client.get(`/api/devops-server/v1/environment/${envId}/asset-sync/tasks/${taskId}`)
  },
  FacilityCatalog: () => {
    return client.get('/api/devops-server/v1/facility/catalog')
  },
  FacilityList: (params) => {
    return client.get('/api/devops-server/v1/facility', { params })
  },
  FacilityDetail: (id) => {
    return client.get(`/api/devops-server/v1/facility/${id}`)
  },
  CreateFacility: (data) => {
    return client.post('/api/devops-server/v1/facility', data)
  },
  UpdateFacility: (id, data) => {
    return client.put(`/api/devops-server/v1/facility/${id}`, data)
  },
  DeleteFacility: (id) => {
    return client.delete(`/api/devops-server/v1/facility/${id}`)
  },
  ProbeKubernetesFacility: (data) => {
    return client.post('/api/devops-server/v1/facility/kubernetes/probe', data)
  },

  // 通用资源池
  ResourceCatalog: () => {
    return client.get('/api/devops-server/v1/resource/catalog')
  },
  ResourceList: (params) => {
    return client.get('/api/devops-server/v1/resource', { params })
  },
  ResourceDetail: (id, params) => {
    return client.get(`/api/devops-server/v1/resource/${id}`, { params })
  },
  ResourceAttrs: (id) => {
    return client.get(`/api/devops-server/v1/resource/${id}/attrs`)
  },
  CreateResource: (data) => {
    return client.post('/api/devops-server/v1/resource', data)
  },
  UpsertResource: (data) => {
    return client.put('/api/devops-server/v1/resource/upsert', data)
  },
  UpdateResource: (id, data) => {
    return client.put(`/api/devops-server/v1/resource/${id}`, data)
  },
  DeleteResource: (id, params) => {
    return client.delete(`/api/devops-server/v1/resource/${id}`, { params })
  },
  SyncResource: (id, data) => {
    return client.post(`/api/devops-server/v1/resource/${id}/sync`, data || {})
  },
  ResourceSyncTaskList: (id, params) => {
    return client.get(`/api/devops-server/v1/resource/${id}/sync-tasks`, { params })
  },
  AssignResource: (id, data) => {
    return client.put(`/api/devops-server/v1/resource/${id}/assign`, data)
  },
  UnassignResource: (id) => {
    return client.put(`/api/devops-server/v1/resource/${id}/unassign`)
  },
  ReallocateResource: (id) => {
    return client.put(`/api/devops-server/v1/resource/${id}/reallocate`)
  },

  // 域名 / DNS Zone（平台级；同步走插件 Job）
  DomainCatalog: () => {
    return client.get('/api/devops-server/v1/domain/catalog')
  },
  DomainZoneList: (params) => {
    return client.get('/api/devops-server/v1/domain/zones', { params })
  },
  DomainZoneDetail: (id) => {
    return client.get(`/api/devops-server/v1/domain/zones/${id}`)
  },
  CreateDomainZone: (data) => {
    return client.post('/api/devops-server/v1/domain/zones', data)
  },
  DeleteDomainZone: (id) => {
    return client.delete(`/api/devops-server/v1/domain/zones/${id}`)
  },
  SyncDomainZone: (id, data) => {
    return client.post(`/api/devops-server/v1/domain/zones/${id}/sync`, data || {})
  },
  DomainRecordList: (params) => {
    return client.get('/api/devops-server/v1/domain/records', { params })
  },
  DomainRecordDetail: (id) => {
    return client.get(`/api/devops-server/v1/domain/records/${id}`)
  },
  DomainResolve: (params) => {
    return client.get('/api/devops-server/v1/domain/resolve', { params })
  },
  CheckGatewayHosts: (data) => {
    return client.post('/api/devops-server/v1/domain/check_gateway_hosts', data)
  },
  DomainBindingList: (params) => {
    return client.get('/api/devops-server/v1/domain/bindings', { params })
  },
  BindHostname: (data) => {
    return client.post('/api/devops-server/v1/domain/bindings', data)
  },
  UnbindHostname: (id) => {
    return client.delete(`/api/devops-server/v1/domain/bindings/${id}`)
  },
}

export default CMDB_API
