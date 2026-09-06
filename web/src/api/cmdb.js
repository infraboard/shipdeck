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
}

export default CMDB_API
