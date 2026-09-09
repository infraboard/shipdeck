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

  /** 空间 LLM 出口覆盖 */
  GetSpaceLLM: (namespace) =>
    client.get('/api/devops-server/v1/ai_provider/llm', { params: { namespace } }),
  PutSpaceLLM: (data) => client.put('/api/devops-server/v1/ai_provider/llm', data || {}),
  DeleteSpaceLLM: (namespace) =>
    client.delete('/api/devops-server/v1/ai_provider/llm', { params: { namespace } }),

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
