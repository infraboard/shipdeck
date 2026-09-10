import client from './client'

const AI_API = {
  Catalog: () => client.get('/api/devops-server/v1/assistant/catalog'),
  ContextPack: (data) => client.post('/api/devops-server/v1/assistant/context-pack', data || {}),
  Chat: (data) => client.post('/api/devops-server/v1/assistant/chat', data || {}),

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
