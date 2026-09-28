import client from './client'

const AI_API = {
  Catalog: () => client.get('/api/devops-server/v1/assistant/catalog'),
  /** 下载预编译 shipdeck-mcp；params: { os, arch }；无产物时 404 */
  DownloadMcpBinary: (params) =>
    client.get('/api/devops-server/v1/assistant/mcp-binary', {
      params: params || {},
      responseType: 'blob',
      timeout: 120000,
      skipErrorMessage: true,
    }),
  ContextPack: (data) => client.post('/api/devops-server/v1/assistant/context-pack', data || {}),
  Chat: (data) => client.post('/api/devops-server/v1/assistant/chat', data || {}),
  ReportExcerpt: (data) => client.post('/api/devops-server/v1/assistant/report-excerpt', data || {}),
  UncoveredLines: (data) => client.post('/api/devops-server/v1/assistant/uncovered-lines', data || {}),
  ImageFindings: (data) => client.post('/api/devops-server/v1/assistant/image-findings', data || {}),
  SastFindings: (data) => client.post('/api/devops-server/v1/assistant/sast-findings', data || {}),
  ScaFindings: (data) => client.post('/api/devops-server/v1/assistant/sca-findings', data || {}),

  /** 空间 LLM 配额覆盖 */
  GetSpaceQuota: (namespace) =>
    client.get('/api/devops-server/v1/ai_provider/quota', { params: { namespace } }),
  PutSpaceQuota: (data) => client.put('/api/devops-server/v1/ai_provider/quota', data || {}),
  DeleteSpaceQuota: (namespace) =>
    client.delete('/api/devops-server/v1/ai_provider/quota', { params: { namespace } }),

  /** 空间大模型选用 */
  GetSpaceLLM: (namespace) =>
    client.get('/api/devops-server/v1/ai_provider/llm', { params: { namespace } }),
  PutSpaceLLM: (data) => client.put('/api/devops-server/v1/ai_provider/llm', data || {}),
  DeleteSpaceLLM: (namespace) =>
    client.delete('/api/devops-server/v1/ai_provider/llm', { params: { namespace } }),

  /** 平台 Provider 目录 */
  GetProviderCatalog: () => client.get('/api/devops-server/v1/ai_provider/catalog'),
  GetPlatformLLM: () => client.get('/api/devops-server/v1/ai_provider/platform/llm'),
  PutPlatformLLM: (data) => client.put('/api/devops-server/v1/ai_provider/platform/llm', data || {}),
  DeletePlatformLLM: () => client.delete('/api/devops-server/v1/ai_provider/platform/llm'),
  ListPlatformProviders: () => client.get('/api/devops-server/v1/ai_provider/platform/providers'),
  GetPlatformProvider: (id) =>
    client.get(`/api/devops-server/v1/ai_provider/platform/providers/${encodeURIComponent(id)}`),
  CreatePlatformProvider: (data) =>
    client.post('/api/devops-server/v1/ai_provider/platform/providers', data || {}),
  UpdatePlatformProvider: (id, data) =>
    client.put(
      `/api/devops-server/v1/ai_provider/platform/providers/${encodeURIComponent(id)}`,
      data || {},
    ),
  DeletePlatformProvider: (id) =>
    client.delete(`/api/devops-server/v1/ai_provider/platform/providers/${encodeURIComponent(id)}`),
  SetDefaultPlatformProvider: (id) =>
    client.post(
      `/api/devops-server/v1/ai_provider/platform/providers/${encodeURIComponent(id)}/default`,
    ),

  /** 空间 AI 资源（角色基线 ∪ 本项目覆盖） */
  ListAIResources: (params) =>
    client.get('/api/devops-server/v1/ai_resource', { params: params || {} }),
  SearchAIResources: (data) =>
    client.post('/api/devops-server/v1/ai_resource/search', data || {}),
  GetAIResource: (id, namespace) =>
    client.get(`/api/devops-server/v1/ai_resource/${encodeURIComponent(id)}`, {
      params: { namespace },
    }),
  UpsertAIResource: (data) => client.post('/api/devops-server/v1/ai_resource', data || {}),
  DeleteAIResource: (id, namespace) =>
    client.delete(`/api/devops-server/v1/ai_resource/${encodeURIComponent(id)}`, {
      params: { namespace },
    }),
  GetAIResourceCatalog: () => client.get('/api/devops-server/v1/ai_resource/catalog'),
  ApplyAIResourcePlan: (data) =>
    client.post('/api/devops-server/v1/ai_resource/apply-plan', data || {}),
  ExportAIResources: (data) =>
    client.post('/api/devops-server/v1/ai_resource/export', data || {}),
  ListAIBaselines: (params) =>
    client.get('/api/devops-server/v1/ai_resource/baselines', { params: params || {} }),
  GetAIBaseline: (id) =>
    client.get(`/api/devops-server/v1/ai_resource/baselines/${encodeURIComponent(id)}`),
  UpsertAIBaseline: (data) => client.post('/api/devops-server/v1/ai_resource/baselines', data || {}),
  DeleteAIBaseline: (id) =>
    client.delete(`/api/devops-server/v1/ai_resource/baselines/${encodeURIComponent(id)}`),
  GetAgentPolicy: (namespace) =>
    client.get('/api/devops-server/v1/assistant/agent-policy', { params: { namespace } }),
  PutAgentPolicy: (data) => client.put('/api/devops-server/v1/assistant/agent-policy', data || {}),
  DeleteAgentPolicy: (namespace) =>
    client.delete('/api/devops-server/v1/assistant/agent-policy', { params: { namespace } }),

  /** 空间 Runbook / 知识 */
  ListKnowledge: (params) =>
    client.get('/api/devops-server/v1/ai_knowledge', { params: params || {} }),
  UpsertKnowledge: (data) => client.post('/api/devops-server/v1/ai_knowledge', data || {}),
  DeleteKnowledge: (id, namespace) =>
    client.delete(`/api/devops-server/v1/ai_knowledge/${encodeURIComponent(id)}`, {
      params: { namespace },
    }),
}

export default AI_API
